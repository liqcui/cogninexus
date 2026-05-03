package template

import (
	"fmt"
	"strings"

	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// TemplateResolver handles template resolution and parameter mapping
type TemplateResolver struct {
	// Add dependencies as needed
}

// NewTemplateResolver creates a new template resolver
func NewTemplateResolver() *TemplateResolver {
	return &TemplateResolver{}
}

// ResolveTemplate resolves a template ID and parameters into workflow steps
func (r *TemplateResolver) ResolveTemplate(templateID string, params map[string]interface{}) ([]*models.WorkflowStep, error) {
	// Try to get from workflow template library
	workflowTemplate, err := template.GlobalRegistry.Get(templateID)
	if err == nil {
		return r.resolveFromWorkflowTemplate(workflowTemplate, params)
	}

	// Fallback to atomic step library
	atomicStep, err := template.GetAtomicStep(templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found in either library: %s", templateID)
	}

	return r.resolveFromAtomicStep(atomicStep, params)
}

// resolveFromWorkflowTemplate resolves a workflow template into steps
func (r *TemplateResolver) resolveFromWorkflowTemplate(tmpl template.WorkflowTemplateInterface, params map[string]interface{}) ([]*models.WorkflowStep, error) {
	// Generate the workflow YAML
	yamlContent, err := tmpl.Generate(params)
	if err != nil {
		return nil, fmt.Errorf("failed to generate template: %w", err)
	}

	// Parse YAML to extract steps
	// This is a simplified version - actual implementation would parse the YAML
	steps, err := r.parseWorkflowYAML(yamlContent)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow YAML: %w", err)
	}

	return steps, nil
}

// resolveFromAtomicStep creates a single step from an atomic step
func (r *TemplateResolver) resolveFromAtomicStep(atomicStep *template.AtomicStep, params map[string]interface{}) ([]*models.WorkflowStep, error) {
	step := &models.WorkflowStep{
		StepName:         atomicStep.Name,
		DisplayName:      atomicStep.DisplayName,
		StepOrder:        1,
		StepType:         "atomic",
		AtomicStepID:     atomicStep.ID,
		ArgoTemplateName: atomicStep.Name,
		ContainerSpec: map[string]interface{}{
			"image":   atomicStep.Container.Image,
			"command": atomicStep.Container.Command,
			"args":    r.substituteParameters(atomicStep.Container.Args, params),
			"env":     atomicStep.Container.Env,
		},
		Inputs:       atomicStep.Inputs,
		Outputs:      atomicStep.Outputs,
		Resources:    atomicStep.Resources,
		Dependencies: []string{},
		Status:       "pending",
	}

	return []*models.WorkflowStep{step}, nil
}

// parseWorkflowYAML parses workflow YAML into steps
// This is a placeholder - actual implementation would use yaml parser
func (r *TemplateResolver) parseWorkflowYAML(yamlContent []byte) ([]*models.WorkflowStep, error) {
	// TODO: Implement YAML parsing
	// For now, return empty slice
	return []*models.WorkflowStep{}, nil
}

// ApplyParameterMapping applies parameter mapping from template to step
func (r *TemplateResolver) ApplyParameterMapping(templateParams map[string]interface{}, mapping map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for stepParam, templateRef := range mapping {
		// Handle template reference like "{{template_param}}"
		if refStr, ok := templateRef.(string); ok {
			if strings.HasPrefix(refStr, "{{") && strings.HasSuffix(refStr, "}}") {
				paramName := strings.TrimSpace(refStr[2 : len(refStr)-2])
				if value, exists := templateParams[paramName]; exists {
					result[stepParam] = value
					continue
				}
			}
		}

		// Direct value
		result[stepParam] = templateRef
	}

	return result
}

// substituteParameters substitutes parameters in args
func (r *TemplateResolver) substituteParameters(args []string, params map[string]interface{}) []string {
	result := make([]string, len(args))

	for i, arg := range args {
		result[i] = arg

		// Replace {{param}} with actual value
		for key, value := range params {
			placeholder := fmt.Sprintf("{{%s}}", key)
			if strings.Contains(arg, placeholder) {
				result[i] = strings.ReplaceAll(result[i], placeholder, fmt.Sprintf("%v", value))
			}
		}
	}

	return result
}
