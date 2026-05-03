package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// AtomicStepsHandler handles atomic steps API requests
type AtomicStepsHandler struct{}

// NewAtomicStepsHandler creates a new atomic steps handler
func NewAtomicStepsHandler() *AtomicStepsHandler {
	return &AtomicStepsHandler{}
}

// ListAtomicSteps lists all atomic steps or filters by category
// @Summary List atomic steps
// @Description Get list of all atomic steps, optionally filtered by category
// @Tags atomic-steps
// @Accept json
// @Produce json
// @Param category query string false "Filter by category (data, training, evaluation, benchmark, analysis, stability)"
// @Success 200 {array} template.AtomicStep
// @Router /api/v1/workflow/atomic-steps [get]
func (h *AtomicStepsHandler) ListAtomicSteps(c *gin.Context) {
	category := c.Query("category")

	steps, err := template.GlobalAtomicStepRegistry.List(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list atomic steps",
		})
		return
	}

	c.JSON(http.StatusOK, steps)
}

// GetAtomicStep gets a single atomic step by ID
// @Summary Get atomic step
// @Description Get details of a specific atomic step
// @Tags atomic-steps
// @Accept json
// @Produce json
// @Param id path string true "Step ID"
// @Success 200 {object} template.AtomicStep
// @Failure 404 {object} map[string]string
// @Router /api/v1/workflow/atomic-steps/{id} [get]
func (h *AtomicStepsHandler) GetAtomicStep(c *gin.Context) {
	stepID := c.Param("id")

	step, err := template.GlobalAtomicStepRegistry.Get(stepID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Atomic step not found",
			"id":    stepID,
		})
		return
	}

	c.JSON(http.StatusOK, step)
}

// GetAtomicStepStatistics gets statistics about atomic steps
// @Summary Get atomic step statistics
// @Description Get statistics about registered atomic steps
// @Tags atomic-steps
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/workflow/atomic-steps/statistics [get]
func (h *AtomicStepsHandler) GetAtomicStepStatistics(c *gin.Context) {
	allSteps, err := template.GlobalAtomicStepRegistry.List("")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get statistics",
		})
		return
	}

	// Calculate statistics
	categoryCounts := make(map[string]int)
	gpuRequiredCount := 0

	for _, step := range allSteps {
		categoryCounts[step.Category]++
		if step.GPURequired {
			gpuRequiredCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total_steps":        len(allSteps),
		"by_category":        categoryCounts,
		"gpu_required_count": gpuRequiredCount,
	})
}
