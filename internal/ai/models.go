package ai

import (
	"time"
)

// ModelProvider represents an AI model provider
type ModelProvider string

const (
	ProviderOpenAI    ModelProvider = "openai"
	ProviderAnthropic ModelProvider = "anthropic"
	ProviderLocal     ModelProvider = "local"
	ProviderCustom    ModelProvider = "custom"
)

// ModelCapability represents model capabilities
type ModelCapability string

const (
	CapabilityChat       ModelCapability = "chat"
	CapabilityCompletion ModelCapability = "completion"
	CapabilityEmbedding  ModelCapability = "embedding"
	CapabilityImage      ModelCapability = "image"
)

// Model represents an AI model configuration
type Model struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Name         string            `json:"name"`
	Provider     ModelProvider     `json:"provider"`
	ModelID      string            `json:"model_id"` // Provider's model ID
	Description  string            `json:"description"`
	Capabilities []ModelCapability `json:"capabilities"`
	Endpoint     string            `json:"endpoint"`
	APIKey       string            `json:"-"` // Hidden from JSON
	MaxTokens    int               `json:"max_tokens"`
	Temperature  float64           `json:"temperature"`
	IsActive     bool              `json:"is_active"`
	Config       string            `json:"config"` // JSON config
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// ChatRequest represents a chat completion request
type ChatRequest struct {
	Model       string          `json:"model" binding:"required"`
	Messages    []ChatMessage   `json:"messages" binding:"required"`
	Temperature *float64        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	Tools       []Tool          `json:"tools,omitempty"`
	ToolChoice  string          `json:"tool_choice,omitempty"`
	User        string          `json:"user,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ChatMessage represents a single message in a chat
type ChatMessage struct {
	Role       string     `json:"role" binding:"required"` // system, user, assistant, tool
	Content    string     `json:"content"`
	Name       string     `json:"name,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// Tool represents a function tool
type Tool struct {
	Type     string       `json:"type"` // function
	Function ToolFunction `json:"function"`
}

// ToolFunction represents a function definition
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall represents a tool call from the assistant
type ToolCall struct {
	ID       string              `json:"id"`
	Type     string              `json:"type"` // function
	Function ToolCallFunction    `json:"function"`
}

// ToolCallFunction represents a function call
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// ChatResponse represents a chat completion response
type ChatResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"` // chat.completion
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []ChatChoice   `json:"choices"`
	Usage   UsageInfo      `json:"usage"`
}

// ChatChoice represents a single completion choice
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"` // stop, length, tool_calls, content_filter
}

// UsageInfo represents token usage information
type UsageInfo struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// TokenUsage is an alias for UsageInfo for backward compatibility
type TokenUsage = UsageInfo

// CompletionRequest represents a text completion request
type CompletionRequest struct {
	Model       string   `json:"model" binding:"required"`
	Prompt      string   `json:"prompt" binding:"required"`
	Temperature *float64 `json:"temperature,omitempty"`
	MaxTokens   *int     `json:"max_tokens,omitempty"`
	Stop        []string `json:"stop,omitempty"`
	Stream      bool     `json:"stream,omitempty"`
}

// CompletionResponse represents a text completion response
type CompletionResponse struct {
	ID      string              `json:"id"`
	Object  string              `json:"object"` // text_completion
	Created int64               `json:"created"`
	Model   string              `json:"model"`
	Choices []CompletionChoice  `json:"choices"`
	Usage   UsageInfo           `json:"usage"`
}

// CompletionChoice represents a single completion choice
type CompletionChoice struct {
	Text         string `json:"text"`
	Index        int    `json:"index"`
	FinishReason string `json:"finish_reason"`
}

// EmbeddingRequest represents an embedding request
type EmbeddingRequest struct {
	Model string   `json:"model" binding:"required"`
	Input []string `json:"input" binding:"required"`
}

// EmbeddingResponse represents an embedding response
type EmbeddingResponse struct {
	Object string           `json:"object"` // list
	Data   []EmbeddingData  `json:"data"`
	Model  string           `json:"model"`
	Usage  UsageInfo        `json:"usage"`
}

