package handler

import (
	"go-fiber-starter/internal/api/presenter"
	"go-fiber-starter/internal/feature/item"

	"github.com/gofiber/fiber/v2"
)

// itemHandler holds the dependencies for the item handler.
type itemHandler struct {
	service item.Service
}

// NewItemHandler creates a new handler for the item feature.
func NewItemHandler(service item.Service) *itemHandler {
	return &itemHandler{service: service}
}

// GetItem handles the request to retrieve a single item.
func (h *itemHandler) GetItem(c *fiber.Ctx) error {
	id := c.Params("id")

	item, err := h.service.GetItemByID(c.Context(), id)
	if err != nil {
		return err // The global error handler will catch this
	}

	return presenter.Success(c, fiber.StatusOK, item)
}

// ListItems handles the request to retrieve all items.
func (h *itemHandler) ListItems(c *fiber.Ctx) error {
	items, err := h.service.GetAllItems(c.Context())
	if err != nil {
		return err
	}

	return presenter.Success(c, fiber.StatusOK, items)
}
