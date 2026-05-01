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
	"github.com/liqcui/cogninexus/internal/gpu"
	"github.com/liqcui/cogninexus/pkg/config"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/k8s"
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

	logger.Info("Starting GPU Resource Service",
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

	// Initialize Kubernetes client
	if err := k8s.InitGlobalClient(k8s.Config{
		InCluster:  cfg.Kubernetes.InCluster,
		Kubeconfig: cfg.Kubernetes.Kubeconfig,
		Namespace:  cfg.Kubernetes.Namespace,
	}); err != nil {
		logger.Fatal("Failed to initialize Kubernetes client", zap.Error(err))
	}

	k8sClient := k8s.GetGlobalClient()

	// Initialize GPU components
	gpuRepo := gpu.NewRepository(dbClient)
	gpuDiscovery := gpu.NewDiscovery(k8sClient, gpuRepo)
	gpuService := gpu.NewService(gpuRepo, gpuDiscovery)
	gpuHandler := gpu.NewHandler(gpuService)

	// Start GPU discovery in background
	discoveryCtx, cancelDiscovery := context.WithCancel(context.Background())
	defer cancelDiscovery()

	go func() {
		if err := gpuDiscovery.Start(discoveryCtx); err != nil {
			logger.Error("GPU discovery stopped", zap.Error(err))
		}
	}()

	// Initialize JWT manager for auth middleware
	jwtManager := auth.NewJWTManager(
		cfg.Auth.JWTSecret,
		cfg.Auth.JWTExpiration,
		cfg.Auth.RefreshExpiration,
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
	router.Use(middleware.RateLimitMiddleware(100, 200))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := dbClient.HealthCheck(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"error":  err.Error(),
			})
			return
		}

		// Check Kubernetes connectivity
		if err := k8sClient.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"error":  "kubernetes unreachable: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "gpu-resource-service",
			"version": "v0.1.0",
		})
	})

	// Readiness check endpoint
	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// API v1 routes (all protected with authentication)
	v1 := router.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware(jwtManager))
	{
		gpuGroup := v1.Group("/gpu")
		{
			// GPU nodes
			gpuGroup.GET("/nodes", gpuHandler.ListNodes)
			gpuGroup.GET("/nodes/:id", gpuHandler.GetNode)
			gpuGroup.POST("/sync", gpuHandler.SyncNodes)

			// GPU devices
			gpuGroup.GET("/devices", gpuHandler.ListGPUs)

			// GPU pools
			gpuGroup.POST("/pools", gpuHandler.CreatePool)

			// GPU allocation
			gpuGroup.POST("/allocate", gpuHandler.AllocateGPUs)
			gpuGroup.POST("/release", gpuHandler.ReleaseGPUs)

			// Utilization
			gpuGroup.GET("/utilization", gpuHandler.GetUtilization)
		}
	}

	// Metrics endpoint
	if cfg.Monitoring.Enabled {
		router.GET("/metrics", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "metrics endpoint - to be implemented",
			})
		})
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:           ":" + cfg.Server.HTTPPort,
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting HTTP server", zap.String("port", cfg.Server.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Stop GPU discovery
	cancelDiscovery()

	// Graceful shutdown with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
