package auth

import (
	"context"
	"errors"
	"time"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid token")
	ErrUserNotFound       = errors.New("user not found")
	ErrValidation         = errors.New("validation error")
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
	User         User
	AccessToken  string
	RefreshToken string
}

// Repository persists users; Create also provisions the user's wallet.
type Repository interface {
	Create(ctx context.Context, email, passwordHash, name string) (User, error)
	ByEmail(ctx context.Context, email string) (User, error)
	ByID(ctx context.Context, id string) (User, error)
}

// TokenStore keeps revocable refresh tokens (Redis in production).
type TokenStore interface {
	SaveRefresh(ctx context.Context, tokenHash, userID string, ttl time.Duration) error
	ConsumeRefresh(ctx context.Context, tokenHash string) (string, error)
	DeleteRefresh(ctx context.Context, tokenHash string) error
}
