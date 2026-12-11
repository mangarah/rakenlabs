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
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type sessionResponse struct {
	User         User   `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "invalid_body", "body JSON tidak valid")
	}
	s, err := h.svc.Register(c.Context(), req.Email, req.Password, req.Name)
	switch {
	case errors.Is(err, ErrValidation):
		return httpx.BadRequest(c, "validation_error", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrEmailTaken):
		return httpx.Error(c, fiber.StatusConflict, "email_taken", "email sudah terdaftar")
	case err != nil:
		return httpx.Internal(c, "gagal membuat akun")
	}
	return c.Status(fiber.StatusCreated).JSON(sessionResponse{User: s.User, AccessToken: s.AccessToken, RefreshToken: s.RefreshToken})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "invalid_body", "body JSON tidak valid")
	}
	s, err := h.svc.Login(c.Context(), req.Email, req.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		return httpx.Error(c, fiber.StatusUnauthorized, "invalid_credentials", "email atau password salah")
	}
	if err != nil {
		return httpx.Internal(c, "gagal login")
	}
	return c.JSON(sessionResponse{User: s.User, AccessToken: s.AccessToken, RefreshToken: s.RefreshToken})
}

func (h *Handler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "invalid_body", "body JSON tidak valid")
	}
	s, err := h.svc.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return httpx.Unauthorized(c, "refresh token tidak valid")
	}
	return c.JSON(sessionResponse{User: s.User, AccessToken: s.AccessToken, RefreshToken: s.RefreshToken})
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "invalid_body", "body JSON tidak valid")
	}
	if err := h.svc.Logout(c.Context(), req.RefreshToken); err != nil {
		return httpx.Internal(c, "gagal logout")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
