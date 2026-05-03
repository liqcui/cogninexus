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
	"github.com/liqcui/cogninexus/internal/settings"
	"github.com/liqcui/cogninexus/internal/workflow"
	"github.com/liqcui/cogninexus/internal/workflow/api"
	v2 "github.com/liqcui/cogninexus/internal/workflow/api/v2"
	"github.com/liqcui/cogninexus/internal/workflow/modules/atomic_step"
	"github.com/liqcui/cogninexus/internal/workflow/modules/template"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"github.com/liqcui/cogninexus/pkg/ai"
	"github.com/liqcui/cogninexus/pkg/config"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/k8s"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"
	workflowtemplate "github.com/liqcui/cogninexus/pkg/workflow/template"

	// Import steps package to trigger init() and register all atomic steps
	_ "github.com/liqcui/cogninexus/pkg/workflow/template/steps"
)

const (
	defaultArgoNamespace     = "argo"
	defaultStatusSyncInterval = 30 * time.Second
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

	logger.Info("Starting Workflow Service",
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

	// Initialize Kubernetes client (optional for development)
	var argoClient *workflow.ArgoClient
	k8sClient, err := k8s.NewClient(k8s.Config{
		InCluster: os.Getenv("KUBERNETES_SERVICE_HOST") != "", // Auto-detect in-cluster
		Namespace: "default",
	})
	if err != nil {
		logger.Warn("Failed to initialize Kubernetes client, Argo integration disabled", zap.Error(err))
		logger.Info("Workflow service will run in database-only mode")
	} else {
		// Get Argo namespace from environment
		argoNamespace := os.Getenv("COGNINEXUS_ARGO_NAMESPACE")
		if argoNamespace == "" {
			argoNamespace = defaultArgoNamespace
			logger.Info("Using default Argo namespace", zap.String("namespace", argoNamespace))
		}

		// Initialize Argo Workflows client
		argoClient = workflow.NewArgoClient(k8sClient.DynamicClient, k8sClient.Clientset, argoNamespace)
		logger.Info("Argo Workflows integration enabled")
	}

	// Initialize workflow service (works with or without Argo)
	workflowService := workflow.NewService(dbClient.DB, argoClient)
	workflowHandler := workflow.NewHandler(workflowService)
	logsHandler := workflow.NewLogsHandler(workflowService)

	// Initialize step manager and handler
	stepManager := workflow.NewStepManager(dbClient.DB)
	stepHandler := workflow.NewStepHandler(stepManager)

	// Initialize analysis service
	analysisService := workflow.NewAnalysisService(dbClient.DB)
	analysisHandler := workflow.NewAnalysisHandler(workflowService, analysisService)
	logger.Info("Analysis service initialized")

	// Initialize loop service for workflow loop management
	loopService := workflow.NewLoopService(workflowService)

	// Initialize LLM settings handler
	llmSettingsHandler := settings.NewLLMHandler(dbClient.DB)

	// Initialize result collector
	// Get storage path from environment or use default
	storagePath := os.Getenv("COGNINEXUS_RESULT_STORAGE_PATH")
	if storagePath == "" {
		storagePath = "/data/workflow-results"
		logger.Info("Using default result storage path", zap.String("path", storagePath))
	}
	resultCollector := workflow.NewResultCollector(storagePath)
	resultHandler := workflow.NewResultHandler(resultCollector)

	logger.Info("Initialized result collector",
		zap.String("storage_path", storagePath),
	)

	// Start background status sync loop
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	syncInterval := defaultStatusSyncInterval
	go workflowService.StartStatusSyncLoop(ctx, syncInterval)

	logger.Info("Started workflow status sync loop",
		zap.Duration("interval", syncInterval),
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
			"service": "workflow-service",
			"version": "v0.1.0",
		})
	})

	// Readiness check endpoint
	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// Initialize AI handler
	llmConfig := &ai.LLMConfig{
		Provider: ai.LLMProvider(os.Getenv("COGNINEXUS_LLM_PROVIDER")),
		APIKey:   os.Getenv("COGNINEXUS_LLM_API_KEY"),
		Model:    os.Getenv("COGNINEXUS_LLM_MODEL"),
		BaseURL:  os.Getenv("COGNINEXUS_LLM_BASE_URL"),
	}

	// Set defaults if not configured
	if llmConfig.Provider == "" {
		llmConfig.Provider = ai.ProviderOpenAI // default provider
	}
	if llmConfig.Model == "" {
		llmConfig.Model = "gpt-3.5-turbo" // default model
	}

	aiHandler, err := api.NewAIHandler(llmConfig)
	if err != nil {
		logger.Warn("Failed to initialize AI handler, AI features disabled", zap.Error(err))
	} else {
		logger.Info("AI handler initialized successfully")
		// Start session cleanup goroutine
		go aiHandler.CleanupSessions()
	}

	// Initialize template repository and service
	templateRepo := workflow.NewTemplateRepository(dbClient.DB)
	templateService := workflow.NewTemplateService(templateRepo)
	logger.Info("Template service initialized")

	// Initialize atomic step repository for v2 API
	atomicStepRepo := repositories.NewAtomicStepRepository(dbClient.DB)
	templateRepoV2 := repositories.NewTemplateRepository(dbClient.DB)

	// Initialize sync services and perform auto-sync on startup
	atomicStepSyncService := atomic_step.NewSyncService(atomicStepRepo, logger.Get())
	templateSyncService := template.NewSyncService(templateRepoV2, logger.Get())

	// Auto-sync on startup
	syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := atomicStepSyncService.SyncFromRegistry(syncCtx); err != nil {
		logger.Warn("Failed to auto-sync atomic steps on startup", zap.Error(err))
	} else {
		logger.Info("Auto-synced atomic steps from code registry")
	}

	if err := templateSyncService.SyncFromRegistry(syncCtx); err != nil {
		logger.Warn("Failed to auto-sync templates on startup", zap.Error(err))
	} else {
		logger.Info("Auto-synced templates from code registry")
	}
	syncCancel()

	// API v1 routes
	v1 := router.Group("/api/v1")

	// Register workflow template, wizard and loop routes (now with database support)
	api.RegisterRoutes(v1, workflowtemplate.GlobalRegistry, templateService, loopService)

	// API v2 routes - Register v2 API with all handlers and authentication
	// Note: v2.RegisterRoutesWithAuth creates the /v2 group internally
	apiGroup := router.Group("/api")
	v2.RegisterRoutesWithAuth(apiGroup, dbClient.DB, logger.Get())
	logger.Info("v2 API routes registered successfully with authentication support")

	// For development/demo: disable authentication
	// TODO: Enable authentication in production
	developmentMode := os.Getenv("COGNINEXUS_DEVELOPMENT_MODE")
	if developmentMode == "true" || developmentMode == "" {
		// Development mode: no authentication required
		logger.Warn("Running in development mode - authentication disabled")
		workflowHandler.RegisterRoutes(v1)
		resultHandler.RegisterRoutes(v1)
		logsHandler.RegisterRoutes(v1)
		stepHandler.RegisterRoutes(v1)
		analysisHandler.RegisterRoutes(v1)

		// Register loop routes for workflow creation with loop support
		if loopService != nil {
			loopHandler := api.NewLoopHandler(loopService)
			workflows := v1.Group("/workflows")
			{
				workflows.GET("/:id/loop-status", loopHandler.GetLoopStatus)
				workflows.GET("/:id/report", loopHandler.DownloadReport)
				workflows.POST("/:id/regenerate-report", loopHandler.RegenerateReport)
			}
		}

		// Register settings routes
		settingsGroup := v1.Group("/settings")
		{
			llmProviders := settingsGroup.Group("/llm-providers")
			{
				llmProviders.GET("", llmSettingsHandler.ListProviders)
				llmProviders.GET("/:id", llmSettingsHandler.GetProvider)
				llmProviders.POST("", llmSettingsHandler.CreateProvider)
				llmProviders.PUT("/:id", llmSettingsHandler.UpdateProvider)
				llmProviders.DELETE("/:id", llmSettingsHandler.DeleteProvider)
				llmProviders.POST("/:id/set-default", llmSettingsHandler.SetDefaultProvider)
			}
		}
		logger.Info("LLM settings API routes registered")

		// Register AI routes if AI handler is available
		if aiHandler != nil {
			ai := v1.Group("/ai")
			{
				ai.POST("/generate-template", aiHandler.GenerateTemplateFromNL)
				ai.POST("/interactive/start", aiHandler.StartInteractiveSession)
				ai.POST("/interactive/continue", aiHandler.ContinueInteractiveSession)
				ai.POST("/analyze-results", aiHandler.AnalyzeTestResultsWithAI)
				ai.POST("/optimize-parameters", aiHandler.OptimizeParameters)
				ai.POST("/ask", aiHandler.AskAI)
				ai.POST("/chat", aiHandler.Chat)
			}
			logger.Info("AI API routes registered")
		}
	} else {
		// Production mode: authentication required
		workflowProtected := v1.Group("")
		workflowProtected.Use(middleware.AuthMiddleware(jwtManager))
		{
			workflowHandler.RegisterRoutes(workflowProtected)
			resultHandler.RegisterRoutes(workflowProtected)
			logsHandler.RegisterRoutes(workflowProtected)
			stepHandler.RegisterRoutes(workflowProtected)
			analysisHandler.RegisterRoutes(workflowProtected)

			// Register settings routes
			settingsGroup := workflowProtected.Group("/settings")
			{
				llmProviders := settingsGroup.Group("/llm-providers")
				{
					llmProviders.GET("", llmSettingsHandler.ListProviders)
					llmProviders.GET("/:id", llmSettingsHandler.GetProvider)
					llmProviders.POST("", llmSettingsHandler.CreateProvider)
					llmProviders.PUT("/:id", llmSettingsHandler.UpdateProvider)
					llmProviders.DELETE("/:id", llmSettingsHandler.DeleteProvider)
					llmProviders.POST("/:id/set-default", llmSettingsHandler.SetDefaultProvider)
				}
			}
			logger.Info("LLM settings API routes registered (with authentication)")

			// Register AI routes if AI handler is available
			if aiHandler != nil {
				ai := workflowProtected.Group("/ai")
				{
					ai.POST("/generate-template", aiHandler.GenerateTemplateFromNL)
					ai.POST("/interactive/start", aiHandler.StartInteractiveSession)
					ai.POST("/interactive/continue", aiHandler.ContinueInteractiveSession)
					ai.POST("/analyze-results", aiHandler.AnalyzeTestResultsWithAI)
					ai.POST("/optimize-parameters", aiHandler.OptimizeParameters)
					ai.POST("/ask", aiHandler.AskAI)
					ai.POST("/chat", aiHandler.Chat)
				}
				logger.Info("AI API routes registered (with authentication)")
			}
		}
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
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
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

	// Stop background sync loop
	cancel()

	// Graceful shutdown with 5 second timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
