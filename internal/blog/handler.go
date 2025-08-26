package blog

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"golang-blog-api/pkg/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(app *fiber.App, authMiddleware *middleware.AuthMiddleware) {
	blogs := app.Group("/api/blogs")
	
	// Public routes
	blogs.Get("/", h.ListBlogs)
	blogs.Get("/search", h.SearchBlogs)
	blogs.Get("/:id", h.GetBlogByID)
	blogs.Get("/slug/:slug", h.GetBlogBySlug)
	
	// Protected routes (require authentication)
	blogs.Post("/", authMiddleware.Authenticate(), h.CreateBlog)
	blogs.Put("/:id", authMiddleware.Authenticate(), h.UpdateBlog)
	blogs.Delete("/:id", authMiddleware.Authenticate(), h.DeleteBlog)
	blogs.Get("/author/:authorID", h.ListBlogsByAuthor)
}

func (h *Handler) CreateBlog(c *fiber.Ctx) error {
	var req CreateBlogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Get author ID from context (set by auth middleware)
	authorID := c.Locals("user_id").(int64)

	blog, err := h.service.CreateBlog(c.Context(), &req, authorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(blog)
}

func (h *Handler) GetBlogByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid blog ID",
		})
	}

	blog, err := h.service.GetBlogByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Blog not found",
		})
	}

	return c.JSON(blog)
}

func (h *Handler) GetBlogBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Slug is required",
		})
	}

	blog, err := h.service.GetBlogBySlug(c.Context(), slug)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Blog not found",
		})
	}

	return c.JSON(blog)
}

func (h *Handler) UpdateBlog(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid blog ID",
		})
	}

	var req UpdateBlogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Get author ID from context (set by auth middleware)
	authorID := c.Locals("user_id").(int64)

	blog, err := h.service.UpdateBlog(c.Context(), id, &req, authorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(blog)
}

func (h *Handler) DeleteBlog(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid blog ID",
		})
	}

	// Get author ID from context (set by auth middleware)
	authorID := c.Locals("user_id").(int64)

	if err := h.service.DeleteBlog(c.Context(), id, authorID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) ListBlogs(c *fiber.Ctx) error {
	limit := 10
	offset := 0
	status := c.Query("status", "")

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	blogs, err := h.service.ListBlogs(c.Context(), limit, offset, status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"blogs": blogs,
		"limit": limit,
		"offset": offset,
		"status": status,
	})
}

func (h *Handler) ListBlogsByAuthor(c *fiber.Ctx) error {
	authorID, err := strconv.ParseInt(c.Params("authorID"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid author ID",
		})
	}

	limit := 10
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	blogs, err := h.service.ListBlogsByAuthor(c.Context(), authorID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"blogs": blogs,
		"author_id": authorID,
		"limit": limit,
		"offset": offset,
	})
}

func (h *Handler) SearchBlogs(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Search query is required",
		})
	}

	limit := 10
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	blogs, err := h.service.SearchBlogs(c.Context(), query, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"blogs": blogs,
		"query": query,
		"limit": limit,
		"offset": offset,
	})
}
