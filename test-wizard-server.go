package main

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/internal/workflow/api"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

func init() {
	// Register sample templates for testing
	registerSampleTemplates()
}

func registerSampleTemplates() {
	// Register all built-in templates
	if err := template.RegisterBuiltinTemplates(); err != nil {
		panic("Failed to register built-in templates: " + err.Error())
	}
}

func main() {
	// Initialize logger
	logger.Init(logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	})

	stats := template.GlobalRegistry.GetStatistics()
	logger.Get().Info("Registered templates initialized",
		zap.Int("total_templates", stats.TotalTemplates),
	)

	// Create router
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API v1
	v1 := router.Group("/api/v1")

	// Register wizard routes
	wizardHandler := api.NewWizardHandler(template.GlobalRegistry)
	v1.GET("/workflow/wizard/:template_id/config", wizardHandler.GetWizardConfig)
	v1.POST("/workflow/wizard/:template_id/steps/:step_id/validate", wizardHandler.ValidateWizardStep)
	v1.POST("/workflow/wizard/submit", wizardHandler.CreateWorkflowFromWizard)

	// Also register catalog routes for template browsing
	catalogHandler := api.NewCatalogHandler(template.GlobalRegistry)
	v1.GET("/workflow/catalog", catalogHandler.GetCatalog)
	v1.GET("/workflow/templates/:id", catalogHandler.GetTemplateDetail)

	// Health check
	v1.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "wizard-test-server"})
	})

	logger.Get().Info("Starting wizard test server on :8081")
	router.Run(":8081")
}
