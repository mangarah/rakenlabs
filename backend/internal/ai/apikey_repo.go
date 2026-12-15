package ai

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type APIKeyRepo struct {
	db *pgxpool.Pool
}

func NewAPIKeyRepo(db *pgxpool.Pool) *APIKeyRepo { return &APIKeyRepo{db: db} }

const apiKeyColumns = `id, user_id, name, key_prefix, budget, created_at, last_used_at, revoked_at`

func scanAPIKey(row pgx.Row) (APIKey, error) {
	var k APIKey
	err := row.Scan(&k.ID, &k.UserID, &k.Name, &k.Prefix, &k.Budget, &k.CreatedAt, &k.LastUsedAt, &k.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return APIKey{}, ErrAPIKeyInvalid
	}
	return k, err
}

func (r *APIKeyRepo) Create(ctx context.Context, k APIKey, keyHash string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO api_keys (id, user_id, name, key_prefix, key_hash, budget)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		k.ID, k.UserID, k.Name, k.Prefix, keyHash, k.Budget)
	return err
}

func (r *APIKeyRepo) List(ctx context.Context, userID string) ([]APIKey, error) {
	rows, err := r.db.Query(ctx, `SELECT `+apiKeyColumns+` FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]APIKey, 0)
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *APIKeyRepo) Update(ctx context.Context, userID, id string, name *string, budget *int64) error {
	var nameArg, budgetArg any
	if name != nil {
		nameArg = *name
	}
	if budget != nil {
		budgetArg = *budget
	}
	_, err := r.db.Exec(ctx, `
		UPDATE api_keys SET
			name = COALESCE($3, name),
			budget = COALESCE($4, budget)
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`, id, userID, nameArg, budgetArg)
	return err
}

func (r *APIKeyRepo) Revoke(ctx context.Context, userID, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		id, userID)
	return err
}

func (r *APIKeyRepo) ByHash(ctx context.Context, keyHash string) (APIKey, error) {
	return scanAPIKey(r.db.QueryRow(ctx, `SELECT `+apiKeyColumns+` FROM api_keys WHERE key_hash = $1`, keyHash))
}

func (r *APIKeyRepo) Touch(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, id)
	return err
}
