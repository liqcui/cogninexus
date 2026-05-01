package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AIGateway AI智能网关 - 统一LLM接入
type AIGateway struct {
	config   *GatewayConfig
	logger   *zap.Logger
	router   *Router
	cache    *ResponseCache
	metrics  *Metrics
	limiter  *RateLimiter
	mu       sync.RWMutex
}

// GatewayConfig 网关配置
type GatewayConfig struct {
	// 国产大模型配置
	DeepSeek    *ModelConfig `json:"deepseek"`
	Qwen        *ModelConfig `json:"qwen"`        // 通义千问
	Baichuan    *ModelConfig `json:"baichuan"`    // 百川
	ZhipuAI     *ModelConfig `json:"zhipu_ai"`    // 智谱AI
	MiniMax     *ModelConfig `json:"minimax"`     // MiniMax

	// 国际模型配置
	Claude      *ModelConfig `json:"claude"`
	OpenAI      *ModelConfig `json:"openai"`

	// 本地部署
	LocalVLLM   *ModelConfig `json:"local_vllm"`

	// 全局配置
	DefaultModel    string        `json:"default_model"`
	Timeout         time.Duration `json:"timeout"`
	MaxRetries      int           `json:"max_retries"`
	EnableCache     bool          `json:"enable_cache"`
	CacheTTL        time.Duration `json:"cache_ttl"`
	EnableRateLimit bool          `json:"enable_rate_limit"`
	RateLimit       int           `json:"rate_limit"` // 每分钟请求数
}

// ModelConfig 模型配置
type ModelConfig struct {
	Name        string            `json:"name"`
	Provider    string            `json:"provider"`    // DeepSeek, Alibaba, Baichuan, etc.
	APIKey      string            `json:"api_key"`
	APIBase     string            `json:"api_base"`
	Model       string            `json:"model"`       // 具体模型名称
	MaxTokens   int               `json:"max_tokens"`
	Temperature float64           `json:"temperature"`
	Enabled     bool              `json:"enabled"`
	Priority    int               `json:"priority"`    // 优先级 1-10
	Headers     map[string]string `json:"headers"`
	IsLocal     bool              `json:"is_local"`    // 是否本地部署
}

// ChatRequest 统一的聊天请求格式 (OpenAI兼容)
type ChatRequest struct {
	Model       string          `json:"model"`
	Messages    []ChatMessage   `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	User        string          `json:"user,omitempty"`
}

// ChatMessage 消息结构
type ChatMessage struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"`
}

// ChatResponse 统一的响应格式
type ChatResponse struct {
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	Created int64         `json:"created"`
	Model   string        `json:"model"`
	Choices []ChatChoice  `json:"choices"`
	Usage   TokenUsage    `json:"usage"`
}

// ChatChoice 选项
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

// TokenUsage Token使用统计
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Router 智能路由器
type Router struct {
	models map[string]*ModelConfig
	mu     sync.RWMutex
}

// ResponseCache 响应缓存
type ResponseCache struct {
	cache map[string]*CachedResponse
	ttl   time.Duration
	mu    sync.RWMutex
}

// CachedResponse 缓存的响应
type CachedResponse struct {
	Response  *ChatResponse
	ExpiresAt time.Time
}

// Metrics 指标统计
type Metrics struct {
	TotalRequests    int64
	SuccessRequests  int64
	FailedRequests   int64
	CacheHits        int64
	TotalTokens      int64
	AvgLatency       time.Duration
	ModelStats       map[string]*ModelStats
	mu               sync.RWMutex
}

// ModelStats 模型统计
type ModelStats struct {
	Requests      int64
	SuccessCount  int64
	FailCount     int64
	TotalTokens   int64
	TotalLatency  time.Duration
	AvgLatency    time.Duration
}

// RateLimiter 限流器
type RateLimiter struct {
	limit    int
	window   time.Duration
	requests map[string][]time.Time
	mu       sync.RWMutex
}

