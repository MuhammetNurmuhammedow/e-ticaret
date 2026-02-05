package domain

import (
	"context"

	"github.com/yourusername/ecommerce-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	AddAddress(ctx context.Context, userID primitive.ObjectID, address *models.Address) error
	UpdateAddress(ctx context.Context, userID, addressID primitive.ObjectID, address *models.Address) error
	DeleteAddress(ctx context.Context, userID, addressID primitive.ObjectID) error
}
