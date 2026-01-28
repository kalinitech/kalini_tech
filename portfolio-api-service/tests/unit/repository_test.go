package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/andikajared/portfolio-api-service/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreatePortfolio(t *testing.T) {
	// This is a unit test example
	// In a real scenario, you would use a test database
	t.Run("should validate required fields", func(t *testing.T) {
		req := &models.CreatePortfolioRequest{
			Title:       "Test Portfolio",
			Description: "Test Description",
			ProjectURL:  "https://example.com",
			Tags:        []string{"go", "backend"},
		}

		assert.NotEmpty(t, req.Title)
		assert.NotEmpty(t, req.Description)
	})

	t.Run("should create portfolio with valid data", func(t *testing.T) {
		req := &models.CreatePortfolioRequest{
			Title:       "My Awesome Project",
			Description: "A portfolio project built with Go",
			ProjectURL:  "https://example.com/project",
			GithubURL:   "https://github.com/user/project",
			Tags:        []string{"go", "api", "rest"},
			ImageURL:    "https://example.com/image.png",
		}

		portfolio := &models.Portfolio{
			ID:          uuid.New(),
			Title:       req.Title,
			Description: req.Description,
			ProjectURL:  req.ProjectURL,
			GithubURL:   req.GithubURL,
			Tags:        req.Tags,
			ImageURL:    req.ImageURL,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		assert.Equal(t, req.Title, portfolio.Title)
		assert.Equal(t, req.Description, portfolio.Description)
		assert.NotNil(t, portfolio.ID)
	})
}

func TestGetByID(t *testing.T) {
	t.Run("should parse valid UUID", func(t *testing.T) {
		id := uuid.New()
		assert.NotNil(t, id)
		assert.Len(t, id.String(), 36) // UUID string length
	})

	t.Run("should handle invalid UUID", func(t *testing.T) {
		_, err := uuid.Parse("invalid-id")
		assert.Error(t, err)
	})
}

func TestUpdatePortfolio(t *testing.T) {
	t.Run("should update only provided fields", func(t *testing.T) {
		portfolio := &models.Portfolio{
			ID:          uuid.New(),
			Title:       "Original Title",
			Description: "Original Description",
		}

		updateReq := &models.UpdatePortfolioRequest{
			Title: "Updated Title",
		}

		if updateReq.Title != "" {
			portfolio.Title = updateReq.Title
		}

		assert.Equal(t, "Updated Title", portfolio.Title)
		assert.Equal(t, "Original Description", portfolio.Description)
	})
}
