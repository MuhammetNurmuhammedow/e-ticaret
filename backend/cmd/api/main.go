package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ecommerce-backend/internal/config"
	"github.com/yourusername/ecommerce-backend/internal/handler"
	"github.com/yourusername/ecommerce-backend/internal/middleware"
	"github.com/yourusername/ecommerce-backend/internal/repository"
	"github.com/yourusername/ecommerce-backend/internal/service"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	var zapLogger *zap.Logger
	if cfg.Server.Env == "production" {
		zapLogger, _ = zap.NewProduction()
	} else {
		zapLogger, _ = zap.NewDevelopment()
	}
	defer zapLogger.Sync()

	// Initialize MongoDB
	mongoClient, err := connectMongoDB(cfg.MongoDB.URI)
	if err != nil {
		zapLogger.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}
	defer disconnectMongoDB(mongoClient)

	db := mongoClient.Database(cfg.MongoDB.Database)

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		zapLogger.Warn("Failed to connect to Redis", zap.Error(err))
	} else {
		zapLogger.Info("Connected to Redis successfully")
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Ensure indexes
	zapLogger.Info("Creating database indexes...")
	if err := ensureIndexes(context.Background(), userRepo, productRepo, orderRepo); err != nil {
		zapLogger.Fatal("Failed to create indexes", zap.Error(err))
	}

	// Initialize services
	userService := service.NewUserService(userRepo, cfg.JWT.Secret, cfg.JWT.Expiry)
	productService := service.NewProductService(productRepo)
	orderService := service.NewOrderService(orderRepo, productRepo, userRepo, mongoClient)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INTERNAL_SERVER_ERROR",
					"message": "An internal error occurred",
				},
			})
		},
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.Origins[0], // e.g., "http://localhost:3000"
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	// Error handling middleware
	app.Use(middleware.ErrorMiddleware(zapLogger))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API v1 routes
	api := app.Group("/api/v1")

	// Rate limiting
	if redisClient != nil {
		api.Use(middleware.RateLimitMiddleware(middleware.RateLimitConfig{
			RedisClient: redisClient,
			MaxRequests: cfg.RateLimit.Requests,
			Window:      cfg.RateLimit.Window,
		}))
	}

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", userHandler.Register)
	auth.Post("/login", userHandler.Login)

	// User routes (protected)
	users := api.Group("/users")
	users.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	users.Get("/profile", userHandler.GetProfile)
	users.Post("/addresses", userHandler.AddAddress)

	// Product routes
	products := api.Group("/products")
	products.Get("/", productHandler.ListProducts)
	products.Get("/:id", productHandler.GetProduct)

	// Admin-only product routes
	productsAdmin := products.Use(middleware.AuthMiddleware(cfg.JWT.Secret), middleware.RequireRole("admin"))
	productsAdmin.Post("/", productHandler.CreateProduct)
	productsAdmin.Put("/:id", productHandler.UpdateProduct)
	productsAdmin.Delete("/:id", productHandler.DeleteProduct)

	// Order routes (protected)
	orders := api.Group("/orders")
	orders.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	orders.Post("/checkout", orderHandler.CreateOrder)
	orders.Get("/", orderHandler.GetUserOrders)
	orders.Get("/:id", orderHandler.GetOrder)

	// Admin-only order routes
	ordersAdmin := orders.Use(middleware.RequireRole("admin"))
	ordersAdmin.Patch("/:id/status", orderHandler.UpdateOrderStatus)

	// Start server
	zapLogger.Info("Starting server", zap.String("port", cfg.Server.Port))

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.Server.Port); err != nil {
			zapLogger.Fatal("Server error", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zapLogger.Info("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		zapLogger.Error("Server shutdown error", zap.Error(err))
	}

	zapLogger.Info("Server stopped")
}

func connectMongoDB(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return client, nil
}

func disconnectMongoDB(client *mongo.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		log.Printf("Error disconnecting from MongoDB: %v", err)
	}
}

func ensureIndexes(ctx context.Context, userRepo *repository.UserRepositoryImpl, productRepo *repository.ProductRepositoryImpl, orderRepo *repository.OrderRepositoryImpl) error {
	if err := userRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := productRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := orderRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	return nil
}
