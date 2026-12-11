package wallet

import (
	"context"
	"sync"
	"testing"

	"github.com/rakenlabs/backend/internal/payment"
)

type fakeStore struct {
	mu       sync.Mutex
	wallet   Wallet
	payments map[string]Payment
	moves    map[string]bool
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		wallet:   Wallet{ID: "w1", UserID: "u1", Balance: 0, Currency: "IDR"},
		payments: map[string]Payment{},
		moves:    map[string]bool{},
	}
}

func (s *fakeStore) Get(context.Context, string) (Wallet, error) { return s.wallet, nil }

func (s *fakeStore) move(amount int64, typ, ref string) (int64, bool, error) {
	key := typ + "|" + ref
	if s.moves[key] {
		return s.wallet.Balance, false, nil
	}
	if amount < 0 && s.wallet.Balance < -amount {
		return 0, false, ErrInsufficientFunds
	}
	s.moves[key] = true
	s.wallet.Balance += amount
	return s.wallet.Balance, true, nil
}

func (s *fakeStore) Credit(_ context.Context, _ string, amount int64, typ, ref string) (int64, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.move(amount, typ, ref)
}

func (s *fakeStore) Debit(_ context.Context, _ string, amount int64, typ, ref string) (int64, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.move(-amount, typ, ref)
}

func (s *fakeStore) Ledger(context.Context, string, int, int) ([]Entry, int64, error) {
	return nil, 0, nil
}

func (s *fakeStore) CreatePayment(_ context.Context, p Payment) error {
	s.payments[p.ID] = p
	return nil
}

func (s *fakeStore) PaymentByRef(_ context.Context, provider, ref string) (Payment, error) {
	for _, p := range s.payments {
		if p.Provider == provider && p.ProviderRef == ref {
			return p, nil
		}
	}
	return Payment{}, ErrPaymentNotFound
}

func (s *fakeStore) ApplyWebhook(_ context.Context, paymentID, status string, _ []byte) (bool, error) {
	p, ok := s.payments[paymentID]
	if !ok {
		return false, ErrPaymentNotFound
	}
	if p.Status != "pending" {
		return false, nil
	}
	p.Status = status
	s.payments[paymentID] = p
	if status == "paid" {
		if _, _, err := s.Credit(context.Background(), p.UserID, p.Amount, "topup", "payment:"+p.ID); err != nil {
			return false, err
		}
	}
	return true, nil
}

func newTestService() (*Service, *fakeStore) {
	store := newFakeStore()
	prov := payment.NewMock("midtrans", "secret", "http://app")
	return NewService(store, prov), store
}

func TestTopupCreatesPendingPayment(t *testing.T) {
	svc, store := newTestService()
	res, err := svc.Topup(context.Background(), "u1", 50_000)
	if err != nil {
		t.Fatalf("topup: %v", err)
	}
	if res.Status != "pending" || res.RedirectURL == "" || res.Amount != 50_000 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if store.payments[res.PaymentID].Status != "pending" {
		t.Fatal("payment not persisted as pending")
	}
}

func TestTopupValidation(t *testing.T) {
	svc, _ := newTestService()
	if _, err := svc.Topup(context.Background(), "u1", 0); err == nil {
		t.Fatal("zero topup accepted")
	}
}

func TestWebhookIsIdempotent(t *testing.T) {
	svc, store := newTestService()
	res, _ := svc.Topup(context.Background(), "u1", 50_000)
	event := payment.WebhookEvent{ProviderRef: res.PaymentID, Status: payment.StatusPaid, Amount: 50_000, Raw: []byte(`{}`)}

	applied, err := svc.ProcessWebhook(context.Background(), "midtrans", event)
	if err != nil || !applied {
		t.Fatalf("first webhook: applied=%v err=%v", applied, err)
	}
	applied, err = svc.ProcessWebhook(context.Background(), "midtrans", event)
	if err != nil {
		t.Fatal(err)
	}
	if applied {
		t.Fatal("duplicate webhook was applied again")
	}
	if store.wallet.Balance != 50_000 {
		t.Fatalf("balance = %d, want 50000", store.wallet.Balance)
	}
}

func TestWebhookRejectsWrongAmount(t *testing.T) {
	svc, store := newTestService()
	res, _ := svc.Topup(context.Background(), "u1", 50_000)
	event := payment.WebhookEvent{ProviderRef: res.PaymentID, Status: payment.StatusPaid, Amount: 10, Raw: []byte(`{}`)}
	if _, err := svc.ProcessWebhook(context.Background(), "midtrans", event); err != ErrAmountMismatch {
		t.Fatalf("want ErrAmountMismatch, got %v", err)
	}
	if store.wallet.Balance != 0 {
		t.Fatal("balance changed on rejected webhook")
	}
}

func TestDebitInsufficientAndIdempotent(t *testing.T) {
	svc, _ := newTestService()
	if _, err := svc.Credit(context.Background(), "u1", 1_000, "topup", "t1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Debit(context.Background(), "u1", 2_000, "container_billing", "c1"); err != ErrInsufficientFunds {
		t.Fatalf("want ErrInsufficientFunds, got %v", err)
	}
	bal, err := svc.Debit(context.Background(), "u1", 1_000, "container_billing", "c2")
	if err != nil || bal != 0 {
		t.Fatalf("debit: balance=%d err=%v", bal, err)
	}
	// Retrying the same reference must not debit twice.
	bal, err = svc.Debit(context.Background(), "u1", 1_000, "container_billing", "c2")
	if err != nil || bal != 0 {
		t.Fatalf("duplicate debit: balance=%d err=%v", bal, err)
	}
}
