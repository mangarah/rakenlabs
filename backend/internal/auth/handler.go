package auth

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type registerRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	Name         string `json:"name"`
	CaptchaToken string `json:"captcha_token"`
}

type loginRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captcha_token"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// The access token never appears in the body; it is set as an httpOnly cookie.
type sessionResponse struct {
	User         User   `json:"user"`
	RefreshToken string `json:"refresh_token"`
}

type refreshResponse struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if err := h.svc.VerifyCaptcha(c.Context(), req.CaptchaToken); err != nil {
		return httpx.BadRequest(c, "verifikasi anti-bot gagal, coba lagi")
	}
	s, err := h.svc.Register(c.Context(), req.Email, req.Password, req.Name)
	switch {
	case errors.Is(err, ErrValidation):
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrEmailTaken):
		return httpx.Error(c, fiber.StatusConflict, "email sudah terdaftar")
	case err != nil:
		return httpx.Internal(c, "gagal membuat akun")
	}
	h.svc.SetAccessCookie(c, s.AccessToken)
	return c.Status(fiber.StatusCreated).JSON(sessionResponse{User: s.User, RefreshToken: s.RefreshToken})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if err := h.svc.VerifyCaptcha(c.Context(), req.CaptchaToken); err != nil {
		return httpx.BadRequest(c, "verifikasi anti-bot gagal, coba lagi")
	}
	s, err := h.svc.Login(c.Context(), req.Email, req.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		return httpx.Unauthorized(c, "email atau password salah")
	}
	if err != nil {
		return httpx.Internal(c, "gagal login")
	}
	h.svc.SetAccessCookie(c, s.AccessToken)
	return c.JSON(sessionResponse{User: s.User, RefreshToken: s.RefreshToken})
}

func (h *Handler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	s, err := h.svc.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return httpx.Unauthorized(c, "refresh token tidak valid")
	}
	h.svc.SetAccessCookie(c, s.AccessToken)
	return c.JSON(refreshResponse{RefreshToken: s.RefreshToken})
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if err := h.svc.Logout(c.Context(), req.RefreshToken); err != nil {
		return httpx.Internal(c, "gagal logout")
	}
	h.svc.ClearAccessCookie(c)
	return c.SendStatus(fiber.StatusNoContent)
}
