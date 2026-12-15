package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"

	"github.com/rakenlabs/backend/internal/billing"
	"github.com/rakenlabs/backend/internal/config"
	"github.com/rakenlabs/backend/internal/container"
	"github.com/rakenlabs/backend/internal/database"
	"github.com/rakenlabs/backend/internal/payment"
	"github.com/rakenlabs/backend/internal/queue"
	"github.com/rakenlabs/backend/internal/wallet"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}

	redisOpt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Error("redis url", "err", err)
		os.Exit(1)
	}
	rdb := redis.NewClient(redisOpt)
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Error("redis", "err", err)
		os.Exit(1)
	}

	rt, err := container.NewDockerRuntime()
	if err != nil {
		log.Warn("docker runtime unavailable; containers cannot be stopped by the billing worker", "err", err)
		rt = nil
	}
	walletSvc := wallet.NewService(wallet.NewRepo(db), payment.NewMock("midtrans", cfg.JWTSecret, cfg.AppURL))
	containerSvc := container.NewService(container.NewRepo(db), walletSvc, rt, container.ServiceConfig{
		Domain:           cfg.ContainerDomain,
		AppPort:          cfg.ContainerAppPort,
		Network:          cfg.ContainerNetwork,
		Entrypoint:       cfg.ContainerEntrypoint,
		CertResolver:     cfg.ContainerCertResolver,
		AllowedImages:    cfg.AllowedImages,
		CPURatePerHour:   cfg.CPURatePerHour,
		MemRatePerMBHour: cfg.MemRatePerMBHour,
		MinBalanceHours:  cfg.MinBalanceHours,
	})
	bill := billing.New(containerSvc, walletSvc, cfg.BillingInterval, cfg.MinBalanceHours, log)

	opt, err := queue.RedisOpt(cfg.RedisURL)
	if err != nil {
		log.Error("queue redis", "err", err)
		os.Exit(1)
	}
	mux := asynq.NewServeMux()
	bill.Register(mux)

	server := asynq.NewServer(opt, asynq.Config{Concurrency: 2})
	scheduler := asynq.NewScheduler(opt, nil)
	if _, err := scheduler.Register("@every 1m", billing.SweepTask()); err != nil {
		log.Error("schedule billing", "err", err)
		os.Exit(1)
	}

	go func() {
		if err := server.Run(mux); err != nil {
			log.Error("asynq server", "err", err)
			stop()
		}
	}()
	go func() {
		if err := scheduler.Run(); err != nil {
			log.Error("asynq scheduler", "err", err)
			stop()
		}
	}()
	log.Info("billing worker running", "interval", cfg.BillingInterval.String())

	<-ctx.Done()
	scheduler.Shutdown()
	server.Shutdown()
}
