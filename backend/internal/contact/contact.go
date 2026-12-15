package contact

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rakenlabs/backend/internal/httpx"
)

type Message struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	UserID    *string   `json:"user_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) Create(ctx context.Context, m Message) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO contact_messages (id, name, email, message, user_id)
		VALUES ($1, $2, $3, $4, $5)`, m.ID, m.Name, m.Email, m.Message, m.UserID)
	return err
}

func (r *Repo) List(ctx context.Context) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, email, message, user_id, created_at
		FROM contact_messages ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Message, &m.UserID, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

// Create accepts a contact message from the public contact page.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return httpx.BadRequest(c, "email tidak valid")
	}
	msg := strings.TrimSpace(req.Message)
	if n := utf8.RuneCountInString(msg); n < 10 || n > 2000 {
		return httpx.BadRequest(c, "pesan harus 10-2000 karakter")
	}
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) > 100 {
		return httpx.BadRequest(c, "nama maks 100 karakter")
	}
	rec := Message{ID: uuid.NewString(), Name: name, Email: email, Message: msg}
	if uid := httpx.UserID(c); uid != "" {
		rec.UserID = &uid
	}
	if err := h.repo.Create(c.Context(), rec); err != nil {
		return httpx.Internal(c, "gagal mengirim pesan")
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": rec.ID, "status": "terkirim"})
}

func (h *Handler) List(c *fiber.Ctx) error {
	items, err := h.repo.List(c.Context())
	if err != nil {
		return httpx.Internal(c, "gagal mengambil pesan kontak")
	}
	return c.JSON(items)
}
