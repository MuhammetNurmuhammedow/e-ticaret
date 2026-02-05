package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/ecommerce-backend/internal/domain"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// OrderService handles order business logic and checkout orchestration
type OrderService struct {
	orderRepo   domain.OrderRepository
	productRepo domain.ProductRepository
	userRepo    domain.UserRepository
	mongoClient *mongo.Client
}

// NewOrderService creates a new order service
func NewOrderService(
	orderRepo domain.OrderRepository,
	productRepo domain.ProductRepository,
	userRepo domain.UserRepository,
	mongoClient *mongo.Client,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		userRepo:    userRepo,
		mongoClient: mongoClient,
	}
}

// CreateOrder processes checkout with atomic transactions
func (s *OrderService) CreateOrder(ctx context.Context, userID string, req *models.CreateOrderRequest) (*models.Order, error) {
	// Parse user ID
	uid, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid user ID")
	}

	// Get user to validate address
	user, err := s.userRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, utils.NewNotFoundError("User")
	}

	// Find the shipping address
	var shippingAddr *models.Address
	for _, addr := range user.Addresses {
		if addr.ID.Hex() == req.ShippingAddressID {
			shippingAddr = &addr
			break
		}
	}

	if shippingAddr == nil {
		return nil, utils.NewBadRequestError("Invalid shipping address")
	}

	// Prepare order items and validate stock
	var orderItems []models.OrderItem
	var stockUpdates []domain.StockUpdate
	var totalAmount float64

	for _, item := range req.Items {
		productID, err := primitive.ObjectIDFromHex(item.ProductID)
		if err != nil {
			return nil, utils.NewBadRequestError(fmt.Sprintf("Invalid product ID: %s", item.ProductID))
		}

		// Get product details
		product, err := s.productRepo.FindByID(ctx, productID)
		if err != nil {
			return nil, utils.NewNotFoundError("Product")
		}

		// Check stock availability
		if product.StockQuantity < item.Quantity {
			return nil, utils.NewInsufficientStockError(product.SKU, product.StockQuantity)
		}

		if !product.IsActive {
			return nil, utils.NewBadRequestError(fmt.Sprintf("Product %s is not available", product.Name))
		}

		// Calculate subtotal (convert Decimal128 to float for calculation)
		priceFloat, err := primitive.ParseDecimal128(product.Price.Decimal128.String())
		if err != nil {
			return nil, utils.NewInternalError(fmt.Errorf("failed to parse price: %w", err))
		}
		priceValue := parseDecimalToFloat(priceFloat.String())
		subtotal := priceValue * float64(item.Quantity)
		totalAmount += subtotal

		subtotalPrice, err := models.NewPrice(subtotal)
		if err != nil {
			return nil, utils.NewInternalError(fmt.Errorf("failed to create subtotal price: %w", err))
		}

		// Create order item with product snapshot
		var imageURL string
		if len(product.Images) > 0 {
			imageURL = product.Images[0]
		}

		orderItems = append(orderItems, models.OrderItem{
			ProductID: productID,
			SKU:       product.SKU,
			Name:      product.Name,
			Price:     product.Price, // Snapshot of current price
			Quantity:  item.Quantity,
			Subtotal:  subtotalPrice,
			ImageURL:  imageURL,
		})

		stockUpdates = append(stockUpdates, domain.StockUpdate{
			ProductID: productID,
			Quantity:  item.Quantity,
		})
	}

	// Create order document
	totalPrice, err := models.NewPrice(totalAmount)
	if err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to create total price: %w", err))
	}

	order := &models.Order{
		UserID:          uid,
		OrderNumber:     generateOrderNumber(),
		Items:           orderItems,
		TotalAmount:     totalPrice,
		Status:          models.OrderStatusPending,
		ShippingAddress: *shippingAddr,
		PaymentMethod:   req.PaymentMethod,
		Notes:           req.Notes,
	}

	// Start a session for transaction
	session, err := s.mongoClient.StartSession()
	if err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to start session: %w", err))
	}
	defer session.EndSession(ctx)

	// Execute transaction
	if err := s.orderRepo.CreateWithTransaction(ctx, session, order, stockUpdates); err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("checkout transaction failed: %w", err))
	}

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *OrderService) GetOrder(ctx context.Context, orderID string) (*models.Order, error) {
	oid, err := primitive.ObjectIDFromHex(orderID)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid order ID")
	}

	order, err := s.orderRepo.FindByID(ctx, oid)
	if err != nil {
		return nil, utils.NewNotFoundError("Order")
	}

	return order, nil
}

// GetUserOrders retrieves all orders for a user
func (s *OrderService) GetUserOrders(ctx context.Context, userID string, page, limit int) ([]*models.Order, int64, error) {
	uid, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, utils.NewBadRequestError("Invalid user ID")
	}

	orders, total, err := s.orderRepo.FindByUserID(ctx, uid, page, limit)
	if err != nil {
		return nil, 0, utils.NewInternalError(fmt.Errorf("failed to get orders: %w", err))
	}

	return orders, total, nil
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID string, status models.OrderStatus) error {
	oid, err := primitive.ObjectIDFromHex(orderID)
	if err != nil {
		return utils.NewBadRequestError("Invalid order ID")
	}

	return s.orderRepo.UpdateStatus(ctx, oid, status)
}

// generateOrderNumber creates a unique order number
func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), primitive.NewObjectID().Hex()[:6])
}

// parseDecimalToFloat converts decimal string to float64
func parseDecimalToFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
