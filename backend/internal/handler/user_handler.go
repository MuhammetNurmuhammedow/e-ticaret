package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/internal/service"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	userService *service.UserService
	validator   *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.New(),
	}
}

// Register handles user registration
// POST /api/v1/auth/register
func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	user, err := h.userService.Register(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.CreatedResponse(c, user)
}

// Login handles user authentication
// POST /api/v1/auth/login
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	loginResp, err := h.userService.Login(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, loginResp)
}

// GetProfile retrieves the authenticated user's profile
// GET /api/v1/users/profile
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return utils.ErrorResponse(c, utils.NewUnauthorizedError("Unauthorized"))
	}

	user, err := h.userService.GetProfile(c.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.SuccessResponse(c, user)
}

// AddAddress adds a new address to user's profile
// POST /api/v1/users/addresses
func (h *UserHandler) AddAddress(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return utils.ErrorResponse(c, utils.NewUnauthorizedError("Unauthorized"))
	}

	var address models.Address
	if err := c.BodyParser(&address); err != nil {
		return utils.ErrorResponse(c, utils.NewBadRequestError("Invalid request body"))
	}

	if err := h.validator.Struct(&address); err != nil {
		return utils.ErrorResponse(c, utils.NewValidationError("Validation failed", map[string]interface{}{
			"errors": err.Error(),
		}))
	}

	if err := h.userService.AddAddress(c.Context(), userID, &address); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return utils.ErrorResponse(c, appErr)
		}
		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}

	return utils.CreatedResponse(c, map[string]string{
		"message": "Address added successfully",
	})
}
