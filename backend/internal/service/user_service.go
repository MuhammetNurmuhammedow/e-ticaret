package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/ecommerce-backend/internal/domain"
	"github.com/yourusername/ecommerce-backend/internal/models"
	"github.com/yourusername/ecommerce-backend/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserService handles user business logic
type UserService struct {
	userRepo  domain.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

// NewUserService creates a new user service
func NewUserService(userRepo domain.UserRepository, jwtSecret string, jwtExpiry time.Duration) *UserService {
	return &UserService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

// Register creates a new user account
func (s *UserService) Register(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, utils.NewConflictError("Email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to hash password: %w", err))
	}

	// Create user
	user := &models.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Roles:        []string{"user"},
		Addresses:    []models.Address{},
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to create user: %w", err))
	}

	return user, nil
}

// Login authenticates a user and returns JWT token
func (s *UserService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.NewAppError(utils.ErrCodeInvalidCredentials, "Invalid email or password", nil)
	}

	// Verify password
	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return nil, utils.NewAppError(utils.ErrCodeInvalidCredentials, "Invalid email or password", nil)
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID.Hex(), user.Email, user.Roles, s.jwtSecret, s.jwtExpiry)
	if err != nil {
		return nil, utils.NewInternalError(fmt.Errorf("failed to generate token: %w", err))
	}

	return &models.LoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// GetProfile retrieves user profile by ID
func (s *UserService) GetProfile(ctx context.Context, userID string) (*models.User, error) {
	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, utils.NewBadRequestError("Invalid user ID")
	}

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, utils.NewNotFoundError("User")
	}

	return user, nil
}

// AddAddress adds a new address to user's profile
func (s *UserService) AddAddress(ctx context.Context, userID string, address *models.Address) error {
	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewBadRequestError("Invalid user ID")
	}

	return s.userRepo.AddAddress(ctx, id, address)
}

// UpdateAddress updates an existing address
func (s *UserService) UpdateAddress(ctx context.Context, userID, addressID string, address *models.Address) error {
	uid, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewBadRequestError("Invalid user ID")
	}

	aid, err := primitive.ObjectIDFromHex(addressID)
	if err != nil {
		return utils.NewBadRequestError("Invalid address ID")
	}

	return s.userRepo.UpdateAddress(ctx, uid, aid, address)
}

// DeleteAddress removes an address from user's profile
func (s *UserService) DeleteAddress(ctx context.Context, userID, addressID string) error {
	uid, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewBadRequestError("Invalid user ID")
	}

	aid, err := primitive.ObjectIDFromHex(addressID)
	if err != nil {
		return utils.NewBadRequestError("Invalid address ID")
	}

	return s.userRepo.DeleteAddress(ctx, uid, aid)
}
