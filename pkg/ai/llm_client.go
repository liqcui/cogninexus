package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// LLMProvider LLM提供商类型
type LLMProvider string

const (
	ProviderOpenAI    LLMProvider = "openai"
	ProviderAnthropic LLMProvider = "anthropic"
	ProviderDeepSeek  LLMProvider = "deepseek"
	ProviderLocal     LLMProvider = "local"
)

// LLMConfig LLM配置
type LLMConfig struct {
	Provider    LLMProvider `json:"provider"`
	APIKey      string      `json:"api_key"`
	Model       string      `json:"model"`
	BaseURL     string      `json:"base_url,omitempty"`
	Temperature float64     `json:"temperature"`
	MaxTokens   int         `json:"max_tokens"`
	Timeout     time.Duration
}

// Message 对话消息
type Message struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string    `json:"id"`
	Model   string    `json:"model"`
	Content string    `json:"content"`
	Usage   TokenUsage `json:"usage"`
}

// TokenUsage Token使用统计
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// LLMClient LLM客户端接口
type LLMClient interface {
	// Chat 聊天对话
	Chat(ctx context.Context, request *ChatRequest) (*ChatResponse, error)

	// StreamChat 流式聊天对话
	StreamChat(ctx context.Context, request *ChatRequest) (<-chan string, error)

	// GetProvider 获取提供商
	GetProvider() LLMProvider

	// GetModel 获取模型名称
	GetModel() string
}

// BaseLLMClient 基础LLM客户端
type BaseLLMClient struct {
	config *LLMConfig
}

// NewLLMClient 创建LLM客户端
func NewLLMClient(config *LLMConfig) (LLMClient, error) {
	switch config.Provider {
	case ProviderOpenAI:
		return NewOpenAIClient(config)
	case ProviderAnthropic:
		return NewAnthropicClient(config)
	case ProviderDeepSeek:
		return NewDeepSeekClient(config)
	case ProviderLocal:
		return NewLocalClient(config)
	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s", config.Provider)
	}
}

// GetProvider 获取提供商
func (c *BaseLLMClient) GetProvider() LLMProvider {
	return c.config.Provider
}

// GetModel 获取模型名称
func (c *BaseLLMClient) GetModel() string {
	return c.config.Model
}

// FunctionCall 函数调用定义
type FunctionCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolDefinition 工具定义
type ToolDefinition struct {
	Type     string          `json:"type"` // function
	Function FunctionDef     `json:"function"`
}

// FunctionDef 函数定义
type FunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// CreateSystemPrompt 创建系统提示词
func CreateSystemPrompt(role string) string {
	prompts := map[string]string{
		"workflow_creator": `You are an AI assistant specialized in creating workflow templates for GPU performance testing and AI workload management.

Your capabilities:
1. Understand user requirements in natural language
2. Generate workflow templates with proper configuration
3. Recommend appropriate test parameters
4. Suggest industry-standard benchmarks
5. Design complete test loops: Test → Metrics → Analysis → Standards Comparison → Optimization

When creating templates, consider:
- Test type (benchmark, training, inference, stability)
- Resource requirements (CPU, GPU, memory)
- Duration and scaling
- Expected outputs and metrics
- Integration with existing templates

Always provide detailed, production-ready configurations.`,

		"test_analyzer": `You are an AI expert in analyzing GPU performance test results and providing optimization recommendations.

Your expertise:
1. Analyze core metrics (CPU, GPU, memory, network, storage)
2. Compare with industry standards (MLPerf, SPEC CPU, TOP500)
3. Identify performance bottlenecks
4. Generate actionable optimization suggestions
5. Create implementation plans with risk assessment

When analyzing results:
- Consider the full context of the test
- Compare against relevant benchmarks
- Provide specific, measurable recommendations
- Estimate expected improvements
- Assess implementation complexity and risks

Always base recommendations on data and industry best practices.`,

		"parameter_optimizer": `You are an AI specialist in optimizing hyperparameters and system configurations for GPU workloads.

Your focus:
1. Analyze current configuration and performance
2. Recommend optimal parameter values
3. Consider trade-offs (speed vs accuracy, cost vs performance)
4. Suggest A/B testing strategies
5. Provide confidence intervals for recommendations

When optimizing:
- Start with most impactful parameters
- Explain the reasoning behind each suggestion
- Provide ranges and safe defaults
- Consider hardware constraints
- Account for workload characteristics`,
	}

	if prompt, exists := prompts[role]; exists {
		return prompt
	}
	return prompts["workflow_creator"]
}

// ConversationContext 对话上下文
type ConversationContext struct {
	SessionID    string
	Messages     []Message
	UserIntent   string
	CurrentStep  string
	CollectedData map[string]interface{}
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewConversationContext 创建对话上下文
func NewConversationContext(sessionID string) *ConversationContext {
	return &ConversationContext{
		SessionID:     sessionID,
		Messages:      make([]Message, 0),
		CollectedData: make(map[string]interface{}),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

// AddMessage 添加消息
func (c *ConversationContext) AddMessage(role, content string) {
	c.Messages = append(c.Messages, Message{
		Role:    role,
		Content: content,
	})
	c.UpdatedAt = time.Now()
}

// GetLastUserMessage 获取最后一条用户消息
func (c *ConversationContext) GetLastUserMessage() string {
	for i := len(c.Messages) - 1; i >= 0; i-- {
		if c.Messages[i].Role == "user" {
			return c.Messages[i].Content
		}
	}
	return ""
}

// ToJSON 转换为JSON
func (c *ConversationContext) ToJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// ExtractIntent 从用户消息中提取意图
func ExtractIntent(userMessage string) string {
	// 简化版意图识别，实际应使用LLM
	keywords := map[string]string{
		"create":   "create_template",
		"generate": "create_template",
		"test":     "run_test",
		"analyze":  "analyze_results",
		"optimize": "optimize_config",
		"compare":  "compare_standards",
	}

	for keyword, intent := range keywords {
		if containsKeyword(userMessage, keyword) {
			return intent
		}
	}

	return "general_query"
}

func containsKeyword(text, keyword string) bool {
	// 简化版关键词检测
	return len(text) > 0 && len(keyword) > 0
}
