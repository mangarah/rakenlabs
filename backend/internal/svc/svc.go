// Package svc stores the user's requests for the catalog services shown in the
// dashboard (VPS, Database, Domain, ...). It records them; it does not provision
// anything or bill the wallet yet.
package svc

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakenlabs/backend/internal/httpx"
	"github.com/rakenlabs/backend/internal/wallet"
)

// Kinds must match RESOURCES in frontend/src/pages/resources.ts.
var Kinds = map[string]bool{
	"vps": true, "vps-nat": true, "database": true, "penyimpanan": true, "domain": true,
	"layanan-api": true, "pembayaran": true, "keamanan": true, "tagihan-cloud": true,
}

const (
	maxFields     = 12
	maxValueRunes = 500
)

var (
	fieldName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	reserved  = map[string]bool{"id": true, "status": true, "created_at": true, "user_id": true}

	ErrValidation = errors.New("validation error")
)

// Resource is one stored request. It is serialized flat: the user's fields next
// to id, status and created_at, which is the shape the frontend expects.
type Resource struct {
	ID        string
	Status    string
	CreatedAt time.Time
	Fields    map[string]string
}

func (r Resource) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(r.Fields)+3)
	for k, v := range r.Fields {
		out[k] = v
	}
	out["id"] = r.ID
	out["status"] = r.Status
	out["created_at"] = r.CreatedAt
	return json.Marshal(out)
}

// parseFields turns the request body into stored fields; values are text only.
func parseFields(raw map[string]any) (map[string]string, error) {
	if len(raw) == 0 || len(raw) > maxFields {
		return nil, ErrValidation
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		s, ok := v.(string)
		if !ok || !fieldName.MatchString(k) || reserved[k] || utf8.RuneCountInString(s) > maxValueRunes {
			return nil, ErrValidation
		}
		out[k] = s
	}
	return out, nil
}

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) List(ctx context.Context, userID, kind string) ([]Resource, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, status, fields, created_at
		FROM service_resources WHERE user_id = $1 AND kind = $2
		ORDER BY created_at DESC LIMIT 200`, userID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Resource, 0)
	for rows.Next() {
		var res Resource
		var raw []byte
		if err := rows.Scan(&res.ID, &res.Status, &raw, &res.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &res.Fields); err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, rows.Err()
}

func (r *Repo) Create(ctx context.Context, userID, kind, id string, fields map[string]string) error {
	raw, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO service_resources (id, user_id, kind, fields)
		VALUES ($1, $2, $3, $4::jsonb)`, id, userID, kind, string(raw))
	return err
}

// Delete reports whether a row owned by userID was removed.
func (r *Repo) Delete(ctx context.Context, userID, kind, id string) (bool, error) {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM service_resources WHERE id = $1 AND user_id = $2 AND kind = $3`, id, userID, kind)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// Debiter takes money from the user's wallet; wallet.Service satisfies it.
type Debiter interface {
	Debit(ctx context.Context, userID string, amount int64, typ, ref string) (int64, error)
}

type Handler struct {
	repo   *Repo
	wallet Debiter
}

func NewHandler(repo *Repo, w Debiter) *Handler { return &Handler{repo: repo, wallet: w} }

func (h *Handler) List(c *fiber.Ctx) error {
	kind := c.Params("kind")
	if !Kinds[kind] {
		return httpx.NotFound(c, "layanan tidak dikenal")
	}
	items, err := h.repo.List(c.Context(), httpx.UserID(c), kind)
	if err != nil {
		return httpx.Internal(c, "gagal mengambil data")
	}
	return c.JSON(items)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	kind := c.Params("kind")
	if !Kinds[kind] {
		return httpx.NotFound(c, "layanan tidak dikenal")
	}
	var body map[string]any
	if err := c.BodyParser(&body); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	fields, err := parseFields(body)
	if err != nil {
		return httpx.BadRequest(c, "isian tidak valid")
	}
	price, err := Price(kind, fields)
	if err != nil {
		return httpx.BadRequest(c, "paket ini belum bisa dipesan: harga belum tersedia")
	}
	userID, id := httpx.UserID(c), uuid.NewString()
	if err := h.repo.Create(c.Context(), userID, kind, id, fields); err != nil {
		return httpx.Internal(c, "gagal menyimpan")
	}
	// Bulan pertama dibayar di muka; perpanjangan bulanan belum otomatis.
	if price > 0 {
		if _, err := h.wallet.Debit(c.Context(), userID, price, "svc_"+kind, id); err != nil {
			_, _ = h.repo.Delete(c.Context(), userID, kind, id)
			if errors.Is(err, wallet.ErrInsufficientFunds) {
				return httpx.Error(c, fiber.StatusPaymentRequired, "saldo tidak cukup. Topup dulu.")
			}
			return httpx.Internal(c, "gagal memotong saldo")
		}
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	kind, id := c.Params("kind"), c.Params("id")
	if _, err := uuid.Parse(id); err != nil || !Kinds[kind] {
		return httpx.NotFound(c, "tidak ditemukan")
	}
	ok, err := h.repo.Delete(c.Context(), httpx.UserID(c), kind, id)
	if err != nil {
		return httpx.Internal(c, "gagal menghapus")
	}
	if !ok {
		return httpx.NotFound(c, "tidak ditemukan")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
