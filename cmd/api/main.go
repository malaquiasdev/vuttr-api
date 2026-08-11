package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "bossabox-vuttr-api/docs"
	"bossabox-vuttr-api/internal/auth"
	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/middleware"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	fiberSwagger "github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// @title                      VUTTR (Very Useful Tools to Remember) API
// @version                    1.0
// @description                Backend API for managing developer tools with JWT authentication, OWASP hardening, structured slog JSON logging, Prometheus metrics, database migrations, and OpenAPI documentation.
// @host                       localhost:3000
// @BasePath                   /
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Enter your bearer token in the format: Bearer <token>
func main() {
	// Initialize Structured JSON Logger (slog)
	jsonLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(jsonLogger)

	if os.Getenv("JWT_SECRET") == "" {
		slog.Error("JWT_SECRET environment variable is required but not set")
		os.Exit(1)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://vuttr_user:vuttr_password@localhost:5432/vuttr_db?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Automatic Database Migrations via golang-migrate
	m, err := migrate.New("file://migrations", dbURL)
	if err != nil {
		slog.Error("Failed to initialize database migration runner", "error", err)
		os.Exit(1)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		slog.Error("Failed to execute database migrations", "error", err)
		os.Exit(1)
	}
	slog.Info("Database migrations applied successfully")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("Unable to connect to database pool", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		slog.Warn("Database ping warning", "error", err)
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

	// Tracing & Observability Middleware
	app.Use(requestid.New())
	app.Use(recover.New())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, OPTIONS",
	}))

	// Structured slog HTTP Request Logging Middleware
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		reqID := c.GetRespHeader("X-Request-ID")

		slog.Info("HTTP Request",
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", c.Response().StatusCode()),
			slog.Duration("latency", latency),
			slog.String("ip", c.IP()),
			slog.String("request_id", reqID),
		)

		return err
	})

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

	// Prometheus Metrics Endpoint (GET /metrics)
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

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
		slog.Info("Server listening", slog.String("port", port))
		if err := app.Listen(":" + port); err != nil {
			log.Printf("Server shut down: %v", err)
		}
	}()

	<-quit
	slog.Info("Shutting down server gracefully...")

	if err := app.Shutdown(); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited cleanly.")
}
