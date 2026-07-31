package auth

import "time"

// User represents a user account record in VUTTR.
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest represents the JSON payload for user registration.
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginRequest represents the JSON payload for user login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse represents the JSON payload returned on successful authentication.
type AuthResponse struct {
	Token string `json:"token"`
}

// UserResponse represents the sanitized public user response object.
type UserResponse struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}
