package ai

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles AI gateway business logic
type Service struct {
	repo      *Repository
	llmClient *LLMClient
	logger    *zap.Logger
}

// NewService creates a new AI gateway service
func NewService(db *sql.DB) *Service {
	return &Service{
		repo:      NewRepository(db),
		llmClient: NewLLMClient(),
		logger:    logger.Get().With(zap.String("component", "ai-service")),
	}
}

// CreateModel creates a new model configuration
func (s *Service) CreateModel(ctx context.Context, tenantID, userID string, req *CreateModelRequest) (*Model, error) {
	s.logger.Info("Creating model configuration",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
		zap.String("provider", string(req.Provider)),
	)

	configJSON, _ := json.Marshal(req.Config)

	model := &Model{
		TenantID:     tenantID,
		Name:         req.Name,
		Provider:     req.Provider,
		ModelID:      req.ModelID,
		Description:  req.Description,
		Capabilities: req.Capabilities,
		Endpoint:     req.Endpoint,
		APIKey:       req.APIKey,
		MaxTokens:    req.MaxTokens,
		Temperature:  req.Temperature,
		IsActive:     true,
		Config:       string(configJSON),
	}

	if err := s.repo.CreateModel(ctx, model); err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	return model, nil
}

// GetModel retrieves a model by ID
func (s *Service) GetModel(ctx context.Context, id, tenantID string) (*Model, error) {
	return s.repo.GetModel(ctx, id, tenantID)
}

// ListModels lists models with filters
func (s *Service) ListModels(ctx context.Context, tenantID string, req *ListModelsRequest) ([]*Model, int, error) {
	return s.repo.ListModels(ctx, tenantID, req)
}

