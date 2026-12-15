package ai

import (
	"context"
	"strings"
	"testing"
	"time"
)

type fakeKeyStore struct {
	keys   map[string]APIKey
	hashes map[string]string
}

func newFakeKeyStore() *fakeKeyStore {
	return &fakeKeyStore{keys: map[string]APIKey{}, hashes: map[string]string{}}
}

func (s *fakeKeyStore) Create(_ context.Context, k APIKey, hash string) error {
	s.keys[k.ID] = k
	s.hashes[k.ID] = hash
	return nil
}

func (s *fakeKeyStore) List(_ context.Context, userID string) ([]APIKey, error) {
	out := []APIKey{}
	for _, k := range s.keys {
		if k.UserID == userID {
			out = append(out, k)
		}
	}
	return out, nil
}

func (s *fakeKeyStore) Update(_ context.Context, userID, id string, name *string, budget *int64) error {
	k := s.keys[id]
	if k.UserID != userID {
		return nil
	}
	if name != nil {
		k.Name = *name
	}
	if budget != nil {
		k.Budget = *budget
	}
	s.keys[id] = k
	return nil
}

func (s *fakeKeyStore) Revoke(_ context.Context, userID, id string) error {
	k := s.keys[id]
	if k.UserID != userID {
		return nil
	}
	now := time.Now()
	k.RevokedAt = &now
	s.keys[id] = k
	return nil
}

func (s *fakeKeyStore) ByHash(_ context.Context, hash string) (APIKey, error) {
	for id, h := range s.hashes {
		if h == hash {
			return s.keys[id], nil
		}
	}
	return APIKey{}, ErrAPIKeyInvalid
}

func (s *fakeKeyStore) Touch(_ context.Context, id string) error {
	now := time.Now()
	k := s.keys[id]
	k.LastUsedAt = &now
	s.keys[id] = k
	return nil
}

func TestAPIKeyCreateAndAuthenticate(t *testing.T) {
	store := newFakeKeyStore()
	svc := NewAPIKeyService(store, nil, 0)

	key, rec, err := svc.Create(context.Background(), "u1", "laptop", 50_000)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !strings.HasPrefix(key, "rl_") || len(key) < 20 {
		t.Fatalf("unexpected key format: %q", key)
	}
	if store.hashes[rec.ID] == key {
		t.Fatal("plaintext key stored")
	}
	if rec.Budget != 50_000 {
		t.Fatalf("budget=%d", rec.Budget)
	}
	got, gotKey, err := svc.Authenticate(context.Background(), key)
	if err != nil || got != "u1" || gotKey.ID != rec.ID {
		t.Fatalf("authenticate: user=%q key=%q err=%v", got, gotKey.ID, err)
	}
	if _, _, err := svc.Authenticate(context.Background(), "rl_invalid"); err == nil {
		t.Fatal("invalid key accepted")
	}
}

func TestAPIKeyUpdateAndRevoke(t *testing.T) {
	store := newFakeKeyStore()
	svc := NewAPIKeyService(store, nil, 0)
	key, rec, _ := svc.Create(context.Background(), "u1", "old", 0)

	name, budget := "new name", int64(10_000)
	if err := svc.Update(context.Background(), "u1", rec.ID, &name, &budget); err != nil {
		t.Fatal(err)
	}
	if got := store.keys[rec.ID]; got.Name != "new name" || got.Budget != 10_000 {
		t.Fatalf("update not applied: %+v", got)
	}
	if err := svc.Revoke(context.Background(), "u1", rec.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(context.Background(), key); err == nil {
		t.Fatal("revoked key accepted")
	}
}

func TestAPIKeyCreateValidation(t *testing.T) {
	svc := NewAPIKeyService(newFakeKeyStore(), nil, 0)
	if _, _, err := svc.Create(context.Background(), "u1", "  ", 0); err != ErrAPIKeyName {
		t.Fatalf("want ErrAPIKeyName, got %v", err)
	}
	if _, _, err := svc.Create(context.Background(), "u1", "x", -1); err == nil {
		t.Fatal("negative budget accepted")
	}
}
