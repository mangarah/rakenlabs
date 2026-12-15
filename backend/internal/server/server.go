package server

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/rakenlabs/backend/internal/ai"
	"github.com/rakenlabs/backend/internal/auth"
	"github.com/rakenlabs/backend/internal/config"
	"github.com/rakenlabs/backend/internal/contact"
	"github.com/rakenlabs/backend/internal/container"
	"github.com/rakenlabs/backend/internal/interest"
	"github.com/rakenlabs/backend/internal/payment"
	"github.com/rakenlabs/backend/internal/security"
	"github.com/rakenlabs/backend/internal/svc"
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

	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.AllowedOrigins, ","),
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	// Must be before auth so a cross-site request never reaches a handler with
	// the victim's cookie.
	app.Use(security.OriginGuard(cfg.AllowedOrigins, auth.AccessCookieName))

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

	// Public pricing so the deploy form can estimate cost before submitting.
	app.Get("/pricing/containers", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"cpu_hour":    cfg.CPURatePerHour,
			"mem_mb_hour": cfg.MemRatePerMBHour,
		})
	})

	authSvc := auth.NewService(
		auth.NewRepo(db),
		auth.NewRedisTokenStore(rdb),
		cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL,
	)
	authSvc.ConfigureExtras(rdb, auth.ExternalConfig{
		GoogleClientID:  cfg.GoogleClientID,
		TurnstileSecret: cfg.TurnstileSecret,
		SMTPHost:        cfg.SMTPHost,
		SMTPPort:        cfg.SMTPPort,
		SMTPUser:        cfg.SMTPUser,
		SMTPPass:        cfg.SMTPPass,
		SMTPFrom:        cfg.SMTPFrom,
	})
	authHandler := auth.NewHandler(authSvc)

	app.Post("/auth/register", authHandler.Register)
	app.Post("/auth/login", authHandler.Login)
	app.Post("/auth/refresh", authHandler.Refresh)
	app.Post("/auth/logout", authHandler.Logout)
	app.Post("/auth/otp/request", authHandler.OTPRequest)
	app.Post("/auth/otp/verify", authHandler.OTPVerify)
	app.Post("/auth/google", authHandler.Google)

	providers := paymentProviders(cfg)
	topupProvider := providers[cfg.PaymentProvider]
	if topupProvider == nil {
		topupProvider = providers["midtrans"]
	}
	walletSvc := wallet.NewService(wallet.NewRepo(db), topupProvider)
	walletHandler := wallet.NewHandler(walletSvc, providers)

	app.Post("/webhooks/payment/:provider", walletHandler.Webhook)

	rt, err := container.NewDockerRuntime()
	if err != nil {
		rt = nil // deploy/stop return 502 until Docker is reachable
	}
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
	containerHandler := container.NewHandler(containerSvc)

	var upstream ai.Upstream
	if cfg.AIBaseURL != "" {
		upstream = ai.NewOpenAICompat(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AITimeout)
	}
	aiRepo := ai.NewRepo(db)
	aiSvc := ai.NewService(aiRepo, walletSvc, upstream)
	aiHandler := ai.NewHandler(aiSvc)
	aiAdmin := ai.NewAdminHandler(aiRepo)
	apiKeySvc := ai.NewAPIKeyService(ai.NewAPIKeyRepo(db), rdb, cfg.AIRateLimit)
	apiKeyHandler := ai.NewAPIKeyHandler(apiKeySvc)
	chatHandler := ai.NewChatHandler(ai.NewChatService(ai.NewChatRepo(db), aiSvc))
	openAIHandler := ai.NewOpenAIHandler(aiSvc, cfg.AIRateLimit)
	interestRepo := interest.NewRepo(db)
	interestHandler := interest.NewHandler(interestRepo)
	contactHandler := contact.NewHandler(contact.NewRepo(db))

	app.Post("/interest", interestHandler.Create)
	app.Post("/contact", contactHandler.Create)

	// OpenAI-compatible endpoints authenticated with an API key. Registered
	// before the cookie-auth group below, whose empty prefix would otherwise
	// run the JWT middleware on these routes too.
	app.Get("/v1/me", apiKeySvc.Middleware(), openAIHandler.Me)
	app.Get("/v1/models", apiKeySvc.Middleware(), openAIHandler.Models)
	app.Post("/v1/chat/completions", apiKeySvc.Middleware(), openAIHandler.ChatCompletions)

	// Authenticated routes are registered from here on.
	guarded := app.Group("", authSvc.Middleware())
	guarded.Get("/wallet", walletHandler.Get)
	guarded.Post("/wallet/topup", walletHandler.Topup)
	guarded.Get("/wallet/ledger", walletHandler.Ledger)

	guarded.Get("/containers", containerHandler.List)
	guarded.Post("/containers", containerHandler.Deploy)
	guarded.Get("/containers/:id", containerHandler.Get)
	guarded.Post("/containers/:id/stop", containerHandler.Stop)
	guarded.Post("/containers/:id/start", containerHandler.Start)
	guarded.Post("/containers/:id/restart", containerHandler.Restart)
	guarded.Delete("/containers/:id", containerHandler.Delete)
	guarded.Get("/containers/:id/logs",
		func(c *fiber.Ctx) error {
			if websocket.IsWebSocketUpgrade(c) {
				return c.Next()
			}
			return fiber.ErrUpgradeRequired
		},
		websocket.New(containerHandler.LogsWS, websocket.Config{
			Subprotocols: []string{"bearer"},
			Origins:      []string{cfg.AppURL, "http://localhost:3000"},
		}),
	)

	guarded.Get("/ai/products", aiHandler.Products)
	guarded.Post("/ai/:product_id/complete", aiHandler.Complete)
	guarded.Get("/ai/usage", aiHandler.Usage)
	guarded.Get("/ai/usage/summary", aiHandler.UsageSummary)

	guarded.Get("/ai/chats", chatHandler.List)
	guarded.Post("/ai/chats", chatHandler.Create)
	guarded.Get("/ai/chats/:id", chatHandler.Get)
	guarded.Delete("/ai/chats/:id", chatHandler.Delete)
	guarded.Post("/ai/chats/:id/messages", chatHandler.Send)

	guarded.Get("/api-keys", apiKeyHandler.List)
	guarded.Post("/api-keys", apiKeyHandler.Create)
	guarded.Patch("/api-keys/:id", apiKeyHandler.Update)
	guarded.Delete("/api-keys/:id", apiKeyHandler.Revoke)

	svcHandler := svc.NewHandler(svc.NewRepo(db), walletSvc)
	guarded.Get("/svc/:kind", svcHandler.List)
	guarded.Post("/svc/:kind", svcHandler.Create)
	guarded.Delete("/svc/:kind/:id", svcHandler.Delete)

	admin := guarded.Group("/admin", authSvc.AdminOnly())
	admin.Get("/models", aiAdmin.ListModels)
	admin.Put("/models/:id", aiAdmin.UpdateModel)
	admin.Get("/interest", interestHandler.List)
	admin.Get("/contact", contactHandler.List)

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
