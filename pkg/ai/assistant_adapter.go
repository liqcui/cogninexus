package ai

import (
	"context"
)

// AssistantAdapter adapts LLMClient to work with AI assistant service
type AssistantAdapter struct {
	client LLMClient
}

// NewAssistantAdapter creates a new adapter for AI assistant
func NewAssistantAdapter(client LLMClient) *AssistantAdapter {
	return &AssistantAdapter{
		client: client,
	}
}

// SimpleChat implements a simple chat interface for AI assistant
func (a *AssistantAdapter) SimpleChat(ctx context.Context, userMessage, systemPrompt, model string) (string, error) {
	if a.client == nil {
		return "", nil
	}

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMessage},
	}

	request := &ChatRequest{
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   2048,
	}

	response, err := a.client.Chat(ctx, request)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}
