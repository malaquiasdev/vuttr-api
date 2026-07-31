package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"bossabox-vuttr-api/internal/auth"
	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/middleware"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/fiber/v2"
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

func TestUserRegistrationAndLogin(t *testing.T) {
	userRepo := &mockUserRepository{}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	// 1. Register User
	regPayload := auth.RegisterRequest{
		Email:    "user@example.com",
		Password: "password123",
	}
	regBytes, _ := json.Marshal(regPayload)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(regBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute register request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d", resp.StatusCode)
	}

	// 2. Duplicate Registration (Conflict)
	reqDup := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(regBytes))
	reqDup.Header.Set("Content-Type", "application/json")
	respDup, _ := app.Test(reqDup)
	if respDup.StatusCode != http.StatusConflict {
		t.Errorf("Expected status 409 Conflict, got %d", respDup.StatusCode)
	}

	// 3. Login User
	loginPayload := auth.LoginRequest{
		Email:    "user@example.com",
		Password: "password123",
	}
	loginBytes, _ := json.Marshal(loginPayload)

	reqLogin := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(loginBytes))
	reqLogin.Header.Set("Content-Type", "application/json")

	respLogin, err := app.Test(reqLogin)
	if err != nil {
		t.Fatalf("Failed to execute login request: %v", err)
	}

	if respLogin.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", respLogin.StatusCode)
	}

	body, _ := io.ReadAll(respLogin.Body)
	var authResp auth.AuthResponse
	json.Unmarshal(body, &authResp)

	if authResp.Token == "" {
		t.Errorf("Expected non-empty JWT token string")
	}
}

func TestProtectedRouteWithoutToken(t *testing.T) {
	userRepo := &mockUserRepository{}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	// Attempt POST /tools without Authorization header
	toolPayload := tools.CreateToolRequest{
		Title:       "Unprotected Tool",
		Link:        "https://example.com",
		Description: "Should be blocked",
		Tags:        []string{"test"},
	}
	toolBytes, _ := json.Marshal(toolPayload)

	req := httptest.NewRequest(http.MethodPost, "/tools", bytes.NewReader(toolBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status 401 Unauthorized, got %d", resp.StatusCode)
	}
}

func TestProtectedRouteWithValidToken(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secretpass"), bcrypt.DefaultCost)
	userRepo := &mockUserRepository{
		users: []auth.User{
			{ID: 10, Email: "authed@example.com", PasswordHash: string(hash)},
		},
	}
	toolRepo := &mockRepository{}
	app := setupAuthApp(userRepo, toolRepo)

	// Generate valid token for user
	token, err := auth.GenerateToken(10, "authed@example.com")
	if err != nil {
		t.Fatalf("Failed to generate test token: %v", err)
	}

	// Attempt POST /tools with valid Bearer token
	toolPayload := tools.CreateToolRequest{
		Title:       "Protected Tool",
		Link:        "https://example.com",
		Description: "Should pass with token",
		Tags:        []string{"security"},
	}
	toolBytes, _ := json.Marshal(toolPayload)

	req := httptest.NewRequest(http.MethodPost, "/tools", bytes.NewReader(toolBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d", resp.StatusCode)
	}
}
