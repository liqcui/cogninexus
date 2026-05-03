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

	"github.com/liqcui/cogninexus/pkg/config"
	"github.com/liqcui/cogninexus/pkg/gateway"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"
	"github.com/liqcui/cogninexus/pkg/registry"
)

const (
	defaultPort        = "8000"
	defaultRoutesFile  = "configs/gateway-routes.yaml"
)

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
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

	logger.Info("Starting API Gateway",
		zap.String("version", "v0.1.0"),
		zap.String("mode", cfg.Server.Mode),
	)

	// Load route configuration
	routesFile := os.Getenv("GATEWAY_ROUTES_FILE")
	if routesFile == "" {
		routesFile = defaultRoutesFile
	}

	routes, err := gateway.LoadRoutes(routesFile)
	if err != nil {
		logger.Fatal("Failed to load routes",
			zap.String("file", routesFile),
			zap.Error(err),
		)
	}

	logger.Info("Loaded gateway routes",
		zap.Int("route_count", len(routes.Routes)),
	)

	// Initialize service discovery (optional)
	var discoveryClient *registry.HybridRegistry
	if cfg.Consul.Enabled {
		logger.Info("Initializing service discovery",
			zap.String("mode", cfg.Consul.RegistryMode),
		)

		regConfig := registry.HybridConfig{
			Mode: registry.RegistryMode(cfg.Consul.RegistryMode),
			ConsulConfig: registry.ConsulConfig{
				Address:    cfg.Consul.Address,
				Datacenter: cfg.Consul.Datacenter,
				Token:      cfg.Consul.Token,
				Scheme:     cfg.Consul.Scheme,
				CheckTTL:   time.Duration(cfg.Consul.CheckTTL) * time.Second,
				Deregister: time.Duration(cfg.Consul.DeregisterTTL) * time.Second,
			},
			CacheTTL: 30 * time.Second,
		}

		discoveryClient, err = registry.NewHybridRegistry(regConfig)
		if err != nil {
			logger.Warn("Failed to initialize service discovery, using static routing only",
				zap.Error(err),
			)
		} else {
			logger.Info("Service discovery initialized successfully")
		}
	} else {
		logger.Info("Service discovery disabled, using static routing only")
	}

	// Create API gateway
	gw := gateway.New(gateway.Config{
		Routes:    routes,
		Discovery: discoveryClient,
	})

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
	// Note: RequestIDMiddleware removed - not implemented yet

	// Health check endpoint
	router.GET("/health", gw.HealthCheck())

	// Readiness check endpoint
	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// Gateway info endpoint
	router.GET("/gateway/info", func(c *gin.Context) {
		discoveryMode := "static"
		if cfg.Consul.Enabled {
			discoveryMode = cfg.Consul.RegistryMode
		}

		c.JSON(http.StatusOK, gin.H{
			"service":   "api-gateway",
			"version":   "v0.1.0",
			"routes":    len(routes.Routes),
			"discovery": discoveryMode,
		})
	})

	// All other requests go through the gateway proxy
	router.NoRoute(gw.ProxyHandler())

	// Get gateway port
	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = defaultPort
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:           ":" + port,
		Handler:        router,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting API Gateway HTTP server",
			zap.String("port", port),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down API Gateway...")

	// Graceful shutdown with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("API Gateway forced to shutdown", zap.Error(err))
	}

	logger.Info("API Gateway exited")
}
