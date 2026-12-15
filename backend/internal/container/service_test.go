package container

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	items map[string]Container
}

func newFakeStore() *fakeStore { return &fakeStore{items: map[string]Container{}} }

func (s *fakeStore) Create(_ context.Context, c Container) error {
	s.items[c.ID] = c
	return nil
}

func (s *fakeStore) List(_ context.Context, userID string) ([]Container, error) {
	out := []Container{}
	for _, c := range s.items {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeStore) Get(_ context.Context, userID, id string) (Container, error) {
	c, ok := s.items[id]
	if !ok || c.UserID != userID {
		return Container{}, ErrNotFound
	}
	return c, nil
}

func (s *fakeStore) GetByID(_ context.Context, id string) (Container, error) {
	c, ok := s.items[id]
	if !ok {
		return Container{}, ErrNotFound
	}
	return c, nil
}

func (s *fakeStore) SetStatus(_ context.Context, userID, id, status string) error {
	c, ok := s.items[id]
	if !ok || c.UserID != userID {
		return ErrNotFound
	}
	now := time.Now()
	c.Status = status
	if status == "running" {
		c.StartedAt = &now
	}
	if status == "stopped" {
		c.StoppedAt = &now
	}
	s.items[id] = c
	return nil
}

func (s *fakeStore) MarkStopped(_ context.Context, id string) error {
	c := s.items[id]
	c.Status = "stopped"
	s.items[id] = c
	return nil
}

func (s *fakeStore) Delete(_ context.Context, userID, id string) error {
	if c, ok := s.items[id]; !ok || c.UserID != userID {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *fakeStore) ListRunning(context.Context) ([]Container, error) {
	out := []Container{}
	for _, c := range s.items {
		if c.Status == "running" {
			out = append(out, c)
		}
	}
	return out, nil
}

type fakeRuntime struct {
	pulled   []string
	created  []Spec
	started  []string
	stopped  []string
	removed  []string
	running  bool
	createIn error
}

func (r *fakeRuntime) Pull(_ context.Context, image string) error {
	r.pulled = append(r.pulled, image)
	return nil
}
func (r *fakeRuntime) Create(_ context.Context, spec Spec) error {
	r.created = append(r.created, spec)
	return r.createIn
}
func (r *fakeRuntime) Start(_ context.Context, name string) error {
	r.started = append(r.started, name)
	r.running = true
	return nil
}
func (r *fakeRuntime) Stop(_ context.Context, name string) error {
	r.stopped = append(r.stopped, name)
	r.running = false
	return nil
}
func (r *fakeRuntime) Restart(_ context.Context, name string) error {
	r.started = append(r.started, name)
	r.running = true
	return nil
}
func (r *fakeRuntime) Remove(_ context.Context, name string) error {
	r.removed = append(r.removed, name)
	return nil
}
func (r *fakeRuntime) Inspect(context.Context, string) (bool, error) { return r.running, nil }
func (r *fakeRuntime) Logs(context.Context, string, bool) (io.ReadCloser, error) {
	return io.NopCloser(nil), nil
}

type fakeWallet struct {
	balance int64
}

func (w *fakeWallet) Balance(context.Context, string) (int64, error) { return w.balance, nil }
func (w *fakeWallet) Debit(context.Context, string, int64, string, string) (int64, error) {
	return w.balance, nil
}

func testConfig() ServiceConfig {
	return ServiceConfig{
		Domain: "example.test", AppPort: 80,
		Network: "rakenlab-edge", Entrypoint: "websecure", CertResolver: "le",
		AllowedImages:    []string{"nginx:alpine"},
		CPURatePerHour:   1000,
		MemRatePerMBHour: 1,
		MinBalanceHours:  1,
	}
}

func TestDeployCreatesAndStartsContainer(t *testing.T) {
	store, rt, wallet := newFakeStore(), &fakeRuntime{}, &fakeWallet{balance: 100_000}
	svc := NewService(store, wallet, rt, testConfig())

	c, err := svc.Deploy(context.Background(), "u1", DeployRequest{
		Name: "web", Image: "nginx:alpine", CPULimit: 0.5, MemLimitMB: 256,
	})
	if err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if c.Status != "running" {
		t.Fatalf("status=%s, want running", c.Status)
	}
	if c.HourlyCost != 756 {
		t.Fatalf("hourly_cost=%d, want 756", c.HourlyCost)
	}
	if len(rt.pulled) != 1 || len(rt.created) != 1 || len(rt.started) != 1 {
		t.Fatalf("runtime calls: %+v", rt)
	}
	if got := rt.created[0].Labels["traefik.http.routers."+c.ID+".rule"]; got != "Host(`"+c.Subdomain+"`)" {
		t.Fatalf("traefik label = %q", got)
	}
	if rt.created[0].Network != "rakenlab-edge" {
		t.Fatalf("network = %q, want rakenlab-edge", rt.created[0].Network)
	}
	if rt.created[0].Labels["traefik.http.routers."+c.ID+".tls.certresolver"] != "le" {
		t.Fatal("TLS certresolver label missing")
	}
	if c.Port != 80 || rt.created[0].Port != 80 {
		t.Fatalf("port=%d spec=%d, want 80", c.Port, rt.created[0].Port)
	}
	if !strings.HasSuffix(c.Subdomain, ".example.test") {
		t.Fatalf("subdomain %q is not a full hostname", c.Subdomain)
	}
}

func TestDeployRejectsUnknownImageAndLowBalance(t *testing.T) {
	store, rt := newFakeStore(), &fakeRuntime{}
	svc := NewService(store, &fakeWallet{balance: 100_000}, rt, testConfig())

	_, err := svc.Deploy(context.Background(), "u1", DeployRequest{Name: "web", Image: "evil/miner", CPULimit: 0.5, MemLimitMB: 256})
	if err == nil {
		t.Fatal("unlisted image accepted")
	}

	poor := NewService(store, &fakeWallet{balance: 100}, rt, testConfig())
	_, err = poor.Deploy(context.Background(), "u1", DeployRequest{Name: "web", Image: "nginx:alpine", CPULimit: 0.5, MemLimitMB: 256})
	if err != ErrInsufficientFunds {
		t.Fatalf("want ErrInsufficientFunds, got %v", err)
	}
}

func TestContainerIsScopedToOwner(t *testing.T) {
	store, rt := newFakeStore(), &fakeRuntime{}
	svc := NewService(store, &fakeWallet{balance: 100_000}, rt, testConfig())
	c, err := svc.Deploy(context.Background(), "u1", DeployRequest{Name: "web", Image: "nginx:alpine", CPULimit: 0.5, MemLimitMB: 256})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Stop(context.Background(), "other-user", c.ID); err != ErrNotFound {
		t.Fatalf("other user could stop container: %v", err)
	}
	if _, err := svc.Stop(context.Background(), "u1", c.ID); err != nil {
		t.Fatal(err)
	}
	if len(rt.stopped) != 1 {
		t.Fatal("docker stop not called")
	}
}
