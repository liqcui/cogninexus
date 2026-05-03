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

// OllamaClient Ollama本地LLM客户端
type OllamaClient struct {
	*BaseLLMClient
	httpClient *http.Client
	baseURL    string
}

// ollamaRequest Ollama API请求格式
type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

// ollamaMessage Ollama消息格式
type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ollamaResponse Ollama API响应格式
type ollamaResponse struct {
	Model     string        `json:"model"`
	CreatedAt string        `json:"created_at"`
	Message   ollamaMessage `json:"message"`
	Done      bool          `json:"done"`
}

// NewLocalClient 创建本地Ollama客户端
func NewLocalClient(config *LLMConfig) (LLMClient, error) {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434" // Ollama默认端口
	}

	if config.Model == "" {
		config.Model = "deepseek-r1:latest" // 默认模型
	}

	return &OllamaClient{
		BaseLLMClient: &BaseLLMClient{config: config},
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		baseURL: baseURL,
	}, nil
}

// Chat 实现聊天接口
func (c *OllamaClient) Chat(ctx context.Context, request *ChatRequest) (*ChatResponse, error) {
	// 转换消息格式
	messages := make([]ollamaMessage, len(request.Messages))
	for i, msg := range request.Messages {
		messages[i] = ollamaMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	reqBody := ollamaRequest{
		Model:    c.config.Model,
		Messages: messages,
		Stream:   false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 发送请求到Ollama
	url := fmt.Sprintf("%s/api/chat", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ollama API error (status %d): %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &ChatResponse{
		ID:      "ollama-" + time.Now().Format("20060102150405"),
		Model:   ollamaResp.Model,
		Content: ollamaResp.Message.Content,
		Usage: TokenUsage{
			// Ollama不返回token统计，使用估算值
			PromptTokens:     len(request.Messages[len(request.Messages)-1].Content) / 4,
			CompletionTokens: len(ollamaResp.Message.Content) / 4,
		},
	}, nil
}

// StreamChat 实现流式聊天（暂不支持）
func (c *OllamaClient) StreamChat(ctx context.Context, request *ChatRequest) (<-chan string, error) {
	resultChan := make(chan string, 1)

	// 转换为非流式调用
	go func() {
		defer close(resultChan)

		resp, err := c.Chat(ctx, request)
		if err != nil {
			resultChan <- fmt.Sprintf("Error: %v", err)
			return
		}

		resultChan <- resp.Content
	}()

	return resultChan, nil
}
