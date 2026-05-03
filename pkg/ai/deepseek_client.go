package ai

import (
	"context"
)

// DeepSeekClient DeepSeek客户端 (使用OpenAI兼容API)
type DeepSeekClient struct {
	*OpenAIClient
}

// NewDeepSeekClient 创建DeepSeek客户端
func NewDeepSeekClient(config *LLMConfig) (*DeepSeekClient, error) {
	// DeepSeek使用OpenAI兼容的API
	if config.BaseURL == "" {
		config.BaseURL = "https://api.deepseek.com/v1"
	}
	if config.Model == "" {
		config.Model = "deepseek-chat"
	}

	openAIClient, err := NewOpenAIClient(config)
	if err != nil {
		return nil, err
	}

	return &DeepSeekClient{
		OpenAIClient: openAIClient,
	}, nil
}

// Chat DeepSeek聊天对话
func (c *DeepSeekClient) Chat(ctx context.Context, request *ChatRequest) (*ChatResponse, error) {
	return c.OpenAIClient.Chat(ctx, request)
}

// StreamChat DeepSeek流式聊天对话
func (c *DeepSeekClient) StreamChat(ctx context.Context, request *ChatRequest) (<-chan string, error) {
	return c.OpenAIClient.StreamChat(ctx, request)
}
