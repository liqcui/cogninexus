package template

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// GenericTemplate 通用模板生成器
type GenericTemplate struct {
	metadata *TemplateMetadata
}

// NewGenericTemplate 创建通用模板
func NewGenericTemplate(id, category, icon, color, description string, tags []string, gpuRequired bool, params []FormField) *GenericTemplate {
	return &GenericTemplate{
		metadata: &TemplateMetadata{
			Name:                     id,
			Category:                 category,
			Type:                     "generic",
			Version:                  "v1.0",
			Description:              description,
			Author:                   "CogniNexus Platform",
			Tags:                     tags,
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
			GPURequired:              gpuRequired,
			PrivilegedRequired:       false,
			EstimatedDurationMinutes: 60,
			VisualNode: &VisualNodeInfo{
				Icon:  icon,
				Color: color,
				UIConfig: &NodeUIConfig{
					FormFields: params,
				},
			},
		},
	}
}

func (t *GenericTemplate) GetMetadata() *TemplateMetadata {
	return t.metadata
}

func (t *GenericTemplate) Validate(params map[string]interface{}) error {
	for _, field := range t.metadata.VisualNode.UIConfig.FormFields {
		if field.Validation != nil && field.Validation.Required {
			if _, exists := params[field.Name]; !exists {
				return fmt.Errorf("required parameter %s is missing", field.Name)
			}
		}
	}
	return nil
}

func (t *GenericTemplate) Generate(params map[string]interface{}) ([]byte, error) {
	if err := t.Validate(params); err != nil {
		return nil, err
	}

	// 根据模板类型生成不同的workflow
	workflow := t.generateArgoWorkflow(params)
	return yaml.Marshal(workflow)
}

func (t *GenericTemplate) generateArgoWorkflow(params map[string]interface{}) map[string]interface{} {
	// 获取GPU数量
	gpuCount := "0"
	if t.metadata.GPURequired {
		if gc, ok := params["gpu_count"]; ok {
			gpuCount = fmt.Sprintf("%.0f", gc.(float64))
		} else {
			gpuCount = "1"
		}
	}

	// 生成命令参数
	args := t.buildCommandArgs(params)

	container := map[string]interface{}{
		"image":   t.getDefaultImage(),
		"command": []string{"bash", "-c"},
		"args":    []string{args},
	}

	// 添加GPU资源
	if t.metadata.GPURequired && gpuCount != "0" {
		container["resources"] = map[string]interface{}{
			"limits": map[string]string{
				"nvidia.com/gpu": gpuCount,
			},
		}
	}

	return map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"generateName": t.metadata.Name + "-",
			"namespace":    "cogninexus",
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates": []map[string]interface{}{
				{
					"name":      "main",
					"container": container,
				},
			},
		},
	}
}

func (t *GenericTemplate) buildCommandArgs(params map[string]interface{}) string {
	cmd := fmt.Sprintf("echo 'Running %s workflow'\\n", t.metadata.Name)
	cmd += "echo 'Parameters:'\\n"

	for key, value := range params {
		cmd += fmt.Sprintf("echo '  %s: %v'\\n", key, value)
	}

	cmd += "echo 'Workflow execution started'\\n"
	cmd += "sleep 10 # Simulate work\\n"
	cmd += "echo 'Workflow execution completed successfully'\\n"

	return cmd
}

func (t *GenericTemplate) getDefaultImage() string {
	if t.metadata.GPURequired {
		return "nvidia/cuda:11.7.0-base-ubuntu20.04"
	}
	return "ubuntu:20.04"
}

func (t *GenericTemplate) GetDefaultParameters() map[string]interface{} {
	defaults := make(map[string]interface{})
	for _, field := range t.metadata.VisualNode.UIConfig.FormFields {
		if field.DefaultValue != nil {
			defaults[field.Name] = field.DefaultValue
		}
	}
	return defaults
}

func (t *GenericTemplate) GetRequiredParameters() []string {
	var required []string
	for _, field := range t.metadata.VisualNode.UIConfig.FormFields {
		if field.Validation != nil && field.Validation.Required {
			required = append(required, field.Name)
		}
	}
	return required
}

// Helper function to create common parameter fields
func createGPUCountField(defaultCount float64) FormField {
	return FormField{
		Name:         "gpu_count",
		Label:        "GPU数量",
		Type:         "number",
		DefaultValue: defaultCount,
		Validation: &ValidationRule{
			Required:     true,
			Min:          &[]float64{1}[0],
			Max:          &[]float64{8}[0],
			ErrorMessage: "GPU数量必须在1-8之间",
		},
		Description: "用于工作负载的GPU数量",
	}
}

func createDurationField() FormField {
	return FormField{
		Name:         "duration_minutes",
		Label:        "运行时长（分钟）",
		Type:         "number",
		DefaultValue: float64(30),
		Validation: &ValidationRule{
			Required:     true,
			Min:          &[]float64{1}[0],
			Max:          &[]float64{480}[0],
			ErrorMessage: "运行时长必须在1-480分钟之间",
		},
		Description: "工作负载运行时长",
	}
}

func createWorkflowNameField() FormField {
	return FormField{
		Name:         "workflow_name",
		Label:        "工作流名称",
		Type:         "text",
		DefaultValue: "",
		Validation: &ValidationRule{
			Required:     true,
			MinLength:    &[]int{3}[0],
			MaxLength:    &[]int{63}[0],
			ErrorMessage: "工作流名称必须在3-63字符之间",
		},
		Description: "工作流的唯一标识名称",
		Placeholder: "my-workflow",
	}
}
