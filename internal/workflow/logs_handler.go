package workflow

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// LogsHandler handles workflow log requests
type LogsHandler struct {
	service  *Service
	logger   *zap.Logger
	upgrader websocket.Upgrader
}

// NewLogsHandler creates a new logs handler
func NewLogsHandler(service *Service) *LogsHandler {
	return &LogsHandler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "logs-handler")),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// Allow all origins for development
				// TODO: Restrict origins in production
				return true
			},
		},
	}
}

// StreamLogs handles WebSocket connections for real-time log streaming
// GET /api/v1/workflows/:id/logs/:node_id/stream
func (h *LogsHandler) StreamLogs(c *gin.Context) {
	workflowID := c.Param("id")
	nodeID := c.Param("node_id")

	h.logger.Info("WebSocket log stream request",
		zap.String("workflow_id", workflowID),
		zap.String("node_id", nodeID),
	)

	// Upgrade HTTP connection to WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade to WebSocket", zap.Error(err))
		return
	}
	defer conn.Close()

	// Get the workflow to find Argo workflow name
	// Get tenant ID from context (dev mode uses default)
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	workflow, err := h.service.GetWorkflow(c.Request.Context(), workflowID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get workflow", zap.Error(err))
		conn.WriteMessage(websocket.TextMessage, []byte("Error: Failed to get workflow"))
		return
	}

	if workflow.ArgoWorkflowName == "" {
		conn.WriteMessage(websocket.TextMessage, []byte("Error: Workflow not yet submitted to Argo"))
		return
	}

	// Check if Argo client is available
	if h.service.argoClient == nil {
		conn.WriteMessage(websocket.TextMessage, []byte("Error: Argo integration not available"))
		return
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Minute)
	defer cancel()

	// Start streaming logs
	logChan, errChan := h.service.argoClient.StreamWorkflowLogs(ctx, workflow.ArgoWorkflowName, nodeID)

	// Create a ping ticker to keep connection alive
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case log, ok := <-logChan:
			if !ok {
				// Log channel closed
				h.logger.Info("Log stream finished")
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, []byte(log)); err != nil {
				h.logger.Error("Failed to write log message", zap.Error(err))
				return
			}

		case err, ok := <-errChan:
			if ok && err != nil {
				h.logger.Error("Error in log stream", zap.Error(err))
				conn.WriteMessage(websocket.TextMessage, []byte("Error: "+err.Error()))
			}
			return

		case <-pingTicker.C:
			// Send ping to keep connection alive
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				h.logger.Error("Failed to send ping", zap.Error(err))
				return
			}

		case <-ctx.Done():
			h.logger.Info("Log stream context cancelled")
			return
		}
	}
}

// GetLogs retrieves historical logs for a workflow node
// GET /api/v1/workflows/:id/logs/:node_id
func (h *LogsHandler) GetLogs(c *gin.Context) {
	workflowID := c.Param("id")
	nodeID := c.Param("node_id")

	h.logger.Info("Fetching workflow logs",
		zap.String("workflow_id", workflowID),
		zap.String("node_id", nodeID),
	)

	// Get the workflow
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	workflow, err := h.service.GetWorkflow(c.Request.Context(), workflowID, tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Workflow not found",
		})
		return
	}

	if workflow.ArgoWorkflowName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Workflow not yet submitted to Argo",
		})
		return
	}

	// Check if Argo client is available
	if h.service.argoClient == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Argo integration not available",
		})
		return
	}

	// Get logs
	logs, err := h.service.argoClient.GetWorkflowLogs(c.Request.Context(), workflow.ArgoWorkflowName, nodeID)
	if err != nil {
		h.logger.Error("Failed to get logs", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve logs: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow_id": workflowID,
		"node_id":     nodeID,
		"logs":        logs,
	})
}

// RegisterRoutes registers log-related routes
func (h *LogsHandler) RegisterRoutes(rg *gin.RouterGroup) {
	workflows := rg.Group("/workflows")
	{
		// Note: Basic logs endpoint is already registered in workflow handler
		// We only add the WebSocket streaming endpoint here
		workflows.GET("/:id/logs/:node_id/stream", h.StreamLogs)
	}
}
