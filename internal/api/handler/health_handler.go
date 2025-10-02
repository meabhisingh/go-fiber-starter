package handler

import "github.com/gofiber/fiber/v2"

// HealthCheck provides a simple health check endpoint.
func HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"message": "Welcome to the Go-Fiber Starter API! ✅",
	})
}