// EmbeddingData represents a single embedding
type EmbeddingData struct {
	Object    string    `json:"object"` // embedding
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

// RequestLog represents a logged API request
type RequestLog struct {
	ID               string        `json:"id"`
	TenantID         string        `json:"tenant_id"`
	UserID           string        `json:"user_id"`
	ModelID          string        `json:"model_id"`
	Provider         ModelProvider `json:"provider"`
	RequestType      string        `json:"request_type"` // chat, completion, embedding
	PromptTokens     int           `json:"prompt_tokens"`
	CompletionTokens int           `json:"completion_tokens"`
	TotalTokens      int           `json:"total_tokens"`
	Cost             float64       `json:"cost"`
	Duration         int64         `json:"duration"` // milliseconds
	Status           string        `json:"status"`   // success, error
	ErrorMessage     string        `json:"error_message,omitempty"`
	Metadata         string        `json:"metadata"` // JSON metadata
	CreatedAt        time.Time     `json:"created_at"`
}

// TokenQuota represents token usage quota for a tenant
type TokenQuota struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	ModelID       string    `json:"model_id"`
	MonthlyLimit  int64     `json:"monthly_limit"`
	CurrentUsage  int64     `json:"current_usage"`
	ResetAt       time.Time `json:"reset_at"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CacheEntry represents a cached response
type CacheEntry struct {
	ID         string    `json:"id"`
	RequestHash string   `json:"request_hash"`
	ModelID    string    `json:"model_id"`
	Response   string    `json:"response"` // JSON response
	HitCount   int       `json:"hit_count"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// GPURecommendation represents a GPU configuration recommendation
type GPURecommendation struct {
	JobType         string  `json:"job_type"`
	DatasetSize     int64   `json:"dataset_size"` // bytes
	ModelSize       int64   `json:"model_size"`   // parameters
	RecommendedGPU  string  `json:"recommended_gpu"`
	GPUCount        int     `json:"gpu_count"`
	EstimatedMemory int64   `json:"estimated_memory"` // GB
	EstimatedTime   int64   `json:"estimated_time"`   // hours
	Confidence      float64 `json:"confidence"`
	Reasoning       string  `json:"reasoning"`
}

// PerformanceAnalysis represents GPU performance analysis
type PerformanceAnalysis struct {
	JobID              string             `json:"job_id"`
	GPUUtilization     float64            `json:"gpu_utilization"`
	MemoryUtilization  float64            `json:"memory_utilization"`
	Bottlenecks        []string           `json:"bottlenecks"`
	Recommendations    []string           `json:"recommendations"`
	EstimatedSavings   float64            `json:"estimated_savings"` // USD
	OptimizationScore  float64            `json:"optimization_score"`
	Analysis           string             `json:"analysis"`
}

// AnomalyDetection represents anomaly detection result
type AnomalyDetection struct {
	ResourceID   string    `json:"resource_id"`
	ResourceType string    `json:"resource_type"`
	AnomalyType  string    `json:"anomaly_type"` // temperature, memory_leak, job_hanging
	Severity     string    `json:"severity"`     // low, medium, high, critical
	Description  string    `json:"description"`
	Metrics      string    `json:"metrics"` // JSON metrics
	DetectedAt   time.Time `json:"detected_at"`
	Resolved     bool      `json:"resolved"`
}

// CreateModelRequest represents a request to create a model
type CreateModelRequest struct {
	Name         string            `json:"name" binding:"required"`
	Provider     ModelProvider     `json:"provider" binding:"required"`
	ModelID      string            `json:"model_id" binding:"required"`
	Description  string            `json:"description"`
	Capabilities []ModelCapability `json:"capabilities"`
	Endpoint     string            `json:"endpoint"`
	APIKey       string            `json:"api_key"`
	MaxTokens    int               `json:"max_tokens"`
	Temperature  float64           `json:"temperature"`
	Config       map[string]interface{} `json:"config"`
}

// UpdateModelRequest represents a request to update a model
type UpdateModelRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Endpoint    string  `json:"endpoint"`
	APIKey      string  `json:"api_key"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	IsActive    bool    `json:"is_active"`
}

// ListModelsRequest represents filters for listing models
type ListModelsRequest struct {
	Provider     string `form:"provider"`
	Capability   string `form:"capability"`
	IsActive     *bool  `form:"is_active"`
	Limit        int    `form:"limit"`
	Offset       int    `form:"offset"`
	SortBy       string `form:"sort_by"`
	SortOrder    string `form:"sort_order"`
}

// ListRequestLogsRequest represents filters for listing request logs
type ListRequestLogsRequest struct {
	ModelID      string    `form:"model_id"`
	Provider     string    `form:"provider"`
	RequestType  string    `form:"request_type"`
	Status       string    `form:"status"`
	StartDate    time.Time `form:"start_date"`
	EndDate      time.Time `form:"end_date"`
	Limit        int       `form:"limit"`
	Offset       int       `form:"offset"`
	SortBy       string    `form:"sort_by"`
	SortOrder    string    `form:"sort_order"`
}

// CreateQuotaRequest represents a request to create a quota
type CreateQuotaRequest struct {
	ModelID      string `json:"model_id" binding:"required"`
	MonthlyLimit int64  `json:"monthly_limit" binding:"required"`
}

// UsageStatistics represents usage statistics
type UsageStatistics struct {
	TenantID         string             `json:"tenant_id"`
	TotalRequests    int64              `json:"total_requests"`
	TotalTokens      int64              `json:"total_tokens"`
	TotalCost        float64            `json:"total_cost"`
	ByModel          map[string]int64   `json:"by_model"`
	ByProvider       map[string]int64   `json:"by_provider"`
	ByRequestType    map[string]int64   `json:"by_request_type"`
	AverageLatency   float64            `json:"average_latency"` // ms
	ErrorRate        float64            `json:"error_rate"`      // percentage
	CacheHitRate     float64            `json:"cache_hit_rate"`  // percentage
}

// GPURecommendationRequest represents a request for GPU recommendation
type GPURecommendationRequest struct {
	JobType     string  `json:"job_type" binding:"required"` // training, inference, fine-tuning
	DatasetSize int64   `json:"dataset_size"`                // bytes
	ModelSize   int64   `json:"model_size"`                  // parameters
	Code        string  `json:"code"`                        // optional code snippet
	Description string  `json:"description"`                 // job description
}

// PerformanceAnalysisRequest represents a request for performance analysis
type PerformanceAnalysisRequest struct {
	JobID      string `json:"job_id" binding:"required"`
	MetricData string `json:"metric_data"` // JSON metrics data
}

// AnomalyDetectionRequest represents a request for anomaly detection
type AnomalyDetectionRequest struct {
	ResourceID   string `json:"resource_id" binding:"required"`
	ResourceType string `json:"resource_type" binding:"required"`
	MetricData   string `json:"metric_data"` // JSON metrics data
}
