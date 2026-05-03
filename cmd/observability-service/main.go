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

	"github.com/liqcui/cogninexus/internal/auth"
	"github.com/liqcui/cogninexus/internal/billing"
	"github.com/liqcui/cogninexus/internal/dashboard"
	"github.com/liqcui/cogninexus/internal/monitor"
	"github.com/liqcui/cogninexus/pkg/config"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

const (
	defaultPrometheusURL     = "http://localhost:9090"
	defaultAlertEvalInterval = 30 * time.Second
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

	logger.Info("Starting Observability Service (Monitor + Dashboard + Billing)",
		zap.String("version", "v0.3.0"),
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

	// Get Prometheus URL from environment
	prometheusURL := os.Getenv("COGNINEXUS_PROMETHEUS_URL")
	if prometheusURL == "" {
		prometheusURL = defaultPrometheusURL
		logger.Info("Using default Prometheus URL", zap.String("url", prometheusURL))
	}

	// Initialize monitoring components
	metricsCollector := monitor.NewMetricsCollector(prometheusURL)
	notifier := monitor.NewNotifier()
	monitorService := monitor.NewService(dbClient.DB, metricsCollector, notifier)
	monitorHandler := monitor.NewHandler(monitorService)

	logger.Info("Monitor module initialized",
		zap.String("prometheus_url", prometheusURL),
	)

	// Initialize dashboard components
	dashboardService := dashboard.NewService(dbClient.DB)
	dashboardHandler := dashboard.NewHandler(dashboardService, dashboardService, dashboardService)

	logger.Info("Dashboard module initialized")

	// Initialize billing components
	billingService := billing.NewService(dbClient.DB)
	billingHandler := billing.NewHandler(billingService)

	logger.Info("Billing module initialized")

	// Initialize Gin router
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()

	// Apply middleware
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(100, 200))

	// Register routes
	v1 := router.Group("/api/v1")
	authMiddleware := middleware.AuthMiddleware(jwtManager)

	// Monitor routes
	monitorGroup := v1.Group("/monitor")
	monitorGroup.Use(authMiddleware)
	monitorHandler.RegisterRoutes(monitorGroup)

	// Dashboard routes
	dashboardGroup := v1.Group("/dashboard")
	dashboardGroup.Use(authMiddleware)
	dashboardGroup.GET("/stats", dashboardHandler.GetStats)

	// Billing routes
	billingGroup := v1.Group("/billing")
	billingGroup.Use(authMiddleware)
	billingHandler.RegisterRoutes(billingGroup)

	// Health check endpoints
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "observability-service",
			"version": "v0.3.0",
			"modules": []string{"monitor", "dashboard", "billing"},
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		if err := dbClient.DB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not ready",
				"error":  "database not available",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ready",
			"service": "observability-service",
		})
	})

	// Start HTTP server
	httpPort := cfg.Server.HTTPPort
	if httpPort == "" {
		httpPort = "8086"
	}

	logger.Info("Starting HTTP server", zap.String("port", httpPort))

	srv := &http.Server{
		Addr:    ":" + httpPort,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	logger.Info("Observability Service started successfully",
		zap.String("port", httpPort),
		zap.Strings("modules", []string{"monitor", "dashboard", "billing"}),
	)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Observability Service...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Observability Service stopped")
}
