package template

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// PyTorchTrainingTemplate PyTorch分布式训练模板
type PyTorchTrainingTemplate struct {
	metadata *TemplateMetadata
}

// NewPyTorchTrainingTemplate creates PyTorch training template
func NewPyTorchTrainingTemplate() *PyTorchTrainingTemplate {
	return &PyTorchTrainingTemplate{
		metadata: &TemplateMetadata{
			Name:                     "pytorch-training",
			Category:                 "ml-training",
			Type:                     "training",
			Version:                  "v1.0",
			Description:              "PyTorch分布式训练 - 支持多GPU训练，包含数据并行和模型并行",
			Author:                   "CogniNexus Platform",
			Tags:                     []string{"pytorch", "deep-learning", "distributed", "training"},
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
			GPURequired:              true,
			PrivilegedRequired:       false,
			EstimatedDurationMinutes: 60,
			VisualNode: &VisualNodeInfo{
				Icon:  "🧠",
				Color: "#9C27B0",
				UIConfig: &NodeUIConfig{
					FormFields: []FormField{
						{
							Name:         "model",
							Label:        "模型类型",
							Type:         "select",
							DefaultValue: "resnet50",
							Options:      []string{"resnet50", "resnet101", "vgg16", "bert-base", "gpt2"},
							Validation: &ValidationRule{
								Required:     true,
								ErrorMessage: "请选择模型类型",
							},
							Description: "选择要训练的深度学习模型",
						},
						{
							Name:         "batch_size",
							Label:        "批次大小",
							Type:         "number",
							DefaultValue: float64(64),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{1024}[0],
								ErrorMessage: "批次大小必须在1-1024之间",
							},
							Description: "每个训练批次的样本数量",
						},
						{
							Name:         "epochs",
							Label:        "训练轮数",
							Type:         "number",
							DefaultValue: float64(10),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{1000}[0],
								ErrorMessage: "训练轮数必须在1-1000之间",
							},
							Description: "完整遍历数据集的次数",
						},
						{
							Name:         "learning_rate",
							Label:        "学习率",
							Type:         "number",
							DefaultValue: float64(0.001),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{0.00001}[0],
								Max:          &[]float64{1.0}[0],
								ErrorMessage: "学习率必须在0.00001-1.0之间",
							},
							Description: "优化器学习率",
						},
						{
							Name:         "gpu_count",
							Label:        "GPU数量",
							Type:         "number",
							DefaultValue: float64(1),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{8}[0],
								ErrorMessage: "GPU数量必须在1-8之间",
							},
							Description: "用于分布式训练的GPU数量",
						},
					},
				},
			},
		},
	}
}

func (t *PyTorchTrainingTemplate) GetMetadata() *TemplateMetadata {
	return t.metadata
}

func (t *PyTorchTrainingTemplate) Validate(params map[string]interface{}) error {
	required := []string{"model", "batch_size", "epochs", "learning_rate", "gpu_count"}
	for _, key := range required {
		if _, exists := params[key]; !exists {
			return fmt.Errorf("required parameter %s is missing", key)
		}
	}
	return nil
}

func (t *PyTorchTrainingTemplate) Generate(params map[string]interface{}) ([]byte, error) {
	if err := t.Validate(params); err != nil {
		return nil, err
	}

	workflow := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"generateName": "pytorch-training-",
			"namespace":    "cogninexus",
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates": []map[string]interface{}{
				{
					"name": "main",
					"container": map[string]interface{}{
						"image":   "pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime",
						"command": []string{"python"},
						"args": []string{
							"-c",
							fmt.Sprintf("print('Training model: %v, batch_size: %v, epochs: %v')", params["model"], params["batch_size"], params["epochs"]),
						},
						"resources": map[string]interface{}{
							"limits": map[string]string{
								"nvidia.com/gpu": fmt.Sprintf("%.0f", params["gpu_count"].(float64)),
							},
						},
					},
				},
			},
		},
	}

	return yaml.Marshal(workflow)
}

func (t *PyTorchTrainingTemplate) GetDefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"model":         "resnet50",
		"batch_size":    float64(64),
		"epochs":        float64(10),
		"learning_rate": float64(0.001),
		"gpu_count":     float64(1),
	}
}

func (t *PyTorchTrainingTemplate) GetRequiredParameters() []string {
	return []string{"model", "batch_size", "epochs", "learning_rate", "gpu_count"}
}

// GPUBenchmarkTemplate GPU基准测试模板
type GPUBenchmarkTemplate struct {
	metadata *TemplateMetadata
}