// NewAIGateway 创建AI网关实例
func NewAIGateway(config *GatewayConfig, logger *zap.Logger) *AIGateway {
	gateway := &AIGateway{
		config:  config,
		logger:  logger,
		router:  NewRouter(),
		cache:   NewResponseCache(config.CacheTTL),
		metrics: NewMetrics(),
		limiter: NewRateLimiter(config.RateLimit, time.Minute),
	}

	// 注册所有模型
	gateway.registerModels()

	return gateway
}

// registerModels 注册所有已启用的模型
func (g *AIGateway) registerModels() {
	models := map[string]*ModelConfig{
		"deepseek":    g.config.DeepSeek,
		"qwen":        g.config.Qwen,
		"baichuan":    g.config.Baichuan,
		"zhipu":       g.config.ZhipuAI,
		"minimax":     g.config.MiniMax,
		"claude":      g.config.Claude,
		"gpt-4":       g.config.OpenAI,
		"local-vllm":  g.config.LocalVLLM,
	}

	for name, config := range models {
		if config != nil && config.Enabled {
			g.router.RegisterModel(name, config)
			g.logger.Info("Registered AI model",
				zap.String("name", name),
				zap.String("provider", config.Provider),
				zap.Int("priority", config.Priority))
		}
	}
}

// Chat 处理聊天请求
func (g *AIGateway) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	startTime := time.Now()

	// 记录请求
	g.metrics.IncrementTotalRequests()

	// 检查限流
	if g.config.EnableRateLimit {
		if !g.limiter.Allow(req.User) {
			g.metrics.IncrementFailedRequests()
			return nil, fmt.Errorf("rate limit exceeded for user: %s", req.User)
		}
	}

	// 检查缓存
	if g.config.EnableCache {
		cacheKey := g.generateCacheKey(req)
		if cached := g.cache.Get(cacheKey); cached != nil {
			g.metrics.IncrementCacheHits()
			g.logger.Info("Cache hit",
				zap.String("model", req.Model),
				zap.String("user", req.User))
			return cached, nil
		}
	}

	// 选择模型
	modelConfig := g.router.SelectModel(req.Model)
	if modelConfig == nil {
		g.metrics.IncrementFailedRequests()
		return nil, fmt.Errorf("model not found or disabled: %s", req.Model)
	}

	// 调用模型API
	response, err := g.callModelAPI(ctx, modelConfig, req)
	if err != nil {
		g.metrics.IncrementFailedRequests()
		g.metrics.RecordModelError(req.Model)
		g.logger.Error("Failed to call model API",
			zap.String("model", req.Model),
			zap.Error(err))
		return nil, err
	}

	// 记录成功
	latency := time.Since(startTime)
	g.metrics.IncrementSuccessRequests()
	g.metrics.RecordModelSuccess(req.Model, response.Usage.TotalTokens, latency)

	// 缓存响应
	if g.config.EnableCache {
		cacheKey := g.generateCacheKey(req)
		g.cache.Set(cacheKey, response)
	}

	g.logger.Info("Chat request completed",
		zap.String("model", req.Model),
		zap.String("user", req.User),
		zap.Int("total_tokens", response.Usage.TotalTokens),
		zap.Duration("latency", latency))

	return response, nil
}

// callModelAPI 调用具体模型的API
func (g *AIGateway) callModelAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// 根据provider选择不同的调用方式
	switch config.Provider {
	case "DeepSeek":
		return g.callDeepSeekAPI(ctx, config, req)
	case "Alibaba":
		return g.callQwenAPI(ctx, config, req)
	case "Baichuan":
		return g.callBaichuanAPI(ctx, config, req)
	case "ZhipuAI":
		return g.callZhipuAIAPI(ctx, config, req)
	case "MiniMax":
		return g.callMiniMaxAPI(ctx, config, req)
	case "Anthropic":
		return g.callClaudeAPI(ctx, config, req)
	case "OpenAI":
		return g.callOpenAIAPI(ctx, config, req)
	case "LocalVLLM":
		return g.callLocalVLLMAPI(ctx, config, req)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}

// callDeepSeekAPI 调用DeepSeek API
func (g *AIGateway) callDeepSeekAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// DeepSeek API兼容OpenAI格式
	return g.callOpenAICompatibleAPI(ctx, config, req)
}

