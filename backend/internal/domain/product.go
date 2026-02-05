package domain

import (
	"context"

	"github.com/yourusername/ecommerce-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error)
	FindBySKU(ctx context.Context, sku string) (*models.Product, error)
	FindAll(ctx context.Context, filter ProductFilter) ([]*models.Product, int64, error)
	Update(ctx context.Context, product *models.Product) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	DecrementStock(ctx context.Context, id primitive.ObjectID, quantity int) error
}

// ProductFilter represents filter options for product queries
type ProductFilter struct {
	Category   string
	Brand      string
	MinPrice   float64
	MaxPrice   float64
	IsActive   *bool
	SearchTerm string
	Page       int
	Limit      int
}
