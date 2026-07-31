package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bossabox-vuttr-api/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func setupSecurityApp(userRepo *mockUserRepository) *fiber.App {
	app := fiber.New()
	authH := handler.NewAuthHandler(userRepo)

	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, OPTIONS",
	}))

	// Global Rate Limiter (Limit = 5 for test)
	globalLimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		},
	})
	app.Use(globalLimiter)

	// Strict Auth Rate Limiter (Limit = 3 for test)
	authLimiter := limiter.New(limiter.Config{
		Max:        3,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		},
	})

	app.Post("/auth/login", authLimiter, authH.Login)
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})

	return app
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	userRepo := &mockUserRepository{}
	app := setupSecurityApp(userRepo)

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"test@example.com","password":"pass"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if xfo := resp.Header.Get("X-Frame-Options"); xfo == "" {
		t.Errorf("Expected X-Frame-Options header to be present")
	}

	if xcto := resp.Header.Get("X-Content-Type-Options"); xcto != "nosniff" {
		t.Errorf("Expected X-Content-Type-Options: nosniff, got %s", xcto)
	}

	if xxss := resp.Header.Get("X-XSS-Protection"); xxss == "" {
		t.Errorf("Expected X-XSS-Protection header to be present")
	}
}

func TestCORSPreflightHeaders(t *testing.T) {
	userRepo := &mockUserRepository{}
	app := setupSecurityApp(userRepo)

	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 204 or 200 for OPTIONS preflight, got %d", resp.StatusCode)
	}

	if allowOrigin := resp.Header.Get("Access-Control-Allow-Origin"); allowOrigin != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin: *, got %s", allowOrigin)
	}
}

func TestAuthRateLimiterMiddleware(t *testing.T) {
	userRepo := &mockUserRepository{}
	app := setupSecurityApp(userRepo)

	payload := `{"email":"test@example.com","password":"pass"}`

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req)
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Errorf("Request %d was unexpectedly rate limited", i+1)
		}
	}

	req4 := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(payload))
	req4.Header.Set("Content-Type", "application/json")
	resp4, err := app.Test(req4)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp4.StatusCode != http.StatusTooManyRequests {
		t.Errorf("Expected status 429 Too Many Requests, got %d", resp4.StatusCode)
	}
}

func TestGlobalRateLimiterMiddleware(t *testing.T) {
	userRepo := &mockUserRepository{}
	app := setupSecurityApp(userRepo)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Errorf("Global request %d was unexpectedly rate limited", i+1)
		}
	}

	req6 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	resp6, err := app.Test(req6)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp6.StatusCode != http.StatusTooManyRequests {
		t.Errorf("Expected status 429 Too Many Requests, got %d", resp6.StatusCode)
	}
}
