package wallet

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
	"github.com/rakenlabs/backend/internal/payment"
)

type Handler struct {
	svc       *Service
	providers map[string]payment.Provider
}

func NewHandler(svc *Service, providers map[string]payment.Provider) *Handler {
	return &Handler{svc: svc, providers: providers}
}

func (h *Handler) Get(c *fiber.Ctx) error {
	w, err := h.svc.Get(c.Context(), httpx.UserID(c))
	if errors.Is(err, ErrWalletNotFound) {
		return httpx.NotFound(c, "wallet tidak ditemukan")
	}
	if err != nil {
		return httpx.Internal(c, "gagal mengambil wallet")
	}
	return c.JSON(fiber.Map{"balance": w.Balance, "currency": w.Currency})
}

func (h *Handler) Topup(c *fiber.Ctx) error {
	var req struct {
		Amount int64 `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	res, err := h.svc.Topup(c.Context(), httpx.UserID(c), req.Amount)
	if errors.Is(err, ErrValidation) {
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	}
	if errors.Is(err, payment.ErrNotConfigured) {
		return httpx.Error(c, fiber.StatusServiceUnavailable, "payment gateway belum dikonfigurasi")
	}
	if err != nil {
		return httpx.Error(c, fiber.StatusBadGateway, "gagal membuat transaksi pembayaran")
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"payment_id":   res.PaymentID,
		"redirect_url": res.RedirectURL,
	})
}

func (h *Handler) Ledger(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	page, err := h.svc.Ledger(c.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		return httpx.Internal(c, "gagal mengambil ledger")
	}
	return c.JSON(page.Items)
}

func (h *Handler) Webhook(c *fiber.Ctx) error {
	name := strings.ToLower(c.Params("provider"))
	provider, ok := h.providers[name]
	if !ok {
		return httpx.NotFound(c, "provider tidak dikenal")
	}
	body := append([]byte(nil), c.Body()...)
	headers := map[string]string{
		"x-callback-token": c.Get("X-Callback-Token"),
		"x-mock-signature": c.Get("X-Mock-Signature"),
	}
	event, err := provider.ParseWebhook(headers, body)
	if err != nil {
		return httpx.Unauthorized(c, "signature webhook tidak valid")
	}
	applied, err := h.svc.ProcessWebhook(c.Context(), name, event)
	switch {
	case errors.Is(err, ErrPaymentNotFound):
		return httpx.NotFound(c, "payment tidak ditemukan")
	case errors.Is(err, ErrAmountMismatch):
		return httpx.BadRequest(c, "nominal webhook tidak sesuai")
	case err != nil:
		return httpx.Internal(c, "gagal memproses webhook")
	}
	if !applied {
		return c.JSON(fiber.Map{"status": "ignored"})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
