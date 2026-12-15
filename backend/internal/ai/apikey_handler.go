package ai

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

type APIKeyHandler struct {
	svc *APIKeyService
}

func NewAPIKeyHandler(svc *APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{svc: svc}
}

func (h *APIKeyHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Name   string `json:"name"`
		Budget int64  `json:"budget"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	key, rec, err := h.svc.Create(c.Context(), httpx.UserID(c), req.Name, req.Budget)
	if errors.Is(err, ErrAPIKeyName) {
		return httpx.BadRequest(c, "nama API key wajib diisi (maks 80 karakter) dan budget tidak negatif")
	}
	if err != nil {
		return httpx.Internal(c, "gagal membuat API key")
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":         rec.ID,
		"name":       rec.Name,
		"prefix":     rec.Prefix,
		"budget":     rec.Budget,
		"key":        key,
		"created_at": rec.CreatedAt,
	})
}

func (h *APIKeyHandler) List(c *fiber.Ctx) error {
	items, err := h.svc.List(c.Context(), httpx.UserID(c))
	if err != nil {
		return httpx.Internal(c, "gagal mengambil API key")
	}
	return c.JSON(items)
}

func (h *APIKeyHandler) Update(c *fiber.Ctx) error {
	var req struct {
		Name   *string `json:"name"`
		Budget *int64  `json:"budget"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if req.Name == nil && req.Budget == nil {
		return httpx.BadRequest(c, "isi name atau budget")
	}
	if err := h.svc.Update(c.Context(), httpx.UserID(c), c.Params("id"), req.Name, req.Budget); err != nil {
		if errors.Is(err, ErrAPIKeyName) {
			return httpx.BadRequest(c, "nama tidak valid atau budget negatif")
		}
		return httpx.Internal(c, "gagal memperbarui API key")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *APIKeyHandler) Revoke(c *fiber.Ctx) error {
	if err := h.svc.Revoke(c.Context(), httpx.UserID(c), c.Params("id")); err != nil {
		return httpx.Internal(c, "gagal mencabut API key")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