// NewGPUBenchmarkTemplate creates GPU benchmark template
func NewGPUBenchmarkTemplate() *GPUBenchmarkTemplate {
	return &GPUBenchmarkTemplate{
		metadata: &TemplateMetadata{
			Name:                     "gpu-benchmark",
			Category:                 "benchmark",
			Type:                     "performance",
			Version:                  "v1.0",
			Description:              "GPU性能基准测试 - 测试GPU计算性能、内存带宽、通信性能等",
			Author:                   "CogniNexus Platform",
			Tags:                     []string{"gpu", "benchmark", "performance", "cuda"},
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
			GPURequired:              true,
			PrivilegedRequired:       false,
			EstimatedDurationMinutes: 30,
			VisualNode: &VisualNodeInfo{
				Icon:  "📊",
				Color: "#2196F3",
				UIConfig: &NodeUIConfig{
					FormFields: []FormField{
						{
							Name:         "benchmark_type",
							Label:        "测试类型",
							Type:         "select",
							DefaultValue: "compute",
							Options:      []string{"compute", "memory", "communication", "all"},
							Validation: &ValidationRule{
								Required:     true,
								ErrorMessage: "请选择测试类型",
							},
							Description: "选择要执行的基准测试类型",
						},
						{
							Name:         "duration_minutes",
							Label:        "测试时长（分钟）",
							Type:         "number",
							DefaultValue: float64(10),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{120}[0],
								ErrorMessage: "测试时长必须在1-120分钟之间",
							},
							Description: "基准测试运行时长",
						},
						{
							Name:         "gpu_count",
							Label:        "GPU数量",
							Type:         "number",
							DefaultValue: float64(1),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{8}[0],
								ErrorMessage: "GPU数量必须在1-8之间",
							},
							Description: "用于测试的GPU数量",
						},
					},
				},
			},
		},
	}
}

func (t *GPUBenchmarkTemplate) GetMetadata() *TemplateMetadata {
	return t.metadata
}

func (t *GPUBenchmarkTemplate) Validate(params map[string]interface{}) error {
	required := []string{"benchmark_type", "duration_minutes", "gpu_count"}
	for _, key := range required {
		if _, exists := params[key]; !exists {
			return fmt.Errorf("required parameter %s is missing", key)
		}
	}
	return nil
}

func (t *GPUBenchmarkTemplate) Generate(params map[string]interface{}) ([]byte, error) {
	if err := t.Validate(params); err != nil {
		return nil, err
	}

	workflow := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"generateName": "gpu-benchmark-",
			"namespace":    "cogninexus",
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates": []map[string]interface{}{
				{
					"name": "main",
					"container": map[string]interface{}{
						"image":   "nvidia/cuda:11.7.0-base-ubuntu20.04",
						"command": []string{"bash", "-c"},
						"args": []string{
							fmt.Sprintf("echo 'Running GPU benchmark: type=%v, duration=%v minutes, gpus=%v'", params["benchmark_type"], params["duration_minutes"], params["gpu_count"]),
						},
						"resources": map[string]interface{}{
							"limits": map[string]string{
								"nvidia.com/gpu": fmt.Sprintf("%.0f", params["gpu_count"].(float64)),
							},
						},
					},
				},
			},
		},
	}

	return yaml.Marshal(workflow)
}

func (t *GPUBenchmarkTemplate) GetDefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"benchmark_type":   "compute",
		"duration_minutes": float64(10),
		"gpu_count":        float64(1),
	}
}

func (t *GPUBenchmarkTemplate) GetRequiredParameters() []string {
	return []string{"benchmark_type", "duration_minutes", "gpu_count"}
}

// LLMFinetuningTemplate LLM LoRA微调模板
type LLMFinetuningTemplate struct {
	metadata *TemplateMetadata
}

