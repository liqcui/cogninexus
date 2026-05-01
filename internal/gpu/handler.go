package gpu

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for GPU resources
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new GPU handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "gpu-handler")),
	}
}

// ListNodes handles listing GPU nodes
// @Summary List GPU nodes
// @Description Get list of GPU nodes with optional filters
// @Tags gpu
// @Accept json
// @Produce json
// @Param status query string false "Node status filter"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} ListGPUNodesResponse
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/nodes [get]
func (h *Handler) ListNodes(c *gin.Context) {
	var req ListGPUNodesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid query parameters: "+err.Error()))
		return
	}

	resp, err := h.service.ListNodes(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetNode handles getting a specific GPU node
// @Summary Get GPU node
// @Description Get detailed information about a GPU node
// @Tags gpu
// @Produce json
// @Param id path string true "Node ID"
// @Success 200 {object} GPUNodeInfo
// @Failure 404 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/nodes/{id} [get]
func (h *Handler) GetNode(c *gin.Context) {
	nodeID := c.Param("id")
	if nodeID == "" {
		h.respondWithError(c, errors.InvalidRequest("node ID is required"))
		return
	}

	nodeInfo, err := h.service.GetNode(c.Request.Context(), nodeID)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, nodeInfo)
}

// ListGPUs handles listing GPU devices
// @Summary List GPUs
// @Description Get list of GPU devices with optional filters
// @Tags gpu
// @Produce json
// @Param node_id query string false "Node ID filter"
// @Param status query string false "Status filter"
// @Param tenant_id query string false "Tenant ID filter"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} ListGPUsResponse
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/devices [get]
func (h *Handler) ListGPUs(c *gin.Context) {
	var req ListGPUsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid query parameters: "+err.Error()))
		return
	}

	resp, err := h.service.ListGPUs(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreatePool handles creating a GPU pool
// @Summary Create GPU pool
// @Description Create a new GPU resource pool for a tenant
// @Tags gpu
// @Accept json
// @Produce json
// @Param request body CreatePoolRequest true "Pool creation request"
// @Success 201 {object} CreatePoolResponse
// @Failure 400 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/pools [post]
func (h *Handler) CreatePool(c *gin.Context) {
	var req CreatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	// Get tenant ID from context (set by auth middleware)
	if tenantID, exists := c.Get("tenant_id"); exists {
		req.TenantID = tenantID.(string)
	}

	resp, err := h.service.CreatePool(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// AllocateGPUs handles GPU allocation
// @Summary Allocate GPUs
// @Description Allocate GPUs for a workload
// @Tags gpu
// @Accept json
// @Produce json
// @Param request body AllocateGPURequest true "Allocation request"
// @Success 200 {object} AllocateGPUResponse
// @Failure 400 {object} errors.AppError
// @Failure 503 {object} errors.AppError "Insufficient GPUs"
// @Security BearerAuth
// @Router /api/v1/gpu/allocate [post]
func (h *Handler) AllocateGPUs(c *gin.Context) {
	var req AllocateGPURequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	// Get tenant and user ID from context
	if tenantID, exists := c.Get("tenant_id"); exists {
		req.TenantID = tenantID.(string)
	}
	if userID, exists := c.Get("user_id"); exists {
		req.UserID = userID.(string)
	}

	resp, err := h.service.AllocateGPUs(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ReleaseGPUs handles GPU release
// @Summary Release GPUs
// @Description Release allocated GPUs
// @Tags gpu
// @Accept json
// @Produce json
// @Param request body ReleaseGPURequest true "Release request"
// @Success 200 {object} ReleaseGPUResponse
// @Failure 400 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/release [post]
func (h *Handler) ReleaseGPUs(c *gin.Context) {
	var req ReleaseGPURequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	resp, err := h.service.ReleaseGPUs(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetUtilization handles getting GPU utilization summary
// @Summary Get GPU utilization
// @Description Get GPU utilization summary for a tenant
// @Tags gpu
// @Produce json
// @Success 200 {object} GPUUtilizationSummary
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/utilization [get]
func (h *Handler) GetUtilization(c *gin.Context) {
	// Get tenant ID from context
	tenantID := ""
	if tid, exists := c.Get("tenant_id"); exists {
		tenantID = tid.(string)
	}

	summary, err := h.service.GetUtilizationSummary(c.Request.Context(), tenantID)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, summary)
}

// SyncNodes handles manual GPU node synchronization
// @Summary Sync GPU nodes
// @Description Trigger manual synchronization of GPU nodes from Kubernetes
// @Tags gpu
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/gpu/sync [post]
func (h *Handler) SyncNodes(c *gin.Context) {
	if err := h.service.SyncGPUNodes(c.Request.Context()); err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "GPU node synchronization triggered",
	})
}

// respondWithError sends an error response
func (h *Handler) respondWithError(c *gin.Context, err error) {
	var appErr *errors.AppError
	var ok bool

	if appErr, ok = err.(*errors.AppError); !ok {
		appErr = errors.Internal("an error occurred", err)
	}

	h.logger.Error("Request failed",
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
		zap.String("error_code", string(appErr.Code)),
		zap.String("error_message", appErr.Message),
		zap.Error(appErr.Err),
	)

	c.JSON(appErr.HTTPStatus, gin.H{
		"error": gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
			"details": appErr.Details,
		},
	})
}
