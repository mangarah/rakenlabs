package container

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

const selectColumns = `id, user_id, name, image, status, cpu_limit, mem_limit_mb,
	subdomain, hourly_cost, env, port, started_at, stopped_at`

func scanContainer(row pgx.Row) (Container, error) {
	var c Container
	var envRaw []byte
	err := row.Scan(&c.ID, &c.UserID, &c.Name, &c.Image, &c.Status, &c.CPULimit,
		&c.MemLimitMB, &c.Subdomain, &c.HourlyCost, &envRaw, &c.Port, &c.StartedAt, &c.StoppedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Container{}, ErrNotFound
	}
	if err != nil {
		return Container{}, err
	}
	c.Env = map[string]string{}
	if len(envRaw) > 0 {
		_ = json.Unmarshal(envRaw, &c.Env)
	}
	return c, nil
}

func (r *Repo) Create(ctx context.Context, c Container) error {
	env, _ := json.Marshal(c.Env)
	_, err := r.db.Exec(ctx, `
		INSERT INTO containers (id, user_id, name, image, status, cpu_limit, mem_limit_mb, subdomain, hourly_cost, env, port)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, $11)`,
		c.ID, c.UserID, c.Name, c.Image, c.Status, c.CPULimit, c.MemLimitMB, c.Subdomain, c.HourlyCost, string(env), c.Port)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrNameTaken
	}
	return err
}

func (r *Repo) List(ctx context.Context, userID string) ([]Container, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+selectColumns+` FROM containers
		WHERE user_id = $1 ORDER BY COALESCE(started_at, stopped_at) DESC NULLS LAST, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Container, 0)
	for rows.Next() {
		c, err := scanContainer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) Get(ctx context.Context, userID, id string) (Container, error) {
	return scanContainer(r.db.QueryRow(ctx, `
		SELECT `+selectColumns+` FROM containers WHERE user_id = $1 AND id = $2`, userID, id))
}

func (r *Repo) GetByID(ctx context.Context, id string) (Container, error) {
	return scanContainer(r.db.QueryRow(ctx, `
		SELECT `+selectColumns+` FROM containers WHERE id = $1`, id))
}

func (r *Repo) SetStatus(ctx context.Context, userID, id, status string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE containers SET
			status = $3,
			started_at = CASE WHEN $3 = 'running' THEN now() ELSE started_at END,
			stopped_at = CASE WHEN $3 = 'stopped' THEN now() ELSE stopped_at END
		WHERE user_id = $1 AND id = $2`, userID, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) MarkStopped(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE containers SET status = 'stopped', stopped_at = now() WHERE id = $1`, id)
	return err
}

func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM containers WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) ListRunning(ctx context.Context) ([]Container, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+selectColumns+` FROM containers WHERE status = 'running'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Container, 0)
	for rows.Next() {
		c, err := scanContainer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
