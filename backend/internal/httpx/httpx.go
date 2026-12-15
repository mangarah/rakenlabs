package httpx

import (
	"github.com/gofiber/fiber/v2"
)

// Error writes the shared error envelope from CHANGELOG.md: {"error": "pesan"}.
func Error(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": message})
}

func BadRequest(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusBadRequest, message)
}

func Unauthorized(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusUnauthorized, message)
}

func NotFound(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusNotFound, message)
}

func Internal(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusInternalServerError, message)
}

const UserIDKey = "user_id"

func SetUserID(c *fiber.Ctx, id string) {
	c.Locals(UserIDKey, id)
}

func UserID(c *fiber.Ctx) string {
	id, _ := c.Locals(UserIDKey).(string)
	return id
}

const (
	APIKeyIDKey     = "api_key_id"
	APIKeyBudgetKey = "api_key_budget"
)

func SetAPIKey(c *fiber.Ctx, id string, budget int64) {
	c.Locals(APIKeyIDKey, id)
	c.Locals(APIKeyBudgetKey, budget)
}

func APIKeyID(c *fiber.Ctx) string {
	id, _ := c.Locals(APIKeyIDKey).(string)
	return id
}

func APIKeyBudget(c *fiber.Ctx) int64 {
	budget, _ := c.Locals(APIKeyBudgetKey).(int64)
	return budget
}
