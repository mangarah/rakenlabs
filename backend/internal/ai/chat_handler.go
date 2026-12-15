package ai

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
	"github.com/rakenlabs/backend/internal/wallet"
)

type ChatHandler struct {
	svc *ChatService
}

func NewChatHandler(svc *ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

func (h *ChatHandler) List(c *fiber.Ctx) error {
	items, err := h.svc.List(c.Context(), httpx.UserID(c), c.Query("q"))
	if err != nil {
		return httpx.Internal(c, "gagal mengambil daftar chat")
	}
	return c.JSON(items)
}

func (h *ChatHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Title       string `json:"title"`
		AiProductID string `json:"ai_product_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	chat, err := h.svc.Create(c.Context(), httpx.UserID(c), req.Title, req.AiProductID)
	if errors.Is(err, ErrValidation) {
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	}
	if err != nil {
		return httpx.Internal(c, "gagal membuat chat")
	}
	return c.Status(fiber.StatusCreated).JSON(chat)
}

func (h *ChatHandler) Get(c *fiber.Ctx) error {
	chat, messages, err := h.svc.Get(c.Context(), httpx.UserID(c), c.Params("id"))
	if errors.Is(err, ErrChatNotFound) {
		return httpx.NotFound(c, "chat tidak ditemukan")
	}
	if err != nil {
		return httpx.Internal(c, "gagal mengambil chat")
	}
	return c.JSON(fiber.Map{"chat": chat, "messages": messages})
}

func (h *ChatHandler) Delete(c *fiber.Ctx) error {
	err := h.svc.Delete(c.Context(), httpx.UserID(c), c.Params("id"))
	if errors.Is(err, ErrChatNotFound) {
		return httpx.NotFound(c, "chat tidak ditemukan")
	}
	if err != nil {
		return httpx.Internal(c, "gagal menghapus chat")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *ChatHandler) Send(c *fiber.Ctx) error {
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	res, err := h.svc.Send(c.Context(), httpx.UserID(c), c.Params("id"), req.Prompt)
	if err != nil {
		return chatError(c, err)
	}
	return c.JSON(res)
}

func chatError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrValidation):
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrChatNotFound), errors.Is(err, ErrProductNotFound):
		return httpx.NotFound(c, "chat atau produk AI tidak ditemukan")
	case errors.Is(err, wallet.ErrInsufficientFunds):
		return httpx.Error(c, fiber.StatusPaymentRequired, "saldo tidak cukup. Topup dulu.")
	case errors.Is(err, ErrUpstreamNotReady):
		return httpx.Error(c, fiber.StatusServiceUnavailable, "model AI belum dikonfigurasi")
	case errors.Is(err, ErrUpstream):
		return httpx.Error(c, fiber.StatusBadGateway, "model AI gagal memproses permintaan")
	default:
		return httpx.Internal(c, "gagal memproses pesan")
	}
}
