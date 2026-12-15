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

func (r *APIKeyRepo) Create(ctx context.Context, k APIKey, keyHash string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO api_keys (id, user_id, name, key_prefix, key_hash)
		VALUES ($1, $2, $3, $4, $5)`,
		k.ID, k.UserID, k.Name, k.Prefix, keyHash)
	return err
}

func (r *APIKeyRepo) List(ctx context.Context, userID string) ([]APIKey, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, name, key_prefix, created_at, last_used_at, revoked_at
		FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]APIKey, 0)
	for rows.Next() {
		var k APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.Prefix, &k.CreatedAt, &k.LastUsedAt, &k.RevokedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *APIKeyRepo) Revoke(ctx context.Context, userID, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		id, userID)
	return err
}

func (r *APIKeyRepo) ByHash(ctx context.Context, keyHash string) (APIKey, error) {
	var k APIKey
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, name, key_prefix, created_at, last_used_at, revoked_at
		FROM api_keys WHERE key_hash = $1`, keyHash,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.Prefix, &k.CreatedAt, &k.LastUsedAt, &k.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return APIKey{}, ErrAPIKeyInvalid
	}
	return k, err
}

func (r *APIKeyRepo) Touch(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, id)
	return err
}
