package template

import (
	"context"
	"time"
)

// WorkflowTemplateInterface 定义工作流模板的通用接口
type WorkflowTemplateInterface interface {
	// GetMetadata 获取模板元数据
	GetMetadata() *TemplateMetadata

	// Validate 验证模板参数
	Validate(params map[string]interface{}) error

	// Generate 生成Argo Workflow YAML
	Generate(params map[string]interface{}) ([]byte, error)

	// GetDefaultParameters 获取默认参数
	GetDefaultParameters() map[string]interface{}

	// GetRequiredParameters 获取必需参数列表
	GetRequiredParameters() []string
}

// TemplateMetadata 模板元数据
type TemplateMetadata struct {
	// 模板名称
	Name string `json:"name"`

	// 模板类别 (benchmark, business-test, stability-test, ml, analysis, custom)
	Category string `json:"category"`

	// 模板类型 (子类别)
	Type string `json:"type"`

	// 版本号
	Version string `json:"version"`

	// 描述
	Description string `json:"description"`

	// 作者
	Author string `json:"author"`

	// 标签
	Tags []string `json:"tags"`

	// 创建时间
	CreatedAt time.Time `json:"created_at"`

	// 更新时间
	UpdatedAt time.Time `json:"updated_at"`

	// 是否需要GPU
	GPURequired bool `json:"gpu_required"`

	// 是否需要特权模式
	PrivilegedRequired bool `json:"privileged_required"`

	// 预计执行时间（分钟）
	EstimatedDurationMinutes int `json:"estimated_duration_minutes"`

	// 可视化工作流节点信息
	VisualNode *VisualNodeInfo `json:"visual_node,omitempty"`
}

// VisualNodeInfo 可视化工作流节点信息
type VisualNodeInfo struct {
	// 节点图标
	Icon string `json:"icon"`

	// 节点颜色
	Color string `json:"color"`

	// 输入端口定义
	InputPorts []PortDefinition `json:"input_ports"`

	// 输出端口定义
	OutputPorts []PortDefinition `json:"output_ports"`

	// 节点UI配置
	UIConfig *NodeUIConfig `json:"ui_config,omitempty"`
}

// PortDefinition 端口定义
type PortDefinition struct {
	// 端口名称
	Name string `json:"name"`

	// 端口类型 (data, control, artifact)
	Type string `json:"type"`

	// 数据类型 (json, file, string, number)
	DataType string `json:"data_type"`

	// 是否必需
	Required bool `json:"required"`

	// 描述
	Description string `json:"description"`
}

// NodeUIConfig 节点UI配置
type NodeUIConfig struct {
	// 表单配置（参数输入）
	FormFields []FormField `json:"form_fields"`

	// 展示模板
	DisplayTemplate string `json:"display_template,omitempty"`
}

// FormField 表单字段
type FormField struct {
	// 字段名
	Name string `json:"name"`

	// 字段标签
	Label string `json:"label"`

	// 输入类型 (text, number, select, checkbox, textarea, slider)
	Type string `json:"type"`

	// 默认值
	DefaultValue interface{} `json:"default_value,omitempty"`

	// 选项 (用于select类型)
	Options []string `json:"options,omitempty"`

	// 验证规则
	Validation *ValidationRule `json:"validation,omitempty"`

	// 描述/帮助文本
	Description string `json:"description,omitempty"`

	// 占位符
	Placeholder string `json:"placeholder,omitempty"`
}

// ValidationRule 验证规则
type ValidationRule struct {
	// 是否必需
	Required bool `json:"required"`

	// 最小值 (数字类型)
	Min *float64 `json:"min,omitempty"`

	// 最大值 (数字类型)
	Max *float64 `json:"max,omitempty"`

	// 最小长度 (字符串类型)
	MinLength *int `json:"min_length,omitempty"`

	// 最大长度 (字符串类型)
	MaxLength *int `json:"max_length,omitempty"`

	// 正则表达式 (字符串类型)
	Pattern *string `json:"pattern,omitempty"`

	// 自定义验证错误信息
	ErrorMessage string `json:"error_message,omitempty"`
}

// TemplateExecutor 模板执行器接口
type TemplateExecutor interface {
	// Submit 提交工作流
	Submit(ctx context.Context, templateName string, params map[string]interface{}) (*WorkflowSubmission, error)

	// GetStatus 获取工作流状态
	GetStatus(ctx context.Context, workflowName string) (*WorkflowStatus, error)

	// GetResults 获取工作流结果
	GetResults(ctx context.Context, workflowName string) (*WorkflowResults, error)

	// Cancel 取消工作流
	Cancel(ctx context.Context, workflowName string) error

	// Delete 删除工作流
	Delete(ctx context.Context, workflowName string) error
}

