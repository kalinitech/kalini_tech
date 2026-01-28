package models

import (
	"time"

	"github.com/google/uuid"
)

// Portfolio represents a user's portfolio entry
type Portfolio struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ProjectURL  string    `json:"project_url"`
	GithubURL   string    `json:"github_url"`
	Tags        []string  `json:"tags"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreatePortfolioRequest is the request payload for creating a portfolio
type CreatePortfolioRequest struct {
	Title       string   `json:"title" binding:"required,min=1,max=255"`
	Description string   `json:"description" binding:"required,min=1,max=2000"`
	ProjectURL  string   `json:"project_url" binding:"required,url"`
	GithubURL   string   `json:"github_url" binding:"url"`
	Tags        []string `json:"tags" binding:"required,min=1"`
	ImageURL    string   `json:"image_url" binding:"url"`
}

// UpdatePortfolioRequest is the request payload for updating a portfolio
type UpdatePortfolioRequest struct {
	Title       string   `json:"title" binding:"min=1,max=255"`
	Description string   `json:"description" binding:"min=1,max=2000"`
	ProjectURL  string   `json:"project_url" binding:"url"`
	GithubURL   string   `json:"github_url" binding:"url"`
	Tags        []string `json:"tags" binding:"min=1"`
	ImageURL    string   `json:"image_url" binding:"url"`
}

// APIResponse is the generic API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// PaginationParams holds pagination parameters
type PaginationParams struct {
	Page     int
	PageSize int
}

// PaginatedResponse holds paginated data
type PaginatedResponse struct {
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Items    interface{} `json:"items"`
}
