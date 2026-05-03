package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// WizardHandler handles workflow creation wizard API
type WizardHandler struct {
	registry template.TemplateRegistry
}

// NewWizardHandler creates a new wizard handler
func NewWizardHandler(registry template.TemplateRegistry) *WizardHandler {
	return &WizardHandler{
		registry: registry,
	}
}

// GetWizardConfig gets the wizard configuration for a specific template
// @Summary Get wizard configuration
// @Description Get step-by-step wizard configuration for a template
// @Tags Workflow Wizard
// @Accept json
// @Produce json
// @Param template_id path string true "Template ID"
// @Success 200 {object} template.WizardConfiguration
// @Router /api/v1/workflow/wizard/{template_id}/config [get]
func (h *WizardHandler) GetWizardConfig(c *gin.Context) {
	templateID := c.Param("template_id")

	tpl, err := h.registry.Get(templateID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found",
		})
		return
	}

	card := convertToTemplateCard(tpl)

	// If template has wizard config, return it
	if card.WizardConfig != nil {
		c.JSON(http.StatusOK, gin.H{
			"template_id":    templateID,
			"template_name":  card.DisplayName,
			"wizard_config":  card.WizardConfig,
			"parameters":     card.Parameters,
			"requirements":   card.Requirements,
			"resource_estimate": card.ResourceEstimate,
		})
		return
	}

	// Otherwise, generate a default wizard config from parameters
	wizardConfig := h.generateDefaultWizardConfig(card)

	c.JSON(http.StatusOK, gin.H{
		"template_id":    templateID,
		"template_name":  card.DisplayName,
		"wizard_config":  wizardConfig,
		"parameters":     card.Parameters,
		"requirements":   card.Requirements,
		"resource_estimate": card.ResourceEstimate,
	})
}

// ValidateWizardStep validates parameters for a specific wizard step
// @Summary Validate wizard step
// @Description Validate user input for a wizard step
// @Tags Workflow Wizard
// @Accept json
// @Produce json
// @Param template_id path string true "Template ID"
// @Param step_id path string true "Step ID"
// @Param body body map[string]interface{} true "Step parameters"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/workflow/wizard/{template_id}/steps/{step_id}/validate [post]
func (h *WizardHandler) ValidateWizardStep(c *gin.Context) {
	templateID := c.Param("template_id")
	stepID := c.Param("step_id")

	var params map[string]interface{}
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	tpl, err := h.registry.Get(templateID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found",
		})
		return
	}

	// Validate parameters
	validationErrors := h.validateStepParameters(tpl, stepID, params)

	if len(validationErrors) > 0 {
		c.JSON(http.StatusOK, gin.H{
			"valid":  false,
			"errors": validationErrors,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
	})
}

// CreateWorkflowFromWizard creates a workflow from wizard submission
// @Summary Create workflow from wizard
// @Description Create and submit a workflow using wizard-collected parameters
// @Tags Workflow Wizard
// @Accept json
// @Produce json
// @Param body body WizardSubmissionRequest true "Wizard submission"
// @Success 201 {object} map[string]interface{}
// @Router /api/v1/workflow/wizard/submit [post]
func (h *WizardHandler) CreateWorkflowFromWizard(c *gin.Context) {
	var req WizardSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	// Get template
	tpl, err := h.registry.Get(req.TemplateID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found",
		})
		return
	}

	// Validate all parameters
	if err := tpl.Validate(req.Parameters); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Parameter validation failed: %v", err),
		})
		return
	}

	// Generate workflow spec
	workflowYAML, err := tpl.Generate(req.Parameters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to generate workflow: %v", err),
		})
		return
	}

	// Return the generated workflow spec for submission
	c.JSON(http.StatusCreated, gin.H{
		"message":      "Workflow generated successfully",
		"template_id":  req.TemplateID,
		"workflow_name": req.WorkflowName,
		"spec":         string(workflowYAML),
		"parameters":   req.Parameters,
	})
}

// WizardSubmissionRequest represents a wizard submission request
type WizardSubmissionRequest struct {
	TemplateID   string                 `json:"template_id" binding:"required"`
	WorkflowName string                 `json:"workflow_name" binding:"required"`
	Parameters   map[string]interface{} `json:"parameters" binding:"required"`
}

