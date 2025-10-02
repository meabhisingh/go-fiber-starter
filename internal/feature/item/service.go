package item

import (
	"context"
	"time"
)

// Service defines the interface for item-related business logic.
type Service interface {
	GetItemByID(ctx context.Context, id string) (*Item, error)
	GetAllItems(ctx context.Context) ([]Item, error)
}

// service is the implementation of the Service interface.
type service struct {
	// In a real application, this would be a database connection.
	inMemoryStorage map[string]Item
}

// NewService creates a new item service with sample data.
func NewService() Service {
	storage := make(map[string]Item)
	// Pre-populate with some sample data.
	storage["item-001"] = Item{ID: "item-001", Name: "Laptop", CreatedAt: time.Now()}
	storage["item-002"] = Item{ID: "item-002", Name: "Mouse", CreatedAt: time.Now()}

	return &service{inMemoryStorage: storage}
}
