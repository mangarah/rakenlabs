package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration read from the environment.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string

	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	AppURL     string

	PaymentProvider     string
	PaymentMock         bool
	MidtransServerKey   string
	MidtransBaseURL     string
	XenditSecretKey     string
	XenditCallbackToken string

	ContainerDomain   string
	ContainerAppPort  int
	AllowedImages     []string
	CPURatePerHour    int64
	MemRatePerMBHour  int64
	BillingInterval   time.Duration
	MinBalanceHours   int64

	AIBaseURL   string
	AIAPIKey    string
	AIModel     string
	AITimeout   time.Duration
}

func Load() Config {
	cfg := Config{
		Port:        env("PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://raken:raken@localhost:5432/rakenlabas?sslmode=disable"),
		RedisURL:    env("REDIS_URL", "redis://localhost:6379/0"),

		JWTSecret:  env("JWT_SECRET", "dev-insecure-secret-change-me"),
		AccessTTL:  envDuration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL: envDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		AppURL:     env("APP_URL", "http://localhost:3000"),

		PaymentProvider:     strings.ToLower(env("PAYMENT_PROVIDER", "midtrans")),
		MidtransServerKey:   env("MIDTRANS_SERVER_KEY", ""),
		MidtransBaseURL:     strings.TrimRight(env("MIDTRANS_BASE_URL", "https://app.sandbox.midtrans.com"), "/"),
		XenditSecretKey:     env("XENDIT_SECRET_KEY", ""),
		XenditCallbackToken: env("XENDIT_CALLBACK_TOKEN", ""),

		ContainerDomain:  env("CONTAINER_DOMAIN", "localhost"),
		ContainerAppPort: envInt("CONTAINER_APP_PORT", 80),
		AllowedImages:    envList("ALLOWED_IMAGES", "nginx:alpine,python:3.12-slim,node:20-alpine,traefik/whoami:latest"),
		CPURatePerHour:   int64(envInt("CPU_RATE_PER_HOUR", 1000)),
		MemRatePerMBHour: int64(envInt("MEM_RATE_PER_MB_HOUR", 1)),
		BillingInterval:  time.Duration(envInt("BILLING_INTERVAL_MINUTES", 15)) * time.Minute,
		MinBalanceHours:  int64(envInt("MIN_BALANCE_HOURS", 1)),

		AIBaseURL: strings.TrimRight(env("AI_BASE_URL", ""), "/"),
		AIAPIKey:  env("AI_API_KEY", ""),
		AIModel:   env("AI_MODEL", "gpt-4o-mini"),
		AITimeout: envDuration("AI_TIMEOUT", 60*time.Second),
	}
	// A missing Midtrans key means no sandbox account is wired up yet; fall back
	// to a local mock so the topup flow stays demoable.
	cfg.PaymentMock = envBool("PAYMENT_MOCK", cfg.MidtransServerKey == "")
	return cfg
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v, err := strconv.Atoi(env(key, ""))
	if err != nil {
		return def
	}
	return v
}

func envBool(key string, def bool) bool {
	v, err := strconv.ParseBool(env(key, ""))
	if err != nil {
		return def
	}
	return v
}

func envDuration(key string, def time.Duration) time.Duration {
	v, err := time.ParseDuration(env(key, ""))
	if err != nil {
		return def
	}
	return v
}

func envList(key, def string) []string {
	raw := env(key, def)
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
