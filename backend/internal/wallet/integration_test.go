package wallet

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakenlabs/backend/internal/database"
)

// These tests need a real PostgreSQL (the unique index + row locks are what make
// the ledger safe). Run with:
//
//	TEST_DATABASE_URL=postgres://raken:raken@localhost:5432/rakenlabas_test?sslmode=disable go test ./internal/wallet -run Integration -v
func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping postgres integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := database.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func seedUser(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	userID := uuid.NewString()
	ctx := context.Background()
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, 'x', 'it')`,
		userID, userID+"@test.local"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO wallets (user_id) VALUES ($1)`, userID); err != nil {
		t.Fatalf("seed wallet: %v", err)
	}
	return userID
}

func TestIntegrationConcurrentCreditIsIdempotent(t *testing.T) {
	pool := integrationPool(t)
	repo := NewRepo(pool)
	userID := seedUser(t, pool)

	const workers = 20
	var applied atomic.Int64
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, ok, err := repo.Credit(context.Background(), userID, 10_000, "topup", "same-ref")
			if err != nil {
				errs <- err
				return
			}
			if ok {
				applied.Add(1)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("credit: %v", err)
	}
	if got := applied.Load(); got != 1 {
		t.Fatalf("applied %d times, want 1", got)
	}
	w, err := repo.Get(context.Background(), userID)
	if err != nil || w.Balance != 10_000 {
		t.Fatalf("balance=%d err=%v, want 10000", w.Balance, err)
	}
}

func TestIntegrationConcurrentDebitNeverGoesNegative(t *testing.T) {
	pool := integrationPool(t)
	repo := NewRepo(pool)
	userID := seedUser(t, pool)
	if _, _, err := repo.Credit(context.Background(), userID, 5_000, "topup", "seed"); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	var okCount atomic.Int64
	var insufficient atomic.Int64
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, ok, err := repo.Debit(context.Background(), userID, 1_000, "container_billing", fmt.Sprintf("ref-%d", i))
			switch {
			case err == nil && ok:
				okCount.Add(1)
			case errors.Is(err, ErrInsufficientFunds):
				insufficient.Add(1)
			case err != nil:
				t.Errorf("debit: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if got := okCount.Load(); got != 5 {
		t.Fatalf("%d debits succeeded, want 5", got)
	}
	if got := insufficient.Load(); got != 15 {
		t.Fatalf("%d debits rejected, want 15", got)
	}
	w, _ := repo.Get(context.Background(), userID)
	if w.Balance != 0 {
		t.Fatalf("balance=%d, want 0", w.Balance)
	}
}

func TestIntegrationWebhookAppliedOnce(t *testing.T) {
	pool := integrationPool(t)
	repo := NewRepo(pool)
	userID := seedUser(t, pool)
	paymentID := uuid.NewString()
	if err := repo.CreatePayment(context.Background(), Payment{
		ID: paymentID, UserID: userID, Provider: "midtrans", ProviderRef: paymentID,
		Amount: 25_000, Status: "pending",
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	var applied atomic.Int64
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := repo.ApplyWebhook(context.Background(), paymentID, "paid", []byte(`{"test":true}`))
			if err != nil {
				t.Errorf("apply webhook: %v", err)
				return
			}
			if ok {
				applied.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := applied.Load(); got != 1 {
		t.Fatalf("webhook applied %d times, want 1", got)
	}
	w, _ := repo.Get(context.Background(), userID)
	if w.Balance != 25_000 {
		t.Fatalf("balance=%d, want 25000", w.Balance)
	}
	var count int
	if err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM wallet_ledger WHERE reference_id = $1`, "payment:"+paymentID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("ledger rows=%d, want 1", count)
	}
}
