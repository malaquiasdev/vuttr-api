package handler

import (
	"errors"
	"strconv"

	"bossabox-vuttr-api/internal/tools"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type ToolHandler struct {
	repo     tools.Repository
	validate *validator.Validate
}

func NewToolHandler(repo tools.Repository) *ToolHandler {
	return &ToolHandler{
		repo:     repo,
		validate: validator.New(),
	}
}

// ListTools godoc
// @Summary      List or search tools
// @Description  Retrieve registered tools, optionally filtered by tag or full-text search term
// @Tags         tools
// @Produce      json
// @Param        tag  query     string  false  "Filter tools by exact tag name"
// @Param        q    query     string  false  "Full-text search query term across title, description, and tags"
// @Success      200  {array}   tools.Tool
// @Failure      500  {object}  map[string]string
// @Router       /tools [get]
func (h *ToolHandler) ListTools(c *fiber.Ctx) error {
	tag := c.Query("tag")
	search := c.Query("q")

	toolsList, err := h.repo.List(c.Context(), tag, search)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list tools",
		})
	}

	return c.JSON(toolsList)
}

// CreateTool godoc
// @Summary      Create a new tool
// @Description  Register a new tool record in the repository (Requires JWT Authentication)
// @Tags         tools
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        tool  body       tools.CreateToolRequest  true  "Tool payload"
// @Success      201   {object}   tools.Tool
// @Failure      400   {object}   map[string]string
// @Failure      401   {object}   map[string]string
// @Failure      500   {object}   map[string]string
// @Router       /tools [post]
func (h *ToolHandler) CreateTool(c *fiber.Ctx) error {
	var req tools.CreateToolRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON payload",
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	tool, err := h.repo.Create(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create tool",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(tool)
}

// DeleteTool godoc
// @Summary      Delete a tool by ID
// @Description  Remove a registered tool record from the database (Requires JWT Authentication)
// @Tags         tools
// @Security     BearerAuth
// @Param        id   path      int  true  "Tool ID"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /tools/{id} [delete]
func (h *ToolHandler) DeleteTool(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid tool ID",
		})
	}

	if err := h.repo.Delete(c.Context(), id); err != nil {
		if errors.Is(err, tools.ErrToolNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "tool not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete tool",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
