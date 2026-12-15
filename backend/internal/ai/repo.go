package ai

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

func (r *Repo) ListProducts(ctx context.Context) ([]Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, provider, unit, price_per_unit, is_active
		FROM ai_products WHERE is_active ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Provider, &p.Unit, &p.PricePerUnit, &p.IsActive); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) ProductByID(ctx context.Context, id string) (Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `
		SELECT id, name, provider, unit, price_per_unit, is_active
		FROM ai_products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Provider, &p.Unit, &p.PricePerUnit, &p.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

func (r *Repo) ProductByProvider(ctx context.Context, provider string) (Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `
		SELECT id, name, provider, unit, price_per_unit, is_active
		FROM ai_products WHERE provider = $1 AND is_active ORDER BY name LIMIT 1`, provider,
	).Scan(&p.ID, &p.Name, &p.Provider, &p.Unit, &p.PricePerUnit, &p.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

func (r *Repo) InsertUsage(ctx context.Context, u Usage) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO ai_usage (id, user_id, ai_product_id, units_used, cost, request_id)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		u.ID, u.UserID, u.AiProductID, u.UnitsUsed, u.Cost, u.RequestID)
	return err
}

func (r *Repo) ListUsage(ctx context.Context, userID string) ([]Usage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, ai_product_id, units_used, cost, request_id, created_at
		FROM ai_usage WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Usage, 0)
	for rows.Next() {
		var u Usage
		if err := rows.Scan(&u.ID, &u.UserID, &u.AiProductID, &u.UnitsUsed, &u.Cost, &u.RequestID, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
