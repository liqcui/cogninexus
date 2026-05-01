package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/liqcui/cogninexus/pkg/logger"
	"go.uber.org/zap"
)

// TrainingResult 训练结果数据结构
type TrainingResult struct {
	WorkflowID   string                 `json:"workflow_id"`
	WorkflowName string                 `json:"workflow_name"`
	JobType      string                 `json:"job_type"` // pytorch-training, llm-finetuning
	StartTime    time.Time              `json:"start_time"`
	EndTime      time.Time              `json:"end_time"`
	Duration     time.Duration          `json:"duration"`
	Status       string                 `json:"status"` // success, failed, timeout

	// 训练参数
	Parameters   TrainingParameters     `json:"parameters"`

	// 训练指标
	Metrics      TrainingMetrics        `json:"metrics"`

	// 资源使用
	ResourceUsage ResourceUsageMetrics  `json:"resource_usage"`

	// 错误信息（如果失败）
	ErrorMessage string                 `json:"error_message,omitempty"`

	// 原始数据路径
	RawDataPath  string                 `json:"raw_data_path"`

	// 采集时间
	CollectedAt  time.Time              `json:"collected_at"`
}

// TrainingParameters 训练参数
type TrainingParameters struct {
	ModelName            string  `json:"model_name,omitempty"`
	DatasetPath          string  `json:"dataset_path,omitempty"`
	BaseModel            string  `json:"base_model,omitempty"`
	DatasetName          string  `json:"dataset_name,omitempty"`
	GPUCount             int     `json:"gpu_count"`
	Epochs               int     `json:"epochs,omitempty"`
	MaxSteps             int     `json:"max_steps,omitempty"`
	BatchSize            int     `json:"batch_size,omitempty"`
	PerDeviceBatchSize   int     `json:"per_device_batch_size,omitempty"`
	LearningRate         float64 `json:"learning_rate"`
	Optimizer            string  `json:"optimizer,omitempty"`
	LoRAR                int     `json:"lora_r,omitempty"`
	LoRAAlpha            int     `json:"lora_alpha,omitempty"`
	GradientAccumulation int     `json:"gradient_accumulation_steps,omitempty"`
}

// TrainingMetrics 训练指标
type TrainingMetrics struct {
	FinalLoss            float64   `json:"final_loss,omitempty"`
	FinalAccuracy        float64   `json:"final_accuracy,omitempty"`
	BestAccuracy         float64   `json:"best_accuracy,omitempty"`
	BestEpoch            int       `json:"best_epoch,omitempty"`

	// 每个epoch的loss历史
	LossHistory          []float64 `json:"loss_history,omitempty"`
	AccuracyHistory      []float64 `json:"accuracy_history,omitempty"`

	// 训练速度
	AverageEpochTime     float64   `json:"average_epoch_time,omitempty"` // 秒
	SamplesPerSecond     float64   `json:"samples_per_second,omitempty"`

	// LLM特定指标
	Perplexity           float64   `json:"perplexity,omitempty"`
	TrainingLoss         float64   `json:"training_loss,omitempty"`
	EvalLoss             float64   `json:"eval_loss,omitempty"`
}

// ResourceUsageMetrics 资源使用指标
type ResourceUsageMetrics struct {
	// GPU指标
	AverageGPUUtilization  float64 `json:"average_gpu_utilization"`  // 0-100
	PeakGPUUtilization     float64 `json:"peak_gpu_utilization"`
	AverageGPUMemoryUsed   float64 `json:"average_gpu_memory_used"`  // GB
	PeakGPUMemoryUsed      float64 `json:"peak_gpu_memory_used"`     // GB
	GPUMemoryTotal         float64 `json:"gpu_memory_total"`         // GB

	// CPU指标
	AverageCPUUtilization  float64 `json:"average_cpu_utilization"`
	PeakCPUUtilization     float64 `json:"peak_cpu_utilization"`

	// 内存指标
	AverageMemoryUsed      float64 `json:"average_memory_used"` // GB
	PeakMemoryUsed         float64 `json:"peak_memory_used"`    // GB

	// 网络指标
	TotalNetworkRx         float64 `json:"total_network_rx"` // GB
	TotalNetworkTx         float64 `json:"total_network_tx"` // GB

	// 存储指标
	TotalDiskRead          float64 `json:"total_disk_read"`  // GB
	TotalDiskWrite         float64 `json:"total_disk_write"` // GB
}