// callQwenAPI 调用通义千问API
func (g *AIGateway) callQwenAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// 通义千问API格式转换
	apiReq := map[string]interface{}{
		"model": config.Model,
		"input": map[string]interface{}{
			"messages": req.Messages,
		},
		"parameters": map[string]interface{}{
			"max_tokens":  req.MaxTokens,
			"temperature": req.Temperature,
		},
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseQwenResponse)
}

// callBaichuanAPI 调用百川大模型API
func (g *AIGateway) callBaichuanAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// 百川API格式
	apiReq := map[string]interface{}{
		"model":       config.Model,
		"messages":    req.Messages,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseBaichuanResponse)
}

// callZhipuAIAPI 调用智谱AI API
func (g *AIGateway) callZhipuAIAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// 智谱AI API格式
	apiReq := map[string]interface{}{
		"model":    config.Model,
		"messages": req.Messages,
		"max_tokens": req.MaxTokens,
		"temperature": req.Temperature,
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseZhipuAIResponse)
}

// callMiniMaxAPI 调用MiniMax API
func (g *AIGateway) callMiniMaxAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// MiniMax API格式
	apiReq := map[string]interface{}{
		"model":    config.Model,
		"messages": req.Messages,
		"max_tokens": req.MaxTokens,
		"temperature": req.Temperature,
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseMiniMaxResponse)
}

// callClaudeAPI 调用Claude API
func (g *AIGateway) callClaudeAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// Claude API格式转换
	messages := make([]map[string]string, 0)
	systemPrompt := ""

	for _, msg := range req.Messages {
		if msg.Role == "system" {
			systemPrompt = msg.Content
		} else {
			messages = append(messages, map[string]string{
				"role":    msg.Role,
				"content": msg.Content,
			})
		}
	}

	apiReq := map[string]interface{}{
		"model":      config.Model,
		"messages":   messages,
		"max_tokens": req.MaxTokens,
		"temperature": req.Temperature,
	}

	if systemPrompt != "" {
		apiReq["system"] = systemPrompt
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseClaudeResponse)
}

// callOpenAIAPI 调用OpenAI API
func (g *AIGateway) callOpenAIAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	return g.callOpenAICompatibleAPI(ctx, config, req)
}

// callLocalVLLMAPI 调用本地vLLM API
func (g *AIGateway) callLocalVLLMAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	// vLLM兼容OpenAI格式
	return g.callOpenAICompatibleAPI(ctx, config, req)
}

// callOpenAICompatibleAPI 调用OpenAI兼容的API
func (g *AIGateway) callOpenAICompatibleAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
	apiReq := map[string]interface{}{
		"model":       config.Model,
		"messages":    req.Messages,
		"temperature": req.Temperature,
	}

	if req.MaxTokens > 0 {
		apiReq["max_tokens"] = req.MaxTokens
	}

	return g.executeHTTPRequest(ctx, config, apiReq, g.parseOpenAIResponse)
}

