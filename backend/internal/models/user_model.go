package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user document in MongoDB
type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string             `bson:"email" json:"email" validate:"required,email"`
	PasswordHash string             `bson:"password_hash" json:"-"` // Never expose in JSON
	Roles        []string           `bson:"roles" json:"roles" validate:"required,dive,oneof=user admin"`
	Addresses    []Address          `bson:"addresses,omitempty" json:"addresses,omitempty"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// Address represents an embedded address within the user document
type Address struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Label      string             `bson:"label" json:"label" validate:"required,oneof=home work other"`
	FullName   string             `bson:"full_name" json:"full_name" validate:"required"`
	Phone      string             `bson:"phone" json:"phone" validate:"required"`
	Street     string             `bson:"street" json:"street" validate:"required"`
	City       string             `bson:"city" json:"city" validate:"required"`
	State      string             `bson:"state" json:"state" validate:"required"`
	PostalCode string             `bson:"postal_code" json:"postal_code" validate:"required"`
	Country    string             `bson:"country" json:"country" validate:"required"`
	IsDefault  bool               `bson:"is_default" json:"is_default"`
}

// CreateUserRequest represents the request body for user registration
type CreateUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// LoginRequest represents the request body for user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the response for successful login
type LoginResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}
