package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// CatalogHandler 模板目录API处理器
type CatalogHandler struct {
	registry template.TemplateRegistry
}

// NewCatalogHandler 创建模板目录处理器
func NewCatalogHandler(registry template.TemplateRegistry) *CatalogHandler {
	return &CatalogHandler{
		registry: registry,
	}
}

// GetCatalog 获取完整模板目录
// @Summary 获取模板目录
// @Description 获取所有可用的工作流模板目录，包括分类和模板卡片
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Success 200 {object} template.TemplateCatalog
// @Router /api/v1/workflow/catalog [get]
func (h *CatalogHandler) GetCatalog(c *gin.Context) {
	catalog, err := template.BuildTemplateCatalog()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to build template catalog",
		})
		return
	}

	c.JSON(http.StatusOK, catalog)
}

// ListCategories 列出所有分类
// @Summary 列出模板分类
// @Description 获取所有预定义的模板分类
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Success 200 {array} template.TemplateCategory
// @Router /api/v1/workflow/categories [get]
func (h *CatalogHandler) ListCategories(c *gin.Context) {
	c.JSON(http.StatusOK, template.PredefinedCategories)
}

// GetTemplatesByCategory 按分类获取模板
// @Summary 按分类获取模板
// @Description 获取指定分类下的所有模板
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Param category path string true "分类名称"
// @Success 200 {array} template.TemplateCard
// @Router /api/v1/workflow/categories/{category}/templates [get]
func (h *CatalogHandler) GetTemplatesByCategory(c *gin.Context) {
	category := c.Param("category")

	templates, err := h.registry.List(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list templates",
		})
		return
	}

	cards := make([]template.TemplateCard, 0)
	for _, tpl := range templates {
		card := convertToTemplateCard(tpl)
		cards = append(cards, *card)
	}

	c.JSON(http.StatusOK, cards)
}

// ListAllTemplates 列出所有模板
// @Summary 列出所有模板
// @Description 获取所有可用的工作流模板
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "templates数组和total数量"
// @Router /api/v1/workflow/templates [get]
func (h *CatalogHandler) ListAllTemplates(c *gin.Context) {
	// Get all templates from registry
	allTemplates := make([]template.TemplateCard, 0)

	// List templates from all categories
	for _, category := range template.PredefinedCategories {
		templates, err := h.registry.List(category.ID)
		if err != nil {
			continue // Skip categories with errors
		}

		for _, tpl := range templates {
			card := convertToTemplateCard(tpl)
			allTemplates = append(allTemplates, *card)
		}
	}

	// 临时添加一个可加载的示例模板（用于测试DAG加载功能）
	loadableTemplate := template.TemplateCard{
		ID:          "simple-training-pipeline",
		Name:        "simple-training-pipeline",
		DisplayName: "简单训练流水线",
		Category:    "training",
		Type:        "pipeline",
		Version:     "v1.0",
		Description: "数据准备 → PyTorch训练 → 模型评估（可直接加载到DAG编辑器）",
		Icon:        "🚀",
		Color:       "#1890ff",
		Tags:        []string{"training", "pipeline", "loadable"},
		Author:      "CogniNexus Platform",
		Verified:    true,
		DAG: &template.TemplateDAG{
			Nodes: []template.TemplateDAGNode{
				{
					ID:          "node-1",
					StepDefID:   "50cf0c28-3d0f-4521-98f2-370b8f47da2a", // Data Preprocessing
					Name:        "数据准备",
					DisplayName: "准备训练数据",
					Parameters: map[string]interface{}{
						"dataset":    "mnist",
						"batch_size": 32,
					},
					Dependencies: []string{},
				},
				{
					ID:          "node-2",
					StepDefID:   "7f541664-53c8-4baf-b904-34489da55beb", // PyTorch Training
					Name:        "模型训练",
					DisplayName: "PyTorch训练",
					Parameters: map[string]interface{}{
						"epochs":        10,
						"learning_rate": 0.001,
					},
					Dependencies: []string{"node-1"},
				},
				{
					ID:          "node-3",
					StepDefID:   "d4b55c1c-e8ff-4f30-b3e5-6ada34254801", // Model Evaluation
					Name:        "模型评估",
					DisplayName: "评估模型性能",
					Parameters: map[string]interface{}{
						"metrics": []string{"accuracy"},
					},
					Dependencies: []string{"node-2"},
				},
			},
			Edges: []template.TemplateDAGEdge{
				{Source: "node-1", Target: "node-2"},
				{Source: "node-2", Target: "node-3"},
			},
		},
	}
	allTemplates = append(allTemplates, loadableTemplate)

	c.JSON(http.StatusOK, gin.H{
		"templates": allTemplates,
		"total":     len(allTemplates),
	})
}

