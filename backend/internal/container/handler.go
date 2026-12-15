package container

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"github.com/rakenlabs/backend/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c *fiber.Ctx) error {
	items, err := h.svc.List(c.Context(), httpx.UserID(c))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(items)
}

func (h *Handler) Deploy(c *fiber.Ctx) error {
	var req DeployRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.BadRequest(c, "body JSON tidak valid")
	}
	if req.CPULimit == 0 {
		req.CPULimit = 0.5
	}
	if req.MemLimitMB == 0 {
		req.MemLimitMB = 256
	}
	item, err := h.svc.Deploy(c.Context(), httpx.UserID(c), req)
	if err != nil {
		return h.fail(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	item, err := h.svc.Get(c.Context(), httpx.UserID(c), c.Params("id"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(item)
}

func (h *Handler) Stop(c *fiber.Ctx) error {
	item, err := h.svc.Stop(c.Context(), httpx.UserID(c), c.Params("id"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(item)
}

func (h *Handler) Start(c *fiber.Ctx) error {
	item, err := h.svc.Start(c.Context(), httpx.UserID(c), c.Params("id"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(item)
}

func (h *Handler) Restart(c *fiber.Ctx) error {
	item, err := h.svc.Restart(c.Context(), httpx.UserID(c), c.Params("id"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(item)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.Context(), httpx.UserID(c), c.Params("id")); err != nil {
		return h.fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type logMessage struct {
	LogLine   string `json:"log_line"`
	CreatedAt string `json:"created_at"`
}

// LogsWS streams {"log_line","created_at"} frames. Docker is asked with Follow
// and a tail, so every (re)connection replays the latest history first.
func (h *Handler) LogsWS(conn *websocket.Conn) {
	userID, _ := conn.Locals(httpx.UserIDKey).(string)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := h.svc.Logs(ctx, userID, conn.Params("id"))
	if err != nil {
		reason := "container tidak ditemukan"
		if errors.Is(err, ErrRuntime) {
			reason = "container runtime tidak tersedia"
		}
		_ = conn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, reason))
		return
	}
	defer stream.Close()

	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		frame, _ := json.Marshal(logMessage{
			LogLine:   scanner.Text(),
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		})
		if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
			return
		}
	}
}

func (h *Handler) fail(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrValidation):
		return httpx.BadRequest(c, strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
	case errors.Is(err, ErrNotFound):
		return httpx.NotFound(c, "container tidak ditemukan")
	case errors.Is(err, ErrNameTaken):
		return httpx.Error(c, fiber.StatusConflict, "nama container sudah dipakai")
	case errors.Is(err, ErrInsufficientFunds):
		return httpx.Error(c, fiber.StatusPaymentRequired, "saldo tidak cukup untuk biaya minimal 1 jam")
	case errors.Is(err, ErrRuntime):
		return httpx.Error(c, fiber.StatusBadGateway, "container runtime gagal: "+err.Error())
	default:
		return httpx.Internal(c, "terjadi kesalahan")
	}
}
