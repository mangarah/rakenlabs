package container

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrNotFound          = errors.New("container not found")
	ErrNameTaken         = errors.New("container name already used")
	ErrInsufficientFunds = errors.New("insufficient balance")
	ErrValidation        = errors.New("validation error")
	ErrRuntime           = errors.New("container runtime error")
)

type Container struct {
	ID         string            `json:"id"`
	UserID     string            `json:"-"`
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	Status     string            `json:"status"`
	CPULimit   float64           `json:"cpu_limit"`
	MemLimitMB int               `json:"mem_limit_mb"`
	Subdomain  string            `json:"subdomain"`
	HourlyCost int64             `json:"hourly_cost"`
	Env        map[string]string `json:"env"`
	Port       int               `json:"port"`
	StartedAt  *time.Time        `json:"started_at"`
	StoppedAt  *time.Time        `json:"stopped_at"`
}

type DeployRequest struct {
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	CPULimit   float64           `json:"cpu_limit"`
	MemLimitMB int               `json:"mem_limit_mb"`
	Env        map[string]string `json:"env"`
	Port       int               `json:"port"`
}

// Spec is the runtime independent description of a container to create.
type Spec struct {
	Name       string
	Image      string
	Subdomain  string
	CPULimit   float64
	MemLimitMB int
	PidsLimit  int
	Network    string
	Env        []string
	Port       int
	Labels     map[string]string
}

type Runtime interface {
	Pull(ctx context.Context, image string) error
	Create(ctx context.Context, spec Spec) error
	Start(ctx context.Context, name string) error
	Stop(ctx context.Context, name string) error
	Restart(ctx context.Context, name string) error
	Remove(ctx context.Context, name string) error
	Inspect(ctx context.Context, name string) (running bool, err error)
	Logs(ctx context.Context, name string, follow bool) (io.ReadCloser, error)
}

type Store interface {
	Create(ctx context.Context, c Container) error
	List(ctx context.Context, userID string) ([]Container, error)
	Get(ctx context.Context, userID, id string) (Container, error)
	GetByID(ctx context.Context, id string) (Container, error)
	SetStatus(ctx context.Context, userID, id, status string) error
	MarkStopped(ctx context.Context, id string) error
	Delete(ctx context.Context, userID, id string) error
	ListRunning(ctx context.Context) ([]Container, error)
}

type Wallet interface {
	Balance(ctx context.Context, userID string) (int64, error)
	Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error)
}

type ServiceConfig struct {
	Domain           string
	AppPort          int
	Network          string
	Entrypoint       string
	CertResolver     string
	AllowedImages    []string
	CPURatePerHour   int64
	MemRatePerMBHour int64
	MinBalanceHours  int64
}
