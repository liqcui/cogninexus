package template

import (
	"encoding/json"
	"fmt"
	"time"
)

// TemplateCatalog 模板目录
type TemplateCatalog struct {
	Categories []TemplateCategory `json:"categories"`
	Templates  []TemplateCard     `json:"templates"`
	Statistics *CatalogStatistics `json:"statistics"`
}

// TemplateCategory 模板分类
type TemplateCategory struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
	Order       int      `json:"order"`
	Count       int      `json:"count"`
	Tags        []string `json:"tags"`
}

// TemplateCard 模板卡片（UI展示用）
type TemplateCard struct {
	// 基础信息
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Category    string `json:"category"`
	Type        string `json:"type"`
	Version     string `json:"version"`

	// 描述信息
	Description     string   `json:"description"`
	LongDescription string   `json:"long_description"`
	Features        []string `json:"features"`
	UseCases        []string `json:"use_cases"`

	// 视觉信息
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
	Screenshots []string `json:"screenshots"`
	Tags        []string `json:"tags"`

	// 元数据
	Author         string    `json:"author"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Downloads      int       `json:"downloads"`
	Rating         float64   `json:"rating"`
	RatingCount    int       `json:"rating_count"`
	Featured       bool      `json:"featured"`
	Verified       bool      `json:"verified"`

	// 技术要求
	Requirements   *TemplateRequirements   `json:"requirements"`
	Compatibility  *TemplateCompatibility  `json:"compatibility"`

	// 配置信息
	Parameters     []ParameterDefinition   `json:"parameters"`
	Outputs        []OutputDefinition      `json:"outputs"`
	TestCases      []TestCaseDefinition    `json:"test_cases"`

	// 资源估算
	ResourceEstimate *ResourceEstimate     `json:"resource_estimate"`

	// 向导配置
	WizardConfig   *WizardConfiguration    `json:"wizard_config"`

	// DAG结构（用于直接加载到DAG编辑器）
	DAG            *TemplateDAG            `json:"dag,omitempty"`
}

// TemplateRequirements 模板技术要求
type TemplateRequirements struct {
	MinCPU            string `json:"min_cpu"`
	MinMemory         string `json:"min_memory"`
	MinStorage        string `json:"min_storage"`
	GPURequired       bool   `json:"gpu_required"`
	MinGPUCount       int    `json:"min_gpu_count,omitempty"`
	GPUMemory         string `json:"gpu_memory,omitempty"`
	PrivilegedMode    bool   `json:"privileged_mode"`
	NetworkRequired   bool   `json:"network_required"`
	KubernetesVersion string `json:"kubernetes_version"`
}

// TemplateCompatibility 模板兼容性
type TemplateCompatibility struct {
	PlatformVersions []string          `json:"platform_versions"`
	GPUModels        []string          `json:"gpu_models,omitempty"`
	OSSupport        []string          `json:"os_support"`
	Dependencies     map[string]string `json:"dependencies"`
}

// ParameterDefinition 参数定义（向导用）
type ParameterDefinition struct {
	Name         string                 `json:"name"`
	DisplayName  string                 `json:"display_name"`
	Type         string                 `json:"type"`  // string, number, boolean, select, multiselect
	Required     bool                   `json:"required"`
	DefaultValue interface{}            `json:"default_value,omitempty"`
	Options      []ParameterOption      `json:"options,omitempty"`
	Validation   *ParameterValidation   `json:"validation,omitempty"`
	Description  string                 `json:"description"`
	Placeholder  string                 `json:"placeholder,omitempty"`
	HelpText     string                 `json:"help_text,omitempty"`
	Group        string                 `json:"group,omitempty"`
	Order        int                    `json:"order"`
	Conditional  *ConditionalDisplay    `json:"conditional,omitempty"`
}

// ParameterOption 参数选项
type ParameterOption struct {
	Label       string      `json:"label"`
	Value       interface{} `json:"value"`
	Description string      `json:"description,omitempty"`
	Icon        string      `json:"icon,omitempty"`
	Recommended bool        `json:"recommended,omitempty"`
}

// ParameterValidation 参数验证规则
type ParameterValidation struct {
	Required     bool     `json:"required"`
	Min          *float64 `json:"min,omitempty"`
	Max          *float64 `json:"max,omitempty"`
	MinLength    *int     `json:"min_length,omitempty"`
	MaxLength    *int     `json:"max_length,omitempty"`
	Pattern      string   `json:"pattern,omitempty"`
	CustomRules  []string `json:"custom_rules,omitempty"`
	ErrorMessage string   `json:"error_message,omitempty"`
}

// ConditionalDisplay 条件显示
type ConditionalDisplay struct {
	DependsOn string      `json:"depends_on"`
	Condition string      `json:"condition"`  // equals, not_equals, contains, greater_than, less_than
	Value     interface{} `json:"value"`
}

// OutputDefinition 输出定义
type OutputDefinition struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Type        string `json:"type"`  // parameter, artifact, metric
	DataType    string `json:"data_type"`
	Description string `json:"description"`
	Format      string `json:"format,omitempty"`
}

// TestCaseDefinition 测试用例定义
type TestCaseDefinition struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	DisplayName string                 `json:"display_name"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"`
	Tags        []string               `json:"tags"`
	Independent bool                   `json:"independent"`  // 是否可以独立执行
	Parameters  map[string]interface{} `json:"parameters"`
	ExpectedOutputs []string           `json:"expected_outputs"`
	EstimatedDuration string           `json:"estimated_duration"`
	Icon        string                 `json:"icon,omitempty"`
}

