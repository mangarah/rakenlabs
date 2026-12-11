package wallet

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/rakenlabs/backend/internal/payment"
)

const (
	minTopup = 10_000
	maxTopup = 100_000_000
)

type Service struct {
	store    Store
	provider payment.Provider
}

func NewService(store Store, provider payment.Provider) *Service {
	return &Service{store: store, provider: provider}
}

func (s *Service) Get(ctx context.Context, userID string) (Wallet, error) {
	return s.store.Get(ctx, userID)
}

func (s *Service) Balance(ctx context.Context, userID string) (int64, error) {
	w, err := s.store.Get(ctx, userID)
	if err != nil {
		return 0, err
	}
	return w.Balance, nil
}

func (s *Service) Topup(ctx context.Context, userID string, amount int64) (TopupResult, error) {
	if amount < minTopup || amount > maxTopup {
		return TopupResult{}, fmt.Errorf("%w: nominal topup harus antara %d dan %d", ErrValidation, minTopup, maxTopup)
	}
	id := uuid.NewString()
	p := Payment{
		ID:          id,
		UserID:      userID,
		Provider:    s.provider.Name(),
		ProviderRef: id,
		Amount:      amount,
		Status:      "pending",
	}
	if err := s.store.CreatePayment(ctx, p); err != nil {
		return TopupResult{}, err
	}
	charge, err := s.provider.CreateCharge(ctx, id, amount)
	if err != nil {
		_, _ = s.store.ApplyWebhook(ctx, id, "failed", []byte(`{"error":"charge_failed"}`))
		return TopupResult{}, fmt.Errorf("create charge: %w", err)
	}
	return TopupResult{
		PaymentID:   id,
		Provider:    p.Provider,
		Amount:      amount,
		Status:      "pending",
		RedirectURL: charge.RedirectURL,
	}, nil
}

func (s *Service) Ledger(ctx context.Context, userID string, limit, offset int) (LedgerPage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := s.store.Ledger(ctx, userID, limit, offset)
	if err != nil {
		return LedgerPage{}, err
	}
	return LedgerPage{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

func (s *Service) Credit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error) {
	balance, _, err := s.store.Credit(ctx, userID, amount, typ, ref)
	return balance, err
}

func (s *Service) Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error) {
	balance, _, err := s.store.Debit(ctx, userID, amount, typ, ref)
	return balance, err
}

// ProcessWebhook resolves our own payment record from the verified provider
// reference, cross-checks the amount and applies the status atomically.
func (s *Service) ProcessWebhook(ctx context.Context, providerName string, event payment.WebhookEvent) (bool, error) {
	if event.Status == payment.StatusPending {
		return false, nil
	}
	rec, err := s.store.PaymentByRef(ctx, providerName, event.ProviderRef)
	if err != nil {
		return false, err
	}
	if event.Amount > 0 && event.Amount != rec.Amount {
		return false, ErrAmountMismatch
	}
	return s.store.ApplyWebhook(ctx, rec.ID, string(event.Status), event.Raw)
}
