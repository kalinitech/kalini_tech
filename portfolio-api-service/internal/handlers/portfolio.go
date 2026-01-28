package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/andikajared/portfolio-api-service/internal/models"
	"github.com/andikajared/portfolio-api-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PortfolioHandler handles portfolio HTTP requests
type PortfolioHandler struct {
	service *service.PortfolioService
}

// NewPortfolioHandler creates a new portfolio handler
func NewPortfolioHandler(service *service.PortfolioService) *PortfolioHandler {
	return &PortfolioHandler{
		service: service,
	}
}

// CreatePortfolio handles POST /api/v1/portfolios
func (h *PortfolioHandler) CreatePortfolio(c *gin.Context) {
	var req models.CreatePortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid request",
			Error:   err.Error(),
		})
		return
	}

	portfolio, err := h.service.CreatePortfolio(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to create portfolio",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Portfolio created successfully",
		Data:    portfolio,
	})
}

// GetPortfolio handles GET /api/v1/portfolios/:id
func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid portfolio ID",
			Error:   err.Error(),
		})
		return
	}

	portfolio, err := h.service.GetPortfolioByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "Portfolio not found",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Portfolio retrieved successfully",
		Data:    portfolio,
	})
}

// GetPortfolios handles GET /api/v1/portfolios
func (h *PortfolioHandler) GetPortfolios(c *gin.Context) {
	page := 1
	pageSize := 10

	if p := c.Query("page"); p != "" {
		if pInt, err := strconv.Atoi(p); err == nil && pInt > 0 {
			page = pInt
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if psInt, err := strconv.Atoi(ps); err == nil && psInt > 0 && psInt <= 100 {
			pageSize = psInt
		}
	}

	portfolios, total, err := h.service.GetAllPortfolios(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to fetch portfolios",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Portfolios retrieved successfully",
		Data: models.PaginatedResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			Items:    portfolios,
		},
	})
}

// UpdatePortfolio handles PUT /api/v1/portfolios/:id
func (h *PortfolioHandler) UpdatePortfolio(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid portfolio ID",
			Error:   err.Error(),
		})
		return
	}

	var req models.UpdatePortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid request",
			Error:   err.Error(),
		})
		return
	}

	portfolio, err := h.service.UpdatePortfolio(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to update portfolio",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Portfolio updated successfully",
		Data:    portfolio,
	})
}

// DeletePortfolio handles DELETE /api/v1/portfolios/:id
func (h *PortfolioHandler) DeletePortfolio(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid portfolio ID",
			Error:   err.Error(),
		})
		return
	}

	err = h.service.DeletePortfolio(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to delete portfolio",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Portfolio deleted successfully",
	})
}

// HealthCheck handles GET /api/v1/health
func (h *PortfolioHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Service is healthy",
		Data: gin.H{
			"status": "ok",
			"timestamp": fmt.Sprintf("%v", c.Request.Context()),
		},
	})
}