// BenchmarkResult 性能测试结果数据结构
type BenchmarkResult struct {
	WorkflowID   string                 `json:"workflow_id"`
	WorkflowName string                 `json:"workflow_name"`
	TestType     string                 `json:"test_type"` // gpu-benchmark, comprehensive-benchmark
	StartTime    time.Time              `json:"start_time"`
	EndTime      time.Time              `json:"end_time"`
	Duration     time.Duration          `json:"duration"`
	Status       string                 `json:"status"`

	// 系统信息
	SystemInfo   SystemInfo             `json:"system_info"`

	// 测试结果
	GPUTest      *GPUTestResult         `json:"gpu_test,omitempty"`
	CPUTest      *CPUTestResult         `json:"cpu_test,omitempty"`
	MemoryTest   *MemoryTestResult      `json:"memory_test,omitempty"`
	NetworkTest  *NetworkTestResult     `json:"network_test,omitempty"`
	StorageTest  *StorageTestResult     `json:"storage_test,omitempty"`

	// 综合评分
	OverallScore float64                `json:"overall_score,omitempty"`

	// 原始数据路径
	RawDataPath  string                 `json:"raw_data_path"`

	// 采集时间
	CollectedAt  time.Time              `json:"collected_at"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	Hostname      string `json:"hostname"`
	CPUCores      int    `json:"cpu_cores"`
	MemoryTotalGB int    `json:"memory_total_gb"`
	GPUModel      string `json:"gpu_model,omitempty"`
	GPUCount      int    `json:"gpu_count"`
}

// GPUTestResult GPU测试结果
type GPUTestResult struct {
	GPUName         string  `json:"gpu_name"`
	GPUMemoryMB     int     `json:"gpu_memory_mb"`
	DriverVersion   string  `json:"driver_version,omitempty"`
	CUDAVersion     string  `json:"cuda_version,omitempty"`
	StressTestPass  bool    `json:"stress_test_pass"`
	MemoryBandwidth float64 `json:"memory_bandwidth_gbps,omitempty"`
	Status          string  `json:"status"`
}

// CPUTestResult CPU测试结果
type CPUTestResult struct {
	CPUCores       int     `json:"cpu_cores"`
	DurationSeconds int    `json:"duration_seconds"`
	TotalOps       int64   `json:"total_ops,omitempty"`
	OpsPerSecond   float64 `json:"ops_per_second,omitempty"`
	Status         string  `json:"status"`
}

// MemoryTestResult 内存测试结果
type MemoryTestResult struct {
	TotalMemoryGB   int     `json:"total_memory_gb"`
	TestSizeGB      int     `json:"test_size_gb"`
	WriteBandwidth  float64 `json:"write_bandwidth_mbps,omitempty"`
	ReadBandwidth   float64 `json:"read_bandwidth_mbps,omitempty"`
	Status          string  `json:"status"`
}

// NetworkTestResult 网络测试结果
type NetworkTestResult struct {
	Latency         float64 `json:"latency_ms,omitempty"`
	PacketLoss      float64 `json:"packet_loss_percent,omitempty"`
	DNSResolution   bool    `json:"dns_resolution"`
	Status          string  `json:"status"`
}

// StorageTestResult 存储测试结果
type StorageTestResult struct {
	DiskSizeGB         int     `json:"disk_size_gb"`
	TestSizeGB         int     `json:"test_size_gb"`
	SeqReadBandwidth   float64 `json:"seq_read_bandwidth_mbps,omitempty"`
	SeqWriteBandwidth  float64 `json:"seq_write_bandwidth_mbps,omitempty"`
	RandReadIOPS       int     `json:"rand_read_iops,omitempty"`
	RandWriteIOPS      int     `json:"rand_write_iops,omitempty"`
	Status             string  `json:"status"`
}

// ResultCollector 结果收集器接口
type ResultCollector interface {
	// CollectTrainingResult 收集训练结果
	CollectTrainingResult(ctx context.Context, workflowID string) (*TrainingResult, error)

	// CollectBenchmarkResult 收集性能测试结果
	CollectBenchmarkResult(ctx context.Context, workflowID string) (*BenchmarkResult, error)

	// SaveResult 保存结果到存储
	SaveResult(ctx context.Context, result interface{}) error

	// GetResult 获取已保存的结果
	GetResult(ctx context.Context, workflowID string) (interface{}, error)
}

// resultCollector 结果收集器实现
type resultCollector struct {
	logger       *zap.Logger
	storagePath  string // 本地存储路径
}

// NewResultCollector 创建结果收集器
func NewResultCollector(storagePath string) ResultCollector {
	return &resultCollector{
		logger:      logger.Get(),
		storagePath: storagePath,
	}
}

// CollectTrainingResult 收集训练结果
func (rc *resultCollector) CollectTrainingResult(ctx context.Context, workflowID string) (*TrainingResult, error) {
	rc.logger.Info("开始收集训练结果",
		zap.String("workflow_id", workflowID),
	)

	// 1. 从工作流artifact中读取metrics.json
	metricsPath := filepath.Join(rc.storagePath, workflowID, "metrics.json")
	metricsData, err := os.ReadFile(metricsPath)
	if err != nil {
		rc.logger.Error("读取训练指标失败",
			zap.String("path", metricsPath),
			zap.Error(err),
		)
		return nil, fmt.Errorf("读取训练指标失败: %w", err)
	}

	// 2. 解析训练指标
	var rawMetrics map[string]interface{}
	if err := json.Unmarshal(metricsData, &rawMetrics); err != nil {
		return nil, fmt.Errorf("解析训练指标失败: %w", err)
	}

	// 3. 读取资源使用数据（从Prometheus或本地文件）
	resourceUsage, err := rc.collectResourceUsage(ctx, workflowID)
	if err != nil {
		rc.logger.Warn("收集资源使用数据失败，使用默认值",
			zap.Error(err),
		)
		resourceUsage = &ResourceUsageMetrics{}
	}

	// 4. 构造结果对象
	result := &TrainingResult{
		WorkflowID:    workflowID,
		WorkflowName:  getStringValue(rawMetrics, "workflow_name"),
		JobType:       getStringValue(rawMetrics, "job_type"),
		Status:        getStringValue(rawMetrics, "status"),
		RawDataPath:   metricsPath,
		CollectedAt:   time.Now(),
	}

	// 解析时间
	if startTimeStr := getStringValue(rawMetrics, "start_time"); startTimeStr != "" {
		result.StartTime, _ = time.Parse(time.RFC3339, startTimeStr)
	}
	if endTimeStr := getStringValue(rawMetrics, "end_time"); endTimeStr != "" {
		result.EndTime, _ = time.Parse(time.RFC3339, endTimeStr)
	}
	result.Duration = result.EndTime.Sub(result.StartTime)

	// 解析参数
	if params, ok := rawMetrics["parameters"].(map[string]interface{}); ok {
		result.Parameters = TrainingParameters{
			ModelName:            getStringValue(params, "model_name"),
			DatasetPath:          getStringValue(params, "dataset_path"),
			BaseModel:            getStringValue(params, "base_model"),
			DatasetName:          getStringValue(params, "dataset_name"),
			GPUCount:             getIntValue(params, "gpu_count"),
			Epochs:               getIntValue(params, "epochs"),
			MaxSteps:             getIntValue(params, "max_steps"),
			BatchSize:            getIntValue(params, "batch_size"),
			PerDeviceBatchSize:   getIntValue(params, "per_device_batch_size"),
			LearningRate:         getFloatValue(params, "learning_rate"),
			Optimizer:            getStringValue(params, "optimizer"),
			LoRAR:                getIntValue(params, "lora_r"),
			LoRAAlpha:            getIntValue(params, "lora_alpha"),
			GradientAccumulation: getIntValue(params, "gradient_accumulation_steps"),
		}
	}

	// 解析指标
	if metrics, ok := rawMetrics["metrics"].(map[string]interface{}); ok {
		result.Metrics = TrainingMetrics{
			FinalLoss:         getFloatValue(metrics, "final_loss"),
			FinalAccuracy:     getFloatValue(metrics, "final_accuracy"),
			BestAccuracy:      getFloatValue(metrics, "best_accuracy"),
			BestEpoch:         getIntValue(metrics, "best_epoch"),
			AverageEpochTime:  getFloatValue(metrics, "average_epoch_time"),
			SamplesPerSecond:  getFloatValue(metrics, "samples_per_second"),
			Perplexity:        getFloatValue(metrics, "perplexity"),
			TrainingLoss:      getFloatValue(metrics, "training_loss"),
			EvalLoss:          getFloatValue(metrics, "eval_loss"),
		}

		// 解析历史数据
		if lossHistory, ok := metrics["loss_history"].([]interface{}); ok {
			result.Metrics.LossHistory = make([]float64, len(lossHistory))
			for i, v := range lossHistory {
				if val, ok := v.(float64); ok {
					result.Metrics.LossHistory[i] = val
				}
			}
		}

		if accHistory, ok := metrics["accuracy_history"].([]interface{}); ok {
			result.Metrics.AccuracyHistory = make([]float64, len(accHistory))
			for i, v := range accHistory {
				if val, ok := v.(float64); ok {
					result.Metrics.AccuracyHistory[i] = val
				}
			}
		}
	}

	result.ResourceUsage = *resourceUsage

	rc.logger.Info("训练结果收集完成",
		zap.String("workflow_id", workflowID),
		zap.String("status", result.Status),
		zap.Float64("final_loss", result.Metrics.FinalLoss),
	)

	return result, nil
}

// CollectBenchmarkResult 收集性能测试结果
func (rc *resultCollector) CollectBenchmarkResult(ctx context.Context, workflowID string) (*BenchmarkResult, error) {
	rc.logger.Info("开始收集性能测试结果",
		zap.String("workflow_id", workflowID),
	)

	// 读取综合测试结果
	summaryPath := filepath.Join(rc.storagePath, workflowID, "comprehensive_summary.json")
	summaryData, err := os.ReadFile(summaryPath)
	if err != nil {
		// 尝试读取GPU benchmark结果
		summaryPath = filepath.Join(rc.storagePath, workflowID, "summary.json")
		summaryData, err = os.ReadFile(summaryPath)
		if err != nil {
			return nil, fmt.Errorf("读取测试结果失败: %w", err)
		}
	}

	var rawSummary map[string]interface{}
	if err := json.Unmarshal(summaryData, &rawSummary); err != nil {
		return nil, fmt.Errorf("解析测试结果失败: %w", err)
	}

	result := &BenchmarkResult{
		WorkflowID:   workflowID,
		WorkflowName: getStringValue(rawSummary, "workflow_id"),
		TestType:     getStringValue(rawSummary, "test_type"),
		Status:       "success",
		RawDataPath:  summaryPath,
		CollectedAt:  time.Now(),
	}

	// 解析系统信息
	if sysInfo, ok := rawSummary["system_info"].(map[string]interface{}); ok {
		result.SystemInfo = SystemInfo{
			Hostname:      getStringValue(sysInfo, "hostname"),
			CPUCores:      getIntValue(sysInfo, "cpu_cores"),
			MemoryTotalGB: getIntValue(sysInfo, "memory_total_gb"),
			GPUCount:      getIntValue(rawSummary, "gpu_count"),
		}
	}

	// 解析测试结果
	if testResults, ok := rawSummary["test_results"].(map[string]interface{}); ok {
		// GPU测试
		if gpuTest, ok := testResults["gpu-performance"].(map[string]interface{}); ok {
			result.GPUTest = &GPUTestResult{
				GPUName:        getStringValue(gpuTest, "gpu_name"),
				GPUMemoryMB:    getIntValue(gpuTest, "gpu_memory_mb"),
				Status:         getStringValue(gpuTest, "status"),
			}
		}

		// CPU测试
		if cpuTest, ok := testResults["cpu-stress"].(map[string]interface{}); ok {
			result.CPUTest = &CPUTestResult{
				CPUCores:        getIntValue(cpuTest, "cpu_cores"),
				DurationSeconds: getIntValue(cpuTest, "duration_seconds"),
				Status:          getStringValue(cpuTest, "status"),
			}
		}

		// 内存测试
		if memTest, ok := testResults["memory-bandwidth"].(map[string]interface{}); ok {
			result.MemoryTest = &MemoryTestResult{
				TotalMemoryGB: getIntValue(memTest, "total_memory_gb"),
				TestSizeGB:    getIntValue(memTest, "test_size_gb"),
				Status:        getStringValue(memTest, "status"),
			}
		}

		// 网络测试
		if netTest, ok := testResults["network-bandwidth"].(map[string]interface{}); ok {
			result.NetworkTest = &NetworkTestResult{
				Status: getStringValue(netTest, "status"),
			}
		}

		// 存储测试
		if storageTest, ok := testResults["storage-io"].(map[string]interface{}); ok {
			result.StorageTest = &StorageTestResult{
				DiskSizeGB: getIntValue(storageTest, "disk_size_gb"),
				TestSizeGB: getIntValue(storageTest, "test_size_gb"),
				Status:     getStringValue(storageTest, "status"),
			}
		}
	}

	// 综合评分
	result.OverallScore = getFloatValue(rawSummary, "overall_score")

	rc.logger.Info("性能测试结果收集完成",
		zap.String("workflow_id", workflowID),
		zap.Float64("overall_score", result.OverallScore),
	)

	return result, nil
}

// collectResourceUsage 收集资源使用数据
func (rc *resultCollector) collectResourceUsage(ctx context.Context, workflowID string) (*ResourceUsageMetrics, error) {
	// TODO: 从Prometheus查询实际的资源使用数据
	// 这里返回模拟数据作为示例

	return &ResourceUsageMetrics{
		AverageGPUUtilization:  85.0,
		PeakGPUUtilization:     98.5,
		AverageGPUMemoryUsed:   20.5,
		PeakGPUMemoryUsed:      22.8,
		GPUMemoryTotal:         24.0,
		AverageCPUUtilization:  45.0,
		PeakCPUUtilization:     78.0,
		AverageMemoryUsed:      32.0,
		PeakMemoryUsed:         48.0,
		TotalNetworkRx:         125.5,
		TotalNetworkTx:         28.3,
		TotalDiskRead:          85.2,
		TotalDiskWrite:         42.6,
	}, nil
}

// SaveResult 保存结果到存储
func (rc *resultCollector) SaveResult(ctx context.Context, result interface{}) error {
	var workflowID string
	var filename string

	switch r := result.(type) {
	case *TrainingResult:
		workflowID = r.WorkflowID
		filename = "training_result.json"
	case *BenchmarkResult:
		workflowID = r.WorkflowID
		filename = "benchmark_result.json"
	default:
		return fmt.Errorf("不支持的结果类型: %T", result)
	}

	// 创建目录
	dir := filepath.Join(rc.storagePath, workflowID, "analyzed")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 序列化结果
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化结果失败: %w", err)
	}

	// 写入文件
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	rc.logger.Info("结果已保存",
		zap.String("workflow_id", workflowID),
		zap.String("path", path),
	)

	return nil
}

// GetResult 获取已保存的结果
func (rc *resultCollector) GetResult(ctx context.Context, workflowID string) (interface{}, error) {
	// 尝试读取训练结果
	trainingPath := filepath.Join(rc.storagePath, workflowID, "analyzed", "training_result.json")
	if data, err := os.ReadFile(trainingPath); err == nil {
		var result TrainingResult
		if err := json.Unmarshal(data, &result); err == nil {
			return &result, nil
		}
	}

	// 尝试读取测试结果
	benchmarkPath := filepath.Join(rc.storagePath, workflowID, "analyzed", "benchmark_result.json")
	if data, err := os.ReadFile(benchmarkPath); err == nil {
		var result BenchmarkResult
		if err := json.Unmarshal(data, &result); err == nil {
			return &result, nil
		}
	}

	return nil, fmt.Errorf("未找到工作流结果: %s", workflowID)
}

// 辅助函数：从map中安全获取字符串值
func getStringValue(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// 辅助函数：从map中安全获取整数值
func getIntValue(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		}
	}
	return 0
}

// 辅助函数：从map中安全获取浮点数值
func getFloatValue(m map[string]interface{}, key string) float64 {
	if v, ok := m[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return 0.0
}
