package payment

import (
	"context"
	"errors"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusPaid    Status = "paid"
	StatusFailed  Status = "failed"
	StatusExpired Status = "expired"
)

var (
	ErrInvalidSignature = errors.New("invalid webhook signature")
	ErrNotConfigured    = errors.New("payment provider is not configured")
)

type Charge struct {
	ProviderRef string
	RedirectURL string
}

// WebhookEvent is the provider independent view of a callback. Amount is in
// whole rupiah and may be 0 when the provider does not send it.
type WebhookEvent struct {
	ProviderRef string
	Status      Status
	Amount      int64
	Raw         []byte
}

type Provider interface {
	Name() string
	CreateCharge(ctx context.Context, paymentID string, amount int64) (Charge, error)
	// ParseWebhook verifies the signature/authenticity of the callback and maps
	// it to a WebhookEvent. It must never trust unverified payloads.
	ParseWebhook(headers map[string]string, body []byte) (WebhookEvent, error)
}