// generateDefaultWizardConfig generates a default wizard configuration from template parameters
func (h *WizardHandler) generateDefaultWizardConfig(card *template.TemplateCard) *template.WizardConfiguration {
	// Group parameters by their group field, or create default groups
	groupedParams := make(map[string][]string)

	for _, param := range card.Parameters {
		group := param.Group
		if group == "" {
			// Default grouping based on parameter name patterns
			if contains([]string{"cpu", "memory", "gpu", "storage"}, param.Name) {
				group = "resources"
			} else if contains([]string{"image", "command", "args"}, param.Name) {
				group = "basic"
			} else {
				group = "advanced"
			}
		}

		groupedParams[group] = append(groupedParams[group], param.Name)
	}

	// Create wizard steps based on groups
	steps := make([]template.WizardStep, 0)
	stepOrder := 1

	// Basic configuration step
	if params, ok := groupedParams["basic"]; ok && len(params) > 0 {
		steps = append(steps, template.WizardStep{
			ID:          "basic",
			Title:       "基础配置",
			Description: "配置工作流的基本参数",
			Icon:        "⚙️",
			Order:       stepOrder,
			Optional:    false,
			Parameters:  params,
			Validation:  true,
			HelpText:    "这些是必需的基础参数",
		})
		stepOrder++
	}

	// Resource configuration step
	if params, ok := groupedParams["resources"]; ok && len(params) > 0 {
		steps = append(steps, template.WizardStep{
			ID:          "resources",
			Title:       "资源配置",
			Description: "配置CPU、内存、GPU等资源需求",
			Icon:        "💾",
			Order:       stepOrder,
			Optional:    false,
			Parameters:  params,
			Validation:  true,
			HelpText:    "根据工作负载需求配置资源",
		})
		stepOrder++
	}

	// Advanced configuration step
	if params, ok := groupedParams["advanced"]; ok && len(params) > 0 {
		steps = append(steps, template.WizardStep{
			ID:          "advanced",
			Title:       "高级配置",
			Description: "可选的高级配置参数",
			Icon:        "🔧",
			Order:       stepOrder,
			Optional:    true,
			Parameters:  params,
			Validation:  false,
			HelpText:    "高级用户可以调整这些参数",
		})
		stepOrder++
	}

	// Create review step config
	reviewStep := &template.ReviewStepConfig{
		Title:       "确认配置",
		Description: "请检查所有配置参数是否正确",
		Sections: []template.ReviewSection{
			{
				Title:      "基础配置",
				Parameters: groupedParams["basic"],
				Collapsed:  false,
			},
			{
				Title:      "资源配置",
				Parameters: groupedParams["resources"],
				Collapsed:  false,
			},
			{
				Title:      "高级配置",
				Parameters: groupedParams["advanced"],
				Collapsed:  true,
			},
		},
	}

	return &template.WizardConfiguration{
		Steps:      steps,
		ReviewStep: reviewStep,
		SubmitButton: &template.ButtonConfig{
			Text:    "创建工作流",
			Icon:    "🚀",
			Color:   "primary",
			Variant: "solid",
		},
		CancelButton: &template.ButtonConfig{
			Text:    "取消",
			Icon:    "❌",
			Color:   "default",
			Variant: "outline",
		},
		SaveDraftButton: &template.ButtonConfig{
			Text:    "保存草稿",
			Icon:    "💾",
			Color:   "secondary",
			Variant: "outline",
		},
	}
}

// validateStepParameters validates parameters for a specific step
func (h *WizardHandler) validateStepParameters(tpl template.WorkflowTemplateInterface, stepID string, params map[string]interface{}) map[string]string {
	errors := make(map[string]string)

	metadata := tpl.GetMetadata()
	if metadata.VisualNode == nil || metadata.VisualNode.UIConfig == nil {
		return errors
	}

	// Get parameters for this step
	card := convertToTemplateCard(tpl)
	stepParams := make(map[string]*template.ParameterDefinition)

	for i := range card.Parameters {
		param := &card.Parameters[i]
		if param.Group == stepID {
			stepParams[param.Name] = param
		}
	}

	// Validate each parameter in the step
	for paramName, paramDef := range stepParams {
		value, exists := params[paramName]

		// Check required
		if paramDef.Validation != nil && paramDef.Validation.Required && !exists {
			errors[paramName] = fmt.Sprintf("%s is required", paramDef.DisplayName)
			continue
		}

		if !exists {
			continue
		}

		// Validate based on type and validation rules
		if paramDef.Validation != nil {
			if err := validateParameter(paramName, value, paramDef.Validation); err != nil {
				errors[paramName] = err.Error()
			}
		}
	}

	return errors
}

// validateParameter validates a single parameter value
func validateParameter(name string, value interface{}, validation *template.ParameterValidation) error {
	if validation == nil {
		return nil
	}

	// Type-specific validation
	switch v := value.(type) {
	case string:
		if validation.MinLength != nil && len(v) < *validation.MinLength {
			return fmt.Errorf("minimum length is %d", *validation.MinLength)
		}
		if validation.MaxLength != nil && len(v) > *validation.MaxLength {
			return fmt.Errorf("maximum length is %d", *validation.MaxLength)
		}
		if validation.Pattern != "" {
			// Pattern validation would go here
		}

	case float64, int:
		numValue, ok := value.(float64)
		if !ok {
			if intValue, ok := value.(int); ok {
				numValue = float64(intValue)
			}
		}

		if validation.Min != nil && numValue < *validation.Min {
			return fmt.Errorf("minimum value is %v", *validation.Min)
		}
		if validation.Max != nil && numValue > *validation.Max {
			return fmt.Errorf("maximum value is %v", *validation.Max)
		}
	}

	return nil
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
