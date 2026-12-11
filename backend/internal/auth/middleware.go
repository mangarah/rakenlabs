package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

// Middleware requires a valid access token in the Authorization header. It also
// accepts ?token= so the browser WebSocket (container logs) can authenticate,
// since WebSocket clients cannot set headers.
func (s *Service) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := bearerToken(c.Get(fiber.HeaderAuthorization))
		if token == "" {
			token = c.Query("token")
		}
		userID, err := s.VerifyAccess(token)
		if err != nil {
			return httpx.Unauthorized(c, "access token tidak valid atau kedaluwarsa")
		}
		httpx.SetUserID(c, userID)
		return c.Next()
	}
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return strings.TrimSpace(header[len(prefix):])
	}
	return ""
}
