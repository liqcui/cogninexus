package workflow

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// TemplateService manages workflow templates from both database and in-memory registry
type TemplateService struct {
	repo     *TemplateRepository
	registry template.TemplateRegistry
}

// NewTemplateService creates a new template service
func NewTemplateService(repo *TemplateRepository) *TemplateService {
	return &TemplateService{
		repo:     repo,
		registry: template.GlobalRegistry,
	}
}

// GetTemplate retrieves a template by name, checking database first, then in-memory registry
func (s *TemplateService) GetTemplate(ctx context.Context, name string, tenantID *string) (*template.TemplateMetadata, json.RawMessage, json.RawMessage, error) {
	// Try database first (user-created or public templates)
	dbTemplate, err := s.repo.GetTemplateByName(ctx, name, tenantID)
	if err == nil {
		// Convert database template to metadata
		metadata := &template.TemplateMetadata{
			Name:                     dbTemplate.Name,
			Category:                 dbTemplate.Category,
			Type:                     dbTemplate.Type,
			Version:                  dbTemplate.Version,
			Description:              dbTemplate.Description,
			Author:                   dbTemplate.Author,
			Tags:                     dbTemplate.Tags,
			GPURequired:              dbTemplate.GPURequired,
			PrivilegedRequired:       dbTemplate.PrivilegedRequired,
			EstimatedDurationMinutes: dbTemplate.EstimatedDurationMinutes,
			CreatedAt:                dbTemplate.CreatedAt,
			UpdatedAt:                dbTemplate.UpdatedAt,
			VisualNode: &template.VisualNodeInfo{
				Icon:  dbTemplate.Icon,
				Color: dbTemplate.Color,
			},
		}

		return metadata, dbTemplate.UIConfig, dbTemplate.Parameters, nil
	}

	// Fallback to in-memory registry (built-in templates)
	tmpl, err := s.registry.Get(name)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("template not found: %s", name)
	}

	metadata := tmpl.GetMetadata()

	// Extract UI config and parameters from metadata
	var uiConfig, parameters json.RawMessage
	if metadata.VisualNode != nil && metadata.VisualNode.UIConfig != nil {
		uiConfig, _ = json.Marshal(metadata.VisualNode.UIConfig)
	}
	if metadata.VisualNode != nil && metadata.VisualNode.UIConfig != nil {
		params := convertFormFieldsToParameters(metadata.VisualNode.UIConfig.FormFields)
		parameters, _ = json.Marshal(params)
	}

	return metadata, uiConfig, parameters, nil
}

// ListTemplates lists all accessible templates (database + in-memory)
func (s *TemplateService) ListTemplates(ctx context.Context, tenantID *string, category string) ([]*Template, error) {
	// Get database templates
	dbTemplates, err := s.repo.ListTemplates(ctx, tenantID, category)
	if err != nil {
		return nil, fmt.Errorf("failed to list database templates: %w", err)
	}

	// Get in-memory templates
	memTemplates, _ := s.registry.List(category)

	// Merge results, preferring database templates
	templateMap := make(map[string]*Template)

	// Add database templates first (higher priority)
	for _, tmpl := range dbTemplates {
		templateMap[tmpl.Name] = tmpl
	}

	// Add in-memory templates if not overridden
	for _, memTmpl := range memTemplates {
		metadata := memTmpl.GetMetadata()
		if _, exists := templateMap[metadata.Name]; !exists {
			// Convert in-memory template to database format
			dbTmpl := s.convertMemoryTemplateToDBFormat(memTmpl)
			templateMap[metadata.Name] = dbTmpl
		}
	}

	// Convert map to slice
	result := make([]*Template, 0, len(templateMap))
	for _, tmpl := range templateMap {
		result = append(result, tmpl)
	}

	return result, nil
}

// SearchTemplates searches templates by query
func (s *TemplateService) SearchTemplates(ctx context.Context, tenantID *string, query string) ([]*Template, error) {
	// Search database
	dbTemplates, err := s.repo.SearchTemplates(ctx, tenantID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to search database templates: %w", err)
	}

	// Search in-memory registry
	memTemplates, _ := s.registry.Search(query)

	// Merge results
	templateMap := make(map[string]*Template)

	for _, tmpl := range dbTemplates {
		templateMap[tmpl.Name] = tmpl
	}

	for _, memTmpl := range memTemplates {
		metadata := memTmpl.GetMetadata()
		if _, exists := templateMap[metadata.Name]; !exists {
			dbTmpl := s.convertMemoryTemplateToDBFormat(memTmpl)
			templateMap[metadata.Name] = dbTmpl
		}
	}

	result := make([]*Template, 0, len(templateMap))
	for _, tmpl := range templateMap {
		result = append(result, tmpl)
	}

	return result, nil
}

