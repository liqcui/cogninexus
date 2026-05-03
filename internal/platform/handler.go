package platform

import (
	"github.com/gin-gonic/gin"

	"github.com/liqcui/cogninexus/internal/auth"
	"github.com/liqcui/cogninexus/internal/settings"
	"github.com/liqcui/cogninexus/internal/tenant"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// Handler is the unified platform handler that combines auth, tenant, and settings
type Handler struct {
	authHandler     *auth.Handler
	tenantHandler   *tenant.Handler
	settingsHandler *settings.LLMHandler
	jwtManager      *auth.JWTManager
}

// NewHandler creates a new platform handler
func NewHandler(
	authHandler *auth.Handler,
	tenantHandler *tenant.Handler,
	settingsHandler *settings.LLMHandler,
	jwtManager *auth.JWTManager,
) *Handler {
	return &Handler{
		authHandler:     authHandler,
		tenantHandler:   tenantHandler,
		settingsHandler: settingsHandler,
		jwtManager:      jwtManager,
	}
}

// RegisterRoutes registers all platform routes
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	// API v1 routes
	v1 := router.Group("/api/v1")

	// ============================================================
	// Auth Module Routes
	// ============================================================

	// Public auth routes (no authentication required)
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/login", h.authHandler.Login)
		authGroup.POST("/register", h.authHandler.Register)
		authGroup.POST("/refresh", h.authHandler.RefreshToken)
	}

	// Protected auth routes (authentication required)
	authProtected := v1.Group("/auth")
	authProtected.Use(middleware.AuthMiddleware(h.jwtManager))
	{
		authProtected.POST("/logout", h.authHandler.Logout)
		authProtected.GET("/me", h.authHandler.GetMe)
	}

	// ============================================================
	// Tenant Module Routes (all protected)
	// ============================================================

	tenantProtected := v1.Group("")
	tenantProtected.Use(middleware.AuthMiddleware(h.jwtManager))
	{
		h.tenantHandler.RegisterRoutes(tenantProtected)
	}

	// ============================================================
	// Settings Module Routes (all protected)
	// ============================================================

	settingsProtected := v1.Group("/settings")
	settingsProtected.Use(middleware.AuthMiddleware(h.jwtManager))
	{
		// LLM Provider management
		llmProviders := settingsProtected.Group("/llm-providers")
		{
			llmProviders.GET("", h.settingsHandler.ListProviders)
			llmProviders.GET("/:id", h.settingsHandler.GetProvider)
			llmProviders.POST("", h.settingsHandler.CreateProvider)
			llmProviders.PUT("/:id", h.settingsHandler.UpdateProvider)
			llmProviders.DELETE("/:id", h.settingsHandler.DeleteProvider)
			llmProviders.POST("/:id/set-default", h.settingsHandler.SetDefaultProvider)
		}
	}
}
