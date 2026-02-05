package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/ecommerce-backend/internal/domain"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const orderCollection = "orders"

// OrderRepositoryImpl implements the OrderRepository interface
type OrderRepositoryImpl struct {
	db *mongo.Database
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *mongo.Database) domain.OrderRepository {
	return &OrderRepositoryImpl{db: db}
}

// Create inserts a new order into the database
func (r *OrderRepositoryImpl) Create(ctx context.Context, order *models.Order) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	result, err := r.db.Collection(orderCollection).InsertOne(ctx, order)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	order.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// FindByID retrieves an order by ID
func (r *OrderRepositoryImpl) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var order models.Order
	err := r.db.Collection(orderCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("order not found")
		}
		return nil, fmt.Errorf("failed to find order: %w", err)
	}

	return &order, nil
}

// FindByUserID retrieves orders for a specific user with pagination
func (r *OrderRepositoryImpl) FindByUserID(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]*models.Order, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	filter := bson.M{"user_id": userID}

	// Count total documents
	total, err := r.db.Collection(orderCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Set pagination defaults
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	skip := (page - 1) * limit

	// Query with pagination
	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.db.Collection(orderCollection).Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// FindByOrderNumber retrieves an order by order number
func (r *OrderRepositoryImpl) FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var order models.Order
	err := r.db.Collection(orderCollection).FindOne(ctx, bson.M{"order_number": orderNumber}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("order not found")
		}
		return nil, fmt.Errorf("failed to find order: %w", err)
	}

	return &order, nil
}

// UpdateStatus updates the status of an order
func (r *OrderRepositoryImpl) UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.OrderStatus) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err := r.db.Collection(orderCollection).UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$set": bson.M{
				"status":     status,
				"updated_at": time.Now(),
			},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("order not found")
	}

	return nil
}

// CreateWithTransaction creates an order and decrements stock atomically using MongoDB transactions
// This is CRITICAL for data consistency - ensures orders are only created if stock is available
func (r *OrderRepositoryImpl) CreateWithTransaction(
	ctx context.Context,
	session mongo.Session,
	order *models.Order,
	stockUpdates []domain.StockUpdate,
) error {
	// Define the transaction callback
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		// Step 1: Decrement stock for all products
		for _, update := range stockUpdates {
			result, err := r.db.Collection(productCollection).UpdateOne(
				sessCtx,
				bson.M{
					"_id":            update.ProductID,
					"stock_quantity": bson.M{"$gte": update.Quantity},
				},
				bson.M{
					"$inc": bson.M{"stock_quantity": -update.Quantity},
					"$set": bson.M{"updated_at": time.Now()},
				},
			)
			if err != nil {
				return nil, fmt.Errorf("failed to decrement stock: %w", err)
			}

			if result.MatchedCount == 0 {
				return nil, fmt.Errorf("insufficient stock for product")
			}
		}

		// Step 2: Create the order
		order.CreatedAt = time.Now()
		order.UpdatedAt = time.Now()
		order.Status = models.OrderStatusPending

		result, err := r.db.Collection(orderCollection).InsertOne(sessCtx, order)
		if err != nil {
			return nil, fmt.Errorf("failed to create order: %w", err)
		}

		order.ID = result.InsertedID.(primitive.ObjectID)
		return nil, nil
	}

	// Execute the transaction
	_, err := session.WithTransaction(ctx, callback)
	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	return nil
}

// EnsureIndexes creates necessary indexes for the orders collection
func (r *OrderRepositoryImpl) EnsureIndexes(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "order_number", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}

	_, err := r.db.Collection(orderCollection).Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create order indexes: %w", err)
	}

	return nil
}
