package v2

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/workflow/modules/atomic_step"
	"github.com/liqcui/cogninexus/internal/workflow/modules/builder"
	"github.com/liqcui/cogninexus/internal/workflow/modules/loop"
	"github.com/liqcui/cogninexus/internal/workflow/modules/template"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// RegisterRoutes registers v2 API routes
func RegisterRoutes(router *gin.RouterGroup, db *sql.DB, logger *zap.Logger) {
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

	// Initialize handlers
	workflowHandler := NewWorkflowHandler(workflowRepo, stepRepo, logger)
	builderHandler := NewBuilderHandler(templateBuilder, atomicBuilder, dagBuilder, logger)
	templateHandler := NewTemplateHandler(templateRepo, templateSyncService, logger)
	atomicStepHandler := NewAtomicStepHandler(atomicStepRepo, atomicStepSyncService, logger)
	loopHandler := NewLoopHandler(loopRepo, executionRepo, iterationRepo, baselineRepo, loopOrchestrator, logger)

	// Workflow routes
	workflows := v2.Group("/workflows")
	{
		workflows.GET("", workflowHandler.ListWorkflows)
		workflows.GET("/:id", workflowHandler.GetWorkflow)
		workflows.GET("/:id/steps", workflowHandler.GetWorkflowSteps)
		workflows.GET("/:id/dag", workflowHandler.GetWorkflowDAG)
		workflows.DELETE("/:id", workflowHandler.DeleteWorkflow)
	}

	// Workflow builder routes
	builders := v2.Group("/workflows/build")
	{
		builders.POST("/from-template", builderHandler.BuildFromTemplate)
		builders.POST("/from-atomic", builderHandler.BuildFromAtomic)
		builders.POST("/from-dag", builderHandler.BuildFromDAG)
	}

	// Template routes
	templates := v2.Group("/templates")
	{
		templates.GET("", templateHandler.ListTemplates)
		templates.GET("/:id", templateHandler.GetTemplate)
		templates.POST("/sync", templateHandler.SyncTemplates)
	}

	// Atomic step routes
	atomicSteps := v2.Group("/atomic-steps")
	{
		atomicSteps.GET("", atomicStepHandler.ListAtomicSteps)
		atomicSteps.GET("/:id", atomicStepHandler.GetAtomicStep)
		atomicSteps.POST("/sync", atomicStepHandler.SyncAtomicSteps)
	}

	// Loop definition routes
	loops := v2.Group("/loops")
	{
		loops.GET("", loopHandler.ListLoops)
		loops.GET("/:id", loopHandler.GetLoop)
		loops.POST("/:id/execute", loopHandler.ExecuteLoop)
		loops.GET("/:id/baselines", loopHandler.ListBaselines)
		loops.PUT("/:id/baselines/:baseline_id/activate", loopHandler.ActivateBaseline)
	}

	// Loop execution routes
	executions := v2.Group("/loop-executions")
	{
		executions.GET("", loopHandler.ListExecutions)
		executions.GET("/:id", loopHandler.GetExecution)
		executions.GET("/:id/iterations", loopHandler.GetExecutionIterations)
		executions.GET("/:id/best", loopHandler.GetExecutionBest)
	}

	logger.Info("v2 API routes registered successfully")
}
