package payment

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Xendit struct {
	SecretKey     string
	CallbackToken string
	BaseURL       string
	Client        *http.Client
}

func NewXendit(secretKey, callbackToken string) *Xendit {
	return &Xendit{
		SecretKey:     secretKey,
		CallbackToken: callbackToken,
		BaseURL:       "https://api.xendit.co",
		Client:        &http.Client{Timeout: 15 * time.Second},
	}
}

func (x *Xendit) Name() string { return "xendit" }

func (x *Xendit) CreateCharge(ctx context.Context, paymentID string, amount int64) (Charge, error) {
	if x.SecretKey == "" {
		return Charge{}, ErrNotConfigured
	}
	body, _ := json.Marshal(map[string]any{
		"external_id":      paymentID,
		"amount":           amount,
		"invoice_duration": 86400,
		"description":      "Rakenlabas wallet topup",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, x.BaseURL+"/v2/invoices", bytes.NewReader(body))
	if err != nil {
		return Charge{}, err
	}
	req.SetBasicAuth(x.SecretKey, "")
	req.Header.Set("Content-Type", "application/json")

	res, err := x.Client.Do(req)
	if err != nil {
		return Charge{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Charge{}, fmt.Errorf("xendit invoice: status %d", res.StatusCode)
	}
	var out struct {
		ID         string `json:"id"`
		InvoiceURL string `json:"invoice_url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return Charge{}, err
	}
	if out.InvoiceURL == "" {
		return Charge{}, fmt.Errorf("xendit invoice: empty invoice_url")
	}
	return Charge{ProviderRef: paymentID, RedirectURL: out.InvoiceURL}, nil
}

type xenditPayload struct {
	ExternalID string `json:"external_id"`
	Status     string `json:"status"`
	Amount     int64  `json:"amount"`
	PaidAmount int64  `json:"paid_amount"`
}

func (x *Xendit) ParseWebhook(headers map[string]string, body []byte) (WebhookEvent, error) {
	token := headers["x-callback-token"]
	if x.CallbackToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(x.CallbackToken)) != 1 {
		return WebhookEvent{}, ErrInvalidSignature
	}
	var p xenditPayload
	if err := json.Unmarshal(body, &p); err != nil || p.ExternalID == "" {
		return WebhookEvent{}, ErrInvalidSignature
	}
	amount := p.Amount
	if p.PaidAmount > 0 {
		amount = p.PaidAmount
	}
	var status Status
	switch strings.ToUpper(p.Status) {
	case "PAID", "SETTLED", "SUCCEEDED":
		status = StatusPaid
	case "EXPIRED":
		status = StatusExpired
	case "FAILED":
		status = StatusFailed
	default:
		status = StatusPending
	}
	return WebhookEvent{ProviderRef: p.ExternalID, Status: status, Amount: amount, Raw: body}, nil
}
