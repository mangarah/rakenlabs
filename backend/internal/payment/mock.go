package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// Mock is a local stand-in used when no sandbox key is configured. It keeps the
// same flow as Midtrans (redirect + signed webhook) so the frontend and tests
// can exercise it without network access. Signed with a server-side secret, so
// it is not an open endpoint: PAYMENT_MOCK must be explicitly enabled.
type Mock struct {
	NameValue string
	Secret    string
	AppURL    string
}

func NewMock(name, secret, appURL string) *Mock {
	return &Mock{NameValue: name, Secret: secret, AppURL: strings.TrimRight(appURL, "/")}
}

func (m *Mock) Name() string { return m.NameValue }

func (m *Mock) CreateCharge(_ context.Context, paymentID string, _ int64) (Charge, error) {
	return Charge{ProviderRef: paymentID, RedirectURL: m.AppURL + "/payment/mock/" + paymentID}, nil
}

type mockPayload struct {
	ProviderRef string `json:"provider_ref"`
	Status      string `json:"status"`
	Amount      int64  `json:"amount"`
}

// ParseWebhook expects header X-Mock-Signature = hex(HMAC-SHA256(body, secret))
// and body {"provider_ref","status","amount"}.
func (m *Mock) ParseWebhook(headers map[string]string, body []byte) (WebhookEvent, error) {
	mac := hmac.New(sha256.New, []byte(m.Secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	got := headers["x-mock-signature"]
	if subtle.ConstantTimeCompare([]byte(expected), []byte(got)) != 1 {
		return WebhookEvent{}, ErrInvalidSignature
	}
	var p mockPayload
	if err := json.Unmarshal(body, &p); err != nil || p.ProviderRef == "" {
		return WebhookEvent{}, ErrInvalidSignature
	}
	status := Status(strings.ToLower(p.Status))
	switch status {
	case StatusPaid, StatusFailed, StatusExpired, StatusPending:
	default:
		return WebhookEvent{}, fmt.Errorf("mock: unknown status %q", p.Status)
	}
	return WebhookEvent{ProviderRef: p.ProviderRef, Status: status, Amount: p.Amount, Raw: body}, nil
}
