package ai

import (
	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

type AdminHandler struct {
	repo *Repo
}

func NewAdminHandler(repo *Repo) *AdminHandler { return &AdminHandler{repo: repo} }

func (h *AdminHandler) ListModels(c *fiber.Ctx) error {
	items, err := h.repo.ListAllProducts(c.Context())
	if err != nil {
		return httpx.Internal(c, "gagal mengambil daftar model")
	}
	return c.JSON(items)
}

func (h *AdminHandler) UpdateModel(c *fiber.Ctx) error {
	var req struct {
		InputPricePerMillion  *int64 `json:"input_price_per_million"`
		OutputPricePerMillion *int64 `json:"output_price_per_million"`
		IsActive              *bool  `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if req.InputPricePerMillion == nil && req.OutputPricePerMillion == nil && req.IsActive == nil {
		return httpx.BadRequest(c, "isi harga atau status model")
	}
	if (req.InputPricePerMillion != nil && *req.InputPricePerMillion < 0) ||
		(req.OutputPricePerMillion != nil && *req.OutputPricePerMillion < 0) {
		return httpx.BadRequest(c, "harga tidak boleh negatif")
	}
	if err := h.repo.UpdateProductPricing(c.Context(), c.Params("id"),
		req.InputPricePerMillion, req.OutputPricePerMillion, req.IsActive); err != nil {
		return httpx.Internal(c, "gagal memperbarui model")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
