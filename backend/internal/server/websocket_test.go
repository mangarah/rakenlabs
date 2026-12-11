package server

import (
	"net"
	"net/http"
	"testing"
	"time"

	wsclient "github.com/fasthttp/websocket"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/auth"
	"github.com/rakenlabs/backend/internal/security"
)

// The browser sends "bearer, <token>" and disconnects unless the server answers
// with the "bearer" subprotocol (CHANGELOG). The upgrade must also pass the
// Origin guard, otherwise a malicious container page could subscribe to logs.
func TestWebSocketBearerSubprotocol(t *testing.T) {
	_, addr := wsTestApp(t)

	d := dialer()
	conn, _, err := d.Dial("ws://"+addr+"/ws", originHeader("http://localhost:3000"))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if conn.Subprotocol() != "bearer" {
		t.Fatalf("server subprotocol = %q, want bearer", conn.Subprotocol())
	}
}

func TestWebSocketRejectsForeignOrigin(t *testing.T) {
	_, addr := wsTestApp(t)

	d := dialer()
	conn, resp, err := d.Dial("ws://"+addr+"/ws", originHeader("https://evil.example"))
	if err == nil {
		conn.Close()
		t.Fatal("foreign origin completed the WebSocket upgrade")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%v, want 403", resp)
	}
}

func wsTestApp(t *testing.T) (*fiber.App, string) {
	t.Helper()
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(security.OriginGuard([]string{"http://localhost:3000"}, auth.AccessCookieName))
	app.Get("/ws", websocket.New(func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"log_line":"hi"}`))
	}, websocket.Config{Subprotocols: []string{"bearer"}}))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	return app, ln.Addr().String()
}

func dialer() wsclient.Dialer {
	return wsclient.Dialer{
		Subprotocols:     []string{"bearer", "test-token"},
		HandshakeTimeout: 5 * time.Second,
		ReadBufferSize:   1024,
		WriteBufferSize:  1024,
	}
}

func originHeader(origin string) http.Header {
	return http.Header{"Origin": []string{origin}}
}
