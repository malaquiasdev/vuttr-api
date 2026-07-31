package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func setupObservabilityApp() *fiber.App {
	app := fiber.New()

	app.Use(requestid.New())
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	return app
}

func TestRequestIDHeader(t *testing.T) {
	app := setupObservabilityApp()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	reqID := resp.Header.Get("X-Request-ID")
	if reqID == "" {
		t.Errorf("Expected X-Request-ID header to be set in HTTP response")
	}
}

func TestPrometheusMetricsEndpoint(t *testing.T) {
	app := setupObservabilityApp()

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 OK for GET /metrics, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "go_goroutines") && !strings.Contains(bodyStr, "promhttp_metric_handler_requests_total") {
		t.Errorf("Expected Prometheus metrics output, got: %s", bodyStr)
	}
}
