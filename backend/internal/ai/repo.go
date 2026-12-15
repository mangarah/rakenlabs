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

const productColumns = `id, name, provider, unit, price_per_unit,
	input_price_per_million, output_price_per_million, is_active`

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.Name, &p.Provider, &p.Unit, &p.PricePerUnit,
		&p.InputPricePerMillion, &p.OutputPricePerMillion, &p.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrProductNotFound
	}
	return p, err
}

func (r *Repo) ListProducts(ctx context.Context) ([]Product, error) {
	rows, err := r.db.Query(ctx, `SELECT `+productColumns+` FROM ai_products WHERE is_active ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) ProductByID(ctx context.Context, id string) (Product, error) {
	return scanProduct(r.db.QueryRow(ctx, `SELECT `+productColumns+` FROM ai_products WHERE id = $1`, id))
}

func (r *Repo) ProductByProvider(ctx context.Context, provider string) (Product, error) {
	return scanProduct(r.db.QueryRow(ctx,
		`SELECT `+productColumns+` FROM ai_products WHERE provider = $1 AND is_active ORDER BY name LIMIT 1`, provider))
}

func (r *Repo) InsertUsage(ctx context.Context, u Usage) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO ai_usage (id, user_id, ai_product_id, api_key_id, units_used, input_tokens, output_tokens, cost, request_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		u.ID, u.UserID, u.AiProductID, u.ApiKeyID, u.UnitsUsed, u.InputTokens, u.OutputTokens, u.Cost, u.RequestID)
	return err
}

func (r *Repo) ListUsage(ctx context.Context, userID string) ([]Usage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, ai_product_id, COALESCE(api_key_id::text, ''), units_used,
		       input_tokens, output_tokens, cost, request_id, created_at
		FROM ai_usage WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Usage, 0)
	for rows.Next() {
		var u Usage
		var keyID string
		if err := rows.Scan(&u.ID, &u.UserID, &u.AiProductID, &keyID, &u.UnitsUsed,
			&u.InputTokens, &u.OutputTokens, &u.Cost, &u.RequestID, &u.CreatedAt); err != nil {
			return nil, err
		}
		if keyID != "" {
			u.ApiKeyID = &keyID
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UsageBucket is one group in the usage aggregation endpoint.
type UsageBucket struct {
	Key          string `json:"key"`
	Requests     int64  `json:"requests"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
	UnitsUsed    int64  `json:"units_used"`
	Cost         int64  `json:"cost"`
}

// Summary groups usage by day, model or API key.
func (r *Repo) Summary(ctx context.Context, userID, groupBy string, from, to string) ([]UsageBucket, error) {
	groupExpr := "to_char(date_trunc('day', u.created_at), 'YYYY-MM-DD')"
	join := ""
	switch groupBy {
	case "model":
		groupExpr = "p.name"
		join = "JOIN ai_products p ON p.id = u.ai_product_id"
	case "key":
		groupExpr = "COALESCE(k.name, '(langsung)')"
		join = "LEFT JOIN api_keys k ON k.id = u.api_key_id"
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+groupExpr+` AS bucket,
		       COUNT(*), COALESCE(SUM(u.input_tokens),0), COALESCE(SUM(u.output_tokens),0),
		       COALESCE(SUM(u.units_used),0), COALESCE(SUM(u.cost),0)
		FROM ai_usage u `+join+`
		WHERE u.user_id = $1
		  AND ($2 = '' OR u.created_at >= $2::date)
		  AND ($3 = '' OR u.created_at < ($3::date + INTERVAL '1 day'))
		GROUP BY bucket ORDER BY bucket`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]UsageBucket, 0)
	for rows.Next() {
		var b UsageBucket
		if err := rows.Scan(&b.Key, &b.Requests, &b.InputTokens, &b.OutputTokens, &b.UnitsUsed, &b.Cost); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// KeySpent is the total cost charged through one API key.
func (r *Repo) KeySpent(ctx context.Context, keyID string) (int64, error) {
	var spent int64
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(cost),0) FROM ai_usage WHERE api_key_id = $1`, keyID).Scan(&spent)
	return spent, err
}

// ListAllProducts includes inactive models for the admin pricing page.
func (r *Repo) ListAllProducts(ctx context.Context) ([]Product, error) {
	rows, err := r.db.Query(ctx, `SELECT `+productColumns+` FROM ai_products ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateProductPricing(ctx context.Context, id string, input, output *int64, active *bool) error {
	var inputArg, outputArg, activeArg any
	if input != nil {
		inputArg = *input
	}
	if output != nil {
		outputArg = *output
	}
	if active != nil {
		activeArg = *active
	}
	_, err := r.db.Exec(ctx, `
		UPDATE ai_products SET
			input_price_per_million = COALESCE($2, input_price_per_million),
			output_price_per_million = COALESCE($3, output_price_per_million),
			is_active = COALESCE($4, is_active)
		WHERE id = $1`, id, inputArg, outputArg, activeArg)
	return err
}
