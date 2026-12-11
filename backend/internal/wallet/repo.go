package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) Get(ctx context.Context, userID string) (Wallet, error) {
	var w Wallet
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, balance, currency FROM wallets WHERE user_id = $1`, userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.Currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	return w, err
}

func (r *Repo) Credit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, bool, error) {
	return r.apply(ctx, userID, amount, typ, ref, false)
}

func (r *Repo) Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, bool, error) {
	return r.apply(ctx, userID, amount, typ, ref, true)
}

// apply moves money in one transaction: lock the wallet row, insert the ledger
// entry (skipping duplicates), then recompute the cached balance from the
// ledger. The row lock serializes concurrent debits so balance cannot go below
// zero, and the unique (wallet, type, reference) index makes retries harmless.
func (r *Repo) apply(ctx context.Context, userID string, amount int64, typ, ref string, debit bool) (int64, bool, error) {
	if amount <= 0 {
		return 0, false, ErrValidation
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback(ctx)

	var walletID string
	var balance int64
	err = tx.QueryRow(ctx,
		`SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID,
	).Scan(&walletID, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrWalletNotFound
	}
	if err != nil {
		return 0, false, err
	}

	signed := amount
	if debit {
		signed = -amount
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO wallet_ledger (wallet_id, amount, type, reference_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (wallet_id, type, reference_id) DO NOTHING`,
		walletID, signed, typ, ref,
	)
	if err != nil {
		return 0, false, err
	}
	if tag.RowsAffected() == 0 {
		return balance, false, tx.Commit(ctx)
	}
	if debit && balance < amount {
		return 0, false, ErrInsufficientFunds
	}

	err = tx.QueryRow(ctx, `
		UPDATE wallets
		SET balance = (SELECT COALESCE(SUM(amount), 0) FROM wallet_ledger WHERE wallet_id = $1)
		WHERE id = $1
		RETURNING balance`, walletID,
	).Scan(&balance)
	if err != nil {
		return 0, false, err
	}
	return balance, true, tx.Commit(ctx)
}

func (r *Repo) Ledger(ctx context.Context, userID string, limit, offset int) ([]Entry, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM wallet_ledger l
		JOIN wallets w ON w.id = l.wallet_id
		WHERE w.user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT l.id, l.amount, l.type, l.reference_id, l.created_at
		FROM wallet_ledger l
		JOIN wallets w ON w.id = l.wallet_id
		WHERE w.user_id = $1
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Entry, 0, limit)
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Amount, &e.Type, &e.ReferenceID, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, e)
	}
	return items, total, rows.Err()
}

func (r *Repo) CreatePayment(ctx context.Context, p Payment) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO payments (id, user_id, provider, provider_ref, amount, status)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		p.ID, p.UserID, p.Provider, p.ProviderRef, p.Amount, p.Status)
	return err
}

func (r *Repo) PaymentByRef(ctx context.Context, provider, ref string) (Payment, error) {
	var p Payment
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, provider, COALESCE(provider_ref, ''), amount, status, raw_payload, created_at
		FROM payments WHERE provider = $1 AND provider_ref = $2`,
		provider, ref,
	).Scan(&p.ID, &p.UserID, &p.Provider, &p.ProviderRef, &p.Amount, &p.Status, &p.RawPayload, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrPaymentNotFound
	}
	return p, err
}

// ApplyWebhook marks a pending payment and, when paid, appends the topup ledger
// entry in the same transaction. A second delivery observes status != pending
// and is ignored; the ledger unique index is a second line of defence.
func (r *Repo) ApplyWebhook(ctx context.Context, paymentID, status string, raw []byte) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var userID string
	var amount int64
	var current string
	err = tx.QueryRow(ctx,
		`SELECT user_id, amount, status FROM payments WHERE id = $1 FOR UPDATE`, paymentID,
	).Scan(&userID, &amount, &current)
	if err != nil {
		return false, err
	}
	if current != "pending" {
		return false, tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE payments SET status = $2, raw_payload = $3::jsonb WHERE id = $1`,
		paymentID, status, string(raw),
	); err != nil {
		return false, err
	}
	if status != "paid" {
		return true, tx.Commit(ctx)
	}

	var walletID string
	var balance int64
	if err := tx.QueryRow(ctx,
		`SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID,
	).Scan(&walletID, &balance); err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO wallet_ledger (wallet_id, amount, type, reference_id)
		VALUES ($1, $2, 'topup', $3)
		ON CONFLICT (wallet_id, type, reference_id) DO NOTHING`,
		walletID, amount, "payment:"+paymentID,
	)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE wallets
			SET balance = (SELECT COALESCE(SUM(amount), 0) FROM wallet_ledger WHERE wallet_id = $1)
			WHERE id = $1`, walletID); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}
