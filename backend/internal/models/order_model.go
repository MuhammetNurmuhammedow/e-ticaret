package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order represents an order document in MongoDB
type Order struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          primitive.ObjectID `bson:"user_id" json:"user_id"`
	OrderNumber     string             `bson:"order_number" json:"order_number"`
	Items           []OrderItem        `bson:"items" json:"items" validate:"required,dive"`
	TotalAmount     Price              `bson:"total_amount" json:"total_amount"`
	Status          OrderStatus        `bson:"status" json:"status" validate:"required,oneof=pending paid shipped delivered cancelled"`
	ShippingAddress Address            `bson:"shipping_address" json:"shipping_address" validate:"required"`
	PaymentMethod   string             `bson:"payment_method" json:"payment_method"`
	PaymentID       string             `bson:"payment_id,omitempty" json:"payment_id,omitempty"`
	Notes           string             `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

// OrderItem represents a product snapshot within an order (Data Duplication Pattern)
// This ensures order details remain static even if product changes
type OrderItem struct {
	ProductID primitive.ObjectID `bson:"product_id" json:"product_id"`
	SKU       string             `bson:"sku" json:"sku" validate:"required"`
	Name      string             `bson:"name" json:"name" validate:"required"`
	Price     Price              `bson:"price" json:"price" validate:"required"` // Price at time of order
	Quantity  int                `bson:"quantity" json:"quantity" validate:"required,gt=0"`
	Subtotal  Price              `bson:"subtotal" json:"subtotal"`
	ImageURL  string             `bson:"image_url,omitempty" json:"image_url,omitempty"`
}

// CreateOrderRequest represents the request body for creating an order (checkout)
type CreateOrderRequest struct {
	Items             []OrderItemRequest `json:"items" validate:"required,dive"`
	ShippingAddressID string             `json:"shipping_address_id" validate:"required"`
	PaymentMethod     string             `json:"payment_method" validate:"required"`
	Notes             string             `json:"notes,omitempty"`
}

// OrderItemRequest represents an item in the checkout request
type OrderItemRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}
