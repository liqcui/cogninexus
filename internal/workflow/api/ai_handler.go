package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/pkg/ai"
	"github.com/liqcui/cogninexus/pkg/analysis"
	"github.com/liqcui/cogninexus/pkg/metrics"
)

// AIHandler AI功能API处理器
type AIHandler struct {
	llmClient       ai.LLMClient
	generator       *ai.WorkflowGenerator
	analyzer        *ai.AITestAnalyzer
	builders        map[string]*ai.InteractiveTemplateBuilder // sessionID -> builder
}

// NewAIHandler 创建AI处理器
func NewAIHandler(config *ai.LLMConfig) (*AIHandler, error) {
	llmClient, err := ai.NewLLMClient(config)
	if err != nil {
		return nil, err
	}

	return &AIHandler{
		llmClient: llmClient,
		generator: ai.NewWorkflowGenerator(llmClient),
		analyzer:  ai.NewAITestAnalyzer(llmClient),
		builders:  make(map[string]*ai.InteractiveTemplateBuilder),
	}, nil
}

// GenerateTemplateFromNLRequest 自然语言生成模板请求
type GenerateTemplateFromNLRequest struct {
	UserInput   string `json:"user_input" binding:"required"`
	LLMProvider string `json:"llm_provider,omitempty"` // Optional: specify which LLM to use
}

// GenerateTemplateFromNL 从自然语言生成模板
// @Summary 从自然语言生成工作流模板
// @Description 用户输入自然语言描述，AI自动生成完整的工作流模板
// @Tags AI
// @Accept json
// @Produce json
// @Param request body GenerateTemplateFromNLRequest true "自然语言输入"
// @Success 200 {object} ai.GenerateTemplateResponse
// @Router /api/v1/ai/generate-template [post]
func (h *AIHandler) GenerateTemplateFromNL(c *gin.Context) {
	var req GenerateTemplateFromNLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	response, err := h.generator.GenerateWorkflowFromNL(c.Request.Context(), req.UserInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate template: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// StartInteractiveSessionRequest 启动交互式会话请求
type StartInteractiveSessionRequest struct {
	InitialInput string `json:"initial_input"`
}

// StartInteractiveSessionResponse 启动交互式会话响应
type StartInteractiveSessionResponse struct {
	SessionID string `json:"session_id"`
	Response  string `json:"response"`
}

// StartInteractiveSession 启动交互式模板创建会话
// @Summary 启动交互式模板创建会话
// @Description 开始与AI的多轮对话，逐步创建自定义模板
// @Tags AI
// @Accept json
// @Produce json
// @Param request body StartInteractiveSessionRequest true "初始输入"
// @Success 200 {object} StartInteractiveSessionResponse
// @Router /api/v1/ai/interactive/start [post]
func (h *AIHandler) StartInteractiveSession(c *gin.Context) {
	var req StartInteractiveSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// 创建新会话
	sessionID := uuid.New().String()
	builder := ai.NewInteractiveTemplateBuilder(h.llmClient, sessionID)
	h.builders[sessionID] = builder

	// 处理初始输入
	response, err := builder.ProcessUserInput(c.Request.Context(), req.InitialInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to start session: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, StartInteractiveSessionResponse{
		SessionID: sessionID,
		Response:  response,
	})
}

// ContinueInteractiveSessionRequest 继续交互式会话请求
type ContinueInteractiveSessionRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	UserInput string `json:"user_input" binding:"required"`
}

// ContinueInteractiveSessionResponse 继续交互式会话响应
type ContinueInteractiveSessionResponse struct {
	Response       string                          `json:"response"`
	Template       *ai.GenerateTemplateResponse    `json:"template,omitempty"`
	Completed      bool                            `json:"completed"`
}

// ContinueInteractiveSession 继续交互式会话
// @Summary 继续交互式模板创建会话
// @Description 在现有会话中继续与AI对话
// @Tags AI
// @Accept json
// @Produce json
// @Param request body ContinueInteractiveSessionRequest true "会话输入"
// @Success 200 {object} ContinueInteractiveSessionResponse
// @Router /api/v1/ai/interactive/continue [post]
func (h *AIHandler) ContinueInteractiveSession(c *gin.Context) {
	var req ContinueInteractiveSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	builder, exists := h.builders[req.SessionID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Session not found",
		})
		return
	}

	response, err := builder.ProcessUserInput(c.Request.Context(), req.UserInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process input: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ContinueInteractiveSessionResponse{
		Response:  response,
		Completed: false,
	})
}

// AnalyzeTestResultsWithAIRequest AI分析测试结果请求
type AnalyzeTestResultsWithAIRequest struct {
	CoreMetrics         *metrics.CoreMetrics          `json:"core_metrics" binding:"required"`
	StandardsComparison *analysis.StandardsComparison `json:"standards_comparison"`
}

