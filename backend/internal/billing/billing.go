package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/hibiken/asynq"

	"github.com/rakenlabs/backend/internal/container"
	"github.com/rakenlabs/backend/internal/wallet"
)

const TaskSweep = "billing:sweep"

type Containers interface {
	ListRunning(ctx context.Context) ([]container.Container, error)
	StopBySystem(ctx context.Context, c container.Container) error
}

type Wallet interface {
	Balance(ctx context.Context, userID string) (int64, error)
	Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error)
}

// Billing debits running containers every interval. The (container id, period)
// reference makes retries and duplicate worker runs harmless.
type Billing struct {
	containers Containers
	wallet     Wallet
	interval   time.Duration
	minHours   int64
	log        *slog.Logger
	now        func() time.Time
}

func New(containers Containers, wallet Wallet, interval time.Duration, minHours int64, log *slog.Logger) *Billing {
	if log == nil {
		log = slog.Default()
	}
	return &Billing{
		containers: containers,
		wallet:     wallet,
		interval:   interval,
		minHours:   minHours,
		log:        log,
		now:        time.Now,
	}
}

func SweepTask() *asynq.Task { return asynq.NewTask(TaskSweep, nil) }

func (b *Billing) Register(mux *asynq.ServeMux) {
	mux.HandleFunc(TaskSweep, b.HandleSweep)
}

func (b *Billing) HandleSweep(ctx context.Context, _ *asynq.Task) error {
	items, err := b.containers.ListRunning(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range items {
		if err := b.settle(ctx, c); err != nil {
			errs = append(errs, fmt.Errorf("container %s: %w", c.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (b *Billing) settle(ctx context.Context, c container.Container) error {
	if c.StartedAt == nil {
		return nil
	}
	balance, err := b.wallet.Balance(ctx, c.UserID)
	if err != nil {
		return err
	}
	// PRD: stop before the balance can no longer cover the next hour.
	if balance < c.HourlyCost*b.minHours {
		b.log.Info("auto-stopping container, low balance", "container", c.ID, "balance", balance)
		return b.containers.StopBySystem(ctx, c)
	}

	period := b.now().UTC().Truncate(b.interval)
	if !period.After(*c.StartedAt) {
		return nil // first full period has not elapsed yet
	}
	amount := int64(math.Ceil(float64(c.HourlyCost) * b.interval.Hours()))
	if amount < 1 {
		amount = 1
	}
	ref := fmt.Sprintf("container:%s:%d", c.ID, period.Unix())
	_, err = b.wallet.Debit(ctx, c.UserID, amount, "container_billing", ref)
	if errors.Is(err, wallet.ErrInsufficientFunds) {
		return b.containers.StopBySystem(ctx, c)
	}
	return err
}
