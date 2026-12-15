package ai

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rakenlabs/backend/internal/wallet"
)

type fakeChatStore struct {
	chats    map[string]Chat
	messages map[string][]Message
}

func newFakeChatStore() *fakeChatStore {
	return &fakeChatStore{chats: map[string]Chat{}, messages: map[string][]Message{}}
}

func (s *fakeChatStore) CreateChat(_ context.Context, c Chat) error {
	s.chats[c.ID] = c
	return nil
}

func (s *fakeChatStore) ListChats(_ context.Context, userID, query string) ([]Chat, error) {
	out := []Chat{}
	for _, c := range s.chats {
		if c.UserID == userID && (query == "" || strings.Contains(c.Title, query)) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeChatStore) GetChat(_ context.Context, userID, id string) (Chat, error) {
	c, ok := s.chats[id]
	if !ok || c.UserID != userID {
		return Chat{}, ErrChatNotFound
	}
	return c, nil
}

func (s *fakeChatStore) Messages(_ context.Context, chatID string) ([]Message, error) {
	return s.messages[chatID], nil
}

func (s *fakeChatStore) AppendMessage(_ context.Context, m Message) error {
	s.messages[m.ChatID] = append(s.messages[m.ChatID], m)
	return nil
}

func (s *fakeChatStore) TouchChat(_ context.Context, id, title string) error {
	c := s.chats[id]
	if title != "" {
		c.Title = title
	}
	c.UpdatedAt = time.Now()
	s.chats[id] = c
	return nil
}

func (s *fakeChatStore) DeleteChat(_ context.Context, userID, id string) error {
	if c, ok := s.chats[id]; !ok || c.UserID != userID {
		return ErrChatNotFound
	}
	delete(s.chats, id)
	return nil
}

type fakeCompleter struct {
	output string
	cost   int64
	err    error
	prompt string
	calls  int
}

func (c *fakeCompleter) Complete(_ context.Context, _, _, prompt string) (Completion, error) {
	c.calls++
	c.prompt = prompt
	if c.err != nil {
		return Completion{}, c.err
	}
	return Completion{RequestID: "r1", Output: c.output, UnitsUsed: 10, Cost: c.cost}, nil
}

func (c *fakeCompleter) Products(context.Context) ([]Product, error) {
	return []Product{{ID: "p1", Name: "Chat", Provider: "model-x", Unit: "per_1k_token", PricePerUnit: 25, IsActive: true}}, nil
}

func TestChatSendPersistsAndTitles(t *testing.T) {
	store := newFakeChatStore()
	ai := &fakeCompleter{output: "halo juga", cost: 5}
	svc := NewChatService(store, ai)

	chat, err := svc.Create(context.Background(), "u1", "", "")
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Send(context.Background(), "u1", chat.ID, "halo")
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if res.Message.Content != "halo juga" || res.Message.Cost != 5 {
		t.Fatalf("unexpected assistant message: %+v", res.Message)
	}
	if res.Chat.Title != "halo" {
		t.Fatalf("title=%q, want halo", res.Chat.Title)
	}
	if len(store.messages[chat.ID]) != 2 {
		t.Fatalf("messages=%d, want 2", len(store.messages[chat.ID]))
	}
	if ai.prompt != "user: halo" {
		t.Fatalf("prompt=%q", ai.prompt)
	}
}

func TestChatSendIncludesHistory(t *testing.T) {
	store := newFakeChatStore()
	ai := &fakeCompleter{output: "jawaban", cost: 1}
	svc := NewChatService(store, ai)
	chat, _ := svc.Create(context.Background(), "u1", "", "")
	if _, err := svc.Send(context.Background(), "u1", chat.ID, "satu"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Send(context.Background(), "u1", chat.ID, "dua"); err != nil {
		t.Fatal(err)
	}
	want := "user: satu\nassistant: jawaban\nuser: dua"
	if ai.prompt != want {
		t.Fatalf("prompt=%q, want %q", ai.prompt, want)
	}
}

func TestChatSendChargesBeforePersisting(t *testing.T) {
	store := newFakeChatStore()
	ai := &fakeCompleter{err: wallet.ErrInsufficientFunds}
	svc := NewChatService(store, ai)
	chat, _ := svc.Create(context.Background(), "u1", "", "")

	if _, err := svc.Send(context.Background(), "u1", chat.ID, "halo"); err != wallet.ErrInsufficientFunds {
		t.Fatalf("want insufficient funds, got %v", err)
	}
	if len(store.messages[chat.ID]) != 0 {
		t.Fatal("messages stored for a failed request")
	}
}

func TestChatIsScopedToOwner(t *testing.T) {
	store := newFakeChatStore()
	svc := NewChatService(store, &fakeCompleter{})
	chat, _ := svc.Create(context.Background(), "u1", "", "")
	if _, _, err := svc.Get(context.Background(), "other", chat.ID); err != ErrChatNotFound {
		t.Fatalf("other user could read chat: %v", err)
	}
}