// AnalyzeTestResultsWithAI AI分析测试结果
// @Summary AI分析测试结果
// @Description 使用AI深度分析测试结果并生成优化建议
// @Tags AI
// @Accept json
// @Produce json
// @Param request body AnalyzeTestResultsWithAIRequest true "测试结果数据"
// @Success 200 {object} analysis.AIOptimizationSuggestion
// @Router /api/v1/ai/analyze-results [post]
func (h *AIHandler) AnalyzeTestResultsWithAI(c *gin.Context) {
	var req AnalyzeTestResultsWithAIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	suggestion, err := h.analyzer.AnalyzeTestResults(
		c.Request.Context(),
		req.CoreMetrics,
		req.StandardsComparison,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to analyze results: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, suggestion)
}

// OptimizeParametersRequest 优化参数请求
type OptimizeParametersRequest struct {
	CurrentConfig      map[string]interface{} `json:"current_config" binding:"required"`
	PerformanceMetrics *metrics.CoreMetrics   `json:"performance_metrics"`
	Goal               string                 `json:"goal" binding:"required"`
}

// OptimizeParametersResponse 优化参数响应
type OptimizeParametersResponse struct {
	OptimizedConfig map[string]interface{} `json:"optimized_config"`
	Reasoning       string                 `json:"reasoning"`
	ExpectedImpact  string                 `json:"expected_impact"`
}

// OptimizeParameters AI优化参数
// @Summary AI优化配置参数
// @Description 使用AI优化当前配置以达到指定目标
// @Tags AI
// @Accept json
// @Produce json
// @Param request body OptimizeParametersRequest true "优化请求"
// @Success 200 {object} OptimizeParametersResponse
// @Router /api/v1/ai/optimize-parameters [post]
func (h *AIHandler) OptimizeParameters(c *gin.Context) {
	var req OptimizeParametersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	optimizedConfig, err := h.analyzer.OptimizeParameters(
		c.Request.Context(),
		req.CurrentConfig,
		req.PerformanceMetrics,
		req.Goal,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to optimize parameters: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, OptimizeParametersResponse{
		OptimizedConfig: optimizedConfig,
	})
}

// AskAIRequest 询问AI请求
type AskAIRequest struct {
	Question    string               `json:"question" binding:"required"`
	CoreMetrics *metrics.CoreMetrics `json:"core_metrics"`
}

// AskAIResponse 询问AI响应
type AskAIResponse struct {
	Answer string `json:"answer"`
}

// AskAI 询问AI关于测试结果的问题
// @Summary 询问AI关于测试结果
// @Description 用户可以用自然语言提问关于测试结果的任何问题
// @Tags AI
// @Accept json
// @Produce json
// @Param request body AskAIRequest true "问题"
// @Success 200 {object} AskAIResponse
// @Router /api/v1/ai/ask [post]
func (h *AIHandler) AskAI(c *gin.Context) {
	var req AskAIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	answer, err := h.analyzer.ExplainResults(
		c.Request.Context(),
		req.CoreMetrics,
		req.Question,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get answer: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, AskAIResponse{
		Answer: answer,
	})
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Messages []ai.Message `json:"messages" binding:"required"`
	Stream   bool         `json:"stream"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Response string `json:"response"`
}

// Chat 通用AI聊天接口
// @Summary 通用AI聊天
// @Description 与AI进行自由对话
// @Tags AI
// @Accept json
// @Produce json
// @Param request body ChatRequest true "聊天消息"
// @Success 200 {object} ChatResponse
// @Router /api/v1/ai/chat [post]
func (h *AIHandler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	if req.Stream {
		// 流式响应
		h.streamChat(c, req.Messages)
		return
	}

	// 普通响应
	chatReq := &ai.ChatRequest{
		Messages: req.Messages,
	}

	response, err := h.llmClient.Chat(c.Request.Context(), chatReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to chat: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ChatResponse{
		Response: response.Content,
	})
}

// streamChat 流式聊天
func (h *AIHandler) streamChat(c *gin.Context, messages []ai.Message) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	chatReq := &ai.ChatRequest{
		Messages: messages,
		Stream:   true,
	}

	stream, err := h.llmClient.StreamChat(c.Request.Context(), chatReq)
	if err != nil {
		c.SSEvent("error", err.Error())
		return
	}

	for chunk := range stream {
		c.SSEvent("message", chunk)
		c.Writer.Flush()
	}

	c.SSEvent("done", "")
}

// CleanupSessions 清理过期会话
func (h *AIHandler) CleanupSessions() {
	// 定期清理超过1小时未使用的会话
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		for sessionID := range h.builders {
			// 简单清理：删除超过1小时的会话
			// 注意：这里无法访问builder的内部状态，可以考虑在builder中添加公开的LastUpdated方法
			// 暂时保留所有会话，或者使用会话ID中的时间戳来判断
			_ = now
			_ = sessionID
			// TODO: 需要在ai包中的InteractiveTemplateBuilder添加GetLastUpdated()方法
		}
	}
}
