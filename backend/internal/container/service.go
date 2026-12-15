package container

import (
	"context"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

var (
	namePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,30}$`)
	envKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type Service struct {
	store  Store
	wallet Wallet
	rt     Runtime
	cfg    ServiceConfig
}

func NewService(store Store, wallet Wallet, rt Runtime, cfg ServiceConfig) *Service {
	return &Service{store: store, wallet: wallet, rt: rt, cfg: cfg}
}

func (s *Service) Deploy(ctx context.Context, userID string, req DeployRequest) (Container, error) {
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if !namePattern.MatchString(name) {
		return Container{}, fmt.Errorf("%w: nama 2-31 karakter, huruf kecil/angka/strip", ErrValidation)
	}
	image := strings.TrimSpace(req.Image)
	if !s.imageAllowed(image) {
		return Container{}, fmt.Errorf("%w: image tidak diizinkan", ErrValidation)
	}
	if req.CPULimit < 0.1 || req.CPULimit > 4 {
		return Container{}, fmt.Errorf("%w: cpu_limit harus 0.1-4", ErrValidation)
	}
	if req.MemLimitMB < 64 || req.MemLimitMB > 4096 {
		return Container{}, fmt.Errorf("%w: mem_limit_mb harus 64-4096", ErrValidation)
	}
	if req.Port == 0 {
		req.Port = s.cfg.AppPort
	}
	if req.Port < 1 || req.Port > 65535 {
		return Container{}, fmt.Errorf("%w: port harus 1-65535", ErrValidation)
	}
	if err := validateEnv(req.Env); err != nil {
		return Container{}, err
	}
	if s.rt == nil {
		return Container{}, ErrRuntime
	}

	cost := s.hourlyCost(req.CPULimit, req.MemLimitMB)
	balance, err := s.wallet.Balance(ctx, userID)
	if err != nil {
		return Container{}, err
	}
	if balance < cost*s.cfg.MinBalanceHours {
		return Container{}, ErrInsufficientFunds
	}

	id := uuid.NewString()
	c := Container{
		ID:         id,
		UserID:     userID,
		Name:       name,
		Image:      image,
		Status:     "stopped",
		CPULimit:   req.CPULimit,
		MemLimitMB: req.MemLimitMB,
		Subdomain:  name + "-" + id[:8] + "." + s.cfg.Domain,
		HourlyCost: cost,
		Env:        req.Env,
		Port:       req.Port,
	}
	if err := s.store.Create(ctx, c); err != nil {
		return Container{}, err
	}

	if err := s.rt.Pull(ctx, image); err != nil {
		_ = s.store.SetStatus(ctx, userID, id, "error")
		return Container{}, fmt.Errorf("%w: pull image: %v", ErrRuntime, err)
	}
	spec := Spec{
		Name:       dockerName(id),
		Image:      image,
		Subdomain:  c.Subdomain,
		CPULimit:   req.CPULimit,
		MemLimitMB: req.MemLimitMB,
		PidsLimit:  256,
		Network:    s.cfg.Network,
		Env:        envList(req.Env),
		Port:       c.Port,
		Labels:     s.labels(c),
	}
	if err := s.rt.Create(ctx, spec); err != nil {
		_ = s.store.SetStatus(ctx, userID, id, "error")
		return Container{}, fmt.Errorf("%w: create: %v", ErrRuntime, err)
	}
	if err := s.rt.Start(ctx, spec.Name); err != nil {
		_ = s.rt.Remove(ctx, spec.Name)
		_ = s.store.SetStatus(ctx, userID, id, "error")
		return Container{}, fmt.Errorf("%w: start: %v", ErrRuntime, err)
	}
	if err := s.store.SetStatus(ctx, userID, id, "running"); err != nil {
		return Container{}, err
	}
	return s.store.Get(ctx, userID, id)
}

func (s *Service) List(ctx context.Context, userID string) ([]Container, error) {
	items, err := s.store.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Status == "running" {
			s.syncStatus(ctx, &items[i])
		}
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, userID, id string) (Container, error) {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Container{}, err
	}
	if c.Status == "running" {
		s.syncStatus(ctx, &c)
	}
	return c, nil
}

func (s *Service) Stop(ctx context.Context, userID, id string) (Container, error) {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Container{}, err
	}
	if s.rt == nil {
		return Container{}, ErrRuntime
	}
	if c.Status == "running" {
		if err := s.rt.Stop(ctx, dockerName(c.ID)); err != nil {
			return Container{}, fmt.Errorf("%w: %v", ErrRuntime, err)
		}
		if err := s.store.SetStatus(ctx, userID, id, "stopped"); err != nil {
			return Container{}, err
		}
	}
	return s.store.Get(ctx, userID, id)
}

func (s *Service) Start(ctx context.Context, userID, id string) (Container, error) {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Container{}, err
	}
	if s.rt == nil {
		return Container{}, ErrRuntime
	}
	balance, err := s.wallet.Balance(ctx, userID)
	if err != nil {
		return Container{}, err
	}
	if balance < c.HourlyCost*s.cfg.MinBalanceHours {
		return Container{}, ErrInsufficientFunds
	}
	if err := s.rt.Start(ctx, dockerName(c.ID)); err != nil {
		return Container{}, fmt.Errorf("%w: %v", ErrRuntime, err)
	}
	if err := s.store.SetStatus(ctx, userID, id, "running"); err != nil {
		return Container{}, err
	}
	return s.store.Get(ctx, userID, id)
}

func (s *Service) Restart(ctx context.Context, userID, id string) (Container, error) {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Container{}, err
	}
	if s.rt == nil {
		return Container{}, ErrRuntime
	}
	balance, err := s.wallet.Balance(ctx, userID)
	if err != nil {
		return Container{}, err
	}
	if balance < c.HourlyCost*s.cfg.MinBalanceHours {
		return Container{}, ErrInsufficientFunds
	}
	if err := s.rt.Restart(ctx, dockerName(c.ID)); err != nil {
		return Container{}, fmt.Errorf("%w: %v", ErrRuntime, err)
	}
	if err := s.store.SetStatus(ctx, userID, id, "running"); err != nil {
		return Container{}, err
	}
	return s.store.Get(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return err
	}
	if s.rt != nil {
		_ = s.rt.Remove(ctx, dockerName(c.ID)) // already gone is fine
	}
	return s.store.Delete(ctx, userID, id)
}

func (s *Service) Logs(ctx context.Context, userID, id string) (io.ReadCloser, error) {
	c, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if s.rt == nil {
		return nil, ErrRuntime
	}
	return s.rt.Logs(ctx, dockerName(c.ID), true)
}

// ListRunning feeds the billing worker.
func (s *Service) ListRunning(ctx context.Context) ([]Container, error) {
	return s.store.ListRunning(ctx)
}

// StopBySystem is used by the billing worker when the balance runs out.
func (s *Service) StopBySystem(ctx context.Context, c Container) error {
	if s.rt == nil {
		return ErrRuntime
	}
	stopErr := s.rt.Stop(ctx, dockerName(c.ID))
	if err := s.store.MarkStopped(ctx, c.ID); err != nil {
		return err
	}
	return stopErr
}

func validateEnv(env map[string]string) error {
	if len(env) > 32 {
		return fmt.Errorf("%w: maksimal 32 env", ErrValidation)
	}
	for k, v := range env {
		if !envKeyPattern.MatchString(k) {
			return fmt.Errorf("%w: nama env %q tidak valid", ErrValidation, k)
		}
		if len(v) > 4096 {
			return fmt.Errorf("%w: nilai env %s terlalu panjang", ErrValidation, k)
		}
	}
	return nil
}

func envList(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+env[k])
	}
	return out
}

func (s *Service) hourlyCost(cpu float64, memMB int) int64 {
	cost := int64(math.Ceil(cpu*float64(s.cfg.CPURatePerHour))) + int64(memMB)*s.cfg.MemRatePerMBHour
	if cost < 1 {
		cost = 1
	}
	return cost
}

func (s *Service) imageAllowed(image string) bool {
	for _, allowed := range s.cfg.AllowedImages {
		if image == allowed {
			return true
		}
	}
	return false
}

func (s *Service) labels(c Container) map[string]string {
	router := c.ID // UUID: valid Traefik router name (no dots)
	entrypoint := s.cfg.Entrypoint
	if entrypoint == "" {
		entrypoint = "web"
	}
	labels := map[string]string{
		"rakenlab.container_id":                                         c.ID,
		"rakenlab.user_id":                                              c.UserID,
		"traefik.enable":                                                "true",
		"traefik.http.routers." + router + ".rule":                      fmt.Sprintf("Host(`%s`)", c.Subdomain),
		"traefik.http.routers." + router + ".entrypoints":               entrypoint,
		"traefik.http.services." + router + ".loadbalancer.server.port": strconv.Itoa(c.Port),
	}
	if s.cfg.CertResolver != "" {
		labels["traefik.http.routers."+router+".tls.certresolver"] = s.cfg.CertResolver
	}
	return labels
}

func (s *Service) syncStatus(ctx context.Context, c *Container) {
	if s.rt == nil {
		return
	}
	running, err := s.rt.Inspect(ctx, dockerName(c.ID))
	if err != nil || running {
		return
	}
	if s.store.SetStatus(ctx, c.UserID, c.ID, "stopped") == nil {
		c.Status = "stopped"
	}
}

func dockerName(id string) string { return "rakenlab-" + id }
