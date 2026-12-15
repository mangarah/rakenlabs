package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/rakenlabs/backend/internal/httpx"
	"github.com/rakenlabs/backend/internal/wallet"
)

// OpenAIHandler exposes a minimal OpenAI-compatible surface (/v1/models and
// /v1/chat/completions) so users can point the OpenAI SDK at Rakenlabas.
type OpenAIHandler struct {
	svc       *Service
	rateLimit int
}

func NewOpenAIHandler(svc *Service, rateLimitPerMin int) *OpenAIHandler {
	return &OpenAIHandler{svc: svc, rateLimit: rateLimitPerMin}
}

func (h *OpenAIHandler) Me(c *fiber.Ctx) error {
	userID := httpx.UserID(c)
	keyID := httpx.APIKeyID(c)
	budget := httpx.APIKeyBudget(c)
	balance, err := h.svc.Balance(c.Context(), userID)
	if err != nil {
		return openAIError(c, fiber.StatusInternalServerError, "server_error", "Failed to read balance")
	}
	spent, err := h.svc.KeySpent(c.Context(), keyID)
	if err != nil {
		return openAIError(c, fiber.StatusInternalServerError, "server_error", "Failed to read usage")
	}
	remaining := balance
	if budget > 0 {
		remaining = budget - spent
		if remaining < 0 {
			remaining = 0
		}
		if balance < remaining {
			remaining = balance
		}
	}
	return c.JSON(fiber.Map{
		"user_id":            userID,
		"balance":            balance,
		"budget":             budget,
		"spent":              spent,
		"remaining":          remaining,
		"rate_limit_per_min": h.rateLimit,
	})
}

func (h *OpenAIHandler) Models(c *fiber.Ctx) error {
	products, err := h.svc.Products(c.Context())
	if err != nil {
		return openAIError(c, fiber.StatusInternalServerError, "server_error", "Failed to list models")
	}
	data := make([]fiber.Map, 0, len(products))
	for _, p := range products {
		data = append(data, fiber.Map{
			"id":       p.Provider,
			"object":   "model",
			"created":  0,
			"owned_by": "rakenlabas",
		})
	}
	return c.JSON(fiber.Map{"object": "list", "data": data})
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (h *OpenAIHandler) ChatCompletions(c *fiber.Ctx) error {
	var req struct {
		Model     string          `json:"model"`
		Messages  []openAIMessage `json:"messages"`
		MaxTokens int             `json:"max_tokens"`
		Stream    bool            `json:"stream"`
	}
	if err := c.BodyParser(&req); err != nil {
		return openAIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid JSON body")
	}
	if strings.TrimSpace(req.Model) == "" || len(req.Messages) == 0 {
		return openAIError(c, fiber.StatusBadRequest, "invalid_request", "model and messages are required")
	}
	product, err := h.svc.ProductByProvider(c.Context(), req.Model)
	if err != nil {
		return openAIError(c, fiber.StatusNotFound, "model_not_found", fmt.Sprintf("Model %q is not available", req.Model))
	}
	keyID := httpx.APIKeyID(c)
	if budget := httpx.APIKeyBudget(c); budget > 0 {
		spent, err := h.svc.KeySpent(c.Context(), keyID)
		if err != nil {
			return openAIError(c, fiber.StatusInternalServerError, "server_error", "Failed to read usage")
		}
		if spent >= budget {
			return openAIError(c, fiber.StatusTooManyRequests, "budget_exceeded", "API key budget exhausted")
		}
	}
	prompt := flattenMessages(req.Messages)
	if req.Stream {
		return h.stream(c, product, prompt, keyID)
	}
	res, err := h.svc.CompleteWithKey(c.Context(), httpx.UserID(c), product.ID, prompt, keyID)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrInsufficientFunds):
			return openAIError(c, fiber.StatusPaymentRequired, "insufficient_quota", "Insufficient balance")
		case errors.Is(err, ErrValidation):
			return openAIError(c, fiber.StatusBadRequest, "invalid_request", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
		case errors.Is(err, ErrUpstreamNotReady):
			return openAIError(c, fiber.StatusServiceUnavailable, "model_unavailable", "AI upstream is not configured")
		default:
			return openAIError(c, fiber.StatusBadGateway, "upstream_error", "The model failed to process the request")
		}
	}
	return c.JSON(fiber.Map{
		"id":      "chatcmpl-" + uuid.NewString()[:24],
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   req.Model,
		"choices": []fiber.Map{{
			"index":         0,
			"message":       fiber.Map{"role": "assistant", "content": res.Output},
			"finish_reason": "stop",
		}},
		"usage": fiber.Map{
			"prompt_tokens":     res.UnitsUsed,
			"completion_tokens": 0,
			"total_tokens":      res.UnitsUsed,
		},
	})
}

