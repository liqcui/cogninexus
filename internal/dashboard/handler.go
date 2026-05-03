package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// StatsResponse 统计数据响应
type StatsResponse struct {
	TotalGPUs       int `json:"total_gpus"`
	AvailableGPUs   int `json:"available_gpus"`
	RunningJobs     int `json:"running_jobs"`
	ActiveWorkflows int `json:"active_workflows"`
}

// Handler Dashboard处理器
type Handler struct {
	gpuService      GPUService
	jobService      JobService
	workflowService WorkflowService
}

// GPUService GPU服务接口
type GPUService interface {
	GetTotalGPUs(ctx context.Context) (int, error)
	GetAvailableGPUs(ctx context.Context) (int, error)
}

// JobService 任务服务接口
type JobService interface {
	GetRunningJobsCount(ctx context.Context) (int, error)
}

// WorkflowService 工作流服务接口
type WorkflowService interface {
	GetActiveWorkflowsCount(ctx context.Context) (int, error)
}

// NewHandler 创建新的Dashboard处理器
func NewHandler(gpu GPUService, job JobService, workflow WorkflowService) *Handler {
	return &Handler{
		gpuService:      gpu,
		jobService:      job,
		workflowService: workflow,
	}
}

// GetStats 获取Dashboard统计数据
// @Summary 获取Dashboard统计数据
// @Description 获取GPU、任务、工作流的实时统计数据
// @Tags Dashboard
// @Produce json
// @Success 200 {object} StatsResponse
// @Router /api/dashboard/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// 并发获取所有统计数据
	type result struct {
		totalGPUs       int
		availableGPUs   int
		runningJobs     int
		activeWorkflows int
		err             error
	}

	resultChan := make(chan result, 1)

	go func() {
		var res result

		// 获取GPU总数
		totalGPUs, err := h.gpuService.GetTotalGPUs(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.totalGPUs = totalGPUs

		// 获取可用GPU数
		availableGPUs, err := h.gpuService.GetAvailableGPUs(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.availableGPUs = availableGPUs

		// 获取运行中任务数
		runningJobs, err := h.jobService.GetRunningJobsCount(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.runningJobs = runningJobs

		// 获取活跃工作流数
		activeWorkflows, err := h.workflowService.GetActiveWorkflowsCount(ctx)
		if err != nil {
			res.err = err
			resultChan <- res
			return
		}
		res.activeWorkflows = activeWorkflows

		resultChan <- res
	}()

	select {
	case res := <-resultChan:
		if res.err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to fetch statistics",
			})
			return
		}

		c.JSON(http.StatusOK, StatsResponse{
			TotalGPUs:       res.totalGPUs,
			AvailableGPUs:   res.availableGPUs,
			RunningJobs:     res.runningJobs,
			ActiveWorkflows: res.activeWorkflows,
		})

	case <-ctx.Done():
		c.JSON(http.StatusRequestTimeout, gin.H{
			"error": "Request timeout",
		})
	}
}

// GetStatsJSON 获取统计数据的纯JSON响应（用于测试）
func (h *Handler) GetStatsJSON(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	stats := StatsResponse{}

	// 获取GPU统计
	if totalGPUs, err := h.gpuService.GetTotalGPUs(ctx); err == nil {
		stats.TotalGPUs = totalGPUs
	}

	if availableGPUs, err := h.gpuService.GetAvailableGPUs(ctx); err == nil {
		stats.AvailableGPUs = availableGPUs
	}

	// 获取任务统计
	if runningJobs, err := h.jobService.GetRunningJobsCount(ctx); err == nil {
		stats.RunningJobs = runningJobs
	}

	// 获取工作流统计
	if activeWorkflows, err := h.workflowService.GetActiveWorkflowsCount(ctx); err == nil {
		stats.ActiveWorkflows = activeWorkflows
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(stats)
}
