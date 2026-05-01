package job

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for job management
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new job handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "job-handler")),
	}
}

// respondWithError handles error responses
func (h *Handler) respondWithError(c *gin.Context, err error) {
	// Convert to AppError if not already
	var appErr *errors.AppError
	var ok bool

	if appErr, ok = err.(*errors.AppError); !ok {
		// Unknown error, wrap it
		appErr = errors.Internal("an error occurred", err)
	}

	// Log error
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

// RegisterRoutes registers job routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	jobs := r.Group("/jobs")
	{
		jobs.POST("", h.CreateJob)
		jobs.GET("", h.ListJobs)
		jobs.GET("/:id", h.GetJob)
		jobs.DELETE("/:id", h.DeleteJob)
		jobs.POST("/:id/cancel", h.CancelJob)
		jobs.GET("/:id/logs", h.GetJobLogs)
		jobs.PATCH("/:id/status", h.UpdateJobStatus)
		jobs.GET("/statistics", h.GetJobStatistics)
	}
}

// CreateJob creates a new job
// @Summary Create a new job
// @Description Create a new training, inference, or notebook job
// @Tags jobs
// @Accept json
// @Produce json
// @Param job body CreateJobRequest true "Job creation request"
// @Success 200 {object} CreateJobResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 401 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs [post]
func (h *Handler) CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	// Get tenant and user from context (set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		h.respondWithError(c, errors.Unauthorized("tenant not found in context"))
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		h.respondWithError(c, errors.Unauthorized("user not found in context"))
		return
	}

	// Create job
	job, err := h.service.CreateJob(c.Request.Context(), &req, tenantID.(string), userID.(string))
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, CreateJobResponse{Job: job})
}

// ListJobs lists jobs with filters
// @Summary List jobs
// @Description List jobs with optional filters
// @Tags jobs
// @Accept json
// @Produce json
// @Param tenant_id query string false "Tenant ID"
// @Param user_id query string false "User ID"
// @Param type query string false "Job type"
// @Param status query string false "Job status"
// @Param namespace query string false "Kubernetes namespace"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} ListJobsResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 401 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs [get]
func (h *Handler) ListJobs(c *gin.Context) {
	var req ListJobsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid query parameters: "+err.Error()))
		return
	}

	// If tenant_id not provided, use from context
	if req.TenantID == "" {
		if tenantID, exists := c.Get("tenant_id"); exists {
			req.TenantID = tenantID.(string)
		}
	}

	// List jobs
	jobs, total, err := h.service.ListJobs(c.Request.Context(), &req)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, ListJobsResponse{
		Jobs:       jobs,
		TotalCount: total,
		Limit:      req.Limit,
		Offset:     req.Offset,
	})
}

// GetJob retrieves a job by ID
// @Summary Get job details
// @Description Get detailed information about a job
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Success 200 {object} Job
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/{id} [get]
func (h *Handler) GetJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	job, err := h.service.GetJob(c.Request.Context(), jobID)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, job)
}

// DeleteJob deletes a job
// @Summary Delete a job
// @Description Delete a job and its associated resources
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/{id} [delete]
func (h *Handler) DeleteJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	if err := h.service.DeleteJob(c.Request.Context(), jobID); err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "job deleted successfully"})
}

// CancelJob cancels a running job
// @Summary Cancel a job
// @Description Cancel a running or pending job
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Success 200 {object} CancelJobResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/{id}/cancel [post]
func (h *Handler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	if err := h.service.CancelJob(c.Request.Context(), jobID); err != nil {
		h.respondWithError(c, err)
		return
	}

	// Get updated job
	job, err := h.service.GetJob(c.Request.Context(), jobID)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, CancelJobResponse{
		Message: "job cancelled successfully",
		Job:     job,
	})
}

// GetJobLogs retrieves logs from a job
// @Summary Get job logs
// @Description Get logs from a job's pod
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Param tail_lines query int false "Number of lines to tail" default(100)
// @Success 200 {object} GetJobLogsResponse
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/{id}/logs [get]
func (h *Handler) GetJobLogs(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	// Get tail lines from query parameter
	var req GetJobLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid query parameters: "+err.Error()))
		return
	}

	// Default to 100 lines if not specified
	tailLines := req.TailLines
	if tailLines == 0 {
		tailLines = 100
	}

	logs, err := h.service.GetJobLogs(c.Request.Context(), jobID, tailLines)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, GetJobLogsResponse{Logs: logs})
}

// UpdateJobStatus updates a job's status (admin only)
// @Summary Update job status
// @Description Update a job's status (admin only)
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Param request body UpdateJobRequest true "Update request"
// @Success 200 {object} UpdateJobResponse
// @Failure 400 {object} errors.ErrorResponse
// @Failure 404 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/{id}/status [patch]
func (h *Handler) UpdateJobStatus(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		h.respondWithError(c, errors.InvalidRequest("job ID is required"))
		return
	}

	var req UpdateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondWithError(c, errors.InvalidRequest("invalid request body: "+err.Error()))
		return
	}

	if req.Status == "" {
		h.respondWithError(c, errors.InvalidRequest("status is required"))
		return
	}

	if err := h.service.UpdateJobStatus(c.Request.Context(), jobID, req.Status); err != nil {
		h.respondWithError(c, err)
		return
	}

	// Get updated job
	job, err := h.service.GetJob(c.Request.Context(), jobID)
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, UpdateJobResponse{Job: job})
}

// GetJobStatistics retrieves job statistics
// @Summary Get job statistics
// @Description Get job statistics for a tenant
// @Tags jobs
// @Accept json
// @Produce json
// @Success 200 {object} JobStatistics
// @Failure 401 {object} errors.ErrorResponse
// @Failure 500 {object} errors.ErrorResponse
// @Router /api/v1/jobs/statistics [get]
func (h *Handler) GetJobStatistics(c *gin.Context) {
	// Get tenant from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		h.respondWithError(c, errors.Unauthorized("tenant not found in context"))
		return
	}

	stats, err := h.service.GetJobStatistics(c.Request.Context(), tenantID.(string))
	if err != nil {
		h.respondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}
