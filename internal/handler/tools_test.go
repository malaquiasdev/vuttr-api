package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/fiber/v2"
)

type mockRepository struct {
	tools []tools.Tool
}

func (m *mockRepository) List(ctx context.Context, tag string) ([]tools.Tool, error) {
	if tag == "" {
		return m.tools, nil
	}

	filtered := make([]tools.Tool, 0)
	for _, t := range m.tools {
		for _, tg := range t.Tags {
			if tg == tag {
				filtered = append(filtered, t)
				break
			}
		}
	}
	return filtered, nil
}

func (m *mockRepository) Create(ctx context.Context, req tools.CreateToolRequest) (*tools.Tool, error) {
	newTool := tools.Tool{
		ID:          len(m.tools) + 1,
		Title:       req.Title,
		Link:        req.Link,
		Description: req.Description,
		Tags:        req.Tags,
	}
	m.tools = append(m.tools, newTool)
	return &newTool, nil
}

func (m *mockRepository) Delete(ctx context.Context, id int) error {
	for i, t := range m.tools {
		if t.ID == id {
			m.tools = append(m.tools[:i], m.tools[i+1:]...)
			return nil
		}
	}
	return tools.ErrToolNotFound
}

func setupApp(repo tools.Repository) *fiber.App {
	app := fiber.New()
	h := handler.NewToolHandler(repo)

	app.Get("/tools", h.ListTools)
	app.Post("/tools", h.CreateTool)
	app.Delete("/tools/:id", h.DeleteTool)

	return app
}

func TestListTools(t *testing.T) {
	repo := &mockRepository{
		tools: []tools.Tool{
			{ID: 1, Title: "Notion", Link: "https://notion.so", Description: "Notes", Tags: []string{"organization", "planning"}},
			{ID: 2, Title: "json-server", Link: "https://github.com/typicode/json-server", Description: "Fake REST API", Tags: []string{"api", "json"}},
		},
	}

	app := setupApp(repo)

	// Test GET /tools (all tools)
	req := httptest.NewRequest(http.MethodGet, "/tools", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var returnedTools []tools.Tool
	json.Unmarshal(body, &returnedTools)

	if len(returnedTools) != 2 {
		t.Errorf("Expected 2 tools, got %d", len(returnedTools))
	}
}

func TestFilterToolsByTag(t *testing.T) {
	repo := &mockRepository{
		tools: []tools.Tool{
			{ID: 1, Title: "Notion", Link: "https://notion.so", Description: "Notes", Tags: []string{"organization", "planning"}},
			{ID: 2, Title: "json-server", Link: "https://github.com/typicode/json-server", Description: "Fake REST API", Tags: []string{"api", "json"}},
		},
	}

	app := setupApp(repo)

	req := httptest.NewRequest(http.MethodGet, "/tools?tag=api", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var returnedTools []tools.Tool
	json.Unmarshal(body, &returnedTools)

	if len(returnedTools) != 1 || returnedTools[0].Title != "json-server" {
		t.Errorf("Expected 1 tool 'json-server', got %v", returnedTools)
	}
}

func TestCreateTool(t *testing.T) {
	repo := &mockRepository{tools: []tools.Tool{}}
	app := setupApp(repo)

	payload := tools.CreateToolRequest{
		Title:       "Fastify",
		Link:        "https://www.fastify.io",
		Description: "Fast web framework",
		Tags:        []string{"web", "node"},
	}

	jsonBytes, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/tools", bytes.NewReader(jsonBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var createdTool tools.Tool
	json.Unmarshal(body, &createdTool)

	if createdTool.ID != 1 || createdTool.Title != "Fastify" {
		t.Errorf("Unexpected created tool: %v", createdTool)
	}
}

func TestDeleteTool(t *testing.T) {
	repo := &mockRepository{
		tools: []tools.Tool{
			{ID: 1, Title: "Notion", Link: "https://notion.so", Description: "Notes", Tags: []string{"organization"}},
		},
	}
	app := setupApp(repo)

	// Delete existing tool
	req := httptest.NewRequest(http.MethodDelete, "/tools/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status 204 No Content, got %d", resp.StatusCode)
	}

	// Delete non-existing tool
	req2 := httptest.NewRequest(http.MethodDelete, "/tools/999", nil)
	resp2, _ := app.Test(req2)
	if resp2.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404 Not Found, got %d", resp2.StatusCode)
	}
}
