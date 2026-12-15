package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var ErrChatNotFound = errors.New("chat not found")

type Chat struct {
	ID          string    `json:"id"`
	UserID      string    `json:"-"`
	Title       string    `json:"title"`
	AiProductID *string   `json:"ai_product_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Message struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chat_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	UnitsUsed int64     `json:"units_used"`
	Cost      int64     `json:"cost"`
	CreatedAt time.Time `json:"created_at"`
}

type ChatStore interface {
	CreateChat(ctx context.Context, c Chat) error
	ListChats(ctx context.Context, userID, query string) ([]Chat, error)
	GetChat(ctx context.Context, userID, id string) (Chat, error)
	Messages(ctx context.Context, chatID string) ([]Message, error)
	AppendMessage(ctx context.Context, m Message) error
	TouchChat(ctx context.Context, id, title string) error
	DeleteChat(ctx context.Context, userID, id string) error
}

type Completer interface {
	Complete(ctx context.Context, userID, productID, prompt string) (Completion, error)
	Products(ctx context.Context) ([]Product, error)
}

type ChatService struct {
	store ChatStore
	ai    Completer
}

func NewChatService(store ChatStore, ai Completer) *ChatService {
	return &ChatService{store: store, ai: ai}
}

func (s *ChatService) List(ctx context.Context, userID, query string) ([]Chat, error) {
	return s.store.ListChats(ctx, userID, strings.TrimSpace(query))
}

func (s *ChatService) Create(ctx context.Context, userID, title, productID string) (Chat, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "New chat"
	}
	if utf8.RuneCountInString(title) > 120 {
		return Chat{}, fmt.Errorf("%w: judul maks 120 karakter", ErrValidation)
	}
	now := time.Now()
	c := Chat{ID: uuid.NewString(), UserID: userID, Title: title, CreatedAt: now, UpdatedAt: now}
	if productID != "" {
		c.AiProductID = &productID
	}
	if err := s.store.CreateChat(ctx, c); err != nil {
		return Chat{}, err
	}
	return c, nil
}

func (s *ChatService) Get(ctx context.Context, userID, id string) (Chat, []Message, error) {
	c, err := s.store.GetChat(ctx, userID, id)
	if err != nil {
		return Chat{}, nil, err
	}
	msgs, err := s.store.Messages(ctx, id)
	if err != nil {
		return Chat{}, nil, err
	}
	return c, msgs, nil
}

func (s *ChatService) Delete(ctx context.Context, userID, id string) error {
	return s.store.DeleteChat(ctx, userID, id)
}

type SendResult struct {
	Chat    Chat    `json:"chat"`
	Message Message `json:"message"`
}

func (s *ChatService) Send(ctx context.Context, userID, chatID, prompt string) (SendResult, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > maxPromptRunes {
		return SendResult{}, fmt.Errorf("%w: prompt wajib diisi (maks %d karakter)", ErrValidation, maxPromptRunes)
	}
	chat, err := s.store.GetChat(ctx, userID, chatID)
	if err != nil {
		return SendResult{}, err
	}
	history, err := s.store.Messages(ctx, chatID)
	if err != nil {
		return SendResult{}, err
	}

	productID := ""
	if chat.AiProductID != nil {
		productID = *chat.AiProductID
	}
	if productID == "" {
		products, err := s.ai.Products(ctx)
		if err != nil {
			return SendResult{}, err
		}
		if len(products) == 0 {
			return SendResult{}, ErrProductNotFound
		}
		productID = products[0].ID
	}

	completion, err := s.ai.Complete(ctx, userID, productID, buildPrompt(history, prompt))
	if err != nil {
		return SendResult{}, err
	}

	now := time.Now()
	userMsg := Message{ID: uuid.NewString(), ChatID: chatID, Role: "user", Content: prompt, CreatedAt: now}
	assistantMsg := Message{
		ID: uuid.NewString(), ChatID: chatID, Role: "assistant", Content: completion.Output,
		UnitsUsed: completion.UnitsUsed, Cost: completion.Cost, CreatedAt: now.Add(time.Millisecond),
	}
	if err := s.store.AppendMessage(ctx, userMsg); err != nil {
		return SendResult{}, err
	}
	if err := s.store.AppendMessage(ctx, assistantMsg); err != nil {
		return SendResult{}, err
	}

	newTitle := ""
	if chat.Title == "" || chat.Title == "New chat" {
		newTitle = truncateTitle(prompt)
	}
	if err := s.store.TouchChat(ctx, chatID, newTitle); err != nil {
		return SendResult{}, err
	}
	if newTitle != "" {
		chat.Title = newTitle
	}
	chat.UpdatedAt = time.Now()
	return SendResult{Chat: chat, Message: assistantMsg}, nil
}

func buildPrompt(history []Message, prompt string) string {
	start := 0
	if len(history) > 20 {
		start = len(history) - 20
	}
	var b strings.Builder
	for _, m := range history[start:] {
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	b.WriteString("user: ")
	b.WriteString(prompt)
	return b.String()
}

func truncateTitle(prompt string) string {
	r := []rune(prompt)
	if len(r) > 60 {
		return string(r[:60])
	}
	return prompt
}
