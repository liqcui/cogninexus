package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/internal/ai"
	"github.com/liqcui/cogninexus/internal/auth"
	"github.com/liqcui/cogninexus/pkg/config"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Printf("Configuration validation failed: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(logger.Config{
		Level:      cfg.Logger.Level,
		Format:     cfg.Logger.Format,
		Output:     cfg.Logger.Output,
		FilePath:   cfg.Logger.FilePath,
		MaxSize:    cfg.Logger.MaxSize,
		MaxBackups: cfg.Logger.MaxBackups,
		MaxAge:     cfg.Logger.MaxAge,
		Compress:   true,
	}); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting AI Gateway Service",
		zap.String("version", "v0.1.0"),
		zap.String("mode", cfg.Server.Mode),
	)

	// Initialize database
	dbClient, err := database.NewPostgresClient(database.PostgresConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer dbClient.Close()

	// Initialize JWT manager for authentication
	jwtManager := auth.NewJWTManager(
		cfg.Auth.JWTSecret,
		cfg.Auth.JWTExpiration,
		cfg.Auth.RefreshExpiration,
	)

	// Initialize AI gateway service
	aiService := ai.NewService(dbClient.DB)
	aiHandler := ai.NewHandler(aiService)

	// Initialize LLM client for Training Analyzer
	// Note: LLM client will be used for deep analysis if configured
	llmClient := ai.NewLLMClient()

	// Create a basic model configuration for analyzer
	// In production, this should be fetched from database or config
	defaultModel := &ai.Model{
		Name:        "claude-3-5-sonnet-20241022",
		Provider:    ai.ProviderAnthropic,
		MaxTokens:   4096,
		Temperature: 0.7,
		IsActive:    true,
	}

	// Initialize Training Analyzer
	trainingAnalyzer := ai.NewTrainingAnalyzer(llmClient, defaultModel)
	analyzerHandler := ai.NewAnalyzerHandler(trainingAnalyzer)

	logger.Info("Initialized Training Analyzer",
		zap.String("model", defaultModel.Name),
	)

	// Set Gin mode
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.New()

	// Apply global middleware
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(100, 200)) // 100 req/sec, burst 200

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		healthCtx, healthCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer healthCancel()

		if err := dbClient.HealthCheck(healthCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"error":  err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "ai-gateway-service",
			"version": "v0.1.0",
		})
	})

	// Readiness check endpoint
	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")

	// Protected AI gateway routes (authentication required)
	aiProtected := v1.Group("")
	aiProtected.Use(middleware.AuthMiddleware(jwtManager))
	{
		aiHandler.RegisterRoutes(aiProtected)
		analyzerHandler.RegisterRoutes(aiProtected)
	}

	// Metrics endpoint (for Prometheus)
	if cfg.Monitoring.Enabled {
		router.GET("/metrics", func(c *gin.Context) {
			// TODO: Implement Prometheus metrics
			c.JSON(http.StatusOK, gin.H{
				"message": "metrics endpoint - to be implemented",
			})
		})
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:           ":" + cfg.Server.HTTPPort,
		Handler:        router,
		ReadTimeout:    30 * time.Second, // Longer timeout for LLM requests
		WriteTimeout:   30 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting HTTP server", zap.String("port", cfg.Server.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	logger.Info("AI Gateway Service started successfully",
		zap.String("port", cfg.Server.HTTPPort),
	)

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with 10 second timeout (longer for pending LLM requests)
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
