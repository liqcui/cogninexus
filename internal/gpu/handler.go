package gpu

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler GPU处理器
type Handler struct {
	service *GPUService
}

// NewHandler 创建GPU处理器
func NewHandler(service *GPUService) *Handler {
	return &Handler{service: service}
}

// GetGPUNodes 获取GPU节点列表
func (h *Handler) GetGPUNodes(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// 获取查询参数
	status := c.Query("status")

	var nodes []GPUListItem
	var err error

	if status != "" && status != "all" {
		nodes, err = h.service.GetGPUNodesByStatus(ctx, status)
	} else {
		nodes, err = h.service.GetGPUNodes(ctx)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get GPU nodes",
		})
		return
	}

	c.JSON(http.StatusOK, nodes)
}
