package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/workflow"
)

// WizardHandlerV2 handles wizard-related API requests with database support
type WizardHandlerV2 struct {
	templateService *workflow.TemplateService
}

// NewWizardHandlerV2 creates a new wizard handler with template service
func NewWizardHandlerV2(templateService *workflow.TemplateService) *WizardHandlerV2 {
	return &WizardHandlerV2{
		templateService: templateService,
	}
}

// WizardConfigResponse represents the wizard configuration response
type WizardConfigResponse struct {
	TemplateID   string                   `json:"template_id"`
	TemplateName string                   `json:"template_name"`
	WizardConfig map[string]interface{}   `json:"wizard_config"`
	Parameters   []map[string]interface{} `json:"parameters"`
}

// GetWizardConfig returns wizard configuration for a template
// GET /api/v1/workflow/wizard/:template_id/config
func (h *WizardHandlerV2) GetWizardConfig(c *gin.Context) {
	templateID := c.Param("template_id")
	if templateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "template_id is required"})
		return
	}

	// Get tenant ID from context (set by auth middleware)
	tenantID := getTenantIDFromContext(c)

	// Get template from service (checks database first, then in-memory)
	metadata, uiConfig, parameters, err := h.templateService.GetTemplate(c.Request.Context(), templateID, tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found: " + templateID})
		return
	}

	// Parse parameters
	var params []map[string]interface{}
	if len(parameters) > 0 {
		if err := json.Unmarshal(parameters, &params); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse parameters"})
			return
		}
	}

	// Generate wizard configuration
	wizardConfig := h.generateWizardConfig(metadata, uiConfig, params)

	response := WizardConfigResponse{
		TemplateID:   templateID,
		TemplateName: metadata.Name,
		WizardConfig: wizardConfig,
		Parameters:   params,
	}

	c.JSON(http.StatusOK, response)
}

// ValidateWizardStep validates a wizard step
// POST /api/v1/workflow/wizard/:template_id/steps/:step_id/validate
func (h *WizardHandlerV2) ValidateWizardStep(c *gin.Context) {
	templateID := c.Param("template_id")
	stepID := c.Param("step_id")

	var input struct {
		Parameters map[string]interface{} `json:"parameters"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	tenantID := getTenantIDFromContext(c)

	// Get template
	_, _, parameters, err := h.templateService.GetTemplate(c.Request.Context(), templateID, tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	// Parse parameters for validation
	var params []map[string]interface{}
	if len(parameters) > 0 {
		if err := json.Unmarshal(parameters, &params); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse parameters"})
			return
		}
	}

	// Validate parameters
	errors := h.validateParameters(input.Parameters, params)

	if len(errors) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":  false,
			"errors": errors,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":    true,
		"step_id":  stepID,
		"template": templateID,
	})
}

// CreateWorkflowFromWizard creates a workflow from wizard submission
// POST /api/v1/workflow/wizard/submit
func (h *WizardHandlerV2) CreateWorkflowFromWizard(c *gin.Context) {
	var input struct {
		TemplateID   string                 `json:"template_id" binding:"required"`
		WorkflowName string                 `json:"workflow_name" binding:"required"`
		Parameters   map[string]interface{} `json:"parameters" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	// For now, just return success with the parameters
	// In a real implementation, this would generate the actual workflow spec
	c.JSON(http.StatusOK, gin.H{
		"message":       "Workflow generated successfully",
		"template_id":   input.TemplateID,
		"workflow_name": input.WorkflowName,
		"parameters":    input.Parameters,
	})
}

// generateWizardConfig generates wizard configuration from template metadata
func (h *WizardHandlerV2) generateWizardConfig(metadata interface{}, uiConfig json.RawMessage, params []map[string]interface{}) map[string]interface{} {
	// Extract parameter names
	paramNames := make([]string, len(params))
	for i, p := range params {
		if name, ok := p["name"].(string); ok {
			paramNames[i] = name
		}
	}

	// Generate steps based on parameters
	steps := []map[string]interface{}{
		{
			"id":          "parameters",
			"title":       "配置参数",
			"description": "配置工作流运行参数",
			"icon":        "⚙️",
			"order":       0,
			"optional":    false,
			"parameters":  paramNames,
			"validation":  true,
		},
	}

	// Add review step with sections
	reviewStep := map[string]interface{}{
		"title":       "确认配置",
		"description": "请检查所有配置参数是否正确",
		"sections": []map[string]interface{}{
			{
				"title":      "工作流参数",
				"parameters": paramNames,
				"collapsed":  false,
			},
		},
	}

	return map[string]interface{}{
		"steps":       steps,
		"review_step": reviewStep,
	}
}

// validateParameters validates parameters against their definitions
func (h *WizardHandlerV2) validateParameters(values map[string]interface{}, paramDefs []map[string]interface{}) []map[string]string {
	errors := make([]map[string]string, 0)

	for _, paramDef := range paramDefs {
		name, _ := paramDef["name"].(string)

		// Check if parameter exists and is required
		validation, hasValidation := paramDef["validation"].(map[string]interface{})
		if hasValidation {
			if required, _ := validation["required"].(bool); required {
				if _, exists := values[name]; !exists {
					errors = append(errors, map[string]string{
						"parameter": name,
						"error":     "Required parameter is missing",
					})
					continue
				}
			}
		}

		value, exists := values[name]
		if !exists {
			continue
		}

		// Validate based on type
		paramType, _ := paramDef["type"].(string)
		switch paramType {
		case "number":
			if hasValidation {
				if floatVal, ok := value.(float64); ok {
					if min, hasMin := validation["min"].(float64); hasMin && floatVal < min {
						errors = append(errors, map[string]string{
							"parameter": name,
							"error":     "Value is below minimum",
						})
					}
					if max, hasMax := validation["max"].(float64); hasMax && floatVal > max {
						errors = append(errors, map[string]string{
							"parameter": name,
							"error":     "Value exceeds maximum",
						})
					}
				}
			}
		case "text", "string":
			if hasValidation {
				if strVal, ok := value.(string); ok {
					if minLen, hasMinLen := validation["min_length"].(int); hasMinLen && len(strVal) < minLen {
						errors = append(errors, map[string]string{
							"parameter": name,
							"error":     "Value is too short",
						})
					}
					if maxLen, hasMaxLen := validation["max_length"].(int); hasMaxLen && len(strVal) > maxLen {
						errors = append(errors, map[string]string{
							"parameter": name,
							"error":     "Value is too long",
						})
					}
				}
			}
		}
	}

	return errors
}

// getTenantIDFromContext extracts tenant ID from context
func getTenantIDFromContext(c *gin.Context) *string {
	// In development mode, tenant_id might not be set
	if tenantID, exists := c.Get("tenant_id"); exists {
		if tid, ok := tenantID.(string); ok {
			return &tid
		}
	}
	return nil
}
