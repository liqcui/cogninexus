package scheduler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for scheduler management
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new scheduler handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "scheduler-handler")),
	}
}

// RegisterRoutes registers scheduler routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	scheduler := r.Group("/scheduler")
	{
		scheduler.GET("/queue", h.GetQueue)
		scheduler.GET("/statistics", h.GetStatistics)
		scheduler.POST("/trigger", h.TriggerScheduling)
		scheduler.PATCH("/config", h.UpdateConfig)
		scheduler.POST("/enqueue", h.EnqueueJob)
		scheduler.DELETE("/queue/:job_id", h.DequeueJob)
	}
}

// respondWithError handles error responses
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

// GetQueue retrieves jobs in the scheduling queue
// @Summary Get scheduling queue
// @Description Get jobs in the scheduling queue with statistics
// @Tags scheduler
// @Accept json
// @Produce json
// @Param tenant_id query string false "Tenant ID"
// @Param user_id query string false "User ID"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} GetQueueResponse
// @Failure 401 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/queue [get]
func (h *Handler) GetQueue(c *gin.Context) {
	var req GetQueueRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid query parameters: "+err.Error()))
		return
	}

	// Default pagination
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	jobs, stats := h.service.GetQueue(req.Limit, req.Offset)

	// Filter by tenant/user if specified
	if req.TenantID != "" || req.UserID != "" {
		filtered := make([]JobQueueItem, 0)
		for _, job := range jobs {
			if req.TenantID != "" && job.TenantID != req.TenantID {
				continue
			}
			if req.UserID != "" && job.UserID != req.UserID {
				continue
			}
			filtered = append(filtered, job)
		}
		jobs = filtered
	}

	c.JSON(http.StatusOK, GetQueueResponse{
		Jobs:       jobs,
		Statistics: stats,
		TotalCount: len(jobs),
		Limit:      req.Limit,
		Offset:     req.Offset,
	})
}

// GetStatistics retrieves scheduler statistics
// @Summary Get scheduler statistics
// @Description Get comprehensive scheduler statistics
// @Tags scheduler
// @Accept json
// @Produce json
// @Success 200 {object} GetSchedulerStatsResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/statistics [get]
func (h *Handler) GetStatistics(c *gin.Context) {
	stats := h.service.GetStatistics()
	c.JSON(http.StatusOK, stats)
}

// TriggerScheduling manually triggers a scheduling cycle
// @Summary Trigger scheduling
// @Description Manually trigger a scheduling cycle
// @Tags scheduler
// @Accept json
// @Produce json
// @Param request body TriggerSchedulingRequest false "Trigger request"
// @Success 200 {object} TriggerSchedulingResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/trigger [post]
func (h *Handler) TriggerScheduling(c *gin.Context) {
	var req TriggerSchedulingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Empty body is OK
		req.Force = false
	}

	result := h.service.TriggerScheduling(c.Request.Context())

	if result == nil {
		h.respondWithError(c, errors.Internal("scheduling cycle failed", nil))
		return
	}

	c.JSON(http.StatusOK, TriggerSchedulingResponse{
		Result: *result,
	})
}

// UpdateConfig updates scheduler configuration
// @Summary Update scheduler configuration
// @Description Update scheduler configuration (policy, strategy, weights)
// @Tags scheduler
// @Accept json
// @Produce json
// @Param request body UpdateSchedulerConfigRequest true "Configuration update"
// @Success 200 {object} UpdateSchedulerConfigResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/config [patch]
func (h *Handler) UpdateConfig(c *gin.Context) {
	var req UpdateSchedulerConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	if err := h.service.UpdateConfig(&req); err != nil {
		h.respondWithError(c, err)
		return
	}

	// Return updated config
	stats := h.service.GetStatistics()
	c.JSON(http.StatusOK, UpdateSchedulerConfigResponse{
		Config: stats.Config,
	})
}

// EnqueueJob adds a job to the scheduling queue
// @Summary Enqueue job
// @Description Add a job to the scheduling queue
// @Tags scheduler
// @Accept json
// @Produce json
// @Param request body JobQueueItem true "Job to enqueue"
// @Success 200 {object} map[string]string
// @Failure 400 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/enqueue [post]
func (h *Handler) EnqueueJob(c *gin.Context) {
	var job JobQueueItem
	if err := c.ShouldBindJSON(&job); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	if err := h.service.EnqueueJob(&job); err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "job enqueued successfully",
		"job_id":  job.JobID,
	})
}

// DequeueJob removes a job from the scheduling queue
// @Summary Dequeue job
// @Description Remove a job from the scheduling queue
// @Tags scheduler
// @Accept json
// @Produce json
// @Param job_id path string true "Job ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/scheduler/queue/{job_id} [delete]
func (h *Handler) DequeueJob(c *gin.Context) {
	jobID := c.Param("job_id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	removed := h.service.DequeueJob(jobID)
	if !removed {
		h.respondWithError(c, errors.NotFound("job in queue"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "job removed from queue",
		"job_id":  jobID,
	})
}
