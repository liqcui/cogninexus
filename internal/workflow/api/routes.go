package api

import (
	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/workflow"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// DEPRECATED: This file contains v1 API routes that are deprecated.
// Use internal/workflow/api/v2/routes_with_auth.go instead.
// This file will be removed in a future release.
//
// Migration guide:
// - /workflow/templates -> /api/v2/public/templates (v2/template_handler.go)
// - /workflow/atomic-steps -> /api/v2/public/atomic-steps (v2/atomic_step_handler.go)
// - /workflow/wizard -> /api/v2/workflows/build/from-template (v2/builder_handler.go)
// - /workflows -> /api/v2/workflows (v2/workflow_handler.go)
// - /workflow-loop -> /api/v2/loops (v2/loop_handler.go)

// RegisterRoutes 注册工作流API路由
// DEPRECATED: Use internal/workflow/api/v2/routes_with_auth.go::RegisterRoutesWithAuth instead
func RegisterRoutes(router *gin.RouterGroup, registry template.TemplateRegistry, templateService *workflow.TemplateService, loopService interface{}) {
	// 原子步骤相关路由
	atomicStepsHandler := NewAtomicStepsHandler()
	router.GET("/workflow/atomic-steps", atomicStepsHandler.ListAtomicSteps)
	router.GET("/workflow/atomic-steps/:id", atomicStepsHandler.GetAtomicStep)
	router.GET("/workflow/atomic-steps-statistics", atomicStepsHandler.GetAtomicStepStatistics)

	// 模板目录相关路由
	catalogHandler := NewCatalogHandler(registry)

	// 获取完整模板目录
	router.GET("/workflow/catalog", catalogHandler.GetCatalog)

	// 获取所有分类
	router.GET("/workflow/categories", catalogHandler.ListCategories)

	// 按分类获取模板
	router.GET("/workflow/categories/:category/templates", catalogHandler.GetTemplatesByCategory)

	// 列出所有模板 (注意：必须在 :id 路由之前)
	router.GET("/workflow/templates", catalogHandler.ListAllTemplates)

	// 获取模板详情
	router.GET("/workflow/templates/:id", catalogHandler.GetTemplateDetail)

	// 搜索模板
	router.GET("/workflow/templates/search", catalogHandler.SearchTemplates)

	// 创建向导相关路由
	if templateService != nil {
		// 使用数据库支持的V2版本
		wizardHandler := NewWizardHandlerV2(templateService)

		// 获取向导配置
		router.GET("/workflow/wizard/:template_id/config", wizardHandler.GetWizardConfig)

		// 验证向导步骤
		router.POST("/workflow/wizard/:template_id/steps/:step_id/validate", wizardHandler.ValidateWizardStep)

		// 提交向导创建工作流
		router.POST("/workflow/wizard/submit", wizardHandler.CreateWorkflowFromWizard)
	} else {
		// Fallback to in-memory registry version
		wizardHandler := NewWizardHandler(registry)

		// 获取向导配置
		router.GET("/workflow/wizard/:template_id/config", wizardHandler.GetWizardConfig)

		// 验证向导步骤
		router.POST("/workflow/wizard/:template_id/steps/:step_id/validate", wizardHandler.ValidateWizardStep)

		// 提交向导创建工作流
		router.POST("/workflow/wizard/submit", wizardHandler.CreateWorkflowFromWizard)
	}

	// 工作流闭环相关路由 (新增)
	// Note: The main /workflows routes are registered in workflowHandler.RegisterRoutes
	// We only register loop-specific routes here to avoid conflicts
	if loopSvc, ok := loopService.(*workflow.LoopService); ok && loopSvc != nil {
		loopHandler := NewLoopHandler(loopSvc)

		// Loop-specific routes under /workflows path
		router.POST("/workflows/with-loop", loopHandler.CreateWorkflowWithLoop)

		// Alternative loop routes under /workflow-loop path (for backward compatibility)
		loopRoutes := router.Group("/workflow-loop")
		{
			// 创建工作流并配置闭环
			loopRoutes.POST("/create", loopHandler.CreateWorkflowWithLoop)

			// 获取闭环执行状态
			loopRoutes.GET("/:workflow_id/status", loopHandler.GetLoopStatus)

			// 获取AI分析结果
			loopRoutes.GET("/:workflow_id/analysis", loopHandler.GetAnalysis)

			// 获取标准对比结果
			loopRoutes.GET("/:workflow_id/comparison", loopHandler.GetComparison)

			// 获取优化建议
			loopRoutes.GET("/:workflow_id/recommendations", loopHandler.GetRecommendations)

			// 下载报告
			loopRoutes.GET("/:workflow_id/report", loopHandler.DownloadReport)

			// 重新生成报告
			loopRoutes.POST("/:workflow_id/regenerate-report", loopHandler.RegenerateReport)
		}
	}

	// 测试闭环相关路由
	orchHandler := NewOrchestratorHandler()

	// 执行完整测试闭环
	router.POST("/test-loop/execute", orchHandler.ExecuteTestLoop)

	// 获取闭环执行状态
	router.GET("/test-loop/:loop_id/status", orchHandler.GetLoopStatus)

	// 导出闭环报告
	router.GET("/test-loop/:loop_id/report", orchHandler.ExportLoopReport)

	// 独立执行测试用例
	router.POST("/test-cases/execute", orchHandler.ExecuteIndependentTest)

	// 与行业标准对比
	router.POST("/analysis/compare-standards", orchHandler.CompareWithStandards)

	// 获取行业标准列表
	router.GET("/analysis/standards", orchHandler.GetIndustryStandards)
}

// SetupAPIServer 设置API服务器
func SetupAPIServer() *gin.Engine {
	router := gin.Default()

	// 跨域中间件
	router.Use(corsMiddleware())

	// API v1路由组
	v1 := router.Group("/api/v1")
	{
		// 注册工作流路由
		// Note: This is a test function, so we pass nil for templateService
		// In production, use the main.go initialization
		RegisterRoutes(v1, template.GlobalRegistry, nil, nil)
	}

	return router
}

// corsMiddleware CORS中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
