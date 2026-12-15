package ai

import (
	"context"
	"errors"
	"time"
)

var (
	ErrProductNotFound  = errors.New("ai product not found")
	ErrValidation       = errors.New("validation error")
	ErrUnsupportedUnit  = errors.New("unit not supported yet")
	ErrUpstreamNotReady = errors.New("ai upstream not configured")
	ErrUpstream         = errors.New("ai upstream error")
)

type Product struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	Unit         string `json:"unit"`
	PricePerUnit int64  `json:"price_per_unit"`
	IsActive     bool   `json:"is_active"`
}

type Usage struct {
	ID          string    `json:"id"`
	UserID      string    `json:"-"`
	AiProductID string    `json:"ai_product_id"`
	UnitsUsed   int64     `json:"units_used"`
	Cost        int64     `json:"cost"`
	RequestID   string    `json:"request_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Completion struct {
	RequestID string `json:"request_id"`
	Output    string `json:"output"`
	UnitsUsed int64  `json:"units_used"`
	Cost      int64  `json:"cost"`
}

type Store interface {
	ListProducts(ctx context.Context) ([]Product, error)
	ProductByID(ctx context.Context, id string) (Product, error)
	ProductByProvider(ctx context.Context, provider string) (Product, error)
	InsertUsage(ctx context.Context, u Usage) error
	ListUsage(ctx context.Context, userID string) ([]Usage, error)
}

type Wallet interface {
	Balance(ctx context.Context, userID string) (int64, error)
	Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error)
	Credit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error)
}

// Upstream is a single OpenAI-compatible chat model for the MVP.
type Upstream interface {
	Complete(ctx context.Context, model, prompt string, maxTokens int) (output string, tokens int64, err error)
}
