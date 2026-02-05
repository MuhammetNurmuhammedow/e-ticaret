package domain

import (
	"context"

	"github.com/yourusername/ecommerce-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Order, error)
	FindByUserID(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]*models.Order, int64, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.OrderStatus) error

	// CreateWithTransaction creates an order and decrements stock atomically
	CreateWithTransaction(ctx context.Context, session mongo.Session, order *models.Order, stockUpdates []StockUpdate) error
}

// StockUpdate represents a stock decrement operation
type StockUpdate struct {
	ProductID primitive.ObjectID
	Quantity  int
}
