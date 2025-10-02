package item

import (
	"context"
	"go-fiber-starter/internal/api/middleware"

	"github.com/gofiber/fiber/v2"
)

// GetItemByID retrieves a single item from our in-memory storage.
func (s *service) GetItemByID(ctx context.Context, id string) (*Item, error) {
	if item, ok := s.inMemoryStorage[id]; ok {
		return &item, nil
	}
	// Return a structured application error.
	return nil, middleware.NewAppError(fiber.StatusNotFound, "item not found")
}

// GetAllItems retrieves all items from our in-memory storage.
func (s *service) GetAllItems(ctx context.Context) ([]Item, error) {
	items := make([]Item, 0, len(s.inMemoryStorage))
	for _, item := range s.inMemoryStorage {
		items = append(items, item)
	}
	return items, nil
}
