package payment

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
)

func midtransBody(orderID, status, gross, key string) []byte {
	sum := sha512.Sum512([]byte(orderID + status + gross + key))
	b, _ := json.Marshal(map[string]string{
		"order_id":           orderID,
		"status_code":        status,
		"gross_amount":       gross,
		"signature_key":      hex.EncodeToString(sum[:]),
		"transaction_status": "settlement",
	})
	return b
}

func TestMidtransWebhookSignature(t *testing.T) {
	key := "sandbox-server-key"
	m := NewMidtrans(key, "https://sandbox", "http://app")
	body := midtransBody("pay-1", "200", "150000.00", key)

	ev, err := m.ParseWebhook(nil, body)
	if err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if ev.ProviderRef != "pay-1" || ev.Status != StatusPaid || ev.Amount != 150_000 {
		t.Fatalf("unexpected event: %+v", ev)
	}

	if _, err := m.ParseWebhook(nil, midtransBody("pay-1", "200", "150000.00", "wrong")); !errors.Is(err, ErrInvalidSignature) {
		t.Fatal("signature made with another key accepted")
	}
}

func TestMidtransStatusMapping(t *testing.T) {
	cases := []struct {
		transaction, fraud string
		want               Status
	}{
		{"settlement", "", StatusPaid},
		{"capture", "accept", StatusPaid},
		{"capture", "challenge", StatusPending},
		{"expire", "", StatusExpired},
		{"deny", "", StatusFailed},
		{"cancel", "", StatusFailed},
		{"pending", "", StatusPending},
	}
	for _, c := range cases {
		if got := midtransStatus(c.transaction, c.fraud); got != c.want {
			t.Errorf("%s/%s = %s, want %s", c.transaction, c.fraud, got, c.want)
		}
	}
}

func TestMockWebhookSignature(t *testing.T) {
	m := NewMock("midtrans", "mock-secret", "http://app")
	body := []byte(`{"provider_ref":"pay-1","status":"paid","amount":25000}`)
	mac := hmac.New(sha256.New, []byte("mock-secret"))
	mac.Write(body)

	ev, err := m.ParseWebhook(map[string]string{"x-mock-signature": hex.EncodeToString(mac.Sum(nil))}, body)
	if err != nil || ev.Status != StatusPaid || ev.Amount != 25_000 {
		t.Fatalf("valid mock webhook rejected: ev=%+v err=%v", ev, err)
	}
	if _, err := m.ParseWebhook(map[string]string{"x-mock-signature": "deadbeef"}, body); !errors.Is(err, ErrInvalidSignature) {
		t.Fatal("invalid mock signature accepted")
	}
}
