package template

import (
	"fmt"
	"strings"
	"sync"
)

// DefaultTemplateRegistry 默认模板注册表实现
type DefaultTemplateRegistry struct {
	templates map[string]WorkflowTemplateInterface
	mu        sync.RWMutex
}

// NewTemplateRegistry 创建新的模板注册表
func NewTemplateRegistry() *DefaultTemplateRegistry {
	return &DefaultTemplateRegistry{
		templates: make(map[string]WorkflowTemplateInterface),
	}
}

// Register 注册模板
func (r *DefaultTemplateRegistry) Register(template WorkflowTemplateInterface) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metadata := template.GetMetadata()
	if metadata == nil || metadata.Name == "" {
		return fmt.Errorf("template metadata is invalid")
	}

	if _, exists := r.templates[metadata.Name]; exists {
		return fmt.Errorf("template %s already registered", metadata.Name)
	}

	r.templates[metadata.Name] = template
	return nil
}

// Unregister 注销模板
func (r *DefaultTemplateRegistry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.templates[name]; !exists {
		return fmt.Errorf("template %s not found", name)
	}

	delete(r.templates, name)
	return nil
}

// Get 获取模板
func (r *DefaultTemplateRegistry) Get(name string) (WorkflowTemplateInterface, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	template, exists := r.templates[name]
	if !exists {
		return nil, fmt.Errorf("template %s not found", name)
	}

	return template, nil
}

// List 列出所有模板
func (r *DefaultTemplateRegistry) List(category string) ([]WorkflowTemplateInterface, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []WorkflowTemplateInterface

	for _, template := range r.templates {
		metadata := template.GetMetadata()

		// 如果指定了类别，进行过滤
		if category != "" && metadata.Category != category {
			continue
		}

		result = append(result, template)
	}

	return result, nil
}

// Search 搜索模板
func (r *DefaultTemplateRegistry) Search(query string) ([]WorkflowTemplateInterface, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []WorkflowTemplateInterface
	queryLower := strings.ToLower(query)

	for _, template := range r.templates {
		metadata := template.GetMetadata()

		// 在名称、描述、标签中搜索
		if strings.Contains(strings.ToLower(metadata.Name), queryLower) ||
			strings.Contains(strings.ToLower(metadata.Description), queryLower) ||
			containsTag(metadata.Tags, queryLower) {
			result = append(result, template)
		}
	}

	return result, nil
}

// containsTag 检查标签列表是否包含查询字符串
func containsTag(tags []string, query string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// GetCategories 获取所有类别列表
func (r *DefaultTemplateRegistry) GetCategories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categorySet := make(map[string]bool)

	for _, template := range r.templates {
		metadata := template.GetMetadata()
		categorySet[metadata.Category] = true
	}

	categories := make([]string, 0, len(categorySet))
	for category := range categorySet {
		categories = append(categories, category)
	}

	return categories
}

// GetStatistics 获取注册表统计信息
func (r *DefaultTemplateRegistry) GetStatistics() *RegistryStatistics {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := &RegistryStatistics{
		TotalTemplates: len(r.templates),
		CategoryCounts: make(map[string]int),
		GPURequired:    0,
	}

	for _, template := range r.templates {
		metadata := template.GetMetadata()

		stats.CategoryCounts[metadata.Category]++

		if metadata.GPURequired {
			stats.GPURequired++
		}
	}

	return stats
}

// RegistryStatistics 注册表统计信息
type RegistryStatistics struct {
	// 总模板数
	TotalTemplates int `json:"total_templates"`

	// 各类别模板数
	CategoryCounts map[string]int `json:"category_counts"`

	// 需要GPU的模板数
	GPURequired int `json:"gpu_required"`
}

// GlobalRegistry 全局模板注册表
var GlobalRegistry = NewTemplateRegistry()

// RegisterTemplate 注册模板到全局注册表
func RegisterTemplate(template WorkflowTemplateInterface) error {
	return GlobalRegistry.Register(template)
}

// GetTemplate 从全局注册表获取模板
func GetTemplate(name string) (WorkflowTemplateInterface, error) {
	return GlobalRegistry.Get(name)
}

// ListTemplates 从全局注册表列出模板
func ListTemplates(category string) ([]WorkflowTemplateInterface, error) {
	return GlobalRegistry.List(category)
}

// SearchTemplates 从全局注册表搜索模板
func SearchTemplates(query string) ([]WorkflowTemplateInterface, error) {
	return GlobalRegistry.Search(query)
}
