package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
)

// AuthMiddleware validates JWT tokens and injects user context
func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.ErrorResponse(c, utils.NewUnauthorizedError("Missing authorization header"))
		}

		// Expected format: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return utils.ErrorResponse(c, utils.NewUnauthorizedError("Invalid authorization header format"))
		}

		tokenString := parts[1]

		// Validate the token
		claims, err := utils.ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			return utils.ErrorResponse(c, utils.NewUnauthorizedError("Invalid or expired token"))
		}

		// Inject user information into context
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("roles", claims.Roles)
		c.Locals("claims", claims)

		return c.Next()
	}
}

// RequireRole checks if the user has a specific role
func RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(*utils.Claims)
		if !ok {
			return utils.ErrorResponse(c, utils.NewUnauthorizedError("Unauthorized"))
		}

		if !claims.HasRole(role) {
			return utils.ErrorResponse(c, utils.NewAppError(
				utils.ErrCodeForbidden,
				"Insufficient permissions",
				nil,
			))
		}

		return c.Next()
	}
}

// OptionalAuth validates JWT if present but doesn't require it
func OptionalAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			claims, err := utils.ValidateJWT(parts[1], jwtSecret)
			if err == nil {
				c.Locals("userID", claims.UserID)
				c.Locals("email", claims.Email)
				c.Locals("roles", claims.Roles)
				c.Locals("claims", claims)
			}
		}

		return c.Next()
	}
}
