package billing

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/rakenlabs/backend/internal/container"
	"github.com/rakenlabs/backend/internal/wallet"
)

type fakeContainers struct {
	running []container.Container
	stopped []string
}

func (f *fakeContainers) ListRunning(context.Context) ([]container.Container, error) {
	return f.running, nil
}

func (f *fakeContainers) StopBySystem(_ context.Context, c container.Container) error {
	f.stopped = append(f.stopped, c.ID)
	return nil
}

type debit struct {
	amount int64
	ref    string
}

type fakeWallet struct {
	balance int64
	applied map[string]bool
	debits  []debit
	refuse  bool
}

func (f *fakeWallet) Balance(context.Context, string) (int64, error) { return f.balance, nil }

func (f *fakeWallet) Debit(_ context.Context, _ string, amount int64, _ string, ref string) (int64, error) {
	if f.refuse {
		return 0, wallet.ErrInsufficientFunds
	}
	if f.applied == nil {
		f.applied = map[string]bool{}
	}
	if f.applied[ref] {
		return f.balance, nil
	}
	f.applied[ref] = true
	f.balance -= amount
	f.debits = append(f.debits, debit{amount: amount, ref: ref})
	return f.balance, nil
}

func runningContainer() container.Container {
	started := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	return container.Container{
		ID: "c1", UserID: "u1", Status: "running", HourlyCost: 1000, StartedAt: &started,
	}
}

func newTestBilling(c *fakeContainers, w *fakeWallet, now time.Time) *Billing {
	b := New(c, w, 15*time.Minute, 1, nil)
	b.now = func() time.Time { return now }
	return b
}

func TestSweepBillsOneInterval(t *testing.T) {
	now := time.Date(2026, 12, 11, 11, 5, 0, 0, time.UTC)
	c := &fakeContainers{running: []container.Container{runningContainer()}}
	w := &fakeWallet{balance: 10_000}
	b := newTestBilling(c, w, now)

	if err := b.HandleSweep(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(w.debits) != 1 {
		t.Fatalf("debits=%d, want 1", len(w.debits))
	}
	if w.debits[0].amount != 250 {
		t.Fatalf("amount=%d, want 250 (15 min of 1000/h)", w.debits[0].amount)
	}
	want := "container:c1:" + strconv.FormatInt(time.Date(2026, 12, 11, 11, 0, 0, 0, time.UTC).Unix(), 10)
	if w.debits[0].ref != want {
		t.Fatalf("ref=%q, want %q", w.debits[0].ref, want)
	}
	if len(c.stopped) != 0 {
		t.Fatal("container stopped while balance was sufficient")
	}

	// A second sweep in the same period must not charge twice.
	if err := b.HandleSweep(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(w.debits) != 1 || w.balance != 9_750 {
		t.Fatalf("duplicate sweep charged again: debits=%d balance=%d", len(w.debits), w.balance)
	}
}

func TestSweepAutoStopsOnLowBalance(t *testing.T) {
	now := time.Date(2026, 12, 11, 11, 5, 0, 0, time.UTC)
	c := &fakeContainers{running: []container.Container{runningContainer()}}
	w := &fakeWallet{balance: 500}
	b := newTestBilling(c, w, now)

	if err := b.HandleSweep(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(c.stopped) != 1 || c.stopped[0] != "c1" {
		t.Fatalf("container not auto-stopped: %v", c.stopped)
	}
	if len(w.debits) != 0 {
		t.Fatal("debited a container that cannot cover the next hour")
	}
}

func TestSweepStopsWhenDebitIsRejected(t *testing.T) {
	now := time.Date(2026, 12, 11, 11, 5, 0, 0, time.UTC)
	c := &fakeContainers{running: []container.Container{runningContainer()}}
	w := &fakeWallet{balance: 10_000, refuse: true}
	b := newTestBilling(c, w, now)

	if err := b.HandleSweep(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(c.stopped) != 1 {
		t.Fatal("container not stopped after rejected debit")
	}
}

func TestSweepSkipsFirstPartialPeriod(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 5, 0, 0, time.UTC)
	started := time.Date(2026, 12, 11, 10, 3, 0, 0, time.UTC)
	c := &fakeContainers{running: []container.Container{{ID: "c1", UserID: "u1", HourlyCost: 1000, StartedAt: &started}}}
	w := &fakeWallet{balance: 10_000}
	b := newTestBilling(c, w, now)

	if err := b.HandleSweep(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(w.debits) != 0 {
		t.Fatal("charged before the first full interval elapsed")
	}
}