// NewLLMFinetuningTemplate creates LLM finetuning template
func NewLLMFinetuningTemplate() *LLMFinetuningTemplate {
	return &LLMFinetuningTemplate{
		metadata: &TemplateMetadata{
			Name:                     "llm-finetuning",
			Category:                 "ml-training",
			Type:                     "training",
			Version:                  "v1.0",
			Description:              "大语言模型LoRA微调 - 支持Llama/Mistral/Qwen等主流开源模型",
			Author:                   "CogniNexus Platform",
			Tags:                     []string{"llm", "lora", "finetuning", "huggingface"},
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
			GPURequired:              true,
			PrivilegedRequired:       false,
			EstimatedDurationMinutes: 120,
			VisualNode: &VisualNodeInfo{
				Icon:  "🦙",
				Color: "#722ed1",
				UIConfig: &NodeUIConfig{
					FormFields: []FormField{
						{
							Name:         "model_name",
							Label:        "基础模型",
							Type:         "select",
							DefaultValue: "meta-llama/Llama-2-7b-hf",
							Options:      []string{"meta-llama/Llama-2-7b-hf", "meta-llama/Llama-2-13b-hf", "mistralai/Mistral-7B-v0.1", "Qwen/Qwen-7B"},
							Validation: &ValidationRule{
								Required:     true,
								ErrorMessage: "请选择基础模型",
							},
							Description: "选择要微调的预训练模型",
						},
						{
							Name:         "dataset_name",
							Label:        "数据集",
							Type:         "text",
							DefaultValue: "alpaca-gpt4",
							Validation: &ValidationRule{
								Required:     true,
								ErrorMessage: "请输入数据集名称",
							},
							Description: "HuggingFace数据集名称或本地路径",
						},
						{
							Name:         "lora_rank",
							Label:        "LoRA Rank",
							Type:         "number",
							DefaultValue: float64(8),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{64}[0],
								ErrorMessage: "LoRA Rank必须在1-64之间",
							},
							Description: "LoRA适配器的秩",
						},
						{
							Name:         "lora_alpha",
							Label:        "LoRA Alpha",
							Type:         "number",
							DefaultValue: float64(16),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{128}[0],
								ErrorMessage: "LoRA Alpha必须在1-128之间",
							},
							Description: "LoRA缩放参数",
						},
						{
							Name:         "batch_size",
							Label:        "批次大小",
							Type:         "number",
							DefaultValue: float64(4),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{128}[0],
								ErrorMessage: "批次大小必须在1-128之间",
							},
							Description: "每个训练批次的样本数",
						},
						{
							Name:         "num_epochs",
							Label:        "训练轮数",
							Type:         "number",
							DefaultValue: float64(3),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{100}[0],
								ErrorMessage: "训练轮数必须在1-100之间",
							},
							Description: "完整遍历数据集的次数",
						},
						{
							Name:         "learning_rate",
							Label:        "学习率",
							Type:         "number",
							DefaultValue: float64(0.0002),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{0.00001}[0],
								Max:          &[]float64{0.01}[0],
								ErrorMessage: "学习率必须在0.00001-0.01之间",
							},
							Description: "优化器学习率",
						},
						{
							Name:         "gpu_count",
							Label:        "GPU数量",
							Type:         "number",
							DefaultValue: float64(1),
							Validation: &ValidationRule{
								Required:     true,
								Min:          &[]float64{1}[0],
								Max:          &[]float64{8}[0],
								ErrorMessage: "GPU数量必须在1-8之间",
							},
							Description: "用于训练的GPU数量",
						},
					},
				},
			},
		},
	}
}

func (t *LLMFinetuningTemplate) GetMetadata() *TemplateMetadata {
	return t.metadata
}

func (t *LLMFinetuningTemplate) Validate(params map[string]interface{}) error {
	required := []string{"model_name", "dataset_name", "lora_rank", "lora_alpha", "batch_size", "num_epochs", "learning_rate", "gpu_count"}
	for _, key := range required {
		if _, exists := params[key]; !exists {
			return fmt.Errorf("required parameter %s is missing", key)
		}
	}
	return nil
}

func (t *LLMFinetuningTemplate) Generate(params map[string]interface{}) ([]byte, error) {
	if err := t.Validate(params); err != nil {
		return nil, err
	}

	workflow := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"generateName": "llm-finetuning-",
			"namespace":    "cogninexus",
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates": []map[string]interface{}{
				{
					"name": "main",
					"container": map[string]interface{}{
						"image":   "huggingface/transformers-pytorch-gpu:latest",
						"command": []string{"python", "-m", "peft.train"},
						"args": []string{
							"--model_name_or_path", fmt.Sprintf("%v", params["model_name"]),
							"--dataset_name", fmt.Sprintf("%v", params["dataset_name"]),
							"--lora_r", fmt.Sprintf("%.0f", params["lora_rank"].(float64)),
							"--lora_alpha", fmt.Sprintf("%.0f", params["lora_alpha"].(float64)),
							"--per_device_train_batch_size", fmt.Sprintf("%.0f", params["batch_size"].(float64)),
							"--num_train_epochs", fmt.Sprintf("%.0f", params["num_epochs"].(float64)),
							"--learning_rate", fmt.Sprintf("%v", params["learning_rate"]),
						},
						"resources": map[string]interface{}{
							"limits": map[string]string{
								"nvidia.com/gpu": fmt.Sprintf("%.0f", params["gpu_count"].(float64)),
								"memory":         "32Gi",
							},
							"requests": map[string]string{
								"nvidia.com/gpu": fmt.Sprintf("%.0f", params["gpu_count"].(float64)),
								"memory":         "16Gi",
							},
						},
					},
				},
			},
		},
	}

	return yaml.Marshal(workflow)
}

