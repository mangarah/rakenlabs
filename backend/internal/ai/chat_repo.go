package ai

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepo struct {
	db *pgxpool.Pool
}

func NewChatRepo(db *pgxpool.Pool) *ChatRepo { return &ChatRepo{db: db} }

func (r *ChatRepo) CreateChat(ctx context.Context, c Chat) error {
	var productID any
	if c.AiProductID != nil {
		productID = *c.AiProductID
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO ai_chats (id, user_id, title, ai_product_id)
		VALUES ($1, $2, $3, $4)`, c.ID, c.UserID, c.Title, productID)
	return err
}

func (r *ChatRepo) ListChats(ctx context.Context, userID, query string) ([]Chat, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, title, COALESCE(ai_product_id::text, ''), created_at, updated_at
		FROM ai_chats
		WHERE user_id = $1 AND ($2 = '' OR title ILIKE '%' || $2 || '%')
		ORDER BY updated_at DESC`, userID, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Chat, 0)
	for rows.Next() {
		var c Chat
		var productID string
		if err := rows.Scan(&c.ID, &c.UserID, &c.Title, &productID, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if productID != "" {
			c.AiProductID = &productID
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ChatRepo) GetChat(ctx context.Context, userID, id string) (Chat, error) {
	var c Chat
	var productID string
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, title, COALESCE(ai_product_id::text, ''), created_at, updated_at
		FROM ai_chats WHERE id = $1 AND user_id = $2`, id, userID,
	).Scan(&c.ID, &c.UserID, &c.Title, &productID, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Chat{}, ErrChatNotFound
	}
	if productID != "" {
		c.AiProductID = &productID
	}
	return c, err
}

func (r *ChatRepo) Messages(ctx context.Context, chatID string) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, chat_id, role, content, units_used, cost, created_at
		FROM ai_messages WHERE chat_id = $1 ORDER BY created_at`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ChatID, &m.Role, &m.Content, &m.UnitsUsed, &m.Cost, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *ChatRepo) AppendMessage(ctx context.Context, m Message) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO ai_messages (id, chat_id, role, content, units_used, cost)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		m.ID, m.ChatID, m.Role, m.Content, m.UnitsUsed, m.Cost)
	return err
}

func (r *ChatRepo) TouchChat(ctx context.Context, id, title string) error {
	if title == "" {
		_, err := r.db.Exec(ctx, `UPDATE ai_chats SET updated_at = now() WHERE id = $1`, id)
		return err
	}
	_, err := r.db.Exec(ctx, `UPDATE ai_chats SET title = $2, updated_at = now() WHERE id = $1`, id, title)
	return err
}

func (r *ChatRepo) DeleteChat(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM ai_chats WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrChatNotFound
	}
	return nil
}