// executeHTTPRequest 执行HTTP请求
func (g *AIGateway) executeHTTPRequest(
	ctx context.Context,
	config *ModelConfig,
	apiReq interface{},
	parseFunc func([]byte) (*ChatResponse, error),
) (*ChatResponse, error) {
	// 序列化请求
	reqBody, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", config.APIBase+"/chat/completions", strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+config.APIKey)

	for key, value := range config.Headers {
		httpReq.Header.Set(key, value)
	}

	// 执行请求
	client := &http.Client{Timeout: g.config.Timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	return parseFunc(respBody)
}

// parseOpenAIResponse 解析OpenAI格式响应
func (g *AIGateway) parseOpenAIResponse(body []byte) (*ChatResponse, error) {
	var response ChatResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &response, nil
}

// parseQwenResponse 解析通义千问响应
func (g *AIGateway) parseQwenResponse(body []byte) (*ChatResponse, error) {
	var qwenResp struct {
		Output struct {
			Text         string `json:"text"`
			FinishReason string `json:"finish_reason"`
		} `json:"output"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		RequestID string `json:"request_id"`
	}

	if err := json.Unmarshal(body, &qwenResp); err != nil {
		return nil, err
	}

	return &ChatResponse{
		ID:      qwenResp.RequestID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   "qwen",
		Choices: []ChatChoice{
			{
				Index: 0,
				Message: ChatMessage{
					Role:    "assistant",
					Content: qwenResp.Output.Text,
				},
				FinishReason: qwenResp.Output.FinishReason,
			},
		},
		Usage: TokenUsage{
			PromptTokens:     qwenResp.Usage.InputTokens,
			CompletionTokens: qwenResp.Usage.OutputTokens,
			TotalTokens:      qwenResp.Usage.InputTokens + qwenResp.Usage.OutputTokens,
		},
	}, nil
}

// parseBaichuanResponse 解析百川响应
func (g *AIGateway) parseBaichuanResponse(body []byte) (*ChatResponse, error) {
	// 百川API格式类似OpenAI
	return g.parseOpenAIResponse(body)
}

// parseZhipuAIResponse 解析智谱AI响应
func (g *AIGateway) parseZhipuAIResponse(body []byte) (*ChatResponse, error) {
	// 智谱AI格式类似OpenAI
	return g.parseOpenAIResponse(body)
}

// parseMiniMaxResponse 解析MiniMax响应
func (g *AIGateway) parseMiniMaxResponse(body []byte) (*ChatResponse, error) {
	// MiniMax格式类似OpenAI
	return g.parseOpenAIResponse(body)
}

// parseClaudeResponse 解析Claude响应
func (g *AIGateway) parseClaudeResponse(body []byte) (*ChatResponse, error) {
	var claudeResp struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
		Usage      struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &claudeResp); err != nil {
		return nil, err
	}

	content := ""
	if len(claudeResp.Content) > 0 {
		content = claudeResp.Content[0].Text
	}

	return &ChatResponse{
		ID:      claudeResp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   "claude",
		Choices: []ChatChoice{
			{
				Index: 0,
				Message: ChatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: claudeResp.StopReason,
			},
		},
		Usage: TokenUsage{
			PromptTokens:     claudeResp.Usage.InputTokens,
			CompletionTokens: claudeResp.Usage.OutputTokens,
			TotalTokens:      claudeResp.Usage.InputTokens + claudeResp.Usage.OutputTokens,
		},
	}, nil
}

// generateCacheKey 生成缓存键
func (g *AIGateway) generateCacheKey(req *ChatRequest) string {
	key := fmt.Sprintf("%s:%v:%.2f:%d",
		req.Model,
		req.Messages,
		req.Temperature,
		req.MaxTokens)
	return key
}

// GetMetrics 获取指标统计
func (g *AIGateway) GetMetrics() *Metrics {
	return g.metrics
}

// RegisterRoutes 注册HTTP路由
func (g *AIGateway) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/ai")
	{
		api.POST("/chat/completions", g.handleChatRequest)
		api.GET("/models", g.handleListModels)
		api.GET("/metrics", g.handleGetMetrics)
	}
}

// handleChatRequest 处理聊天请求
func (g *AIGateway) handleChatRequest(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认模型
	if req.Model == "" {
		req.Model = g.config.DefaultModel
	}

	// 从请求头获取用户信息
	req.User = c.GetHeader("X-User-ID")
	if req.User == "" {
		req.User = "anonymous"
	}

	response, err := g.Chat(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// handleListModels 列出所有可用模型
func (g *AIGateway) handleListModels(c *gin.Context) {
	models := g.router.ListModels()
	c.JSON(http.StatusOK, gin.H{
		"models": models,
		"count":  len(models),
	})
}

// handleGetMetrics 获取指标
func (g *AIGateway) handleGetMetrics(c *gin.Context) {
	metrics := g.GetMetrics()
	c.JSON(http.StatusOK, metrics)
}

// NewRouter 创建路由器
func NewRouter() *Router {
	return &Router{
		models: make(map[string]*ModelConfig),
	}
}

// RegisterModel 注册模型
func (r *Router) RegisterModel(name string, config *ModelConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.models[name] = config
}

// SelectModel 选择模型
func (r *Router) SelectModel(name string) *ModelConfig {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.models[name]
}

// ListModels 列出所有模型
func (r *Router) ListModels() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	models := make([]string, 0, len(r.models))
	for name := range r.models {
		models = append(models, name)
	}
	return models
}

// NewResponseCache 创建响应缓存
func NewResponseCache(ttl time.Duration) *ResponseCache {
	cache := &ResponseCache{
		cache: make(map[string]*CachedResponse),
		ttl:   ttl,
	}

	// 启动清理goroutine
	go cache.cleanupLoop()

	return cache
}

// Get 获取缓存
func (c *ResponseCache) Get(key string) *ChatResponse {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cached, exists := c.cache[key]
	if !exists {
		return nil
	}

	if time.Now().After(cached.ExpiresAt) {
		return nil
	}

	return cached.Response
}

// Set 设置缓存
func (c *ResponseCache) Set(key string, response *ChatResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = &CachedResponse{
		Response:  response,
		ExpiresAt: time.Now().Add(c.ttl),
	}
}

// cleanupLoop 清理过期缓存
func (c *ResponseCache) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.cleanup()
	}
}

// cleanup 清理过期项
func (c *ResponseCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, cached := range c.cache {
		if now.After(cached.ExpiresAt) {
			delete(c.cache, key)
		}
	}
}

// NewMetrics 创建指标统计
func NewMetrics() *Metrics {
	return &Metrics{
		ModelStats: make(map[string]*ModelStats),
	}
}

// IncrementTotalRequests 增加总请求数
func (m *Metrics) IncrementTotalRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TotalRequests++
}

// IncrementSuccessRequests 增加成功请求数
func (m *Metrics) IncrementSuccessRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SuccessRequests++
}

// IncrementFailedRequests 增加失败请求数
func (m *Metrics) IncrementFailedRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FailedRequests++
}

// IncrementCacheHits 增加缓存命中数
func (m *Metrics) IncrementCacheHits() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CacheHits++
}

// RecordModelSuccess 记录模型成功
func (m *Metrics) RecordModelSuccess(model string, tokens int, latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.ModelStats[model]; !exists {
		m.ModelStats[model] = &ModelStats{}
	}

	stats := m.ModelStats[model]
	stats.Requests++
	stats.SuccessCount++
	stats.TotalTokens += int64(tokens)
	stats.TotalLatency += latency
	stats.AvgLatency = time.Duration(int64(stats.TotalLatency) / stats.Requests)

	m.TotalTokens += int64(tokens)
}

// RecordModelError 记录模型错误
func (m *Metrics) RecordModelError(model string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.ModelStats[model]; !exists {
		m.ModelStats[model] = &ModelStats{}
	}

	stats := m.ModelStats[model]
	stats.Requests++
	stats.FailCount++
}

// NewRateLimiter 创建限流器
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	limiter := &RateLimiter{
		limit:    limit,
		window:   window,
		requests: make(map[string][]time.Time),
	}

	// 启动清理goroutine
	go limiter.cleanupLoop()

	return limiter
}

// Allow 检查是否允许请求
func (l *RateLimiter) Allow(user string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)

	// 清理过期记录
	if requests, exists := l.requests[user]; exists {
		valid := make([]time.Time, 0)
		for _, t := range requests {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		l.requests[user] = valid
	} else {
		l.requests[user] = make([]time.Time, 0)
	}

	// 检查限流
	if len(l.requests[user]) >= l.limit {
		return false
	}

	// 记录请求
	l.requests[user] = append(l.requests[user], now)
	return true
}

// cleanupLoop 定期清理
func (l *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		l.cleanup()
	}
}

// cleanup 清理过期记录
func (l *RateLimiter) cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)

	for user, requests := range l.requests {
		valid := make([]time.Time, 0)
		for _, t := range requests {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}

		if len(valid) == 0 {
			delete(l.requests, user)
		} else {
			l.requests[user] = valid
		}
	}
}
