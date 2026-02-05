package service

import (
	"context"
	"fmt"

	"github.com/yourusername/ecommerce-backend/internal/domain"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ProductService handles product business logic
type ProductService struct {
	productRepo domain.ProductRepository
}

// NewProductService creates a new product service
func NewProductService(productRepo domain.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error) {
	// Check if SKU already exists
	existing, _ := s.productRepo.FindBySKU(ctx, req.SKU)
	if existing != nil {
		return nil, utils.NewConflictError("Product with this SKU already exists")
	}

	// Convert price to Decimal128
	price, err := models.NewPrice(req.Price)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid price format")
	}

	// Create product
	product := &models.Product{
		SKU:           req.SKU,
		Name:          req.Name,
		Description:   req.Description,
		Price:         price,
		Category:      req.Category,
		Brand:         req.Brand,
		Images:        req.Images,
		Attributes:    req.Attributes,
		StockQuantity: req.StockQuantity,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to create product: %w", err))
	}

	return product, nil
}

// GetProduct retrieves a product by ID
func (s *ProductService) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	productID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid product ID")
	}

	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return nil, utils.NewNotFoundError("Product")
	}

	return product, nil
}

// ListProducts retrieves products with filtering and pagination
func (s *ProductService) ListProducts(ctx context.Context, filter domain.ProductFilter) ([]*models.Product, int64, error) {
	products, total, err := s.productRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, utils.NewInternalError(fmt.Errorf("failed to list products: %w", err))
	}

	return products, total, nil
}

// UpdateProduct updates an existing product
func (s *ProductService) UpdateProduct(ctx context.Context, id string, req *models.UpdateProductRequest) (*models.Product, error) {
	productID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid product ID")
	}

	// Get existing product
	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return nil, utils.NewNotFoundError("Product")
	}

	// Update fields if provided
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		price, err := models.NewPrice(*req.Price)
		if err != nil {
			return nil, utils.NewBadRequestError("Invalid price format")
		}
		product.Price = price
	}
	if req.Category != nil {
		product.Category = *req.Category
	}
	if req.Brand != nil {
		product.Brand = *req.Brand
	}
	if req.Images != nil {
		product.Images = req.Images
	}
	if req.Attributes != nil {
		product.Attributes = req.Attributes
	}
	if req.StockQuantity != nil {
		product.StockQuantity = *req.StockQuantity
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.productRepo.Update(ctx, product); err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to update product: %w", err))
	}

	return product, nil
}

// DeleteProduct soft-deletes a product by setting is_active to false
func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	productID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.NewBadRequestError("Invalid product ID")
	}

	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return utils.NewNotFoundError("Product")
	}

	product.IsActive = false

	if err := s.productRepo.Update(ctx, product); err != nil {
		return utils.NewInternalError(fmt.Errorf("failed to delete product: %w", err))
	}

	return nil
}

// CheckStockAvailability checks if sufficient stock is available
func (s *ProductService) CheckStockAvailability(ctx context.Context, productID primitive.ObjectID, quantity int) error {
	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return utils.NewNotFoundError("Product")
	}

	if !product.IsActive {
		return utils.NewBadRequestError("Product is not available")
	}

	if product.StockQuantity < quantity {
		return utils.NewInsufficientStockError(product.SKU, product.StockQuantity)
	}

	return nil
}
