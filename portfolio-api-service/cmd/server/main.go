package main

import (
	"fmt"
	"net/http"

	"github.com/andikajared/portfolio-api-service/internal/config"
	"github.com/andikajared/portfolio-api-service/internal/handlers"
	"github.com/andikajared/portfolio-api-service/internal/repository"
	"github.com/andikajared/portfolio-api-service/internal/service"
	"github.com/andikajared/portfolio-api-service/pkg/cache"
	"github.com/andikajared/portfolio-api-service/pkg/database"
	"github.com/andikajared/portfolio-api-service/pkg/logger"
	"github.com/andikajared/portfolio-api-service/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// Initialize logger
	log := logger.New(cfg.Logger.Level)
	log.Info("Starting Portfolio API Service")
	log.Info("Environment: %s", cfg.App.Env)

	// Initialize database
	db, err := database.New(cfg.GetDatabaseURL())
	if err != nil {
		log.Fatal("failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Info("Database connected successfully")

	// Initialize Redis cache
	cacheClient, err := cache.New(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Fatal("failed to initialize cache: %v", err)
	}
	defer cacheClient.Close()
	log.Info("Redis cache connected successfully")

	// Initialize repositories
	portfolioRepo := repository.NewPortfolioRepository(db.GetConnection())

	// Initialize services
	portfolioService := service.NewPortfolioService(portfolioRepo, cacheClient)

	// Initialize handlers
	portfolioHandler := handlers.NewPortfolioHandler(portfolioService)

	// Setup Gin router
	router := setupRouter(cfg, portfolioHandler, log)

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Info("Starting server on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatal("failed to start server: %v", err)
	}
}

func setupRouter(cfg *config.Config, handler *handlers.PortfolioHandler, log *logger.Logger) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Apply middlewares
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.RecoveryMiddleware())

	// Health check
	router.GET("/health", handler.HealthCheck)

	// API v1 routes
	v1 := router.Group(fmt.Sprintf("/api/%s", cfg.App.Version))
	{
		// Health check
		v1.GET("/health", handler.HealthCheck)

		// Portfolio endpoints
		portfolios := v1.Group("/portfolios")
		{
			portfolios.POST("", handler.CreatePortfolio)
			portfolios.GET("", handler.GetPortfolios)
			portfolios.GET("/:id", handler.GetPortfolio)
			portfolios.PUT("/:id", handler.UpdatePortfolio)
			portfolios.DELETE("/:id", handler.DeletePortfolio)
		}
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Endpoint not found",
			"error":   fmt.Sprintf("%s %s not found", c.Request.Method, c.Request.RequestURI),
		})
	})

	return router
}
