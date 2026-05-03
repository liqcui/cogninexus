package ai

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// LLMManager manages multiple LLM providers
type LLMManager struct {
	providers       map[string]LLMClient
	defaultProvider string
	mu              sync.RWMutex
}

// ProviderConfig configuration for a single provider
type ProviderConfig struct {
	Name            string        `yaml:"name" json:"name"`
	Provider        LLMProvider   `yaml:"provider" json:"provider"`
	Model           string        `yaml:"model" json:"model"`
	APIKey          string        `yaml:"api_key" json:"api_key,omitempty"`
	BaseURL         string        `yaml:"base_url" json:"base_url,omitempty"`
	Temperature     float64       `yaml:"temperature" json:"temperature"`
	MaxTokens       int           `yaml:"max_tokens" json:"max_tokens"`
	Timeout         time.Duration `yaml:"timeout" json:"timeout"`
	Description     string        `yaml:"description" json:"description"`
	RecommendedFor  string        `yaml:"recommended_for" json:"recommended_for"`
}

// NewLLMManager creates a new LLM manager
func NewLLMManager(defaultProvider string) *LLMManager {
	return &LLMManager{
		providers:       make(map[string]LLMClient),
		defaultProvider: defaultProvider,
	}
}

// RegisterProvider registers a new LLM provider
func (m *LLMManager) RegisterProvider(name string, config *LLMConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	client, err := NewLLMClient(config)
	if err != nil {
		return fmt.Errorf("failed to create client for provider %s: %w", name, err)
	}

	m.providers[name] = client
	return nil
}

// GetProvider gets a specific provider by name
func (m *LLMManager) GetProvider(name string) (LLMClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if name == "" {
		name = m.defaultProvider
	}

	client, exists := m.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", name)
	}

	return client, nil
}

// GetDefaultProvider gets the default provider
func (m *LLMManager) GetDefaultProvider() LLMClient {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.providers[m.defaultProvider]
}

// ListProviders lists all available providers
func (m *LLMManager) ListProviders() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	providers := make([]string, 0, len(m.providers))
	for name := range m.providers {
		providers = append(providers, name)
	}
	return providers
}

// Chat sends a chat request to a specific provider
func (m *LLMManager) Chat(ctx context.Context, providerName string, request *ChatRequest) (*ChatResponse, error) {
	provider, err := m.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	return provider.Chat(ctx, request)
}

// SetDefaultProvider sets the default provider
func (m *LLMManager) SetDefaultProvider(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.providers[name]; !exists {
		return fmt.Errorf("provider %s not found", name)
	}

	m.defaultProvider = name
	return nil
}
