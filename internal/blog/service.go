package blog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang-blog-api/internal/common"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

type CreateBlogRequest struct {
	Title   string   `json:"title" validate:"required,min=1,max=200"`
	Content string   `json:"content" validate:"required,min=1"`
	Excerpt string   `json:"excerpt"`
	Tags    []string `json:"tags"`
	Status  string   `json:"status" validate:"omitempty,oneof=draft published archived"`
}

type UpdateBlogRequest struct {
	Title   string   `json:"title" validate:"omitempty,min=1,max=200"`
	Content string   `json:"content" validate:"omitempty,min=1"`
	Excerpt string   `json:"excerpt"`
	Tags    []string `json:"tags"`
	Status  string   `json:"status" validate:"omitempty,oneof=draft published archived"`
}

type BlogResponse struct {
	ID          int64         `json:"id"`
	Title       string        `json:"title"`
	Content     string        `json:"content"`
	Slug        string        `json:"slug"`
	Excerpt     string        `json:"excerpt"`
	AuthorID    int64         `json:"author_id"`
	Author      *UserResponse `json:"author,omitempty"`
	Status      string        `json:"status"`
	Tags        []string      `json:"tags"`
	ViewCount   int           `json:"view_count"`
	PublishedAt *time.Time    `json:"published_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type UserResponse struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (s *Service) CreateBlog(ctx context.Context, req *CreateBlogRequest, authorID int64) (*BlogResponse, error) {
	// Generate slug from title
	slug := generateSlug(req.Title)

	// Check if slug already exists
	exists, err := s.repo.ExistsBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if exists {
		slug = generateUniqueSlug(slug)
	}

	status := req.Status
	if status == "" {
		status = "draft"
	}

	var publishedAt *time.Time
	if status == "published" {
		now := time.Now()
		publishedAt = &now
	}

	blog := &common.Blog{
		Title:       req.Title,
		Content:     req.Content,
		Slug:        slug,
		Excerpt:     req.Excerpt,
		AuthorID:    authorID,
		Status:      status,
		Tags:        common.StringArray(req.Tags),
		PublishedAt: publishedAt,
	}

	if err := s.repo.Create(ctx, blog); err != nil {
		return nil, err
	}

	return s.toBlogResponse(blog), nil
}

func (s *Service) GetBlogByID(ctx context.Context, id int64) (*BlogResponse, error) {
	blog, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Increment view count
	go s.repo.IncrementViewCount(context.Background(), id)

	return s.toBlogResponse(blog), nil
}

func (s *Service) GetBlogBySlug(ctx context.Context, slug string) (*BlogResponse, error) {
	blog, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Increment view count
	go s.repo.IncrementViewCount(context.Background(), blog.ID)

	return s.toBlogResponse(blog), nil
}

func (s *Service) UpdateBlog(ctx context.Context, id int64, req *UpdateBlogRequest, authorID int64) (*BlogResponse, error) {
	blog, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check if user is the author or has admin role
	if blog.AuthorID != authorID {
		return nil, errors.New("unauthorized to update this blog")
	}

	if req.Title != "" {
		blog.Title = req.Title
		// Generate new slug if title changed
		blog.Slug = generateSlug(req.Title)
	}
	if req.Content != "" {
		blog.Content = req.Content
	}
	if req.Excerpt != "" {
		blog.Excerpt = req.Excerpt
	}
	if req.Tags != nil {
		blog.Tags = common.StringArray(req.Tags)
	}
	if req.Status != "" {
		blog.Status = req.Status
		if req.Status == "published" && blog.PublishedAt == nil {
			now := time.Now()
			blog.PublishedAt = &now
		}
	}

	blog.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, blog); err != nil {
		return nil, err
	}

	return s.toBlogResponse(blog), nil
}

func (s *Service) DeleteBlog(ctx context.Context, id int64, authorID int64) error {
	blog, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if user is the author or has admin role
	if blog.AuthorID != authorID {
		return errors.New("unauthorized to delete this blog")
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) ListBlogs(ctx context.Context, limit, offset int, status string) ([]*BlogResponse, error) {
	blogs, err := s.repo.List(ctx, limit, offset, status)
	if err != nil {
		return nil, err
	}

	var responses []*BlogResponse
	for _, blog := range blogs {
		responses = append(responses, s.toBlogResponse(blog))
	}

	return responses, nil
}

func (s *Service) ListBlogsByAuthor(ctx context.Context, authorID int64, limit, offset int) ([]*BlogResponse, error) {
	blogs, err := s.repo.ListByAuthor(ctx, authorID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*BlogResponse
	for _, blog := range blogs {
		responses = append(responses, s.toBlogResponse(blog))
	}

	return responses, nil
}

func (s *Service) SearchBlogs(ctx context.Context, query string, limit, offset int) ([]*BlogResponse, error) {
	blogs, err := s.repo.Search(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*BlogResponse
	for _, blog := range blogs {
		responses = append(responses, s.toBlogResponse(blog))
	}

	return responses, nil
}

func (s *Service) toBlogResponse(blog *common.Blog) *BlogResponse {
	response := &BlogResponse{
		ID:          blog.ID,
		Title:       blog.Title,
		Content:     blog.Content,
		Slug:        blog.Slug,
		Excerpt:     blog.Excerpt,
		AuthorID:    blog.AuthorID,
		Status:      blog.Status,
		Tags:        []string(blog.Tags),
		ViewCount:   blog.ViewCount,
		PublishedAt: blog.PublishedAt,
		CreatedAt:   blog.CreatedAt,
		UpdatedAt:   blog.UpdatedAt,
	}

	// Check if Author has valid data (ID > 0 indicates it's loaded)
	if blog.Author.ID > 0 {
		response.Author = &UserResponse{
			ID:        blog.Author.ID,
			Username:  blog.Author.Username,
			FirstName: blog.Author.FirstName,
			LastName:  blog.Author.LastName,
		}
	}

	return response
}

func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	// Remove special characters
	slug = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, slug)
	// Remove multiple consecutive dashes
	slug = strings.ReplaceAll(slug, "--", "-")
	slug = strings.Trim(slug, "-")
	return slug
}

func generateUniqueSlug(baseSlug string) string {
	timestamp := time.Now().Unix()
	return fmt.Sprintf("%s-%d", baseSlug, timestamp)
}