func (t *LLMFinetuningTemplate) GetDefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"model_name":    "meta-llama/Llama-2-7b-hf",
		"dataset_name":  "alpaca-gpt4",
		"lora_rank":     float64(8),
		"lora_alpha":    float64(16),
		"batch_size":    float64(4),
		"num_epochs":    float64(3),
		"learning_rate": float64(0.0002),
		"gpu_count":     float64(1),
	}
}

func (t *LLMFinetuningTemplate) GetRequiredParameters() []string {
	return []string{"model_name", "dataset_name", "lora_rank", "lora_alpha", "batch_size", "num_epochs", "learning_rate", "gpu_count"}
}

// RegisterBuiltinTemplates registers all built-in templates
func RegisterBuiltinTemplates() error {
	templates := []WorkflowTemplateInterface{
		// 精细定义的模板
		NewPyTorchTrainingTemplate(),
		NewGPUBenchmarkTemplate(),
		NewCustomBenchmarkTemplate(),
		NewLLMFinetuningTemplate(),

		// 使用通用模板快速定义的其他模板
		NewComprehensiveBenchmarkTemplate(),
		NewMemoryNetworkDiskBenchmarkTemplate(),
		NewAIAnalysisLoopTemplate(),
		NewAITrainingAnalysisTemplate(),
		NewLongRunningStabilityTestTemplate(),
		NewFaultInjectionTestTemplate(),
		NewInferencePerformanceTestTemplate(),
		NewScientificComputingTestTemplate(),
		NewCompleteMLLoopTemplate(),
	}

	for _, tmpl := range templates {
		if err := RegisterTemplate(tmpl); err != nil {
			return fmt.Errorf("failed to register template %s: %w", tmpl.GetMetadata().Name, err)
		}
	}

	return nil
}

// 下面是使用通用模板快速创建的其他模板

func NewComprehensiveBenchmarkTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"comprehensive-benchmark",
		"benchmark",
		"⚡",
		"#faad14",
		"GPU/CPU/内存/网络/存储综合评估",
		[]string{"Comprehensive", "System"},
		true,
		[]FormField{
			{
				Name:         "test_scope",
				Label:        "测试范围",
				Type:         "select",
				DefaultValue: "all",
				Options:      []string{"all", "gpu", "cpu", "memory", "network", "storage"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择测试范围",
				},
				Description: "选择要执行的测试范围",
			},
			createDurationField(),
			createGPUCountField(1),
		},
	)
}

func NewMemoryNetworkDiskBenchmarkTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"memory-network-disk-benchmark",
		"benchmark",
		"💾",
		"#faad14",
		"内存带宽、网络吞吐量、磁盘IO性能测试",
		[]string{"Memory", "Network", "Disk"},
		false,
		[]FormField{
			{
				Name:         "test_type",
				Label:        "测试类型",
				Type:         "select",
				DefaultValue: "memory",
				Options:      []string{"memory", "network", "disk", "all"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择测试类型",
				},
				Description: "选择要执行的测试类型",
			},
			createDurationField(),
		},
	)
}

func NewAIAnalysisLoopTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"ai-analysis-loop",
		"analysis",
		"🤖",
		"#13c2c2",
		"自动收集工作流结果并进行AI智能分析",
		[]string{"AI", "LLM", "Automation"},
		false,
		[]FormField{
			{
				Name:         "analysis_type",
				Label:        "分析类型",
				Type:         "select",
				DefaultValue: "performance",
				Options:      []string{"performance", "quality", "efficiency", "comprehensive"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择分析类型",
				},
				Description: "选择AI分析的重点",
			},
			{
				Name:         "llm_provider",
				Label:        "LLM提供商",
				Type:         "select",
				DefaultValue: "ollama-granite",
				Options:      []string{"ollama-granite", "ollama-deepseek", "openai"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择LLM提供商",
				},
				Description: "选择用于分析的大语言模型",
			},
		},
	)
}

func NewAITrainingAnalysisTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"ai-training-analysis",
		"analysis",
		"📊",
		"#13c2c2",
		"深度学习训练过程和结果的智能分析",
		[]string{"Training", "Analysis"},
		true,
		[]FormField{
			{
				Name:         "model_type",
				Label:        "模型类型",
				Type:         "select",
				DefaultValue: "cnn",
				Options:      []string{"cnn", "rnn", "transformer", "gan"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择模型类型",
				},
				Description: "选择要分析的模型类型",
			},
			createGPUCountField(1),
		},
	)
}

func NewLongRunningStabilityTestTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"long-running-stability-test",
		"stability",
		"⏱️",
		"#52c41a",
		"7x24小时压力测试，验证系统长期稳定性",
		[]string{"Stability", "24/7", "Stress"},
		true,
		[]FormField{
			{
				Name:         "test_duration_hours",
				Label:        "测试时长（小时）",
				Type:         "number",
				DefaultValue: float64(24),
				Validation: &ValidationRule{
					Required:     true,
					Min:          &[]float64{1}[0],
					Max:          &[]float64{168}[0],
					ErrorMessage: "测试时长必须在1-168小时之间",
				},
				Description: "长期稳定性测试时长",
			},
			createGPUCountField(1),
		},
	)
}

func NewFaultInjectionTestTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"fault-injection-test",
		"stability",
		"💥",
		"#52c41a",
		"模拟各种故障场景，测试系统容错能力",
		[]string{"Chaos", "Fault"},
		true,
		[]FormField{
			{
				Name:         "fault_type",
				Label:        "故障类型",
				Type:         "select",
				DefaultValue: "random",
				Options:      []string{"random", "network", "disk", "cpu", "memory", "gpu"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择故障类型",
				},
				Description: "选择要注入的故障类型",
			},
			createDurationField(),
			createGPUCountField(1),
		},
	)
}

func NewInferencePerformanceTestTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"inference-performance-test",
		"inference",
		"🚀",
		"#1890ff",
		"AI模型推理服务性能测试 (ResNet-50, BERT-base等)",
		[]string{"Inference", "PyTorch", "ONNX"},
		true,
		[]FormField{
			{
				Name:         "model_name",
				Label:        "模型名称",
				Type:         "select",
				DefaultValue: "resnet50",
				Options:      []string{"resnet50", "bert-base", "gpt2", "yolov5"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择模型",
				},
				Description: "选择要测试的推理模型",
			},
			{
				Name:         "batch_size",
				Label:        "批次大小",
				Type:         "number",
				DefaultValue: float64(32),
				Validation: &ValidationRule{
					Required:     true,
					Min:          &[]float64{1}[0],
					Max:          &[]float64{256}[0],
					ErrorMessage: "批次大小必须在1-256之间",
				},
				Description: "推理批次大小",
			},
			createGPUCountField(1),
		},
	)
}

func NewScientificComputingTestTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"scientific-computing-test",
		"hpc",
		"🔬",
		"#1890ff",
		"高性能科学计算工作负载性能评估",
		[]string{"HPC", "Scientific"},
		true,
		[]FormField{
			{
				Name:         "workload_type",
				Label:        "工作负载类型",
				Type:         "select",
				DefaultValue: "matrix",
				Options:      []string{"matrix", "fft", "molecular", "weather"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择工作负载类型",
				},
				Description: "选择科学计算工作负载类型",
			},
			createDurationField(),
			createGPUCountField(2),
		},
	)
}

func NewCompleteMLLoopTemplate() *GenericTemplate {
	return NewGenericTemplate(
		"complete-ml-loop",
		"ml-pipeline",
		"🔄",
		"#faad14",
		"数据准备→模型训练→评估→部署完整流程",
		[]string{"E2E", "ML", "Production"},
		true,
		[]FormField{
			{
				Name:         "dataset",
				Label:        "数据集",
				Type:         "text",
				DefaultValue: "cifar10",
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请输入数据集名称",
				},
				Description: "训练数据集名称",
			},
			{
				Name:         "model_type",
				Label:        "模型类型",
				Type:         "select",
				DefaultValue: "resnet",
				Options:      []string{"resnet", "vgg", "efficientnet", "mobilenet"},
				Validation: &ValidationRule{
					Required:     true,
					ErrorMessage: "请选择模型类型",
				},
				Description: "选择要训练的模型",
			},
			{
				Name:         "epochs",
				Label:        "训练轮数",
				Type:         "number",
				DefaultValue: float64(10),
				Validation: &ValidationRule{
					Required:     true,
					Min:          &[]float64{1}[0],
					Max:          &[]float64{1000}[0],
					ErrorMessage: "训练轮数必须在1-1000之间",
				},
				Description: "模型训练轮数",
			},
			createGPUCountField(2),
		},
	)
}

// init automatically registers all built-in templates on package initialization
func init() {
	if err := RegisterBuiltinTemplates(); err != nil {
		// Log error but don't panic - allow service to start
		fmt.Printf("Warning: Failed to register built-in templates: %v\n", err)
	}
}
