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

const productCollection = "products"

// ProductRepositoryImpl implements the ProductRepository interface
type ProductRepositoryImpl struct {
	db *mongo.Database
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *mongo.Database) domain.ProductRepository {
	return &ProductRepositoryImpl{db: db}
}

// Create inserts a new product into the database
func (r *ProductRepositoryImpl) Create(ctx context.Context, product *models.Product) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()
	product.IsActive = true

	result, err := r.db.Collection(productCollection).InsertOne(ctx, product)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("product with SKU already exists")
		}
		return fmt.Errorf("failed to create product: %w", err)
	}

	product.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// FindByID retrieves a product by ID
func (r *ProductRepositoryImpl) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var product models.Product
	err := r.db.Collection(productCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	return &product, nil
}

// FindBySKU retrieves a product by SKU
func (r *ProductRepositoryImpl) FindBySKU(ctx context.Context, sku string) (*models.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var product models.Product
	err := r.db.Collection(productCollection).FindOne(ctx, bson.M{"sku": sku}).Decode(&product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	return &product, nil
}

// FindAll retrieves products with filtering and pagination
func (r *ProductRepositoryImpl) FindAll(ctx context.Context, filter domain.ProductFilter) ([]*models.Product, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Build MongoDB filter
	mongoFilter := bson.M{}

	if filter.Category != "" {
		mongoFilter["category"] = filter.Category
	}

	if filter.Brand != "" {
		mongoFilter["brand"] = filter.Brand
	}

	if filter.IsActive != nil {
		mongoFilter["is_active"] = *filter.IsActive
	}

	if filter.SearchTerm != "" {
		// Text search on name and description
		mongoFilter["$or"] = []bson.M{
			{"name": bson.M{"$regex": filter.SearchTerm, "$options": "i"}},
			{"description": bson.M{"$regex": filter.SearchTerm, "$options": "i"}},
		}
	}

	// Price range filtering would require converting to Decimal128
	// For simplicity, we'll handle this in the service layer

	// Count total documents matching filter
	total, err := r.db.Collection(productCollection).CountDocuments(ctx, mongoFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Set pagination defaults
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}

	skip := (filter.Page - 1) * filter.Limit

	// Query with pagination
	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(filter.Limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.db.Collection(productCollection).Find(ctx, mongoFilter, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// Update updates an existing product
func (r *ProductRepositoryImpl) Update(ctx context.Context, product *models.Product) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	product.UpdatedAt = time.Now()

	result, err := r.db.Collection(productCollection).UpdateOne(
		ctx,
		bson.M{"_id": product.ID},
		bson.M{"$set": product},
	)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

// Delete removes a product from the database
func (r *ProductRepositoryImpl) Delete(ctx context.Context, id primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err := r.db.Collection(productCollection).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

// DecrementStock decrements the stock quantity of a product
func (r *ProductRepositoryImpl) DecrementStock(ctx context.Context, id primitive.ObjectID, quantity int) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err := r.db.Collection(productCollection).UpdateOne(
		ctx,
		bson.M{
			"_id":            id,
			"stock_quantity": bson.M{"$gte": quantity}, // Ensure sufficient stock
		},
		bson.M{
			"$inc": bson.M{"stock_quantity": -quantity},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to decrement stock: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("insufficient stock or product not found")
	}

	return nil
}

// EnsureIndexes creates necessary indexes for the products collection
func (r *ProductRepositoryImpl) EnsureIndexes(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "sku", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "category", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "brand", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "is_active", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "name", Value: "text"},
				{Key: "description", Value: "text"},
			},
		},
	}

	_, err := r.db.Collection(productCollection).Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create product indexes: %w", err)
	}

	return nil
}
