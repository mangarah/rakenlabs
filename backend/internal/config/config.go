package config

import (
	"fmt"
	"net/url"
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

	GoogleClientID  string
	TurnstileSecret string
	SMTPHost        string
	SMTPPort        int
	SMTPUser        string
	SMTPPass        string
	SMTPFrom        string
	// AllowedOrigins is the CSRF allowlist for unsafe requests and WebSocket
	// upgrades. Defaults to APP_URL; add extra dashboard origins if needed.
	AllowedOrigins []string

	PaymentProvider     string
	PaymentMock         bool
	MidtransServerKey   string
	MidtransBaseURL     string
	XenditSecretKey     string
	XenditCallbackToken string

	ContainerDomain       string
	ContainerAppPort      int
	ContainerNetwork      string
	ContainerEntrypoint   string
	ContainerCertResolver string
	AllowedImages         []string
	CPURatePerHour        int64
	MemRatePerMBHour      int64
	BillingInterval       time.Duration
	MinBalanceHours       int64

	AIBaseURL   string
	AIAPIKey    string
	AIModel     string
	AITimeout   time.Duration
	AIRateLimit int
}

func Load() Config {
	cfg := Config{
		Port:        env("PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://raken:raken@localhost:5432/rakenlabas?sslmode=disable"),
		RedisURL:    env("REDIS_URL", "redis://localhost:6379/0"),

		JWTSecret:           env("JWT_SECRET", "dev-insecure-secret-change-me"),
		AccessTTL:           envDuration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL:          envDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		AppURL:              env("APP_URL", "http://localhost:3000"),
		GoogleClientID:      env("GOOGLE_CLIENT_ID", ""),
		TurnstileSecret:     env("TURNSTILE_SECRET", ""),
		SMTPHost:            env("SMTP_HOST", ""),
		SMTPPort:            envInt("SMTP_PORT", 587),
		SMTPUser:            env("SMTP_USER", ""),
		SMTPPass:            env("SMTP_PASS", ""),
		SMTPFrom:            env("SMTP_FROM", "no-reply@rakenlabas.com"),
		PaymentProvider:     strings.ToLower(env("PAYMENT_PROVIDER", "midtrans")),
		MidtransServerKey:   env("MIDTRANS_SERVER_KEY", ""),
		MidtransBaseURL:     strings.TrimRight(env("MIDTRANS_BASE_URL", "https://app.sandbox.midtrans.com"), "/"),
		XenditSecretKey:     env("XENDIT_SECRET_KEY", ""),
		XenditCallbackToken: env("XENDIT_CALLBACK_TOKEN", ""),

		ContainerDomain:       env("CONTAINER_DOMAIN", "rakenlabas.app"),
		ContainerAppPort:      envInt("CONTAINER_APP_PORT", 80),
		ContainerNetwork:      env("CONTAINER_NETWORK", ""),
		ContainerEntrypoint:   env("CONTAINER_ENTRYPOINT", "web"),
		ContainerCertResolver: env("CONTAINER_CERT_RESOLVER", ""),
		AllowedImages:         envList("ALLOWED_IMAGES", "nginx:alpine,python:3.12-slim,node:20-alpine,traefik/whoami:latest,n8nio/n8n:latest"),
		CPURatePerHour:        int64(envInt("CPU_RATE_PER_HOUR", 1000)),
		MemRatePerMBHour:      int64(envInt("MEM_RATE_PER_MB_HOUR", 1)),
		BillingInterval:       time.Duration(envInt("BILLING_INTERVAL_MINUTES", 15)) * time.Minute,
		MinBalanceHours:       int64(envInt("MIN_BALANCE_HOURS", 1)),

		AIBaseURL:   strings.TrimRight(env("AI_BASE_URL", ""), "/"),
		AIAPIKey:    env("AI_API_KEY", ""),
		AIModel:     env("AI_MODEL", "gpt-4o-mini"),
		AITimeout:   envDuration("AI_TIMEOUT", 60*time.Second),
		AIRateLimit: envInt("AI_RATE_LIMIT_PER_MIN", 60),
	}
	// A missing Midtrans key means no sandbox account is wired up yet; fall back
	// to a local mock so the topup flow stays demoable.
	cfg.PaymentMock = envBool("PAYMENT_MOCK", cfg.MidtransServerKey == "")
	cfg.AllowedOrigins = envList("ALLOWED_ORIGINS", cfg.AppURL)
	if !containsString(cfg.AllowedOrigins, cfg.AppURL) {
		cfg.AllowedOrigins = append(cfg.AllowedOrigins, cfg.AppURL)
	}
	return cfg
}

// ValidateDomains enforces that user containers are served from a different
// registrable domain than the dashboard/API. Same-site subdomains would keep
// SameSite=Lax cookies flowing to attacker-controlled container pages.
func (c Config) ValidateDomains() error {
	dash, err := url.Parse(c.AppURL)
	if err != nil || dash.Hostname() == "" {
		return fmt.Errorf("APP_URL tidak valid: %q", c.AppURL)
	}
	dh := strings.ToLower(dash.Hostname())
	cd := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(c.ContainerDomain), "."))
	if cd == "" {
		return fmt.Errorf("CONTAINER_DOMAIN wajib diisi")
	}
	if dh == cd {
		return fmt.Errorf("CONTAINER_DOMAIN (%s) harus terpisah dari APP_URL (%s)", cd, dh)
	}
	if isLoopback(dh) {
		return nil // local development may use *.localhost
	}
	if strings.HasSuffix(dh, "."+cd) || strings.HasSuffix(cd, "."+dh) {
		return fmt.Errorf("CONTAINER_DOMAIN (%s) harus terpisah dari APP_URL (%s)", cd, dh)
	}
	if baseDomain(dh) == baseDomain(cd) {
		return fmt.Errorf("CONTAINER_DOMAIN (%s) dan APP_URL (%s) berbagi registrable domain; gunakan domain berbeda (mis. dashboard .com, container .app)", cd, dh)
	}
	return nil
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func isLoopback(host string) bool {
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return strings.HasSuffix(host, ".localhost")
}

// baseDomain is the naive last-two-labels approximation of a registrable
// domain. Good enough for .com/.app; multi-part TLDs (co.id) should use clearly
// unrelated domains anyway.
func baseDomain(host string) string {
	parts := strings.Split(strings.Trim(host, "."), ".")
	if len(parts) < 2 {
		return host
	}
	return strings.Join(parts[len(parts)-2:], ".")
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
