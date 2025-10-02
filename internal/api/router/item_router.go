package router

import (
	"go-fiber-starter/internal/api/handler"
	"go-fiber-starter/internal/feature/item"

	"github.com/gofiber/fiber/v2"
)

// SetupItemRoutes configures the routes for the item feature.
func SetupItemRoutes(router fiber.Router, service item.Service) {
	itemHandler := handler.NewItemHandler(service)

	// Define group for items
	itemRoutes := router.Group("/items")

	itemRoutes.Get("/", itemHandler.ListItems)
	itemRoutes.Get("/:id", itemHandler.GetItem)
}
