package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type fakeRepo struct {
	mu    sync.Mutex
	users map[string]User
}

func newFakeRepo() *fakeRepo { return &fakeRepo{users: map[string]User{}} }

func (r *fakeRepo) Create(_ context.Context, email, hash, name string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[email]; ok {
		return User{}, ErrEmailTaken
	}
	u := User{ID: "u" + email, Email: email, PasswordHash: hash, Name: name, Role: "user", CreatedAt: time.Now()}
	r.users[email] = u
	return u, nil
}

func (r *fakeRepo) ByEmail(_ context.Context, email string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

func (r *fakeRepo) ByID(_ context.Context, id string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrUserNotFound
}

type fakeTokens struct {
	mu   sync.Mutex
	data map[string]string
}

func newFakeTokens() *fakeTokens { return &fakeTokens{data: map[string]string{}} }

func (t *fakeTokens) SaveRefresh(_ context.Context, hash, userID string, _ time.Duration) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data[hash] = userID
	return nil
}

func (t *fakeTokens) ConsumeRefresh(_ context.Context, hash string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	uid, ok := t.data[hash]
	if !ok {
		return "", ErrInvalidToken
	}
	delete(t.data, hash)
	return uid, nil
}

func (t *fakeTokens) DeleteRefresh(_ context.Context, hash string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.data, hash)
	return nil
}

func newTestService() *Service {
	return NewService(newFakeRepo(), newFakeTokens(), "test-secret", time.Minute, time.Hour)
}

func TestRegisterHashesPasswordAndIssuesTokens(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, newFakeTokens(), "test-secret", time.Minute, time.Hour)

	s, err := svc.Register(context.Background(), "A@Example.com", "rahasia123", "Andi")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if s.User.Email != "a@example.com" {
		t.Fatalf("email not normalized: %q", s.User.Email)
	}
	if s.User.PasswordHash == "rahasia123" {
		t.Fatal("password stored in plaintext")
	}
	if bcrypt.CompareHashAndPassword([]byte(s.User.PasswordHash), []byte("rahasia123")) != nil {
		t.Fatal("stored hash does not match password")
	}
	uid, err := svc.VerifyAccess(s.AccessToken)
	if err != nil || uid != s.User.ID {
		t.Fatalf("verify access: uid=%q err=%v", uid, err)
	}
}

func TestRegisterValidation(t *testing.T) {
	svc := newTestService()
	if _, err := svc.Register(context.Background(), "not-an-email", "rahasia123", "Andi"); !errors.Is(err, ErrValidation) {
		t.Fatalf("want ErrValidation, got %v", err)
	}
	if _, err := svc.Register(context.Background(), "a@b.co", "short", "Andi"); !errors.Is(err, ErrValidation) {
		t.Fatalf("want ErrValidation for short password, got %v", err)
	}
}

func TestLoginAndRefreshRotation(t *testing.T) {
	svc := newTestService()
	if _, err := svc.Register(context.Background(), "a@b.co", "rahasia123", "Andi"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(context.Background(), "a@b.co", "salah"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("want invalid credentials, got %v", err)
	}
	s, err := svc.Login(context.Background(), "a@b.co", "rahasia123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, err := svc.Refresh(context.Background(), s.RefreshToken); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	// Refresh tokens are single use (rotation).
	if _, err := svc.Refresh(context.Background(), s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused refresh token accepted: %v", err)
	}
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	svc := newTestService()
	s, err := svc.Register(context.Background(), "a@b.co", "rahasia123", "Andi")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), s.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(context.Background(), s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("logged out refresh token still valid")
	}
}

func TestVerifyAccessRejectsForeignToken(t *testing.T) {
	svc := newTestService()
	if _, err := svc.VerifyAccess("garbage"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("want ErrInvalidToken, got %v", err)
	}
	other := NewService(newFakeRepo(), newFakeTokens(), "other-secret", time.Minute, time.Hour)
	s, _ := other.Register(context.Background(), "a@b.co", "rahasia123", "Andi")
	if _, err := svc.VerifyAccess(s.AccessToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("token signed with another secret accepted")
	}
}
