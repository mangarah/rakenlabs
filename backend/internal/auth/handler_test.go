package auth

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestSubprotocolToken(t *testing.T) {
	cases := map[string]string{
		"bearer, abc.def.ghi": "abc.def.ghi",
		"Bearer,  token":      "token",
		"bearer":              "",
		"garbage":             "",
		"":                    "",
	}
	for header, want := range cases {
		if got := subprotocolToken(header); got != want {
			t.Errorf("subprotocolToken(%q)=%q, want %q", header, got, want)
		}
	}
}

func TestLoginSetsHttpOnlyCookieAndOmitsTokenFromBody(t *testing.T) {
	svc := newTestService()
	if _, err := svc.Register(t.Context(), "a@b.co", "rahasia123", "Andi"); err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Post("/auth/login", NewHandler(svc).Login)
	req := httptest.NewRequest("POST", "/auth/login", strings.NewReader(`{"email":"a@b.co","password":"rahasia123"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}

	cookie := res.Header.Get("Set-Cookie")
	for _, attr := range []string{"access_token=", "HttpOnly", "Secure", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(strings.ToLower(cookie), strings.ToLower(attr)) {
			t.Fatalf("Set-Cookie missing %q: %q", attr, cookie)
		}
	}

	body, _ := io.ReadAll(res.Body)
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["access_token"]; ok {
		t.Fatal("access_token must not be in the response body")
	}
	if payload["refresh_token"] == "" {
		t.Fatal("refresh_token missing from body")
	}
}