// GetTemplateDetail 获取模板详情
// @Summary 获取模板详情
// @Description 获取指定模板的详细信息，包括参数定义和向导配置
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Param id path string true "模板ID"
// @Success 200 {object} template.TemplateCard
// @Router /api/v1/workflow/templates/{id} [get]
func (h *CatalogHandler) GetTemplateDetail(c *gin.Context) {
	templateID := c.Param("id")

	tpl, err := h.registry.Get(templateID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found",
		})
		return
	}

	card := convertToTemplateCard(tpl)
	c.JSON(http.StatusOK, card)
}

// SearchTemplates 搜索模板
// @Summary 搜索模板
// @Description 根据关键词搜索模板（支持名称、描述、标签）
// @Tags Workflow Template
// @Accept json
// @Produce json
// @Param q query string true "搜索关键词"
// @Success 200 {array} template.TemplateCard
// @Router /api/v1/workflow/templates/search [get]
func (h *CatalogHandler) SearchTemplates(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query is required",
		})
		return
	}

	templates, err := h.registry.Search(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Search failed",
		})
		return
	}

	cards := make([]template.TemplateCard, 0)
	for _, tpl := range templates {
		card := convertToTemplateCard(tpl)
		cards = append(cards, *card)
	}

	c.JSON(http.StatusOK, cards)
}

// convertToTemplateCard 转换为模板卡片
func convertToTemplateCard(tpl template.WorkflowTemplateInterface) *template.TemplateCard {
	metadata := tpl.GetMetadata()

	card := &template.TemplateCard{
		ID:          metadata.Name,
		Name:        metadata.Name,
		DisplayName: metadata.Name,
		Category:    metadata.Category,
		Type:        metadata.Type,
		Version:     metadata.Version,
		Description: metadata.Description,
		Icon:        metadata.VisualNode.Icon,
		Color:       metadata.VisualNode.Color,
		Author:      metadata.Author,
		CreatedAt:   metadata.CreatedAt,
		UpdatedAt:   metadata.UpdatedAt,
		Tags:        metadata.Tags,
		Verified:    true,
	}

	// 设置要求
	card.Requirements = &template.TemplateRequirements{
		GPURequired:    metadata.GPURequired,
		PrivilegedMode: metadata.PrivilegedRequired,
	}

	// 设置资源估算
	if metadata.EstimatedDurationMinutes > 0 {
		card.ResourceEstimate = &template.ResourceEstimate{
			EstimatedDuration: fmt.Sprintf("%d minutes", metadata.EstimatedDurationMinutes),
		}
	}

	// 转换参数定义
	if metadata.VisualNode != nil && metadata.VisualNode.UIConfig != nil {
		card.Parameters = convertFormFieldsToParameters(metadata.VisualNode.UIConfig.FormFields)
	}

	return card
}

// convertFormFieldsToParameters 转换表单字段为参数定义
func convertFormFieldsToParameters(fields []template.FormField) []template.ParameterDefinition {
	params := make([]template.ParameterDefinition, len(fields))

	for i, field := range fields {
		param := template.ParameterDefinition{
			Name:         field.Name,
			DisplayName:  field.Label,
			Type:         field.Type,
			DefaultValue: field.DefaultValue,
			Description:  field.Description,
			Placeholder:  field.Placeholder,
			Order:        i,
		}

		// 转换选项
		if len(field.Options) > 0 {
			param.Options = make([]template.ParameterOption, len(field.Options))
			for j, opt := range field.Options {
				param.Options[j] = template.ParameterOption{
					Label: opt,
					Value: opt,
				}
			}
		}

		// 转换验证规则
		if field.Validation != nil {
			pattern := ""
			if field.Validation.Pattern != nil {
				pattern = *field.Validation.Pattern
			}
			param.Validation = &template.ParameterValidation{
				Required:     field.Validation.Required,
				Min:          field.Validation.Min,
				Max:          field.Validation.Max,
				MinLength:    field.Validation.MinLength,
				MaxLength:    field.Validation.MaxLength,
				Pattern:      pattern,
				ErrorMessage: field.Validation.ErrorMessage,
			}
		}

		params[i] = param
	}

	return params
}
