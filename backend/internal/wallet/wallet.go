package wallet

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrWalletNotFound     = errors.New("wallet not found")
	ErrInsufficientFunds  = errors.New("insufficient balance")
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrAmountMismatch     = errors.New("webhook amount does not match payment")
	ErrValidation         = errors.New("validation error")
)

type Wallet struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Balance  int64  `json:"balance"`
	Currency string `json:"currency"`
}

type Entry struct {
	ID          string    `json:"id"`
	Amount      int64     `json:"amount"`
	Type        string    `json:"type"`
	ReferenceID string    `json:"reference_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Payment struct {
	ID          string          `json:"id"`
	UserID      string          `json:"user_id"`
	Provider    string          `json:"provider"`
	ProviderRef string          `json:"provider_ref"`
	Amount      int64           `json:"amount"`
	Status      string          `json:"status"`
	RawPayload  json.RawMessage `json:"raw_payload,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type TopupResult struct {
	PaymentID   string `json:"payment_id"`
	Provider    string `json:"provider"`
	Amount      int64  `json:"amount"`
	Status      string `json:"status"`
	RedirectURL string `json:"redirect_url"`
}

type LedgerPage struct {
	Items  []Entry `json:"items"`
	Total  int64   `json:"total"`
	Limit  int     `json:"limit"`
	Offset int     `json:"offset"`
}

// Store is the persistence boundary; tests use an in-memory fake.
type Store interface {
	Get(ctx context.Context, userID string) (Wallet, error)
	Credit(ctx context.Context, userID string, amount int64, typ, ref string) (balance int64, applied bool, err error)
	Debit(ctx context.Context, userID string, amount int64, typ, ref string) (balance int64, applied bool, err error)
	Ledger(ctx context.Context, userID string, limit, offset int) ([]Entry, int64, error)
	CreatePayment(ctx context.Context, p Payment) error
	PaymentByRef(ctx context.Context, provider, ref string) (Payment, error)
	ApplyWebhook(ctx context.Context, paymentID, status string, raw []byte) (applied bool, err error)
}
