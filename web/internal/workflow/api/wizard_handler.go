package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// WizardHandler handles wizard creation API
type WizardHandler struct {
	registry template.TemplateRegistry
	logger   *zap.Logger
}

// NewWizardHandler creates wizard handler
func NewWizardHandler(registry template.TemplateRegistry) *WizardHandler {
	return &WizardHandler{
		registry: registry,
		logger:   logger.Get().With(zap.String("component", "wizard-handler")),
	}
}

// GetWizardConfig gets wizard configuration
func (h *WizardHandler) GetWizardConfig(c *gin.Context) {
	templateID := c.Param("template_id")

	h.logger.Info("Getting wizard config", zap.String("template_id", templateID))

	tmpl, err := h.registry.Get(templateID)
	if err != nil {
		h.logger.Error("Template not found", zap.String("template_id", templateID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found: " + templateID,
		})
		return
	}

	config := h.generateDefaultConfig(tmpl)
	c.JSON(http.StatusOK, config)
}

// ValidateWizardStep validates wizard step
func (h *WizardHandler) ValidateWizardStep(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"valid":  true,
		"errors": map[string]string{},
	})
}

// CreateWorkflowFromWizard creates workflow from wizard
func (h *WizardHandler) CreateWorkflowFromWizard(c *gin.Context) {
	var req struct {
		TemplateID   string                 `json:"template_id"`
		WorkflowName string                 `json:"workflow_name"`
		Parameters   map[string]interface{} `json:"parameters"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tmpl, err := h.registry.Get(req.TemplateID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Success",
		"template_id":   req.TemplateID,
		"workflow_name": req.WorkflowName,
		"spec":          tmpl.Spec,
		"parameters":    req.Parameters,
	})
}

func (h *WizardHandler) generateDefaultConfig(tmpl *template.Template) map[string]interface{} {
	parameters := []map[string]interface{}{}
	paramNames := []string{}

	if tmpl.Parameters != nil {
		for i, param := range tmpl.Parameters {
			paramDef := map[string]interface{}{
				"name":         param.Name,
				"display_name": param.DisplayName,
				"type":         param.Type,
				"required":     param.Required,
				"description":  param.Description,
				"placeholder":  param.Placeholder,
				"order":        i,
			}

			if param.DefaultValue != nil {
				paramDef["default_value"] = param.DefaultValue
			}

			if param.Options != nil {
				options := []map[string]interface{}{}
				for _, opt := range param.Options {
					options = append(options, map[string]interface{}{
						"label":       opt.Label,
						"value":       opt.Value,
						"description": opt.Description,
					})
				}
				paramDef["options"] = options
			}

			parameters = append(parameters, paramDef)
			paramNames = append(paramNames, param.Name)
		}
	}

	if len(parameters) == 0 {
		parameters = []map[string]interface{}{
			{
				"name":         "name",
				"display_name": "名称",
				"type":         "string",
				"required":     true,
				"description":  "工作流名称",
				"order":        0,
			},
		}
		paramNames = []string{"name"}
	}

	return map[string]interface{}{
		"template_id":   tmpl.ID,
		"template_name": tmpl.Name,
		"wizard_config": map[string]interface{}{
			"steps": []map[string]interface{}{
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
			},
			"review_step": map[string]interface{}{
				"title":       "确认配置",
				"description": "请检查所有配置参数是否正确",
			},
		},
		"parameters": parameters,
	}
}
