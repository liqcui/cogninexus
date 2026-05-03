package v2

import (
	"database/sql"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/auth"
	"github.com/liqcui/cogninexus/internal/workflow/modules/atomic_step"
	"github.com/liqcui/cogninexus/internal/workflow/modules/builder"
	"github.com/liqcui/cogninexus/internal/workflow/modules/loop"
	"github.com/liqcui/cogninexus/internal/workflow/modules/template"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/middleware"
	"go.uber.org/zap"
)

// RegisterRoutesWithAuth registers v2 API routes with authentication
func RegisterRoutesWithAuth(router *gin.RouterGroup, db *sql.DB, logger *zap.Logger) {
	v2 := router.Group("/v2")

	// Initialize repositories
	workflowRepo := repositories.NewWorkflowRepository(db)
	stepRepo := repositories.NewStepRepository(db)
	atomicStepRepo := repositories.NewAtomicStepRepository(db)
	templateRepo := repositories.NewTemplateRepository(db)
	loopRepo := repositories.NewLoopRepository(db)
	executionRepo := repositories.NewLoopExecutionRepository(db)
	iterationRepo := repositories.NewLoopIterationRepository(db)
	baselineRepo := repositories.NewLoopBaselineRepository(db)

	// Initialize sync services
	atomicStepSyncService := atomic_step.NewSyncService(atomicStepRepo, logger)
	templateSyncService := template.NewSyncService(templateRepo, logger)

	// Initialize builders
	baseBuilder := builder.NewBaseBuilder(db, workflowRepo, stepRepo, logger)
	templateBuilder := builder.NewTemplateWorkflowBuilder(baseBuilder)
	atomicBuilder := builder.NewAtomicWorkflowBuilder(baseBuilder)
	dagBuilder := builder.NewDAGWorkflowBuilder(baseBuilder, atomicStepRepo)

	// Initialize loop services
	optimizationService := loop.NewOptimizationService(iterationRepo, logger)
	loopOrchestrator := loop.NewOrchestrator(
		db,
		loopRepo,
		executionRepo,
		iterationRepo,
		baselineRepo,
		templateBuilder,
		optimizationService,
		logger,
	)

	// Initialize auth components
	jwtSecret := os.Getenv("COGNINEXUS_JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "development-secret-key-change-in-production" // Default for development
		logger.Warn("Using default JWT secret - NOT SAFE FOR PRODUCTION")
	}

	jwtManager := auth.NewJWTManager(jwtSecret, 15, 7) // 15 minutes access, 7 days refresh
	passwordManager := auth.NewPasswordManager(12)    // bcrypt cost factor 12

	// Wrap sql.DB in PostgresClient for auth repository
	// Note: We only need the DB field for auth repository
	dbClient := &database.PostgresClient{DB: db}
	authRepo := auth.NewRepository(dbClient)
	authService := auth.NewService(authRepo, jwtManager, passwordManager)
	authHandlerV1 := auth.NewHandler(authService)

	// Initialize handlers
	workflowHandler := NewWorkflowHandler(workflowRepo, stepRepo, logger)
	builderHandler := NewBuilderHandler(templateBuilder, atomicBuilder, dagBuilder, logger)
	templateHandler := NewTemplateHandler(templateRepo, templateSyncService, logger)
	atomicStepHandler := NewAtomicStepHandler(atomicStepRepo, atomicStepSyncService, logger)
	loopHandler := NewLoopHandler(loopRepo, executionRepo, iterationRepo, baselineRepo, loopOrchestrator, logger)
	authHandler := NewAuthHandler(authHandlerV1)
	wsHandler := NewWebSocketHandler(workflowRepo, stepRepo, logger)

	// Check development mode
	developmentMode := os.Getenv("COGNINEXUS_DEVELOPMENT_MODE") == "true"

	// Create auth middleware
	var authMiddleware gin.HandlerFunc
	if developmentMode {
		logger.Warn("Running in development mode - authentication disabled")
		authMiddleware = func(c *gin.Context) {
			// Development mode - no authentication required
			// Set dummy values for development
			c.Set("user_id", "dev-user")
			c.Set("tenant_id", "00000000-0000-0000-0000-000000000000")
			c.Set("username", "developer")
			c.Set("roles", []string{"admin"})
			c.Next()
		}
	} else {
		// Production mode - require authentication
		authMiddleware = middleware.AuthMiddleware(jwtManager)
	}

	// ========================================
	// Public routes (no authentication required)
	// ========================================

	// Auth routes
	auth := v2.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	// Health/Status routes (public for monitoring)
	public := v2.Group("/public")
	{
		public.GET("/templates", templateHandler.ListTemplates)       // Browse available templates
		public.GET("/templates/:id", templateHandler.GetTemplate)     // View template details
		public.GET("/atomic-steps", atomicStepHandler.ListAtomicSteps) // Browse available steps
		public.GET("/atomic-steps/:id", atomicStepHandler.GetAtomicStep)
	}

	// ========================================
	// Protected routes (authentication required)
	// ========================================

	// Apply auth middleware to all protected routes
	protected := v2.Group("")
	protected.Use(authMiddleware)

	// Authenticated auth routes
	authProtected := protected.Group("/auth")
	{
		authProtected.POST("/logout", authHandler.Logout)
		authProtected.GET("/me", authHandler.GetMe)
	}

	// Workflow routes (protected)
	workflows := protected.Group("/workflows")
	{
		workflows.GET("", workflowHandler.ListWorkflows)
		workflows.GET("/:id", workflowHandler.GetWorkflow)
		workflows.GET("/:id/steps", workflowHandler.GetWorkflowSteps)
		workflows.GET("/:id/dag", workflowHandler.GetWorkflowDAG)
		workflows.DELETE("/:id", workflowHandler.DeleteWorkflow)
	}

	// Workflow builder routes (protected)
	builders := protected.Group("/workflows/build")
	{
		builders.POST("/from-template", builderHandler.BuildFromTemplate)
		builders.POST("/from-atomic", builderHandler.BuildFromAtomic)
		builders.POST("/from-dag", builderHandler.BuildFromDAG)
	}

	// Admin-only template sync (protected)
	templateAdmin := protected.Group("/templates")
	{
		templateAdmin.POST("/sync", templateHandler.SyncTemplates) // Admin only
	}

	// Admin-only atomic step sync (protected)
	atomicStepAdmin := protected.Group("/atomic-steps")
	{
		atomicStepAdmin.POST("/sync", atomicStepHandler.SyncAtomicSteps) // Admin only
	}

	// Loop definition routes (protected)
	loops := protected.Group("/loops")
	{
		loops.GET("", loopHandler.ListLoops)
		loops.GET("/:id", loopHandler.GetLoop)
		loops.POST("/:id/execute", loopHandler.ExecuteLoop)
		loops.GET("/:id/baselines", loopHandler.ListBaselines)
		loops.PUT("/:id/baselines/:baseline_id/activate", loopHandler.ActivateBaseline)
	}

	// Loop execution routes (protected)
	executions := protected.Group("/loop-executions")
	{
		executions.GET("", loopHandler.ListExecutions)
		executions.GET("/:id", loopHandler.GetExecution)
		executions.GET("/:id/iterations", loopHandler.GetExecutionIterations)
		executions.GET("/:id/best", loopHandler.GetExecutionBest)
	}

	// WebSocket routes (protected)
	ws := protected.Group("/ws")
	{
		ws.GET("/workflows/:id", wsHandler.HandleWorkflowConnection)
	}

	if developmentMode {
		logger.Info("v2 API routes registered successfully (DEVELOPMENT MODE - AUTH DISABLED)")
	} else {
		logger.Info("v2 API routes registered successfully (PRODUCTION MODE - AUTH ENABLED)")
	}
}
