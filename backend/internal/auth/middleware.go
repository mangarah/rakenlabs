package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

// Middleware accepts the access token in three places:
//  1. Sec-WebSocket-Protocol: "bearer, <token>" (browser WebSocket, see CHANGELOG)
//  2. the httpOnly access_token cookie (dashboard requests)
//  3. Authorization: Bearer <token> (kept for API clients)
func (s *Service) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := subprotocolToken(c.Get("Sec-WebSocket-Protocol"))
		if token == "" {
			token = c.Cookies(AccessCookieName)
		}
		if token == "" {
			token = bearerToken(c.Get(fiber.HeaderAuthorization))
		}
		userID, err := s.VerifyAccess(token)
		if err != nil {
			return httpx.Unauthorized(c, "akses tidak valid atau kedaluwarsa")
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

func subprotocolToken(header string) string {
	parts := strings.Split(header, ",")
	if len(parts) < 2 {
		return ""
	}
	if !strings.EqualFold(strings.TrimSpace(parts[0]), "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
