package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bossabox-vuttr-api/internal/handler"
	"bossabox-vuttr-api/internal/tools"

	"github.com/gofiber/fiber/v2"
)

type mockRepository struct {
	tools []tools.Tool
}

func (m *mockRepository) List(ctx context.Context, tag string, search string) ([]tools.Tool, error) {
	filtered := make([]tools.Tool, 0)
	for _, t := range m.tools {
		if tag != "" {
			hasTag := false
			for _, tg := range t.Tags {
				if tg == tag {
					hasTag = true
					break
				}
			}
			if !hasTag {
				continue
			}
		}

		if search != "" {
			searchLower := strings.ToLower(search)
			matches := strings.Contains(strings.ToLower(t.Title), searchLower) ||
				strings.Contains(strings.ToLower(t.Description), searchLower)
			if !matches {
				for _, tg := range t.Tags {
					if strings.Contains(strings.ToLower(tg), searchLower) {
						matches = true
						break
					}
				}
			}
			if !matches {
				continue
			}
		}

		filtered = append(filtered, t)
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

func TestFullTextSearchTools_TableDriven(t *testing.T) {
	repo := &mockRepository{
		tools: []tools.Tool{
			{ID: 1, Title: "Notion", Link: "https://notion.so", Description: "Notes and organization tool", Tags: []string{"organization", "planning"}},
			{ID: 2, Title: "json-server", Link: "https://github.com/typicode/json-server", Description: "Fake REST API mock server", Tags: []string{"api", "json"}},
			{ID: 3, Title: "Fastify", Link: "https://fastify.io", Description: "Extremely fast web framework", Tags: []string{"web", "node"}},
		},
	}

	app := setupApp(repo)

	tests := []struct {
		name          string
		query         string
		expectedCount int
		expectedTitle string
	}{
		{
			name:          "Search by Title Substring ('Notion')",
			query:         "?q=notion",
			expectedCount: 1,
			expectedTitle: "Notion",
		},
		{
			name:          "Search by Description Substring ('mock server')",
			query:         "?q=mock%20server",
			expectedCount: 1,
			expectedTitle: "json-server",
		},
		{
			name:          "Search by Tag Substring ('node')",
			query:         "?q=node",
			expectedCount: 1,
			expectedTitle: "Fastify",
		},
		{
			name:          "Search Non-Existent Term ('unknown')",
			query:         "?q=unknown",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tools"+tt.query, nil)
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

			if len(returnedTools) != tt.expectedCount {
				t.Errorf("Expected %d tools, got %d", tt.expectedCount, len(returnedTools))
			}

			if tt.expectedCount > 0 && returnedTools[0].Title != tt.expectedTitle {
				t.Errorf("Expected tool title '%s', got '%s'", tt.expectedTitle, returnedTools[0].Title)
			}
		})
	}
}

func TestCreateToolValidation_TableDriven(t *testing.T) {
	repo := &mockRepository{tools: []tools.Tool{}}
	app := setupApp(repo)

	tests := []struct {
		name           string
		payload        string
		expectedStatus int
	}{
		{
			name:           "Valid Tool Payload",
			payload:        `{"title":"Fastify","link":"https://www.fastify.io","description":"Fast web framework","tags":["web","node"]}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Missing Title",
			payload:        `{"link":"https://www.fastify.io","description":"Fast web framework","tags":["web"]}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid URL Link Format",
			payload:        `{"title":"Fastify","link":"not-a-valid-url","description":"Fast web framework","tags":["web"]}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Empty Tags Array",
			payload:        `{"title":"Fastify","link":"https://www.fastify.io","description":"Fast web framework","tags":[]}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Malformed JSON Payload",
			payload:        `{"title":"Fastify", link:`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/tools", bytes.NewBufferString(tt.payload))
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

func TestDeleteTool_TableDriven(t *testing.T) {
	repo := &mockRepository{
		tools: []tools.Tool{
			{ID: 1, Title: "Notion", Link: "https://notion.so", Description: "Notes", Tags: []string{"organization"}},
		},
	}
	app := setupApp(repo)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "Delete Existing Tool (ID 1)",
			path:           "/tools/1",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "Delete Non-Existent Tool (ID 999)",
			path:           "/tools/999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Invalid Non-Numeric ID Parameter",
			path:           "/tools/invalid-id",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid Negative ID Parameter",
			path:           "/tools/-10",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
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