// ResourceEstimate 资源估算
type ResourceEstimate struct {
	EstimatedDuration string            `json:"estimated_duration"`
	CPUUsage          string            `json:"cpu_usage"`
	MemoryUsage       string            `json:"memory_usage"`
	GPUUsage          string            `json:"gpu_usage,omitempty"`
	StorageUsage      string            `json:"storage_usage"`
	NetworkUsage      string            `json:"network_usage,omitempty"`
	EstimatedCost     *CostEstimate     `json:"estimated_cost,omitempty"`
}

// CostEstimate 成本估算
type CostEstimate struct {
	ComputeCost  float64 `json:"compute_cost"`
	StorageCost  float64 `json:"storage_cost"`
	NetworkCost  float64 `json:"network_cost"`
	TotalCost    float64 `json:"total_cost"`
	Currency     string  `json:"currency"`
	BillingUnit  string  `json:"billing_unit"`
}

// WizardConfiguration 向导配置
type WizardConfiguration struct {
	Steps          []WizardStep          `json:"steps"`
	ReviewStep     *ReviewStepConfig     `json:"review_step"`
	SubmitButton   *ButtonConfig         `json:"submit_button"`
	CancelButton   *ButtonConfig         `json:"cancel_button"`
	SaveDraftButton *ButtonConfig        `json:"save_draft_button,omitempty"`
}

// WizardStep 向导步骤
type WizardStep struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Icon        string   `json:"icon,omitempty"`
	Order       int      `json:"order"`
	Optional    bool     `json:"optional"`
	Parameters  []string `json:"parameters"`  // 参数名称列表
	Validation  bool     `json:"validation"`
	HelpText    string   `json:"help_text,omitempty"`
}

// ReviewStepConfig 审核步骤配置
type ReviewStepConfig struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Sections    []ReviewSection `json:"sections"`
}

// ReviewSection 审核部分
type ReviewSection struct {
	Title      string   `json:"title"`
	Parameters []string `json:"parameters"`
	Collapsed  bool     `json:"collapsed"`
}

// ButtonConfig 按钮配置
type ButtonConfig struct {
	Text    string `json:"text"`
	Icon    string `json:"icon,omitempty"`
	Color   string `json:"color,omitempty"`
	Variant string `json:"variant,omitempty"`
}

// CatalogStatistics 目录统计
type CatalogStatistics struct {
	TotalTemplates   int            `json:"total_templates"`
	TotalCategories  int            `json:"total_categories"`
	TotalDownloads   int            `json:"total_downloads"`
	FeaturedCount    int            `json:"featured_count"`
	VerifiedCount    int            `json:"verified_count"`
	CategoryBreakdown map[string]int `json:"category_breakdown"`
	PopularTemplates []string       `json:"popular_templates"`
	RecentUpdates    []string       `json:"recent_updates"`
}

