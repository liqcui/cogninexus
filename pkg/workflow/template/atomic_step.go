package template

import (
	"time"
)

// AtomicStep 原子步骤定义（可组合的最小执行单元）
type AtomicStep struct {
	// 基础信息
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Category    string `json:"category"` // data, training, evaluation, benchmark, analysis, stability
	Description string `json:"description"`
	Version     string `json:"version"`
	Author      string `json:"author"`
	Tags        []string `json:"tags"`

	// Argo Workflow容器定义
	Container ContainerTemplate `json:"container"`

	// 输入输出定义
	Inputs  StepInputs  `json:"inputs"`
	Outputs StepOutputs `json:"outputs"`

	// 资源需求
	Resources ResourceRequirements `json:"resources"`

	// 可配置参数
	Parameters []ParameterDefinition `json:"parameters"`

	// 可视化信息
	VisualNode *VisualNodeInfo `json:"visual_node,omitempty"`

	// 元数据
	GPURequired              bool      `json:"gpu_required"`
	PrivilegedRequired       bool      `json:"privileged_required"`
	EstimatedDurationMinutes int       `json:"estimated_duration_minutes"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// ContainerTemplate Argo Workflow容器定义
type ContainerTemplate struct {
	Image           string            `json:"image"`
	Command         []string          `json:"command,omitempty"`
	Args            []string          `json:"args,omitempty"`
	Env             []EnvVar          `json:"env,omitempty"`
	WorkingDir      string            `json:"working_dir,omitempty"`
	VolumeMounts    []VolumeMount     `json:"volume_mounts,omitempty"`
	ImagePullPolicy string            `json:"image_pull_policy,omitempty"` // Always, IfNotPresent, Never
}

// EnvVar 环境变量
type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// VolumeMount 卷挂载
type VolumeMount struct {
	Name      string `json:"name"`
	MountPath string `json:"mount_path"`
	SubPath   string `json:"sub_path,omitempty"`
	ReadOnly  bool   `json:"read_only,omitempty"`
}

// StepInputs 步骤输入定义
type StepInputs struct {
	Parameters []ParameterInput `json:"parameters,omitempty"`
	Artifacts  []ArtifactInput  `json:"artifacts,omitempty"`
}

// ParameterInput 参数输入
type ParameterInput struct {
	Name         string      `json:"name"`
	DisplayName  string      `json:"display_name"`
	Description  string      `json:"description"`
	Required     bool        `json:"required"`
	DefaultValue interface{} `json:"default_value,omitempty"`
	Type         string      `json:"type"` // string, number, boolean
}

// ArtifactInput 制品输入
type ArtifactInput struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Path        string `json:"path"`        // 容器内路径
	Required    bool   `json:"required"`
	Optional    bool   `json:"optional"`
}

// StepOutputs 步骤输出定义
type StepOutputs struct {
	Parameters []ParameterOutput `json:"parameters,omitempty"`
	Artifacts  []ArtifactOutput  `json:"artifacts,omitempty"`
}

// ParameterOutput 参数输出
type ParameterOutput struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	ValueFrom   struct {
		Path       string `json:"path,omitempty"`        // 从文件读取
		Expression string `json:"expression,omitempty"`  // 表达式
		Default    string `json:"default,omitempty"`     // 默认值
	} `json:"value_from"`
}

// ArtifactOutput 制品输出
type ArtifactOutput struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Path        string `json:"path"`        // 容器内路径
	Archive     *ArchiveStrategy `json:"archive,omitempty"`
	S3          *S3Artifact      `json:"s3,omitempty"`
}

// ArchiveStrategy 归档策略
type ArchiveStrategy struct {
	None bool   `json:"none,omitempty"` // 不归档
	Tar  *TarStrategy `json:"tar,omitempty"`
	Zip  bool   `json:"zip,omitempty"`
}

// TarStrategy Tar归档配置
type TarStrategy struct {
	CompressionLevel int `json:"compression_level,omitempty"` // 0-9
}

// S3Artifact S3存储配置
type S3Artifact struct {
	Key      string `json:"key"`       // S3 key模板
	Bucket   string `json:"bucket,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
}

// ResourceRequirements 资源需求
type ResourceRequirements struct {
	Requests ResourceSpec `json:"requests,omitempty"`
	Limits   ResourceSpec `json:"limits,omitempty"`
}

// ResourceSpec 资源规格
type ResourceSpec struct {
	CPU    string `json:"cpu,omitempty"`    // "1", "2000m"
	Memory string `json:"memory,omitempty"` // "1Gi", "512Mi"
	GPU    string `json:"gpu,omitempty"`    // "1", "2"
	Storage string `json:"storage,omitempty"` // "10Gi"
}

// AtomicStepRegistry 原子步骤注册表
type AtomicStepRegistry struct {
	steps map[string]*AtomicStep
}

// GlobalAtomicStepRegistry 全局原子步骤注册表
var GlobalAtomicStepRegistry = &AtomicStepRegistry{
	steps: make(map[string]*AtomicStep),
}

// Register 注册原子步骤
func (r *AtomicStepRegistry) Register(step *AtomicStep) error {
	if step.ID == "" {
		return ErrInvalidStepID
	}
	if _, exists := r.steps[step.ID]; exists {
		// 如果步骤已存在，直接返回成功（幂等性）
		return nil
	}
	r.steps[step.ID] = step
	return nil
}

// Get 获取原子步骤
func (r *AtomicStepRegistry) Get(id string) (*AtomicStep, error) {
	step, exists := r.steps[id]
	if !exists {
		return nil, ErrStepNotFound
	}
	return step, nil
}

// List 列出所有原子步骤
func (r *AtomicStepRegistry) List(category string) ([]*AtomicStep, error) {
	var steps []*AtomicStep
	for _, step := range r.steps {
		if category == "" || step.Category == category {
			steps = append(steps, step)
		}
	}
	return steps, nil
}

// RegisterAtomicStep 注册原子步骤到全局注册表
func RegisterAtomicStep(step *AtomicStep) error {
	return GlobalAtomicStepRegistry.Register(step)
}

// GetAtomicStep 从全局注册表获取原子步骤
func GetAtomicStep(id string) (*AtomicStep, error) {
	return GlobalAtomicStepRegistry.Get(id)
}

// ListAtomicSteps 列出全局注册表中的原子步骤
func ListAtomicSteps(category string) ([]*AtomicStep, error) {
	return GlobalAtomicStepRegistry.List(category)
}
