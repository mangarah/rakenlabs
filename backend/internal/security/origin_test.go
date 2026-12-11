package security

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func guardApp() *fiber.App {
	app := fiber.New()
	app.Use(OriginGuard([]string{"https://rakenlabas.com"}, "access_token"))
	ok := func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) }
	app.Post("/containers/:id/stop", ok)
	app.Delete("/containers/:id", ok)
	app.Get("/wallet", ok)
	app.Post("/webhooks/payment/midtrans", ok)
	return app
}

func do(t *testing.T, method, path, origin, cookie string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if cookie != "" {
		req.Header.Set("Cookie", "access_token="+cookie)
	}
	res, err := guardApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

func TestOriginGuardBlocksCrossSiteCookieRequests(t *testing.T) {
	cases := []struct {
		name, method, path, origin, cookie string
		want                               int
	}{
		{"foreign origin + victim cookie", "POST", "/containers/c1/stop", "https://evil.example", "jwt", 403},
		{"foreign origin on delete", "DELETE", "/containers/c1", "https://evil.example", "jwt", 403},
		{"foreign origin without cookie", "POST", "/containers/c1/stop", "https://evil.example", "", 403},
		{"cookie without origin", "POST", "/containers/c1/stop", "", "jwt", 403},
		{"allowed origin + cookie", "POST", "/containers/c1/stop", "https://rakenlabas.com", "jwt", 200},
		{"bearer client without origin", "POST", "/containers/c1/stop", "", "", 200},
		{"webhook is exempt", "POST", "/webhooks/payment/midtrans", "https://evil.example", "", 200},
		{"safe GET is not blocked", "GET", "/wallet", "https://evil.example", "jwt", 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := do(t, tc.method, tc.path, tc.origin, tc.cookie); got != tc.want {
				t.Fatalf("status=%d, want %d", got, tc.want)
			}
		})
	}
}

func TestOriginGuardBlocksForeignWebSocketUpgrade(t *testing.T) {
	if got := doUpgrade(t, "https://evil.example"); got != 403 {
		t.Fatalf("foreign origin upgrade status=%d, want 403", got)
	}
}

func doUpgrade(t *testing.T, origin string) int {
	t.Helper()
	req := httptest.NewRequest("GET", "/containers/c1/logs", nil)
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Origin", origin)
	res, err := guardApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}
