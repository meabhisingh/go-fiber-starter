package presenter

import (
	"github.com/gofiber/fiber/v2"
)

// Response is the generic structure for all API responses.
// It uses Go generics to wrap any kind of data payload.
type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data,omitempty"`
}

// Success is a helper function to create a standardized successful response.
func Success[T any](c *fiber.Ctx, status int, data T) error {
	return c.Status(status).JSON(Response[T]{
		Success: true,
		Data:    data,
	})
}

// Error is a helper function (though our middleware handles most errors).
// It's useful for demonstrating the response structure.
func Error(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(Response[any]{
		Success: false,
		Message: message,
	})
}
