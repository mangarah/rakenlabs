package ai

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/rakenlabs/backend/internal/wallet"
)

type fakeStore struct {
	products  map[string]Product
	usage     []Usage
	insertErr error
}

func newFakeStore() *fakeStore {
	return &fakeStore{products: map[string]Product{
		"p1": {ID: "p1", Name: "Chat", Provider: "model-x", Unit: "per_1k_token", PricePerUnit: 25, IsActive: true},
		"p2": {ID: "p2", Name: "Off", Provider: "model-x", Unit: "per_1k_token", PricePerUnit: 25, IsActive: false},
	}}
}

func (s *fakeStore) ListProducts(context.Context) ([]Product, error) {
	out := []Product{}
	for _, p := range s.products {
		if p.IsActive {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *fakeStore) ProductByID(_ context.Context, id string) (Product, error) {
	p, ok := s.products[id]
	if !ok {
		return Product{}, ErrProductNotFound
	}
	return p, nil
}

func (s *fakeStore) ProductByProvider(_ context.Context, provider string) (Product, error) {
	for _, p := range s.products {
		if p.Provider == provider && p.IsActive {
			return p, nil
		}
	}
	return Product{}, ErrProductNotFound
}

func (s *fakeStore) InsertUsage(_ context.Context, u Usage) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	s.usage = append(s.usage, u)
	return nil
}

func (s *fakeStore) ListUsage(context.Context, string) ([]Usage, error) { return s.usage, nil }

func (s *fakeStore) Summary(context.Context, string, string, string, string) ([]UsageBucket, error) {
	return nil, nil
}

func (s *fakeStore) KeySpent(context.Context, string) (int64, error) { return 0, nil }

type fakeWallet struct {
	balance int64
	debits  map[string]int64
	refunds int64
}

func (w *fakeWallet) Balance(context.Context, string) (int64, error) { return w.balance, nil }

func (w *fakeWallet) Debit(_ context.Context, _ string, amount int64, _, ref string) (int64, error) {
	if w.balance < amount {
		return w.balance, wallet.ErrInsufficientFunds
	}
	if w.debits == nil {
		w.debits = map[string]int64{}
	}
	w.debits[ref] = amount
	w.balance -= amount
	return w.balance, nil
}

func (w *fakeWallet) Credit(_ context.Context, _ string, amount int64, _, _ string) (int64, error) {
	w.refunds += amount
	w.balance += amount
	return w.balance, nil
}

type fakeUpstream struct {
	output string
	tokens int64
	err    error
	calls  int
}

func (u *fakeUpstream) Complete(context.Context, string, string, int) (string, int64, int64, error) {
	u.calls++
	return u.output, u.tokens, 0, u.err
}

func (u *fakeUpstream) Stream(context.Context, string, string, int) (io.ReadCloser, error) {
	u.calls++
	if u.err != nil {
		return nil, u.err
	}
	return io.NopCloser(strings.NewReader("")), nil
}

func TestCompleteChargesTokensAndRecordsUsage(t *testing.T) {
	store, w, up := newFakeStore(), &fakeWallet{balance: 10_000}, &fakeUpstream{output: "halo", tokens: 2_000}
	svc := NewService(store, w, up)

	res, err := svc.Complete(context.Background(), "u1", "p1", "hai")
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if res.Output != "halo" || res.UnitsUsed != 2_000 || res.Cost != 50 {
		t.Fatalf("unexpected completion: %+v", res)
	}
	if w.debits[res.RequestID] != 50 {
		t.Fatalf("debit not recorded for request: %+v", w.debits)
	}
	if len(store.usage) != 1 || store.usage[0].RequestID != res.RequestID {
		t.Fatalf("usage not recorded: %+v", store.usage)
	}
}

func TestCompleteRejectsInsufficientBalanceBeforeCallingModel(t *testing.T) {
	store, w, up := newFakeStore(), &fakeWallet{balance: 0}, &fakeUpstream{tokens: 10}
	svc := NewService(store, w, up)
	if _, err := svc.Complete(context.Background(), "u1", "p1", "hai"); !errors.Is(err, wallet.ErrInsufficientFunds) {
		t.Fatalf("want insufficient funds, got %v", err)
	}
	if up.calls != 0 {
		t.Fatal("model called without balance")
	}
}

func TestCompleteRejectsUnknownInactiveAndLongPrompt(t *testing.T) {
	store, w, up := newFakeStore(), &fakeWallet{balance: 10_000}, &fakeUpstream{}
	svc := NewService(store, w, up)
	if _, err := svc.Complete(context.Background(), "u1", "nope", "hai"); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("unknown product: %v", err)
	}
	if _, err := svc.Complete(context.Background(), "u1", "p2", "hai"); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("inactive product: %v", err)
	}
	if _, err := svc.Complete(context.Background(), "u1", "p1", strings.Repeat("x", 4001)); !errors.Is(err, ErrValidation) {
		t.Fatalf("long prompt: %v", err)
	}
}

func TestCompleteRefundsWhenUsageInsertFails(t *testing.T) {
	store, w, up := newFakeStore(), &fakeWallet{balance: 10_000}, &fakeUpstream{tokens: 1_000}
	store.insertErr = errors.New("db down")
	svc := NewService(store, w, up)

	if _, err := svc.Complete(context.Background(), "u1", "p1", "hai"); err == nil {
		t.Fatal("insert failure not surfaced")
	}
	if w.refunds != 25 || w.balance != 10_000 {
		t.Fatalf("charge not refunded: refunds=%d balance=%d", w.refunds, w.balance)
	}
}

func TestCostForRoundsUp(t *testing.T) {
	p := Product{PricePerUnit: 25}
	cases := map[int64]int64{1: 1, 1000: 25, 1500: 38}
	for units, want := range cases {
		if got := costFor(p, units, 0); got != want {
			t.Errorf("costFor(%d)=%d, want %d", units, got, want)
		}
	}
}
