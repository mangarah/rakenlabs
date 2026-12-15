package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo       Repository
	tokens     TokenStore
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	rdb        *redis.Client
	ext        ExternalConfig
}

// ExternalConfig holds optional integrations (OTP mail, Google, CAPTCHA).
type ExternalConfig struct {
	GoogleClientID  string
	TurnstileSecret string
	SMTPHost        string
	SMTPPort        int
	SMTPUser        string
	SMTPPass        string
	SMTPFrom        string
}

func (s *Service) ConfigureExtras(rdb *redis.Client, ext ExternalConfig) {
	s.rdb = rdb
	s.ext = ext
}

func NewService(repo Repository, tokens TokenStore, secret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{
		repo:       repo,
		tokens:     tokens,
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (s *Service) Register(ctx context.Context, email, password, name string) (Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if !validEmail(email) {
		return Session{}, fmt.Errorf("%w: email tidak valid", ErrValidation)
	}
	if utf8.RuneCountInString(password) < 8 {
		return Session{}, fmt.Errorf("%w: password minimal 8 karakter", ErrValidation)
	}
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return Session{}, fmt.Errorf("%w: nama wajib diisi (maks 80 karakter)", ErrValidation)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, err
	}
	u, err := s.repo.Create(ctx, email, string(hash), name)
	if err != nil {
		return Session{}, err
	}
	return s.newSession(ctx, u)
}

func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	u, err := s.repo.ByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return Session{}, ErrInvalidCredentials
	}
	return s.newSession(ctx, u)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (Session, error) {
	if refreshToken == "" {
		return Session{}, ErrInvalidToken
	}
	userID, err := s.tokens.ConsumeRefresh(ctx, hashToken(refreshToken))
	if err != nil {
		return Session{}, ErrInvalidToken
	}
	u, err := s.repo.ByID(ctx, userID)
	if err != nil {
		return Session{}, err
	}
	return s.newSession(ctx, u)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.tokens.DeleteRefresh(ctx, hashToken(refreshToken))
}

func (s *Service) VerifyAccess(token string) (string, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		return "", ErrInvalidToken
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || claims["typ"] != "access" {
		return "", ErrInvalidToken
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", ErrInvalidToken
	}
	return sub, nil
}

func (s *Service) User(ctx context.Context, id string) (User, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) newSession(ctx context.Context, u User) (Session, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": u.ID,
		"typ": "access",
		"iat": now.Unix(),
		"exp": now.Add(s.accessTTL).Unix(),
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return Session{}, err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, err
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	if err := s.tokens.SaveRefresh(ctx, hashToken(refresh), u.ID, s.refreshTTL); err != nil {
		return Session{}, err
	}
	return Session{User: u, AccessToken: access, RefreshToken: refresh}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}

// RedisTokenStore stores refresh tokens by hash so a database dump cannot be
// replayed as a session.
type RedisTokenStore struct {
	rdb *redis.Client
}

func NewRedisTokenStore(rdb *redis.Client) *RedisTokenStore {
	return &RedisTokenStore{rdb: rdb}
}

func (s *RedisTokenStore) SaveRefresh(ctx context.Context, tokenHash, userID string, ttl time.Duration) error {
	return s.rdb.Set(ctx, "refresh:"+tokenHash, userID, ttl).Err()
}

func (s *RedisTokenStore) ConsumeRefresh(ctx context.Context, tokenHash string) (string, error) {
	userID, err := s.rdb.GetDel(ctx, "refresh:"+tokenHash).Result()
	if err != nil {
		return "", ErrInvalidToken
	}
	return userID, nil
}

func (s *RedisTokenStore) DeleteRefresh(ctx context.Context, tokenHash string) error {
	return s.rdb.Del(ctx, "refresh:"+tokenHash).Err()
}
