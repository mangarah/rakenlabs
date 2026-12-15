package auth

import (
	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

// AdminOnly must run after Middleware (it relies on the user id local).
func (s *Service) AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := s.repo.ByID(c.Context(), httpx.UserID(c))
		if err != nil {
			return httpx.Unauthorized(c, "akses tidak valid")
		}
		if user.Role != "admin" {
			return httpx.Error(c, fiber.StatusForbidden, "butuh akses admin")
		}
		return c.Next()
	}
}
