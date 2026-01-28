package service

import (
	"context"
	"fmt"

	"github.com/andikajared/portfolio-api-service/internal/models"
	"github.com/andikajared/portfolio-api-service/internal/repository"
	"github.com/andikajared/portfolio-api-service/pkg/cache"
	"github.com/google/uuid"
)

// PortfolioService handles business logic for portfolios
type PortfolioService struct {
	repo  *repository.PortfolioRepository
	cache *cache.Cache
}

// NewPortfolioService creates a new portfolio service
func NewPortfolioService(repo *repository.PortfolioRepository, cache *cache.Cache) *PortfolioService {
	return &PortfolioService{
		repo:  repo,
		cache: cache,
	}
}

// CreatePortfolio creates a new portfolio
func (s *PortfolioService) CreatePortfolio(ctx context.Context, req *models.CreatePortfolioRequest) (*models.Portfolio, error) {
	if req.Title == "" || req.Description == "" {
		return nil, fmt.Errorf("title and description are required")
	}

	portfolio, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	// Invalidate list cache
	_ = s.cache.Delete(ctx, "portfolios:all")

	return portfolio, nil
}

// GetPortfolioByID retrieves a portfolio by ID
func (s *PortfolioService) GetPortfolioByID(ctx context.Context, id uuid.UUID) (*models.Portfolio, error) {
	return s.repo.GetByID(ctx, id)
}

// GetAllPortfolios retrieves all portfolios with pagination
func (s *PortfolioService) GetAllPortfolios(ctx context.Context, page, pageSize int) ([]*models.Portfolio, int64, error) {
	return s.repo.GetAll(ctx, page, pageSize)
}

// UpdatePortfolio updates an existing portfolio
func (s *PortfolioService) UpdatePortfolio(ctx context.Context, id uuid.UUID, req *models.UpdatePortfolioRequest) (*models.Portfolio, error) {
	portfolio, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}

	// Invalidate caches
	_ = s.cache.Delete(ctx, "portfolios:all", fmt.Sprintf("portfolio:%s", id.String()))

	return portfolio, nil
}

// DeletePortfolio deletes a portfolio
func (s *PortfolioService) DeletePortfolio(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	// Invalidate caches
	_ = s.cache.Delete(ctx, "portfolios:all", fmt.Sprintf("portfolio:%s", id.String()))

	return nil
}
