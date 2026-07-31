package tools

// Tool represents a developer tool entry in VUTTR.
type Tool struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Link        string   `json:"link"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

// CreateToolRequest represents the JSON request body for creating a tool.
type CreateToolRequest struct {
	Title       string   `json:"title" validate:"required"`
	Link        string   `json:"link" validate:"required,url"`
	Description string   `json:"description" validate:"required"`
	Tags        []string `json:"tags" validate:"required,min=1"`
}
