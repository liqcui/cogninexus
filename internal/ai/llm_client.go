package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LLMClient handles communication with LLM providers
type LLMClient struct {
	httpClient *http.Client
}

// NewLLMClient creates a new LLM client
func NewLLMClient() *LLMClient {
	return &LLMClient{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// ChatCompletion performs a chat completion request
func (c *LLMClient) ChatCompletion(ctx context.Context, model *Model, req *ChatRequest) (*ChatResponse, error) {
	switch model.Provider {
	case ProviderOpenAI:
		return c.openAIChatCompletion(ctx, model, req)
	case ProviderAnthropic:
		return c.anthropicChatCompletion(ctx, model, req)
	case ProviderLocal:
		return c.localChatCompletion(ctx, model, req)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", model.Provider)
	}
}

// openAIChatCompletion handles OpenAI chat completion
func (c *LLMClient) openAIChatCompletion(ctx context.Context, model *Model, req *ChatRequest) (*ChatResponse, error) {
	endpoint := model.Endpoint
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/chat/completions"
	}

	// Prepare request body
	requestBody := map[string]interface{}{
		"model":    model.ModelID,
		"messages": req.Messages,
	}

	if req.Temperature != nil {
		requestBody["temperature"] = *req.Temperature
	} else if model.Temperature > 0 {
		requestBody["temperature"] = model.Temperature
	}

	if req.MaxTokens != nil {
		requestBody["max_tokens"] = *req.MaxTokens
	} else if model.MaxTokens > 0 {
		requestBody["max_tokens"] = model.MaxTokens
	}

	if req.Stream {
		requestBody["stream"] = true
	}

	if len(req.Tools) > 0 {
		requestBody["tools"] = req.Tools
		if req.ToolChoice != "" {
			requestBody["tool_choice"] = req.ToolChoice
		}
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+model.APIKey)

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response
	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &chatResp, nil
}

// anthropicChatCompletion handles Anthropic chat completion
func (c *LLMClient) anthropicChatCompletion(ctx context.Context, model *Model, req *ChatRequest) (*ChatResponse, error) {
	endpoint := model.Endpoint
	if endpoint == "" {
		endpoint = "https://api.anthropic.com/v1/messages"
	}

	// Convert messages to Anthropic format
	var systemPrompt string
	var messages []map[string]interface{}

	for _, msg := range req.Messages {
		if msg.Role == "system" {
			systemPrompt = msg.Content
		} else {
			messages = append(messages, map[string]interface{}{
				"role":    msg.Role,
				"content": msg.Content,
			})
		}
	}

	// Prepare request body
	requestBody := map[string]interface{}{
		"model":    model.ModelID,
		"messages": messages,
	}

	if systemPrompt != "" {
		requestBody["system"] = systemPrompt
	}

	if req.MaxTokens != nil {
		requestBody["max_tokens"] = *req.MaxTokens
	} else if model.MaxTokens > 0 {
		requestBody["max_tokens"] = model.MaxTokens
	} else {
		requestBody["max_tokens"] = 4096 // Default for Anthropic
	}

	if req.Temperature != nil {
		requestBody["temperature"] = *req.Temperature
	} else if model.Temperature > 0 {
		requestBody["temperature"] = model.Temperature
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", model.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse Anthropic response
	var anthropicResp struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Model        string `json:"model"`
		StopReason   string `json:"stop_reason"`
		Usage        struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to standard format
	var content string
	if len(anthropicResp.Content) > 0 {
		content = anthropicResp.Content[0].Text
	}

	chatResp := &ChatResponse{
		ID:      anthropicResp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   anthropicResp.Model,
		Choices: []ChatChoice{
			{
				Index: 0,
				Message: ChatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: anthropicResp.StopReason,
			},
		},
		Usage: UsageInfo{
			PromptTokens:     anthropicResp.Usage.InputTokens,
			CompletionTokens: anthropicResp.Usage.OutputTokens,
			TotalTokens:      anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		},
	}

	return chatResp, nil
}

// localChatCompletion handles local model chat completion (e.g., vLLM)
func (c *LLMClient) localChatCompletion(ctx context.Context, model *Model, req *ChatRequest) (*ChatResponse, error) {
	// Local models typically use OpenAI-compatible API
	if model.Endpoint == "" {
		return nil, fmt.Errorf("endpoint required for local models")
	}

	// Use OpenAI format for local models
	return c.openAIChatCompletion(ctx, model, req)
}

// TextCompletion performs a text completion request
func (c *LLMClient) TextCompletion(ctx context.Context, model *Model, req *CompletionRequest) (*CompletionResponse, error) {
	endpoint := model.Endpoint
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/completions"
	}

	// Prepare request body
	requestBody := map[string]interface{}{
		"model":  model.ModelID,
		"prompt": req.Prompt,
	}

	if req.Temperature != nil {
		requestBody["temperature"] = *req.Temperature
	} else if model.Temperature > 0 {
		requestBody["temperature"] = model.Temperature
	}

	if req.MaxTokens != nil {
		requestBody["max_tokens"] = *req.MaxTokens
	} else if model.MaxTokens > 0 {
		requestBody["max_tokens"] = model.MaxTokens
	}

	if len(req.Stop) > 0 {
		requestBody["stop"] = req.Stop
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+model.APIKey)

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response
	var completionResp CompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&completionResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &completionResp, nil
}

// Embedding performs an embedding request
func (c *LLMClient) Embedding(ctx context.Context, model *Model, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	endpoint := model.Endpoint
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/embeddings"
	}

	// Prepare request body
	requestBody := map[string]interface{}{
		"model": model.ModelID,
		"input": req.Input,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+model.APIKey)

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response
	var embeddingResp EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&embeddingResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &embeddingResp, nil
}