func (h *OpenAIHandler) stream(c *fiber.Ctx, product Product, prompt, keyID string) error {
	userID := httpx.UserID(c)
	if err := h.svc.Precheck(c.Context(), userID); err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			return openAIError(c, fiber.StatusPaymentRequired, "insufficient_quota", "Insufficient balance")
		}
		return openAIError(c, fiber.StatusInternalServerError, "server_error", "Failed to read balance")
	}
	reader, err := h.svc.OpenStream(c.Context(), product.ID, prompt)
	if err != nil {
		return streamOpenError(c, err)
	}
	defer reader.Close()

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("X-Accel-Buffering", "no")
	c.Status(fiber.StatusOK)

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 64*1024), 1<<20)
		var content strings.Builder
		var inputTokens, outputTokens int64
		for scanner.Scan() {
			line := scanner.Bytes()
			if bytes.HasPrefix(line, []byte("data: ")) {
				payload := line[6:]
				if string(payload) != "[DONE]" {
					var chunk struct {
						Choices []struct {
							Delta struct {
								Content string `json:"content"`
							} `json:"delta"`
						} `json:"choices"`
						Usage *struct {
							PromptTokens     int64 `json:"prompt_tokens"`
							CompletionTokens int64 `json:"completion_tokens"`
						} `json:"usage"`
					}
					if json.Unmarshal(payload, &chunk) == nil {
						for _, ch := range chunk.Choices {
							content.WriteString(ch.Delta.Content)
						}
						if chunk.Usage != nil {
							inputTokens = chunk.Usage.PromptTokens
							outputTokens = chunk.Usage.CompletionTokens
						}
					}
				}
			}
			_, _ = w.Write(line)
			_ = w.WriteByte('\n')
			_ = w.Flush()
		}
		if inputTokens <= 0 && outputTokens <= 0 {
			inputTokens = estimateTokens(prompt)
			outputTokens = estimateTokens(content.String())
		} else if inputTokens <= 0 {
			inputTokens = estimateTokens(prompt)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = h.svc.RecordUsage(ctx, userID, product.ID, keyID, inputTokens, outputTokens)
	})
	return nil
}

func streamOpenError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrValidation):
		return openAIError(c, fiber.StatusBadRequest, "invalid_request", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrProductNotFound):
		return openAIError(c, fiber.StatusNotFound, "model_not_found", "Model is not available")
	case errors.Is(err, ErrUpstreamNotReady):
		return openAIError(c, fiber.StatusServiceUnavailable, "model_unavailable", "AI upstream is not configured")
	default:
		return openAIError(c, fiber.StatusBadGateway, "upstream_error", "The model failed to process the request")
	}
}

func openAIError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"error": fiber.Map{"message": message, "type": "invalid_request_error", "code": code},
	})
}

func flattenMessages(messages []openAIMessage) string {
	start := 0
	if len(messages) > 20 {
		start = len(messages) - 20
	}
	var b strings.Builder
	for _, m := range messages[start:] {
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	out := b.String()
	// The completion endpoint enforces a 4000-rune prompt cap.
	if utf8.RuneCountInString(out) > 4000 {
		r := []rune(out)
		out = string(r[len(r)-4000:])
	}
	return out
}
