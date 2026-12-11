package security

import (
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// OriginGuard blocks cross-site request forgery against cookie-authenticated
// endpoints. SameSite=Lax is not enough when the attacker page and the API share
// a registrable domain (e.g. a user container on a *.rakenlabas.com subdomain),
// so every unsafe request and every WebSocket upgrade must carry an Origin from
// the dashboard allowlist.
//
// Rules:
//   - safe methods (GET/HEAD/OPTIONS) pass, except WebSocket upgrades;
//   - /webhooks/* is exempt (providers authenticate with signatures);
//   - a present Origin must exactly match an allowed origin;
//   - with the auth cookie but no Origin, the request is rejected (a browser
//     always sends Origin for unsafe requests, so this is a non-browser replay);
//   - token/API clients without the cookie keep working without Origin.
func OriginGuard(allowedOrigins []string, cookieName string) fiber.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if n := NormalizeOrigin(o); n != "" {
			allowed[n] = struct{}{}
		}
	}

	return func(c *fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), "/webhooks/") {
			return c.Next()
		}
		upgrade := isWebSocketUpgrade(c)
		if !upgrade && isSafeMethod(c.Method()) {
			return c.Next()
		}

		origin := c.Get(fiber.HeaderOrigin)
		if origin == "" {
			if upgrade || c.Cookies(cookieName) != "" {
				return deny(c)
			}
			return c.Next()
		}
		if _, ok := allowed[NormalizeOrigin(origin)]; !ok {
			return deny(c)
		}
		return c.Next()
	}
}

// NormalizeOrigin reduces an origin to lowercase scheme://host[:port].
func NormalizeOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func isSafeMethod(method string) bool {
	switch method {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return true
	default:
		return false
	}
}

func isWebSocketUpgrade(c *fiber.Ctx) bool {
	return strings.EqualFold(c.Get("Upgrade"), "websocket")
}

func deny(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "origin tidak diizinkan"})
}
