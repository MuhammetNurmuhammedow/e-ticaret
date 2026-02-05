package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Product represents a product document in MongoDB
type Product struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	SKU           string             `bson:"sku" json:"sku" validate:"required"`
	Name          string             `bson:"name" json:"name" validate:"required"`
	Description   string             `bson:"description" json:"description"`
	Price         Price              `bson:"price" json:"price" validate:"required"`
	Category      string             `bson:"category" json:"category" validate:"required"`
	Brand         string             `bson:"brand" json:"brand"`
	Images        []string           `bson:"images" json:"images"`
	Attributes    bson.M             `bson:"attributes,omitempty" json:"attributes,omitempty"` // Flexible schema
	StockQuantity int                `bson:"stock_quantity" json:"stock_quantity" validate:"gte=0"`
	IsActive      bool               `bson:"is_active" json:"is_active"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}

// Price wraps primitive.Decimal128 for proper JSON marshaling
type Price struct {
	Decimal128 primitive.Decimal128 `bson:"decimal128"`
}

// MarshalJSON custom marshaler to convert Decimal128 to float for JSON
func (p Price) MarshalJSON() ([]byte, error) {
	// Convert Decimal128 to string, then to float
	value, err := primitive.ParseDecimal128(p.Decimal128.String())
	if err != nil {
		return nil, fmt.Errorf("failed to parse Decimal128: %w", err)
	}

	// Convert to float64 for JSON representation
	floatVal, err := strconv.ParseFloat(value.String(), 64)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to float: %w", err)
	}

	return json.Marshal(floatVal)
}

// UnmarshalJSON custom unmarshaler to convert float to Decimal128
func (p *Price) UnmarshalJSON(data []byte) error {
	var floatVal float64
	if err := json.Unmarshal(data, &floatVal); err != nil {
		return err
	}

	// Convert float to string with 2 decimal places
	strVal := fmt.Sprintf("%.2f", floatVal)

	// Parse string to Decimal128
	decimal, err := primitive.ParseDecimal128(strVal)
	if err != nil {
		return fmt.Errorf("failed to parse price: %w", err)
	}

	p.Decimal128 = decimal
	return nil
}

// NewPrice creates a new Price from a float64
func NewPrice(value float64) (Price, error) {
	strVal := fmt.Sprintf("%.2f", value)
	decimal, err := primitive.ParseDecimal128(strVal)
	if err != nil {
		return Price{}, fmt.Errorf("failed to create price: %w", err)
	}
	return Price{Decimal128: decimal}, nil
}

// CreateProductRequest represents the request body for creating a product
type CreateProductRequest struct {
	SKU           string                 `json:"sku" validate:"required"`
	Name          string                 `json:"name" validate:"required"`
	Description   string                 `json:"description"`
	Price         float64                `json:"price" validate:"required,gt=0"`
	Category      string                 `json:"category" validate:"required"`
	Brand         string                 `json:"brand"`
	Images        []string               `json:"images"`
	Attributes    map[string]interface{} `json:"attributes,omitempty"`
	StockQuantity int                    `json:"stock_quantity" validate:"gte=0"`
}

// UpdateProductRequest represents the request body for updating a product
type UpdateProductRequest struct {
	Name          *string                `json:"name,omitempty"`
	Description   *string                `json:"description,omitempty"`
	Price         *float64               `json:"price,omitempty" validate:"omitempty,gt=0"`
	Category      *string                `json:"category,omitempty"`
	Brand         *string                `json:"brand,omitempty"`
	Images        []string               `json:"images,omitempty"`
	Attributes    map[string]interface{} `json:"attributes,omitempty"`
	StockQuantity *int                   `json:"stock_quantity,omitempty" validate:"omitempty,gte=0"`
	IsActive      *bool                  `json:"is_active,omitempty"`
}
