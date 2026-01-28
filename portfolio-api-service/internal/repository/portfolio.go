package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/andikajared/portfolio-api-service/internal/models"
	"github.com/google/uuid"
)

// PortfolioRepository handles portfolio data operations
type PortfolioRepository struct {
	db *sql.DB
}

// NewPortfolioRepository creates a new portfolio repository
func NewPortfolioRepository(db *sql.DB) *PortfolioRepository {
	return &PortfolioRepository{db: db}
}

// Create inserts a new portfolio
func (r *PortfolioRepository) Create(ctx context.Context, req *models.CreatePortfolioRequest) (*models.Portfolio, error) {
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

	tagsJSON, err := json.Marshal(portfolio.Tags)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `
		INSERT INTO portfolios (id, title, description, project_url, github_url, tags, image_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, description, project_url, github_url, tags, image_url, created_at, updated_at
	`

	var tagsData []byte
	err = r.db.QueryRowContext(
		ctx,
		query,
		portfolio.ID,
		portfolio.Title,
		portfolio.Description,
		portfolio.ProjectURL,
		portfolio.GithubURL,
		tagsJSON,
		portfolio.ImageURL,
		portfolio.CreatedAt,
		portfolio.UpdatedAt,
	).Scan(
		&portfolio.ID,
		&portfolio.Title,
		&portfolio.Description,
		&portfolio.ProjectURL,
		&portfolio.GithubURL,
		&tagsData,
		&portfolio.ImageURL,
		&portfolio.CreatedAt,
		&portfolio.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create portfolio: %w", err)
	}

	if err := json.Unmarshal(tagsData, &portfolio.Tags); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
	}

	return portfolio, nil
}

// GetByID retrieves a portfolio by ID
func (r *PortfolioRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Portfolio, error) {
	portfolio := &models.Portfolio{}
	var tagsData []byte

	query := `
		SELECT id, title, description, project_url, github_url, tags, image_url, created_at, updated_at
		FROM portfolios WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&portfolio.ID,
		&portfolio.Title,
		&portfolio.Description,
		&portfolio.ProjectURL,
		&portfolio.GithubURL,
		&tagsData,
		&portfolio.ImageURL,
		&portfolio.CreatedAt,
		&portfolio.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("portfolio not found")
		}
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}

	if err := json.Unmarshal(tagsData, &portfolio.Tags); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
	}

	return portfolio, nil
}

// GetAll retrieves all portfolios with pagination
func (r *PortfolioRepository) GetAll(ctx context.Context, page, pageSize int) ([]*models.Portfolio, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// Get total count
	var total int64
	countQuery := "SELECT COUNT(*) FROM portfolios"
	err := r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count portfolios: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, title, description, project_url, github_url, tags, image_url, created_at, updated_at
		FROM portfolios
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get portfolios: %w", err)
	}
	defer rows.Close()

	var portfolios []*models.Portfolio
	for rows.Next() {
		portfolio := &models.Portfolio{}
		var tagsData []byte

		err := rows.Scan(
			&portfolio.ID,
			&portfolio.Title,
			&portfolio.Description,
			&portfolio.ProjectURL,
			&portfolio.GithubURL,
			&tagsData,
			&portfolio.ImageURL,
			&portfolio.CreatedAt,
			&portfolio.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan portfolio: %w", err)
		}

		if err := json.Unmarshal(tagsData, &portfolio.Tags); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal tags: %w", err)
		}

		portfolios = append(portfolios, portfolio)
	}

	return portfolios, total, nil
}

// Update updates an existing portfolio
func (r *PortfolioRepository) Update(ctx context.Context, id uuid.UUID, req *models.UpdatePortfolioRequest) (*models.Portfolio, error) {
	portfolio, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != "" {
		portfolio.Title = req.Title
	}
	if req.Description != "" {
		portfolio.Description = req.Description
	}
	if req.ProjectURL != "" {
		portfolio.ProjectURL = req.ProjectURL
	}
	if req.GithubURL != "" {
		portfolio.GithubURL = req.GithubURL
	}
	if len(req.Tags) > 0 {
		portfolio.Tags = req.Tags
	}
	if req.ImageURL != "" {
		portfolio.ImageURL = req.ImageURL
	}

	portfolio.UpdatedAt = time.Now()

	tagsJSON, err := json.Marshal(portfolio.Tags)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `
		UPDATE portfolios
		SET title = $1, description = $2, project_url = $3, github_url = $4, tags = $5, image_url = $6, updated_at = $7
		WHERE id = $8
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		portfolio.Title,
		portfolio.Description,
		portfolio.ProjectURL,
		portfolio.GithubURL,
		tagsJSON,
		portfolio.ImageURL,
		portfolio.UpdatedAt,
		id,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update portfolio: %w", err)
	}

	return portfolio, nil
}

// Delete removes a portfolio
func (r *PortfolioRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM portfolios WHERE id = $1"
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete portfolio: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("portfolio not found")
	}

	return nil
}
