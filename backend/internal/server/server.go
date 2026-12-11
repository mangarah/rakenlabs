package server

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/rakenlabs/backend/internal/auth"
	"github.com/rakenlabs/backend/internal/config"
	"github.com/rakenlabs/backend/internal/payment"
	"github.com/rakenlabs/backend/internal/wallet"
)

// New builds the HTTP app and wires domain modules.
func New(cfg config.Config, db *pgxpool.Pool, rdb *redis.Client) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "rakenlabas",
		DisableStartupMessage: true,
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		BodyLimit:             1 << 20,
	})

	app.Get("/healthz", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "degraded", "postgres": err.Error()})
		}
		if err := rdb.Ping(ctx).Err(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "degraded", "redis": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})

	authSvc := auth.NewService(
		auth.NewRepo(db),
		auth.NewRedisTokenStore(rdb),
		cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL,
	)
	authHandler := auth.NewHandler(authSvc)

	app.Post("/auth/register", authHandler.Register)
	app.Post("/auth/login", authHandler.Login)
	app.Post("/auth/refresh", authHandler.Refresh)
	app.Post("/auth/logout", authHandler.Logout)

	providers := paymentProviders(cfg)
	topupProvider := providers[cfg.PaymentProvider]
	if topupProvider == nil {
		topupProvider = providers["midtrans"]
	}
	walletSvc := wallet.NewService(wallet.NewRepo(db), topupProvider)
	walletHandler := wallet.NewHandler(walletSvc, providers)

	app.Post("/webhooks/payment/:provider", walletHandler.Webhook)

	// Authenticated routes are registered from here on.
	guarded := app.Group("", authSvc.Middleware())
	guarded.Get("/wallet", walletHandler.Get)
	guarded.Post("/wallet/topup", walletHandler.Topup)
	guarded.Get("/wallet/ledger", walletHandler.Ledger)

	return app
}

func paymentProviders(cfg config.Config) map[string]payment.Provider {
	providers := map[string]payment.Provider{}
	if cfg.PaymentMock {
		providers["midtrans"] = payment.NewMock("midtrans", cfg.JWTSecret, cfg.AppURL)
	} else {
		providers["midtrans"] = payment.NewMidtrans(cfg.MidtransServerKey, cfg.MidtransBaseURL, cfg.AppURL)
	}
	if cfg.XenditSecretKey != "" {
		providers["xendit"] = payment.NewXendit(cfg.XenditSecretKey, cfg.XenditCallbackToken)
	}
	return providers
}