// UpdateModel updates a model
func (s *Service) UpdateModel(ctx context.Context, id, tenantID string, req *UpdateModelRequest) error {
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Endpoint != "" {
		updates["endpoint"] = req.Endpoint
	}
	if req.APIKey != "" {
		updates["api_key"] = req.APIKey
	}
	if req.MaxTokens > 0 {
		updates["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		updates["temperature"] = req.Temperature
	}
	updates["is_active"] = req.IsActive

	return s.repo.UpdateModel(ctx, id, tenantID, updates)
}

// DeleteModel deletes a model
func (s *Service) DeleteModel(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteModel(ctx, id, tenantID)
}

// ChatCompletion performs a chat completion request
func (s *Service) ChatCompletion(ctx context.Context, tenantID, userID string, req *ChatRequest) (*ChatResponse, error) {
	startTime := time.Now()

	// Get model configuration
	model, err := s.getModelByName(ctx, tenantID, req.Model)
	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Check quota
	if err := s.checkQuota(ctx, tenantID, model.ID); err != nil {
		return nil, err
	}

	// Check cache (simple hash-based caching)
	cacheKey := s.generateCacheKey(req)
	_ = cacheKey // Cache not implemented yet

	// Make LLM request
	resp, err := s.llmClient.ChatCompletion(ctx, model, req)
	if err != nil {
		// Log error
		s.logRequest(ctx, tenantID, userID, model, "chat", 0, 0, 0, time.Since(startTime).Milliseconds(), "error", err.Error())
		return nil, fmt.Errorf("chat completion failed: %w", err)
	}

	// Calculate cost (simple pricing: $0.01 per 1000 tokens)
	cost := float64(resp.Usage.TotalTokens) * 0.00001

	// Update quota
	s.repo.UpdateTokenUsage(ctx, tenantID, model.ID, int64(resp.Usage.TotalTokens))

	// Log successful request
	s.logRequest(ctx, tenantID, userID, model, "chat",
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
		time.Since(startTime).Milliseconds(),
		"success", "")

	// Update cost (simplified - in production would integrate with billing service)
	_ = cost

	return resp, nil
}

// TextCompletion performs a text completion request
func (s *Service) TextCompletion(ctx context.Context, tenantID, userID string, req *CompletionRequest) (*CompletionResponse, error) {
	startTime := time.Now()

	// Get model configuration
	model, err := s.getModelByName(ctx, tenantID, req.Model)
	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Check quota
	if err := s.checkQuota(ctx, tenantID, model.ID); err != nil {
		return nil, err
	}

	// Make LLM request
	resp, err := s.llmClient.TextCompletion(ctx, model, req)
	if err != nil {
		s.logRequest(ctx, tenantID, userID, model, "completion", 0, 0, 0, time.Since(startTime).Milliseconds(), "error", err.Error())
		return nil, fmt.Errorf("text completion failed: %w", err)
	}

	// Update quota
	s.repo.UpdateTokenUsage(ctx, tenantID, model.ID, int64(resp.Usage.TotalTokens))

	// Log successful request
	s.logRequest(ctx, tenantID, userID, model, "completion",
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
		time.Since(startTime).Milliseconds(),
		"success", "")

	return resp, nil
}

// Embedding performs an embedding request
func (s *Service) Embedding(ctx context.Context, tenantID, userID string, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	startTime := time.Now()

	// Get model configuration
	model, err := s.getModelByName(ctx, tenantID, req.Model)
	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Make LLM request
	resp, err := s.llmClient.Embedding(ctx, model, req)
	if err != nil {
		s.logRequest(ctx, tenantID, userID, model, "embedding", 0, 0, 0, time.Since(startTime).Milliseconds(), "error", err.Error())
		return nil, fmt.Errorf("embedding failed: %w", err)
	}

	// Log successful request
	s.logRequest(ctx, tenantID, userID, model, "embedding",
		resp.Usage.PromptTokens,
		0,
		resp.Usage.TotalTokens,
		time.Since(startTime).Milliseconds(),
		"success", "")

	return resp, nil
}

// GPURecommendation provides GPU configuration recommendations using LLM
func (s *Service) GPURecommendation(ctx context.Context, tenantID, userID string, req *GPURecommendationRequest) (*GPURecommendation, error) {
	// Build prompt for LLM
	prompt := fmt.Sprintf(`You are an expert GPU resource advisor for machine learning workloads.

Job Type: %s
Dataset Size: %d bytes
Model Size: %d parameters
Description: %s

Based on this information, recommend:
1. GPU model (e.g., NVIDIA A100, V100, T4)
2. Number of GPUs needed
3. Estimated memory requirement in GB
4. Estimated training time in hours
5. Confidence level (0-1)
6. Reasoning for the recommendation

Respond in JSON format:
{
  "recommended_gpu": "string",
  "gpu_count": number,
  "estimated_memory": number,
  "estimated_time": number,
  "confidence": number,
  "reasoning": "string"
}`,
		req.JobType,
		req.DatasetSize,
		req.ModelSize,
		req.Description,
	)

	// Use default model for recommendations (could be configurable)
	chatReq := &ChatRequest{
		Model: "gpt-4", // Or use a tenant's configured model
		Messages: []ChatMessage{
			{Role: "user", Content: prompt},
		},
	}

	resp, err := s.ChatCompletion(ctx, tenantID, userID, chatReq)
	if err != nil {
		return nil, err
	}

	// Parse LLM response
	var recommendation GPURecommendation
	if len(resp.Choices) > 0 {
		content := resp.Choices[0].Message.Content
		if err := json.Unmarshal([]byte(content), &recommendation); err != nil {
			// If JSON parsing fails, return a default recommendation
			recommendation = GPURecommendation{
				JobType:         req.JobType,
				RecommendedGPU:  "NVIDIA A100",
				GPUCount:        1,
				EstimatedMemory: 40,
				EstimatedTime:   24,
				Confidence:      0.7,
				Reasoning:       "Default recommendation based on typical workload requirements",
			}
		}
	}

	recommendation.JobType = req.JobType
	recommendation.DatasetSize = req.DatasetSize
	recommendation.ModelSize = req.ModelSize

	return &recommendation, nil
}

// PerformanceAnalysis analyzes GPU job performance using LLM
func (s *Service) PerformanceAnalysis(ctx context.Context, tenantID, userID string, req *PerformanceAnalysisRequest) (*PerformanceAnalysis, error) {
	// Build prompt for LLM
	prompt := fmt.Sprintf(`You are an expert in GPU performance optimization for machine learning.

Job ID: %s
Performance Metrics: %s

Analyze the GPU utilization and provide:
1. GPU utilization percentage
2. Memory utilization percentage
3. List of bottlenecks
4. Optimization recommendations
5. Estimated cost savings in USD
6. Optimization score (0-100)
7. Detailed analysis

Respond in JSON format:
{
  "gpu_utilization": number,
  "memory_utilization": number,
  "bottlenecks": ["string"],
  "recommendations": ["string"],
  "estimated_savings": number,
  "optimization_score": number,
  "analysis": "string"
}`,
		req.JobID,
		req.MetricData,
	)

	chatReq := &ChatRequest{
		Model: "gpt-4",
		Messages: []ChatMessage{
			{Role: "user", Content: prompt},
		},
	}

	resp, err := s.ChatCompletion(ctx, tenantID, userID, chatReq)
	if err != nil {
		return nil, err
	}

	// Parse LLM response
	var analysis PerformanceAnalysis
	if len(resp.Choices) > 0 {
		content := resp.Choices[0].Message.Content
		if err := json.Unmarshal([]byte(content), &analysis); err != nil {
			// Default analysis if parsing fails
			analysis = PerformanceAnalysis{
				JobID:             req.JobID,
				GPUUtilization:    75.0,
				MemoryUtilization: 60.0,
				Bottlenecks:       []string{"Data loading", "CPU preprocessing"},
				Recommendations:   []string{"Increase batch size", "Use GPU for preprocessing"},
				EstimatedSavings:  50.0,
				OptimizationScore: 65.0,
				Analysis:          "Performance analysis pending detailed metrics",
			}
		}
	}

	analysis.JobID = req.JobID
	return &analysis, nil
}

// ListRequestLogs lists request logs
func (s *Service) ListRequestLogs(ctx context.Context, tenantID string, req *ListRequestLogsRequest) ([]*RequestLog, int, error) {
	return s.repo.ListRequestLogs(ctx, tenantID, req)
}

// CreateTokenQuota creates a token quota
func (s *Service) CreateTokenQuota(ctx context.Context, tenantID string, req *CreateQuotaRequest) (*TokenQuota, error) {
	quota := &TokenQuota{
		TenantID:     tenantID,
		ModelID:      req.ModelID,
		MonthlyLimit: req.MonthlyLimit,
	}

	if err := s.repo.CreateTokenQuota(ctx, quota); err != nil {
		return nil, fmt.Errorf("failed to create quota: %w", err)
	}

	return quota, nil
}

// ListTokenQuotas lists all quotas for a tenant
func (s *Service) ListTokenQuotas(ctx context.Context, tenantID string) ([]*TokenQuota, error) {
	return s.repo.ListTokenQuotas(ctx, tenantID)
}

// GetUsageStatistics retrieves usage statistics
func (s *Service) GetUsageStatistics(ctx context.Context, tenantID string) (*UsageStatistics, error) {
	return s.repo.GetUsageStatistics(ctx, tenantID)
}

// Helper functions

func (s *Service) getModelByName(ctx context.Context, tenantID, modelName string) (*Model, error) {
	// First try to get by exact ID
	model, err := s.repo.GetModel(ctx, modelName, tenantID)
	if err == nil {
		return model, nil
	}

	// If not found, list models and find by name
	req := &ListModelsRequest{Limit: 100}
	models, _, err := s.repo.ListModels(ctx, tenantID, req)
	if err != nil {
		return nil, err
	}

	for _, m := range models {
		if m.Name == modelName || m.ModelID == modelName {
			return m, nil
		}
	}

	return nil, fmt.Errorf("model not found: %s", modelName)
}

func (s *Service) checkQuota(ctx context.Context, tenantID, modelID string) error {
	quota, err := s.repo.GetTokenQuota(ctx, tenantID, modelID)
	if err != nil {
		return err
	}

	if quota == nil {
		return nil // No quota set, allow request
	}

	// Check if over quota
	if quota.CurrentUsage >= quota.MonthlyLimit {
		return fmt.Errorf("monthly quota exceeded: %d/%d tokens used", quota.CurrentUsage, quota.MonthlyLimit)
	}

	return nil
}

func (s *Service) logRequest(ctx context.Context, tenantID, userID string, model *Model, requestType string,
	promptTokens, completionTokens, totalTokens int, duration int64, status, errorMsg string) {

	cost := float64(totalTokens) * 0.00001 // $0.01 per 1000 tokens

	log := &RequestLog{
		TenantID:         tenantID,
		UserID:           userID,
		ModelID:          model.ID,
		Provider:         model.Provider,
		RequestType:      requestType,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		TotalTokens:      totalTokens,
		Cost:             cost,
		Duration:         duration,
		Status:           status,
		ErrorMessage:     errorMsg,
	}

	if err := s.repo.CreateRequestLog(ctx, log); err != nil {
		s.logger.Error("Failed to log request", zap.Error(err))
	}
}

func (s *Service) generateCacheKey(req *ChatRequest) string {
	data, _ := json.Marshal(req)
	hash := md5.Sum(data)
	return fmt.Sprintf("%x", hash)
}
