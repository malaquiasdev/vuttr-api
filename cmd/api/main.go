package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "bossabox-vuttr-api/docs"
	"bossabox-vuttr-api/internal/auth"
	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/middleware"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// @title                      VUTTR (Very Useful Tools to Remember) API
// @version                    1.0
// @description                Backend API for managing developer tools with JWT authentication, OWASP hardening, global rate limiting, and OpenAPI documentation.
// @host                       localhost:3000
// @BasePath                   /
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Enter your bearer token in the format: Bearer <token>
func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://vuttr_user:vuttr_password@localhost:5432/vuttr_db?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Printf("Warning: Database ping failed: %v\n", err)
	}

	// Repositories
	toolRepo := tools.NewRepository(dbPool)
	authRepo := auth.NewRepository(dbPool)

	// Handlers
	toolHandler := handler.NewToolHandler(toolRepo)
	authHandler := handler.NewAuthHandler(authRepo)

	app := fiber.New(fiber.Config{
		AppName:               "VUTTR API",
		DisableStartupMessage: false,
		ServerHeader:          "VUTTR-API",
	})

	// Security & Observability Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, OPTIONS",
	}))

	// Global Rate Limiter Middleware (100 requests per minute per IP)
	globalRateLimiter := limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		},
	})
	app.Use(globalRateLimiter)

	// Strict Rate Limiter for Authentication Endpoints (10 requests per minute per IP)
	authRateLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		},
	})

	// Auth routes (Public with Strict Auth Rate Limiting)
	app.Post("/auth/register", authRateLimiter, authHandler.Register)
	app.Post("/auth/login", authRateLimiter, authHandler.Login)

	// Tool routes (Public read-only)
	app.Get("/tools", toolHandler.ListTools)

	// Protected tool routes (JWT Required)
	protected := app.Group("/", middleware.Protected())
	protected.Post("/tools", toolHandler.CreateTool)
	protected.Delete("/tools/:id", toolHandler.DeleteTool)

	// Swagger UI
	app.Get("/api-docs/*", fiberSwagger.HandlerDefault)

	// Graceful shutdown channel
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Server listening on port :%s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Printf("Server shut down: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server gracefully...")

	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited cleanly.")
}
