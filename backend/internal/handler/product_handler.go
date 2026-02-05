package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/ecommerce-backend/internal/domain"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/internal/service"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
)

// ProductHandler handles HTTP requests for products
type ProductHandler struct {
	productService *service.ProductService
	validator      *validator.Validate
}

// NewProductHandler creates a new product handler
func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
		validator:      validator.New(),
	}
}

// CreateProduct creates a new product (admin only)
// POST /api/v1/products
func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	var req models.CreateProductRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	product, err := h.productService.CreateProduct(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.CreatedResponse(c, product)
}

// GetProduct retrieves a product by ID
// GET /api/v1/products/:id
func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	product, err := h.productService.GetProduct(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, product)
}

// ListProducts retrieves products with filtering and pagination
// GET /api/v1/products
func (h *ProductHandler) ListProducts(c *fiber.Ctx) error {
	// Parse query parameters
	filter := domain.ProductFilter{
		Category:   c.Query("category"),
		Brand:      c.Query("brand"),
		SearchTerm: c.Query("search"),
	}

	// Parse page and limit
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	filter.Page = page
	filter.Limit = limit

	// Parse is_active filter
	if activeStr := c.Query("is_active"); activeStr != "" {
		active, _ := strconv.ParseBool(activeStr)
		filter.IsActive = &active
	}

	products, total, err := h.productService.ListProducts(c.Context(), filter)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	// Calculate total pages
	totalPages := int(total) / filter.Limit
	if int(total)%filter.Limit > 0 {
		totalPages++
	}

	meta := &utils.Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return utils.SuccessResponseWithMeta(c, products, meta)
}

// UpdateProduct updates an existing product (admin only)
// PUT /api/v1/products/:id
func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	var req models.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	product, err := h.productService.UpdateProduct(c.Context(), id, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, product)
}

// DeleteProduct soft deletes a product (admin only)
// DELETE /api/v1/products/:id
func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.productService.DeleteProduct(c.Context(), id); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, map[string]string{
		"message": "Product deleted successfully",
	})
}
