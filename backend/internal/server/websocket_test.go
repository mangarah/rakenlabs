package server

import (
	"net"
	"testing"
	"time"

	wsclient "github.com/fasthttp/websocket"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

// The browser sends "bearer, <token>" and disconnects unless the server answers
// with the "bearer" subprotocol (CHANGELOG). This exercises that handshake.
func TestWebSocketBearerSubprotocol(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	gotHeader := make(chan string, 1)
	app.Use(func(c *fiber.Ctx) error {
		gotHeader <- c.Get("Sec-WebSocket-Protocol")
		return c.Next()
	})
	app.Get("/ws", websocket.New(func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"log_line":"hi"}`))
	}, websocket.Config{Subprotocols: []string{"bearer"}}))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	defer app.Shutdown()

	dialer := wsclient.Dialer{Subprotocols: []string{"bearer", "test-token"}, HandshakeTimeout: 5 * time.Second}
	conn, _, err := dialer.Dial("ws://"+ln.Addr().String()+"/ws", nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if conn.Subprotocol() != "bearer" {
		t.Fatalf("server subprotocol = %q, want bearer", conn.Subprotocol())
	}
	select {
	case header := <-gotHeader:
		if header != "bearer, test-token" {
			t.Fatalf("middleware saw header %q", header)
		}
	case <-time.After(time.Second):
		t.Fatal("middleware did not run")
	}
}
