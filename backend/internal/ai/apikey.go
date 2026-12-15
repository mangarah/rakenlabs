package ai

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/rakenlabs/backend/internal/httpx"
)

const apiKeyPrefix = "rl_"

var (
	ErrAPIKeyInvalid = errors.New("invalid api key")
	ErrAPIKeyName    = errors.New("api key name is required")
)

type APIKey struct {
	ID         string     `json:"id"`
	UserID     string     `json:"-"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Budget     int64      `json:"budget"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

type APIKeyStore interface {
	Create(ctx context.Context, k APIKey, keyHash string) error
	List(ctx context.Context, userID string) ([]APIKey, error)
	Update(ctx context.Context, userID, id string, name *string, budget *int64) error
	Revoke(ctx context.Context, userID, id string) error
	ByHash(ctx context.Context, keyHash string) (APIKey, error)
	Touch(ctx context.Context, id string) error
}

type APIKeyService struct {
	store     APIKeyStore
	rdb       *redis.Client
	rateLimit int
}

func NewAPIKeyService(store APIKeyStore, rdb *redis.Client, rateLimitPerMin int) *APIKeyService {
	return &APIKeyService{store: store, rdb: rdb, rateLimit: rateLimitPerMin}
}

// Create returns the plaintext key once; only its hash is stored. budget 0
// means unlimited.
func (s *APIKeyService) Create(ctx context.Context, userID, name string, budget int64) (string, APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return "", APIKey{}, ErrAPIKeyName
	}
	if budget < 0 {
		return "", APIKey{}, fmt.Errorf("%w: budget tidak boleh negatif", ErrAPIKeyName)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", APIKey{}, err
	}
	key := apiKeyPrefix + base64.RawURLEncoding.EncodeToString(raw)
	k := APIKey{
		ID:        uuid.NewString(),
		UserID:    userID,
		Name:      name,
		Prefix:    key[:10],
		Budget:    budget,
		CreatedAt: time.Now(),
	}
	if err := s.store.Create(ctx, k, hashAPIKey(key)); err != nil {
		return "", APIKey{}, err
	}
	return key, k, nil
}

func (s *APIKeyService) List(ctx context.Context, userID string) ([]APIKey, error) {
	return s.store.List(ctx, userID)
}

func (s *APIKeyService) Update(ctx context.Context, userID, id string, name *string, budget *int64) error {
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" || len(trimmed) > 80 {
			return ErrAPIKeyName
		}
		name = &trimmed
	}
	if budget != nil && *budget < 0 {
		return fmt.Errorf("%w: budget tidak boleh negatif", ErrAPIKeyName)
	}
	return s.store.Update(ctx, userID, id, name, budget)
}

func (s *APIKeyService) Revoke(ctx context.Context, userID, id string) error {
	return s.store.Revoke(ctx, userID, id)
}

// Authenticate returns the owning user and key record for a plaintext key.
func (s *APIKeyService) Authenticate(ctx context.Context, raw string) (string, APIKey, error) {
	if !strings.HasPrefix(raw, apiKeyPrefix) || len(raw) < 20 {
		return "", APIKey{}, ErrAPIKeyInvalid
	}
	k, err := s.store.ByHash(ctx, hashAPIKey(raw))
	if err != nil || k.RevokedAt != nil {
		return "", APIKey{}, ErrAPIKeyInvalid
	}
	_ = s.store.Touch(ctx, k.ID)
	return k.UserID, k, nil
}

func (s *APIKeyService) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := bearerToken(c.Get(fiber.HeaderAuthorization))
		userID, key, err := s.Authenticate(c.Context(), raw)
		if err != nil {
			return openAIError(c, fiber.StatusUnauthorized, "invalid_api_key", "Invalid API key")
		}
		if s.rateLimit > 0 && s.rdb != nil {
			limited, retry := s.tooMany(c.Context(), key.ID)
			if limited {
				c.Set("Retry-After", "60")
				return openAIError(c, fiber.StatusTooManyRequests, "rate_limit_exceeded", fmt.Sprintf("Rate limit exceeded; retry in %ds", retry))
			}
		}
		httpx.SetUserID(c, userID)
		httpx.SetAPIKey(c, key.ID, key.Budget)
		return c.Next()
	}
}

func (s *APIKeyService) tooMany(ctx context.Context, keyID string) (bool, int) {
	window := time.Now().Unix() / 60
	redisKey := fmt.Sprintf("ratelimit:ai:%s:%d", keyID, window)
	n, err := s.rdb.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, 0 // fail open; upstream billing checks still apply
	}
	if n == 1 {
		s.rdb.Expire(ctx, redisKey, 65*time.Second)
	}
	return n > int64(s.rateLimit), 60 - int(time.Now().Unix()%60)
}

func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return strings.TrimSpace(header[len(prefix):])
	}
	return ""
}
