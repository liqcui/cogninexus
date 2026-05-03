package main

import (
	"context"
	"fmt"
	"net"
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
	"github.com/liqcui/cogninexus/pkg/registry"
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
		zap.Bool("consul_enabled", cfg.Consul.Enabled),
	)

	// Initialize service registry (Consul)
	var serviceRegistry *registry.HybridRegistry
	if cfg.Consul.Enabled {
		logger.Info("Initializing Consul service registry",
			zap.String("address", cfg.Consul.Address),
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

		var err error
		serviceRegistry, err = registry.NewHybridRegistry(regConfig)
		if err != nil {
			logger.Warn("Failed to initialize Consul registry, continuing without service discovery",
				zap.Error(err),
			)
		} else {
			logger.Info("Consul registry initialized successfully")
		}
	}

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

	// Initialize GPU service with database connection
	gpuService := gpu.NewGPUService(dbClient.DB)
	gpuHandler := gpu.NewHandler(gpuService)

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
			// GPU nodes - using the only implemented handler method
			gpuGroup.GET("/nodes", gpuHandler.GetGPUNodes)
			// TODO: Implement additional handler methods:
			// - GetNode, SyncNodes, ListGPUs, CreatePool
			// - AllocateGPUs, ReleaseGPUs, GetUtilization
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

	// Wait for server to be ready
	time.Sleep(500 * time.Millisecond)

	// Register with Consul if enabled
	if serviceRegistry != nil {
		localIP := getLocalIP()
		port := cfg.Server.HTTPPort

		healthCheckURL := fmt.Sprintf("http://%s:%s/health", localIP, port)

		logger.Info("Registering service with Consul",
			zap.String("service", "gpu-resource-service"),
			zap.String("address", localIP),
			zap.String("port", port),
			zap.String("health_check", healthCheckURL),
		)

		err := serviceRegistry.Register("gpu-resource-service", mustParsePort(port),
			registry.WithAddress(localIP),
			registry.WithHealthCheck(healthCheckURL),
			registry.WithTags("gpu", "resource", "api", "v1"),
			registry.WithMeta(map[string]string{
				"version":    "v0.1.0",
				"service":    "gpu-resource-service",
				"git_commit": os.Getenv("GIT_COMMIT"),
			}),
		)

		if err != nil {
			logger.Error("Failed to register service with Consul", zap.Error(err))
		} else {
			logger.Info("Service registered with Consul successfully")
		}
	}

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Deregister from Consul
	if serviceRegistry != nil {
		logger.Info("Deregistering service from Consul...")
		if err := serviceRegistry.Deregister(); err != nil {
			logger.Error("Failed to deregister from Consul", zap.Error(err))
		} else {
			logger.Info("Service deregistered from Consul successfully")
		}
	}

	// Graceful shutdown with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}

// getLocalIP returns the local IP address
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "127.0.0.1"
}

// mustParsePort converts port string to int, panics if invalid
func mustParsePort(portStr string) int {
	var port int
	if _, err := fmt.Sscanf(portStr, "%d", &port); err != nil {
		panic(fmt.Sprintf("invalid port: %s", portStr))
	}
	return port
}
