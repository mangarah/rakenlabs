package ai

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
	"github.com/rakenlabs/backend/internal/wallet"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Products(c *fiber.Ctx) error {
	items, err := h.svc.Products(c.Context())
	if err != nil {
		return httpx.Internal(c, "gagal mengambil produk AI")
	}
	return c.JSON(items)
}

func (h *Handler) Complete(c *fiber.Ctx) error {
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	res, err := h.svc.Complete(c.Context(), httpx.UserID(c), c.Params("product_id"), req.Prompt)
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
		case errors.Is(err, ErrUnsupportedUnit):
			return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrUnsupportedUnit.Error()+": "))
		case errors.Is(err, ErrProductNotFound):
			return httpx.NotFound(c, "produk AI tidak ditemukan")
		case errors.Is(err, wallet.ErrInsufficientFunds):
			return httpx.Error(c, fiber.StatusPaymentRequired, "saldo tidak cukup. Topup dulu.")
		case errors.Is(err, ErrUpstreamNotReady):
			return httpx.Error(c, fiber.StatusServiceUnavailable, "model AI belum dikonfigurasi")
		case errors.Is(err, ErrUpstream):
			return httpx.Error(c, fiber.StatusBadGateway, "model AI gagal memproses permintaan")
		default:
			return httpx.Internal(c, "gagal memproses permintaan AI")
		}
	}
	return c.JSON(res)
}

func (h *Handler) Usage(c *fiber.Ctx) error {
	items, err := h.svc.Usage(c.Context(), httpx.UserID(c))
	if err != nil {
		return httpx.Internal(c, "gagal mengambil riwayat pemakaian AI")
	}
	return c.JSON(items)
}

// UsageSummary groups usage by day/model/key for the Usage tab.
func (h *Handler) UsageSummary(c *fiber.Ctx) error {
	groupBy := c.Query("group_by", "day")
	if groupBy != "day" && groupBy != "model" && groupBy != "key" {
		return httpx.BadRequest(c, "group_by harus day, model, atau key")
	}
	from, to := c.Query("from"), c.Query("to")
	for _, d := range []string{from, to} {
		if d == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return httpx.BadRequest(c, "format tanggal harus YYYY-MM-DD")
		}
	}
	items, err := h.svc.Summary(c.Context(), httpx.UserID(c), groupBy, from, to)
	if err != nil {
		return httpx.Internal(c, "gagal mengambil ringkasan pemakaian")
	}
	var totalCost, totalUnits int64
	for _, it := range items {
		totalCost += it.Cost
		totalUnits += it.UnitsUsed
	}
	return c.JSON(fiber.Map{
		"group_by":    groupBy,
		"from":        from,
		"to":          to,
		"total_cost":  totalCost,
		"total_units": totalUnits,
		"items":       items,
	})
}
