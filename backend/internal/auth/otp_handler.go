package auth

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

func (h *Handler) OTPRequest(c *fiber.Ctx) error {
	var req struct {
		Email        string `json:"email"`
		CaptchaToken string `json:"captcha_token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	err := h.svc.RequestOTP(c.Context(), req.Email, req.CaptchaToken)
	switch {
	case errors.Is(err, ErrValidation):
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrCaptcha):
		return httpx.BadRequest(c, "verifikasi anti-bot gagal, coba lagi")
	case errors.Is(err, ErrRateLimited):
		return httpx.Error(c, fiber.StatusTooManyRequests, "terlalu banyak permintaan kode, coba lagi nanti")
	case errors.Is(err, ErrOTPUnavailable):
		return httpx.Error(c, fiber.StatusServiceUnavailable, "layanan kode OTP sedang tidak tersedia")
	case err != nil:
		return httpx.Internal(c, "gagal mengirim kode OTP")
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "sent"})
}

func (h *Handler) OTPVerify(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	s, err := h.svc.VerifyOTP(c.Context(), req.Email, req.Code)
	if err != nil {
		if errors.Is(err, ErrInvalidOTP) {
			return httpx.Unauthorized(c, "kode OTP tidak valid atau kedaluwarsa")
		}
		if errors.Is(err, ErrOTPUnavailable) {
			return httpx.Error(c, fiber.StatusServiceUnavailable, "layanan kode OTP sedang tidak tersedia")
		}
		return httpx.Internal(c, "gagal memverifikasi kode OTP")
	}
	h.svc.SetAccessCookie(c, s.AccessToken)
	return c.JSON(sessionResponse{User: s.User, RefreshToken: s.RefreshToken})
}

func (h *Handler) Google(c *fiber.Ctx) error {
	var req struct {
		Credential string `json:"credential"`
	}
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	s, err := h.svc.GoogleLogin(c.Context(), req.Credential)
	switch {
	case errors.Is(err, ErrOAuthNotConfigured):
		return httpx.Error(c, fiber.StatusServiceUnavailable, "login Google belum dikonfigurasi")
	case errors.Is(err, ErrInvalidOAuth):
		return httpx.Unauthorized(c, "kredensial Google tidak valid")
	case err != nil:
		return httpx.Internal(c, "gagal login dengan Google")
	}
	h.svc.SetAccessCookie(c, s.AccessToken)
	return c.JSON(sessionResponse{User: s.User, RefreshToken: s.RefreshToken})
}
