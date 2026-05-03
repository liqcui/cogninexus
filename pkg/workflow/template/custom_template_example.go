package template

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// CustomBenchmarkTemplate 自定义性能测试模板示例
type CustomBenchmarkTemplate struct {
	metadata *TemplateMetadata
}

// NewCustomBenchmarkTemplate 创建自定义性能测试模板
func NewCustomBenchmarkTemplate() *CustomBenchmarkTemplate {
	return &CustomBenchmarkTemplate{
		metadata: &TemplateMetadata{
			Name:                     "custom-benchmark",
			Category:                 "custom",
			Type:                     "performance",
			Version:                  "v1.0",
			Description:              "自定义性能测试模板 - 用户可以自定义测试脚本和参数",
			Author:                   "CogniNexus Platform",
			Tags:                     []string{"custom", "benchmark", "performance", "user-defined"},
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
			GPURequired:              false,
			PrivilegedRequired:       false,
			EstimatedDurationMinutes: 10,
			VisualNode: &VisualNodeInfo{
				Icon:  "📊",
				Color: "#4CAF50",
				InputPorts: []PortDefinition{
					{
						Name:        "test-config",
						Type:        "data",
						DataType:    "json",
						Required:    false,
						Description: "测试配置（可选）",
					},
				},
				OutputPorts: []PortDefinition{
					{
						Name:        "results",
						Type:        "data",
						DataType:    "json",
						Required:    true,
						Description: "测试结果",
					},
					{
						Name:        "report",
						Type:        "artifact",
						DataType:    "file",
						Required:    true,
						Description: "测试报告",
					},
				},
				UIConfig: &NodeUIConfig{
					FormFields: []FormField{
						{
							Name:         "test-name",
							Label:        "测试名称",
							Type:         "text",
							DefaultValue: "my-custom-test",
							Validation: &ValidationRule{
								Required:     true,
								MinLength:    &[]int{3}[0],
								MaxLength:    &[]int{50}[0],
								ErrorMessage: "测试名称长度必须在3-50字符之间",
							},
							Description: "为你的自定义测试指定一个名称",
							Placeholder: "输入测试名称",
						},
						{
							Name:         "test-type",
							Label:        "测试类型",
							Type:         "select",
							DefaultValue: "cpu",
							Options:      []string{"cpu", "memory", "disk", "network", "mixed"},
							Validation: &ValidationRule{
								Required:     true,
								ErrorMessage: "请选择测试类型",
							},
							Description: "选择要执行的测试类型",
						},
						{
							Name:         "duration-seconds",
							Label:        "测试时长（秒）",
							Type:         "slider",
							DefaultValue: float64(60),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{10}[0],
								Max:          &[]float64{3600}[0],
								ErrorMessage: "测试时长必须在10-3600秒之间",
							},
							Description: "测试持续时间",
						},
						{
							Name:         "custom-script",
							Label:        "自定义脚本",
							Type:         "textarea",
							DefaultValue: "#!/bin/bash\necho 'Custom test started'\n# Add your test commands here\n",
							Validation: &ValidationRule{
								Required:     false,
								MinLength:    &[]int{10}[0],
								ErrorMessage: "脚本内容至少需要10个字符",
							},
							Description: "输入自定义测试脚本（Bash）",
							Placeholder: "#!/bin/bash\n...",
						},
						{
							Name:         "enable-profiling",
							Label:        "启用性能分析",
							Type:         "checkbox",
							DefaultValue: false,
							Description:  "是否启用详细的性能分析",
						},
					},
					DisplayTemplate: "{{test-name}} ({{test-type}}) - {{duration-seconds}}s",
				},
			},
		},
	}
}

// GetMetadata 获取模板元数据
func (t *CustomBenchmarkTemplate) GetMetadata() *TemplateMetadata {
	return t.metadata
}