// 预定义的模板分类
var PredefinedCategories = []TemplateCategory{
	{
		ID:          "benchmark",
		Name:        "benchmark",
		DisplayName: "基准性能测试",
		Description: "CPU、GPU、内存、网络、磁盘等基础性能测试",
		Icon:        "📊",
		Color:       "#2196F3",
		Order:       1,
		Tags:        []string{"performance", "benchmark", "baseline"},
	},
	{
		ID:          "business-test",
		Name:        "business-test",
		DisplayName: "业务化测试",
		Description: "AI训练、推理服务、科学计算等业务场景测试",
		Icon:        "🎯",
		Color:       "#4CAF50",
		Order:       2,
		Tags:        []string{"ai", "ml", "hpc", "business"},
	},
	{
		ID:          "stability-test",
		Name:        "stability-test",
		DisplayName: "稳定性测试",
		Description: "长时间运行测试、故障注入、压力测试等",
		Icon:        "🔄",
		Color:       "#FF9800",
		Order:       3,
		Tags:        []string{"stability", "chaos", "stress"},
	},
	{
		ID:          "ml-training",
		Name:        "ml-training",
		DisplayName: "机器学习训练",
		Description: "PyTorch、TensorFlow等深度学习训练工作流",
		Icon:        "🧠",
		Color:       "#9C27B0",
		Order:       4,
		Tags:        []string{"ml", "training", "deep-learning"},
	},
	{
		ID:          "analysis",
		Name:        "analysis",
		DisplayName: "结果分析",
		Description: "AI分析、性能分析、报告生成等",
		Icon:        "📈",
		Color:       "#00BCD4",
		Order:       5,
		Tags:        []string{"analysis", "ai", "report"},
	},
	{
		ID:          "workflow",
		Name:        "workflow",
		DisplayName: "完整工作流",
		Description: "端到端的完整测试和分析流程",
		Icon:        "⚡",
		Color:       "#E91E63",
		Order:       6,
		Tags:        []string{"workflow", "pipeline", "end-to-end"},
	},
}

// BuildTemplateCatalog 构建模板目录
func BuildTemplateCatalog() (*TemplateCatalog, error) {
	catalog := &TemplateCatalog{
		Categories: PredefinedCategories,
		Templates:  make([]TemplateCard, 0),
	}

	// 从注册表获取所有模板
	for _, category := range PredefinedCategories {
		templates, err := GlobalRegistry.List(category.Name)
		if err != nil {
			continue
		}

		for _, template := range templates {
			card := convertToTemplateCard(template)
			catalog.Templates = append(catalog.Templates, *card)
		}
	}

	// 计算统计信息
	catalog.Statistics = calculateStatistics(catalog)

	return catalog, nil
}

// convertToTemplateCard 将模板接口转换为模板卡片
func convertToTemplateCard(template WorkflowTemplateInterface) *TemplateCard {
	metadata := template.GetMetadata()

	card := &TemplateCard{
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
	card.Requirements = &TemplateRequirements{
		GPURequired:    metadata.GPURequired,
		PrivilegedMode: metadata.PrivilegedRequired,
	}

	// 设置资源估算
	card.ResourceEstimate = &ResourceEstimate{
		EstimatedDuration: fmt.Sprintf("%d minutes", metadata.EstimatedDurationMinutes),
	}

	// 转换参数定义
	if metadata.VisualNode != nil && metadata.VisualNode.UIConfig != nil {
		card.Parameters = convertFormFieldsToParameters(metadata.VisualNode.UIConfig.FormFields)
	}

	return card
}

// convertFormFieldsToParameters 转换表单字段为参数定义
func convertFormFieldsToParameters(fields []FormField) []ParameterDefinition {
	params := make([]ParameterDefinition, len(fields))

	for i, field := range fields {
		param := ParameterDefinition{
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
			param.Options = make([]ParameterOption, len(field.Options))
			for j, opt := range field.Options {
				param.Options[j] = ParameterOption{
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
			param.Validation = &ParameterValidation{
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

// calculateStatistics 计算目录统计信息
func calculateStatistics(catalog *TemplateCatalog) *CatalogStatistics {
	stats := &CatalogStatistics{
		TotalTemplates:    len(catalog.Templates),
		TotalCategories:   len(catalog.Categories),
		CategoryBreakdown: make(map[string]int),
	}

	for _, template := range catalog.Templates {
		stats.CategoryBreakdown[template.Category]++

		if template.Featured {
			stats.FeaturedCount++
		}
		if template.Verified {
			stats.VerifiedCount++
		}

		stats.TotalDownloads += template.Downloads
	}

	return stats
}

// ExportJSON 导出为JSON
func (c *TemplateCatalog) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// TemplateDAG DAG结构定义（用于直接加载到编辑器）
type TemplateDAG struct {
	Nodes []TemplateDAGNode `json:"nodes"`
	Edges []TemplateDAGEdge `json:"edges"`
}

// TemplateDAGNode DAG节点定义
type TemplateDAGNode struct {
	ID           string                 `json:"id"`
	StepDefID    string                 `json:"step_def_id"`
	Name         string                 `json:"name"`
	DisplayName  string                 `json:"display_name"`
	Parameters   map[string]interface{} `json:"parameters,omitempty"`
	Dependencies []string               `json:"dependencies,omitempty"`
}

// TemplateDAGEdge DAG边定义
type TemplateDAGEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}
