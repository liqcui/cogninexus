package aiassistant

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

// Handler AI助手HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建处理器
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	assistant := r.Group("/ai-assistant")
	{
		// 聊天
		assistant.POST("/chat",
			middleware.RequirePermission(middleware.PermissionAIAssistantUse),
			h.Chat)

		// 对话历史
		assistant.GET("/history",
			middleware.RequirePermission(middleware.PermissionAIAssistantUse),
			h.GetHistory)

		// 热门话题
		assistant.GET("/hot-topics",
			middleware.RequirePermission(middleware.PermissionAIAssistantUse),
			h.GetHotTopics)

		// 删除会话
		assistant.DELETE("/sessions/:sessionId",
			middleware.RequirePermission(middleware.PermissionAIAssistantUse),
			h.DeleteSession)
	}
}

// Chat 处理聊天请求
func (h *Handler) Chat(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	response, err := h.service.Chat(c.Request.Context(), user.UserID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_process_chat",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetHistory 获取对话历史
func (h *Handler) GetHistory(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)

	var req GetHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	history, err := h.service.GetHistory(c.Request.Context(), user.UserID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_history",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, history)
}

// GetHotTopics 获取热门话题
func (h *Handler) GetHotTopics(c *gin.Context) {
	limit := 5
	if l := c.Query("limit"); l != "" {
		if parsed, err := parseLimit(l); err == nil {
			limit = parsed
		}
	}

	topics, err := h.service.GetHotTopics(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_get_hot_topics",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, topics)
}

// DeleteSession 删除会话
func (h *Handler) DeleteSession(c *gin.Context) {
	user := c.MustGet("user").(*middleware.UserClaims)
	sessionID := c.Param("sessionId")

	if err := h.service.DeleteSession(c.Request.Context(), user.UserID, sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed_to_delete_session",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "session deleted successfully",
	})
}

// parseLimit 解析limit参数
func parseLimit(s string) (int, error) {
	var limit int
	if _, err := fmt.Sscanf(s, "%d", &limit); err != nil {
		return 0, err
	}
	if limit <= 0 || limit > 20 {
		return 5, nil
	}
	return limit, nil
}
