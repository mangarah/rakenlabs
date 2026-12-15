package ai

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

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
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

type APIKeyStore interface {
	Create(ctx context.Context, k APIKey, keyHash string) error
	List(ctx context.Context, userID string) ([]APIKey, error)
	Revoke(ctx context.Context, userID, id string) error
	ByHash(ctx context.Context, keyHash string) (APIKey, error)
	Touch(ctx context.Context, id string) error
}

type APIKeyService struct {
	store APIKeyStore
}

func NewAPIKeyService(store APIKeyStore) *APIKeyService {
	return &APIKeyService{store: store}
}

// Create returns the plaintext key once; only its hash is stored.
func (s *APIKeyService) Create(ctx context.Context, userID, name string) (string, APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return "", APIKey{}, ErrAPIKeyName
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

func (s *APIKeyService) Revoke(ctx context.Context, userID, id string) error {
	return s.store.Revoke(ctx, userID, id)
}

func (s *APIKeyService) Authenticate(ctx context.Context, raw string) (string, error) {
	if !strings.HasPrefix(raw, apiKeyPrefix) || len(raw) < 20 {
		return "", ErrAPIKeyInvalid
	}
	k, err := s.store.ByHash(ctx, hashAPIKey(raw))
	if err != nil || k.RevokedAt != nil {
		return "", ErrAPIKeyInvalid
	}
	_ = s.store.Touch(ctx, k.ID)
	return k.UserID, nil
}

func (s *APIKeyService) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := bearerToken(c.Get(fiber.HeaderAuthorization))
		userID, err := s.Authenticate(c.Context(), raw)
		if err != nil {
			return openAIError(c, fiber.StatusUnauthorized, "invalid_api_key", "Invalid API key")
		}
		httpx.SetUserID(c, userID)
		return c.Next()
	}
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
