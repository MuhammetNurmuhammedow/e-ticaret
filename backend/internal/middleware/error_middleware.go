package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
	"go.uber.org/zap"
)

// ErrorMiddleware handles errors and converts them to standardized responses
func ErrorMiddleware(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Recover from panics
		defer func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered",
					zap.Any("error", r),
					zap.String("path", c.Path()),
					zap.String("method", c.Method()),
				)

				_ = utils.ErrorResponse(c, utils.NewInternalError(nil))
			}
		}()

		// Process request
		err := c.Next()

		// If no error, continue
		if err == nil {
			return nil
		}

		// Type assertion to check if it's an AppError
		if appErr, ok := err.(*utils.AppError); ok {
			// Log error (but don't expose internal details)
			if appErr.Err != nil {
				logger.Error("Application error",
					zap.String("code", string(appErr.Code)),
					zap.String("message", appErr.Message),
					zap.Error(appErr.Err),
					zap.String("path", c.Path()),
				)
			}

			return utils.ErrorResponse(c, appErr)
		}

		// For Fiber errors, convert to AppError
		if fiberErr, ok := err.(*fiber.Error); ok {
			logger.Warn("Fiber error",
				zap.Int("status", fiberErr.Code),
				zap.String("message", fiberErr.Message),
				zap.String("path", c.Path()),
			)

			var appErr *utils.AppError
			switch fiberErr.Code {
			case fiber.StatusBadRequest:
				appErr = utils.NewBadRequestError(fiberErr.Message)
			case fiber.StatusUnauthorized:
				appErr = utils.NewUnauthorizedError(fiberErr.Message)
			case fiber.StatusNotFound:
				appErr = utils.NewNotFoundError("Resource")
			default:
				appErr = utils.NewInternalError(fiberErr)
			}

			return utils.ErrorResponse(c, appErr)
		}

		// Unknown error type - log and return generic error
		logger.Error("Unknown error",
			zap.Error(err),
			zap.String("path", c.Path()),
			zap.String("method", c.Method()),
		)

		return utils.ErrorResponse(c, utils.NewInternalError(err))
	}
}
