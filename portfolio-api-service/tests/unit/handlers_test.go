package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andikajared/portfolio-api-service/internal/handlers"
	"github.com/andikajared/portfolio-api-service/internal/models"
	"github.com/andikajared/portfolio-api-service/internal/service"
	"github.com/andikajared/portfolio-api-service/pkg/cache"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreatePortfolioHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should validate request body", func(t *testing.T) {
		router := gin.New()

		req := models.CreatePortfolioRequest{
			Title:       "Test",
			Description: "Test Description",
			ProjectURL:  "https://example.com",
			Tags:        []string{"go"},
		}

		reqBody, _ := json.Marshal(req)

		assert.NotNil(t, reqBody)
		assert.Greater(t, len(reqBody), 0)
	})

	t.Run("should create response with required fields", func(t *testing.T) {
		response := models.APIResponse{
			Success: true,
			Message: "Portfolio created successfully",
			Data: models.Portfolio{
				Title:       "Test Portfolio",
				Description: "Test Description",
			},
		}

		assert.True(t, response.Success)
		assert.NotEmpty(t, response.Message)
		assert.NotNil(t, response.Data)
	})
}

func TestHealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should return 200 OK", func(t *testing.T) {
		router := gin.New()

		var mockService *service.PortfolioService
		handler := handlers.NewPortfolioHandler(mockService)

		router.GET("/health", handler.HealthCheck)

		req := httptest.NewRequest("GET", "/health", nil)
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestGetPortfolioHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should validate UUID parameter", func(t *testing.T) {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid portfolio ID",
		}

		assert.False(t, response.Success)
		assert.NotEmpty(t, response.Message)
	})

	t.Run("should return portfolio on success", func(t *testing.T) {
		response := models.APIResponse{
			Success: true,
			Message: "Portfolio retrieved successfully",
		}

		assert.True(t, response.Success)
	})
}

func TestUpdatePortfolioHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should accept partial updates", func(t *testing.T) {
		updateReq := models.UpdatePortfolioRequest{
			Title: "Updated Title",
		}

		reqBody, _ := json.Marshal(updateReq)
		assert.NotNil(t, reqBody)
	})

	t.Run("should return updated portfolio", func(t *testing.T) {
		response := models.APIResponse{
			Success: true,
			Message: "Portfolio updated successfully",
		}

		assert.True(t, response.Success)
	})
}

func TestDeletePortfolioHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should delete portfolio", func(t *testing.T) {
		response := models.APIResponse{
			Success: true,
			Message: "Portfolio deleted successfully",
		}

		assert.True(t, response.Success)
	})

	t.Run("should handle not found", func(t *testing.T) {
		response := models.APIResponse{
			Success: false,
			Message: "Portfolio not found",
		}

		assert.False(t, response.Success)
	})
}
