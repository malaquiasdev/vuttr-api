package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bossabox-vuttr-api/internal/auth"
	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/middleware"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepository struct {
	users []auth.User
}

func (m *mockUserRepository) CreateUser(ctx context.Context, email, passwordHash string) (*auth.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return nil, auth.ErrDuplicateEmail
		}
	}

	user := auth.User{
		ID:           len(m.users) + 1,
		Email:        email,
		PasswordHash: passwordHash,
	}
	m.users = append(m.users, user)
	return &user, nil
}

func (m *mockUserRepository) GetUserByEmail(ctx context.Context, email string) (*auth.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return &u, nil
		}
	}
	return nil, auth.ErrUserNotFound
}

func setupAuthApp(userRepo auth.Repository, toolRepo tools.Repository) *fiber.App {
	app := fiber.New()
	authH := handler.NewAuthHandler(userRepo)
	toolH := handler.NewToolHandler(toolRepo)

	app.Post("/auth/register", authH.Register)
	app.Post("/auth/login", authH.Login)

	protected := app.Group("/", middleware.Protected())
	protected.Post("/tools", toolH.CreateTool)
	protected.Delete("/tools/:id", toolH.DeleteTool)

	return app
}

func TestUserRegistrationValidation_TableDriven(t *testing.T) {
	userRepo := &mockUserRepository{}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	tests := []struct {
		name           string
		payload        string
		expectedStatus int
	}{
		{
			name:           "Valid Registration",
			payload:        `{"email":"valid@example.com","password":"secretpassword"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Missing Email",
			payload:        `{"password":"secretpassword"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid Email Format",
			payload:        `{"email":"not-an-email","password":"secretpassword"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Short Password (< 6 chars)",
			payload:        `{"email":"user@example.com","password":"123"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Malformed JSON",
			payload:        `{"email":"user@example.com",password:`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(tt.payload))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to execute request: %v", err)
			}

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}

func TestUserLoginValidation_TableDriven(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	userRepo := &mockUserRepository{
		users: []auth.User{
			{ID: 1, Email: "registered@example.com", PasswordHash: string(hash)},
		},
	}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	tests := []struct {
		name           string
		payload        string
		expectedStatus int
	}{
		{
			name:           "Valid Login",
			payload:        `{"email":"registered@example.com","password":"correctpassword"}`,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Incorrect Password",
			payload:        `{"email":"registered@example.com","password":"wrongpassword"}`,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Non-Existent Email",
			payload:        `{"email":"nonexistent@example.com","password":"correctpassword"}`,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid Email Format",
			payload:        `{"email":"invalid-email-format","password":"correctpassword"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing Password",
			payload:        `{"email":"registered@example.com"}`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(tt.payload))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to execute request: %v", err)
			}

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}

func TestProtectedRoutesAuthValidation_TableDriven(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key")

	hash, _ := bcrypt.GenerateFromPassword([]byte("secretpass"), bcrypt.DefaultCost)
	userRepo := &mockUserRepository{
		users: []auth.User{
			{ID: 10, Email: "authed@example.com", PasswordHash: string(hash)},
		},
	}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	validToken, _ := auth.GenerateToken(10, "authed@example.com")

	// Generate expired token
	expiredClaims := auth.JWTClaims{
		UserID: 10,
		Email:  "authed@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	expiredToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte("test-secret-key"))

	// Generate token signed with wrong secret key
	invalidKeyToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte("wrong-secret-key"))

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "Valid Bearer Token",
			authHeader:     "Bearer " + validToken,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Missing Authorization Header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid Header Format (No Bearer prefix)",
			authHeader:     validToken,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Expired Token",
			authHeader:     "Bearer " + expiredToken,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid HMAC Secret Signature",
			authHeader:     "Bearer " + invalidKeyToken,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	payload := `{"title":"Test Tool","link":"https://example.com","description":"Desc","tags":["test"]}`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/tools", bytes.NewBufferString(payload))
			req.Header.Set("Content-Type", "application/json")
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to execute request: %v", err)
			}

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}
