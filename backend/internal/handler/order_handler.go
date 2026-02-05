package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/internal/service"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
)

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	orderService *service.OrderService
	validator    *validator.Validate
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		validator:    validator.New(),
	}
}

// CreateOrder handles checkout and order creation
// POST /api/v1/orders/checkout
func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return utils.ErrorResponse(c, utils.NewUnauthorizedError("Unauthorized"))
	}

	var req models.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	order, err := h.orderService.CreateOrder(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.CreatedResponse(c, order)
}

// GetOrder retrieves an order by ID
// GET /api/v1/orders/:id
func (h *OrderHandler) GetOrder(c *fiber.Ctx) error {
	id := c.Params("id")

	order, err := h.orderService.GetOrder(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, order)
}

// GetUserOrders retrieves all orders for the authenticated user
// GET /api/v1/orders
func (h *OrderHandler) GetUserOrders(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return utils.ErrorResponse(c, utils.NewUnauthorizedError("Unauthorized"))
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	orders, total, err := h.orderService.GetUserOrders(c.Context(), userID, page, limit)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	meta := &utils.Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return utils.SuccessResponseWithMeta(c, orders, meta)
}

// UpdateOrderStatus updates the status of an order (admin only)
// PATCH /api/v1/orders/:id/status
func (h *OrderHandler) UpdateOrderStatus(c *fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		Status models.OrderStatus `json:"status" validate:"required,oneof=pending paid shipped delivered cancelled"`
	}

	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, req.Status); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, map[string]string{
		"message": "Order status updated successfully",
	})
}