// Validate 验证模板参数
func (t *CustomBenchmarkTemplate) Validate(params map[string]interface{}) error {
	// 验证必需参数
	requiredParams := t.GetRequiredParameters()

	for _, paramName := range requiredParams {
		if _, exists := params[paramName]; !exists {
			return fmt.Errorf("required parameter %s is missing", paramName)
		}
	}

	// 验证test-type
	if testType, ok := params["test-type"].(string); ok {
		validTypes := []string{"cpu", "memory", "disk", "network", "mixed"}
		valid := false
		for _, vt := range validTypes {
			if testType == vt {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid test-type: %s", testType)
		}
	}

	// 验证duration-seconds
	if duration, ok := params["duration-seconds"].(float64); ok {
		if duration < 10 || duration > 3600 {
			return fmt.Errorf("duration-seconds must be between 10 and 3600")
		}
	}

	return nil
}

// Generate 生成Argo Workflow YAML
func (t *CustomBenchmarkTemplate) Generate(params map[string]interface{}) ([]byte, error) {
	// 验证参数
	if err := t.Validate(params); err != nil {
		return nil, err
	}

	// 提取参数
	testName := params["test-name"].(string)
	testType := params["test-type"].(string)
	durationSeconds := int(params["duration-seconds"].(float64))
	customScript := params["custom-script"].(string)
	enableProfiling := params["enable-profiling"].(bool)

	// 构建workflow定义
	workflow := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "WorkflowTemplate",
		"metadata": map[string]interface{}{
			"name":      testName,
			"namespace": "cogninexus",
			"labels": map[string]string{
				"category":  "custom",
				"test-type": testType,
			},
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"arguments": map[string]interface{}{
				"parameters": []map[string]interface{}{
					{
						"name":  "test-name",
						"value": testName,
					},
					{
						"name":  "test-type",
						"value": testType,
					},
					{
						"name":  "duration-seconds",
						"value": fmt.Sprintf("%d", durationSeconds),
					},
				},
			},
			"templates": []map[string]interface{}{
				{
					"name": "main",
					"steps": [][]map[string]interface{}{
						{
							{
								"name":     "run-custom-test",
								"template": "custom-test-runner",
							},
						},
						{
							{
								"name":     "generate-report",
								"template": "report-generator",
							},
						},
					},
				},
				{
					"name": "custom-test-runner",
					"container": map[string]interface{}{
						"image":   "ubuntu:22.04",
						"command": []string{"bash", "-c"},
						"args": []string{
							fmt.Sprintf(`
set -e
echo "🚀 Running Custom Test: {{workflow.parameters.test-name}}"
echo "Test Type: {{workflow.parameters.test-type}}"
echo "Duration: {{workflow.parameters.duration-seconds}}s"

# 安装依赖
apt-get update -qq && apt-get install -y -qq stress-ng sysstat jq

# 执行用户自定义脚本
cat > /tmp/custom_test.sh << 'EOFSCRIPT'
%s
EOFSCRIPT

chmod +x /tmp/custom_test.sh

# 运行测试
START_TIME=$(date +%%s)

if [ "%v" == "true" ]; then
  echo "Profiling enabled"
  # 启动性能分析
  sar -u 1 > /tmp/cpu_usage.log &
  SAR_PID=$!
fi

# 执行自定义脚本
/tmp/custom_test.sh 2>&1 | tee /tmp/test_output.log

if [ "%v" == "true" ]; then
  kill $SAR_PID || true
fi

END_TIME=$(date +%%s)
DURATION=$((END_TIME - START_TIME))

# 生成结果JSON
cat > /results/test_result.json << EOF
{
  "test_name": "{{workflow.parameters.test-name}}",
  "test_type": "{{workflow.parameters.test-type}}",
  "duration_seconds": $DURATION,
  "status": "COMPLETED",
  "timestamp": "$(date -Iseconds)"
}
EOF

echo "✅ Custom test completed"
`, customScript, enableProfiling, enableProfiling),
						},
						"volumeMounts": []map[string]string{
							{"name": "results", "mountPath": "/results"},
						},
					},
					"outputs": map[string]interface{}{
						"artifacts": []map[string]interface{}{
							{
								"name": "test-results",
								"path": "/results/test_result.json",
								"s3": map[string]string{
									"key": "{{workflow.name}}/test_result.json",
								},
							},
						},
					},
				},
				{
					"name": "report-generator",
					"container": map[string]interface{}{
						"image":   "python:3.11-slim",
						"command": []string{"python", "-c"},
						"args": []string{
							`
import json
from datetime import datetime

with open("/results/test_result.json") as f:
    result = json.load(f)

report = {
    "workflow_name": "{{workflow.name}}",
    "timestamp": datetime.now().isoformat(),
    "test_summary": result,
    "recommendations": [
        "自定义测试已完成",
        "请查看详细日志了解测试输出"
    ]
}

with open("/results/custom_test_report.json", "w") as f:
    json.dump(report, f, indent=2)

print("=" * 60)
print("📊 Custom Test Report")
print("=" * 60)
print(json.dumps(report, indent=2))
`,
						},
						"volumeMounts": []map[string]string{
							{"name": "results", "mountPath": "/results"},
						},
					},
					"inputs": map[string]interface{}{
						"artifacts": []map[string]interface{}{
							{
								"name": "test-results",
								"path": "/results/test_result.json",
								"s3": map[string]string{
									"key": "{{workflow.name}}/test_result.json",
								},
							},
						},
					},
					"outputs": map[string]interface{}{
						"artifacts": []map[string]interface{}{
							{
								"name": "report",
								"path": "/results/custom_test_report.json",
								"s3": map[string]string{
									"key": "{{workflow.name}}/custom_test_report.json",
								},
							},
						},
					},
				},
			},
			"volumeClaimTemplates": []map[string]interface{}{
				{
					"metadata": map[string]string{
						"name": "results",
					},
					"spec": map[string]interface{}{
						"accessModes": []string{"ReadWriteOnce"},
						"resources": map[string]interface{}{
							"requests": map[string]string{
								"storage": "1Gi",
							},
						},
					},
				},
			},
		},
	}

	// 序列化为YAML
	yamlBytes, err := yaml.Marshal(workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal workflow: %w", err)
	}

	return yamlBytes, nil
}

// GetDefaultParameters 获取默认参数
func (t *CustomBenchmarkTemplate) GetDefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"test-name":         "my-custom-test",
		"test-type":         "cpu",
		"duration-seconds":  float64(60),
		"custom-script":     "#!/bin/bash\necho 'Custom test started'\n# Add your test commands here\n",
		"enable-profiling":  false,
	}
}

// GetRequiredParameters 获取必需参数列表
func (t *CustomBenchmarkTemplate) GetRequiredParameters() []string {
	return []string{
		"test-name",
		"test-type",
		"duration-seconds",
	}
}