// WorkflowSubmission 工作流提交响应
type WorkflowSubmission struct {
	// 工作流名称
	WorkflowName string `json:"workflow_name"`

	// 工作流UID
	UID string `json:"uid"`

	// 提交时间
	SubmittedAt time.Time `json:"submitted_at"`

	// 状态
	Status string `json:"status"`
}

// WorkflowStatus 工作流状态
type WorkflowStatus struct {
	// 工作流名称
	Name string `json:"name"`

	// 阶段 (Pending, Running, Succeeded, Failed, Error)
	Phase string `json:"phase"`

	// 开始时间
	StartedAt *time.Time `json:"started_at,omitempty"`

	// 完成时间
	FinishedAt *time.Time `json:"finished_at,omitempty"`

	// 消息
	Message string `json:"message,omitempty"`

	// 进度信息
	Progress *WorkflowProgress `json:"progress,omitempty"`

	// 节点状态
	Nodes map[string]*NodeStatus `json:"nodes,omitempty"`
}

// WorkflowProgress 工作流进度
type WorkflowProgress struct {
	// 总任务数
	Total int `json:"total"`

	// 已完成任务数
	Completed int `json:"completed"`

	// 失败任务数
	Failed int `json:"failed"`

	// 运行中任务数
	Running int `json:"running"`

	// 进度百分比
	Percentage float64 `json:"percentage"`
}

// NodeStatus 节点状态
type NodeStatus struct {
	// 节点ID
	ID string `json:"id"`

	// 节点名称
	Name string `json:"name"`

	// 节点类型
	Type string `json:"type"`

	// 阶段
	Phase string `json:"phase"`

	// 开始时间
	StartedAt *time.Time `json:"started_at,omitempty"`

	// 完成时间
	FinishedAt *time.Time `json:"finished_at,omitempty"`

	// 消息
	Message string `json:"message,omitempty"`

	// 输出参数
	Outputs map[string]string `json:"outputs,omitempty"`
}

// WorkflowResults 工作流结果
type WorkflowResults struct {
	// 工作流名称
	WorkflowName string `json:"workflow_name"`

	// 状态
	Status string `json:"status"`

	// 输出参数
	OutputParameters map[string]string `json:"output_parameters,omitempty"`

	// 输出Artifacts
	OutputArtifacts map[string]*Artifact `json:"output_artifacts,omitempty"`

	// 执行摘要
	Summary *ExecutionSummary `json:"summary,omitempty"`
}

// Artifact Artifact信息
type Artifact struct {
	// Artifact名称
	Name string `json:"name"`

	// 路径
	Path string `json:"path"`

	// S3 Key
	S3Key string `json:"s3_key,omitempty"`

	// 大小（字节）
	Size int64 `json:"size,omitempty"`

	// 内容类型
	ContentType string `json:"content_type,omitempty"`
}

// ExecutionSummary 执行摘要
type ExecutionSummary struct {
	// 开始时间
	StartedAt time.Time `json:"started_at"`

	// 完成时间
	FinishedAt time.Time `json:"finished_at"`

	// 执行时长（秒）
	DurationSeconds float64 `json:"duration_seconds"`

	// 成功节点数
	SucceededNodes int `json:"succeeded_nodes"`

	// 失败节点数
	FailedNodes int `json:"failed_nodes"`

	// 总节点数
	TotalNodes int `json:"total_nodes"`
}

// TemplateRegistry 模板注册表接口
type TemplateRegistry interface {
	// Register 注册模板
	Register(template WorkflowTemplateInterface) error

	// Unregister 注销模板
	Unregister(name string) error

	// Get 获取模板
	Get(name string) (WorkflowTemplateInterface, error)

	// List 列出所有模板
	List(category string) ([]WorkflowTemplateInterface, error)

	// Search 搜索模板
	Search(query string) ([]WorkflowTemplateInterface, error)
}

// TemplatePlugin 模板插件接口
type TemplatePlugin interface {
	// GetName 获取插件名称
	GetName() string

	// GetVersion 获取插件版本
	GetVersion() string

	// GetTemplates 获取插件提供的模板列表
	GetTemplates() []WorkflowTemplateInterface

	// Initialize 初始化插件
	Initialize(config map[string]interface{}) error

	// Cleanup 清理插件资源
	Cleanup() error
}
