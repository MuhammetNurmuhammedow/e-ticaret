package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
)

// RateLimitConfig holds configuration for rate limiting
type RateLimitConfig struct {
	RedisClient *redis.Client
	MaxRequests int
	Window      time.Duration
}

// RateLimitMiddleware implements Redis-based rate limiting
func RateLimitMiddleware(config RateLimitConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Use IP address as the key (in production, consider using user ID for authenticated requests)
		ip := c.IP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// Increment the counter
		pipe := config.RedisClient.Pipeline()
		incr := pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, config.Window)
		_, err := pipe.Exec(ctx)

		if err != nil {
			// On Redis error, allow the request (fail open)
			return c.Next()
		}

		count := incr.Val()

		// Set rate limit headers
		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", config.MaxRequests))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", max(0, config.MaxRequests-int(count))))

		// Check if limit exceeded
		if count > int64(config.MaxRequests) {
			return utils.ErrorResponse(c, &utils.AppError{
				Code:    "RATE_LIMIT_EXCEEDED",
				Message: "Too many requests, please try again later",
			})
		}

		return c.Next()
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
