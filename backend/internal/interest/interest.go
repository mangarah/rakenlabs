package interest

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakenlabs/backend/internal/httpx"
)

var allowedMenus = map[string]bool{
	"belajar": true, "layanan-api": true, "pembayaran-terkelola": true,
	"penasihat-keamanan": true, "vps": true, "domain": true,
}

type Request struct {
	ID        string    `json:"id"`
	Menu      string    `json:"menu"`
	Email     string    `json:"email"`
	Note      string    `json:"note"`
	UserID    *string   `json:"user_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) Create(req Request) error {
	_, err := r.db.Exec(context.Background(), `
		INSERT INTO interest_requests (id, menu, email, note, user_id)
		VALUES ($1, $2, $3, $4, $5)`, req.ID, req.Menu, req.Email, req.Note, req.UserID)
	return err
}

func (r *Repo) List(menu string) ([]Request, error) {
	rows, err := r.db.Query(context.Background(), `
		SELECT id, menu, email, note, user_id, created_at
		FROM interest_requests
		WHERE ($1 = '' OR menu = $1)
		ORDER BY created_at DESC LIMIT 200`, menu)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Request, 0)
	for rows.Next() {
		var it Request
		if err := rows.Scan(&it.ID, &it.Menu, &it.Email, &it.Note, &it.UserID, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

// Create accepts a waitlist entry for a coming-soon menu. Public endpoint.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req struct {
		Menu  string `json:"menu"`
		Email string `json:"email"`
		Note  string `json:"note"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	menu := strings.ToLower(strings.TrimSpace(req.Menu))
	if !allowedMenus[menu] {
		return httpx.BadRequest(c, "menu tidak dikenal")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return httpx.BadRequest(c, "email tidak valid")
	}
	if len(req.Note) > 1000 {
		return httpx.BadRequest(c, "catatan maks 1000 karakter")
	}
	rec := Request{ID: uuid.NewString(), Menu: menu, Email: email, Note: strings.TrimSpace(req.Note)}
	if uid := httpx.UserID(c); uid != "" {
		rec.UserID = &uid
	}
	if err := h.repo.Create(rec); err != nil {
		return httpx.Internal(c, "gagal menyimpan formulir minat")
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": rec.ID, "status": "tercatat"})
}

func (h *Handler) List(c *fiber.Ctx) error {
	items, err := h.repo.List(strings.ToLower(strings.TrimSpace(c.Query("menu"))))
	if err != nil {
		return httpx.Internal(c, "gagal mengambil daftar minat")
	}
	return c.JSON(items)
}
