package router

import (
	"go-fiber-starter/internal/api/handler"

	"github.com/gofiber/fiber/v2"
)

// SetupHealthRoutes configures the routes for the health check.
func SetupHealthRoutes(router fiber.Router) {
	router.Get("/health", handler.HealthCheck)
}
