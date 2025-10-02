package router

import (
	"go-fiber-starter/internal/config"
	"go-fiber-starter/internal/feature/item"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes initializes all the application's routes.
func SetupRoutes(app *fiber.App, cfg *config.Config) {

	itemService := item.NewService()

	// Create a group for v1 of the API
	apiV1 := app.Group("/api/v1")

	// Register feature-specific routes
	SetupHealthRoutes(apiV1)
	SetupItemRoutes(apiV1, itemService)
	// SetupUserRoutes(apiV1, userService) // Add your new feature routes here
}
