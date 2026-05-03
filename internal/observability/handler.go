package observability

import (
	"github.com/gin-gonic/gin"

	"github.com/liqcui/cogninexus/internal/dashboard"
	"github.com/liqcui/cogninexus/internal/monitor"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// JWTValidator interface for authentication middleware
type JWTValidator interface {
	ValidateToken(token string) (map[string]interface{}, error)
}

// Handler consolidates monitor and dashboard handlers
type Handler struct {
	monitorHandler   *monitor.Handler
	dashboardHandler *dashboard.Handler
	jwtManager       JWTValidator
}

// NewHandler creates a new observability handler
func NewHandler(
	monitorHandler *monitor.Handler,
	dashboardHandler *dashboard.Handler,
	jwtManager JWTValidator,
) *Handler {
	return &Handler{
		monitorHandler:   monitorHandler,
		dashboardHandler: dashboardHandler,
		jwtManager:       jwtManager,
	}
}

// RegisterRoutes registers all observability service routes
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")

	// Authentication middleware
	authMiddleware := middleware.AuthMiddleware(h.jwtManager)

	// ===== Monitor Routes =====
	// Prometheus metrics collection, alerting, notification channels
	if h.monitorHandler != nil {
		monitorGroup := v1.Group("/monitor")
		monitorGroup.Use(authMiddleware)
		h.monitorHandler.RegisterRoutes(monitorGroup)
	}

	// ===== Dashboard Routes =====
	// Dashboard statistics and visualization data
	// Uses database queries directly - no HTTP calls to other services
	if h.dashboardHandler != nil {
		dashboardGroup := v1.Group("/dashboard")
		dashboardGroup.Use(authMiddleware)
		{
			// Get real-time statistics (GPU, jobs, workflows)
			dashboardGroup.GET("/stats", h.dashboardHandler.GetStats)
		}
	}
}