// CreateTemplate creates a new user template
func (s *TemplateService) CreateTemplate(ctx context.Context, template *Template) error {
	return s.repo.CreateTemplate(ctx, template)
}

// UpdateTemplate updates an existing template
func (s *TemplateService) UpdateTemplate(ctx context.Context, template *Template) error {
	return s.repo.UpdateTemplate(ctx, template)
}

// DeleteTemplate deletes a template
func (s *TemplateService) DeleteTemplate(ctx context.Context, id string) error {
	return s.repo.DeleteTemplate(ctx, id)
}

// GetCategories returns all unique categories
func (s *TemplateService) GetCategories(ctx context.Context, tenantID *string) ([]string, error) {
	// Get database categories
	dbCategories, err := s.repo.GetCategories(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Get in-memory categories by listing all templates
	memTemplates, _ := s.registry.List("")
	memCategorySet := make(map[string]bool)
	for _, tmpl := range memTemplates {
		metadata := tmpl.GetMetadata()
		if metadata.Category != "" {
			memCategorySet[metadata.Category] = true
		}
	}

	// Merge and deduplicate
	categorySet := make(map[string]bool)
	for _, cat := range dbCategories {
		categorySet[cat] = true
	}
	for cat := range memCategorySet {
		categorySet[cat] = true
	}

	categories := make([]string, 0, len(categorySet))
	for cat := range categorySet {
		categories = append(categories, cat)
	}

	return categories, nil
}

// convertMemoryTemplateToDBFormat converts in-memory template to database format
func (s *TemplateService) convertMemoryTemplateToDBFormat(memTmpl template.WorkflowTemplateInterface) *Template {
	metadata := memTmpl.GetMetadata()

	var uiConfig, parameters json.RawMessage
	if metadata.VisualNode != nil && metadata.VisualNode.UIConfig != nil {
		uiConfig, _ = json.Marshal(metadata.VisualNode.UIConfig)
		params := convertFormFieldsToParameters(metadata.VisualNode.UIConfig.FormFields)
		parameters, _ = json.Marshal(params)
	}

	// Generate spec by calling Generate with default parameters
	spec, _ := memTmpl.Generate(memTmpl.GetDefaultParameters())

	return &Template{
		ID:                       metadata.Name, // Use name as ID for in-memory templates
		Name:                     metadata.Name,
		Description:              metadata.Description,
		Spec:                     spec,
		IsPublic:                 true,
		Category:                 metadata.Category,
		Type:                     metadata.Type,
		Version:                  metadata.Version,
		Author:                   metadata.Author,
		Tags:                     metadata.Tags,
		Icon:                     metadata.VisualNode.Icon,
		Color:                    metadata.VisualNode.Color,
		GPURequired:              metadata.GPURequired,
		PrivilegedRequired:       metadata.PrivilegedRequired,
		EstimatedDurationMinutes: metadata.EstimatedDurationMinutes,
		IsBuiltin:                true,
		UIConfig:                 uiConfig,
		Parameters:               parameters,
		CreatedAt:                metadata.CreatedAt,
		UpdatedAt:                metadata.UpdatedAt,
	}
}

// convertFormFieldsToParameters converts FormField array to parameter definitions
func convertFormFieldsToParameters(fields []template.FormField) []map[string]interface{} {
	params := make([]map[string]interface{}, len(fields))

	for i, field := range fields {
		param := map[string]interface{}{
			"name":          field.Name,
			"display_name":  field.Label,
			"type":          field.Type,
			"required":      false,
			"default_value": field.DefaultValue,
			"description":   field.Description,
			"placeholder":   field.Placeholder,
			"order":         i,
		}

		if len(field.Options) > 0 {
			options := make([]map[string]interface{}, len(field.Options))
			for j, opt := range field.Options {
				options[j] = map[string]interface{}{
					"label": opt,
					"value": opt,
				}
			}
			param["options"] = options
		}

		if field.Validation != nil {
			validation := make(map[string]interface{})
			validation["required"] = field.Validation.Required
			if field.Validation.Min != nil {
				validation["min"] = *field.Validation.Min
			}
			if field.Validation.Max != nil {
				validation["max"] = *field.Validation.Max
			}
			if field.Validation.MinLength != nil {
				validation["min_length"] = *field.Validation.MinLength
			}
			if field.Validation.MaxLength != nil {
				validation["max_length"] = *field.Validation.MaxLength
			}
			if field.Validation.Pattern != nil {
				validation["pattern"] = *field.Validation.Pattern
			}
			validation["error_message"] = field.Validation.ErrorMessage
			param["validation"] = validation
		}

		params[i] = param
	}

	return params
}
