package auth

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

const AccessCookieName = "access_token"

// SetAccessCookie delivers the JWT as an httpOnly cookie (CHANGELOG 2026-12-11).
func (s *Service) SetAccessCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     AccessCookieName,
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Lax",
		Expires:  time.Now().Add(s.accessTTL),
		MaxAge:   int(s.accessTTL.Seconds()),
	})
}

func (s *Service) ClearAccessCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     AccessCookieName,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Lax",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}
