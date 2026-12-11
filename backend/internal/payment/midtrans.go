package payment

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Midtrans struct {
	ServerKey string
	BaseURL   string
	AppURL    string
	Client    *http.Client
}

func NewMidtrans(serverKey, baseURL, appURL string) *Midtrans {
	return &Midtrans{
		ServerKey: serverKey,
		BaseURL:   strings.TrimRight(baseURL, "/"),
		AppURL:    appURL,
		Client:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (m *Midtrans) Name() string { return "midtrans" }

func (m *Midtrans) CreateCharge(ctx context.Context, paymentID string, amount int64) (Charge, error) {
	if m.ServerKey == "" {
		return Charge{}, ErrNotConfigured
	}
	body, _ := json.Marshal(map[string]any{
		"transaction_details": map[string]any{
			"order_id":     paymentID,
			"gross_amount": amount,
		},
		"callbacks": map[string]string{"finish": m.AppURL},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.BaseURL+"/snap/v1/transactions", bytes.NewReader(body))
	if err != nil {
		return Charge{}, err
	}
	req.SetBasicAuth(m.ServerKey, "")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := m.Client.Do(req)
	if err != nil {
		return Charge{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Charge{}, fmt.Errorf("midtrans snap: status %d", res.StatusCode)
	}
	var out struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return Charge{}, err
	}
	if out.RedirectURL == "" {
		return Charge{}, fmt.Errorf("midtrans snap: empty redirect_url")
	}
	// The order_id we send is our own payment ID, so it doubles as the
	// provider_ref used to look the payment back up on webhook.
	return Charge{ProviderRef: paymentID, RedirectURL: out.RedirectURL}, nil
}

type midtransPayload struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
}

func (m *Midtrans) ParseWebhook(_ map[string]string, body []byte) (WebhookEvent, error) {
	var p midtransPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return WebhookEvent{}, ErrInvalidSignature
	}
	if p.OrderID == "" || p.SignatureKey == "" {
		return WebhookEvent{}, ErrInvalidSignature
	}
	sum := sha512.Sum512([]byte(p.OrderID + p.StatusCode + p.GrossAmount + m.ServerKey))
	expected := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(strings.ToLower(expected)), []byte(strings.ToLower(p.SignatureKey))) != 1 {
		return WebhookEvent{}, ErrInvalidSignature
	}

	var amount int64
	if f, err := strconv.ParseFloat(p.GrossAmount, 64); err == nil {
		amount = int64(math.Round(f))
	}
	return WebhookEvent{
		ProviderRef: p.OrderID,
		Status:      midtransStatus(p.TransactionStatus, p.FraudStatus),
		Amount:      amount,
		Raw:         body,
	}, nil
}

func midtransStatus(transaction, fraud string) Status {
	switch transaction {
	case "settlement":
		return StatusPaid
	case "capture":
		if fraud == "accept" {
			return StatusPaid
		}
		return StatusPending
	case "expire":
		return StatusExpired
	case "deny", "cancel", "failure":
		return StatusFailed
	default:
		return StatusPending
	}
}
