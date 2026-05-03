package metrics

import (
	"encoding/json"
	"fmt"
	"time"
)

// CoreMetrics 核心指标集合
type CoreMetrics struct {
	// 测试标识
	TestID        string    `json:"test_id"`
	TestName      string    `json:"test_name"`
	TestCategory  string    `json:"test_category"`
	Timestamp     time.Time `json:"timestamp"`

	// 系统指标
	System        *SystemMetrics        `json:"system,omitempty"`

	// CPU指标
	CPU           *CPUMetrics           `json:"cpu,omitempty"`

	// GPU指标
	GPU           *GPUMetrics           `json:"gpu,omitempty"`

	// 内存指标
	Memory        *MemoryMetrics        `json:"memory,omitempty"`

	// 网络指标
	Network       *NetworkMetrics       `json:"network,omitempty"`

	// 存储指标
	Storage       *StorageMetrics       `json:"storage,omitempty"`

	// 应用指标
	Application   *ApplicationMetrics   `json:"application,omitempty"`

	// 业务指标
	Business      *BusinessMetrics      `json:"business,omitempty"`

	// 质量指标
	Quality       *QualityMetrics       `json:"quality,omitempty"`
}

// SystemMetrics 系统级指标
type SystemMetrics struct {
	Hostname          string  `json:"hostname"`
	OSType            string  `json:"os_type"`
	OSVersion         string  `json:"os_version"`
	KernelVersion     string  `json:"kernel_version"`
	Architecture      string  `json:"architecture"`
	UptimeSeconds     int64   `json:"uptime_seconds"`
	LoadAverage       [3]float64 `json:"load_average"`  // 1min, 5min, 15min
	ProcessCount      int     `json:"process_count"`
	ThreadCount       int     `json:"thread_count"`
}

// CPUMetrics CPU指标
type CPUMetrics struct {
	// 基础信息
	ModelName         string  `json:"model_name"`
	Cores             int     `json:"cores"`
	Threads           int     `json:"threads"`
	FrequencyMHz      float64 `json:"frequency_mhz"`

	// 使用率
	UsagePercent      float64 `json:"usage_percent"`
	UserPercent       float64 `json:"user_percent"`
	SystemPercent     float64 `json:"system_percent"`
	IdlePercent       float64 `json:"idle_percent"`
	IOWaitPercent     float64 `json:"iowait_percent"`

	// 性能指标
	ContextSwitches   int64   `json:"context_switches"`
	Interrupts        int64   `json:"interrupts"`

	// 缓存命中率
	L1CacheHitRate    float64 `json:"l1_cache_hit_rate,omitempty"`
	L2CacheHitRate    float64 `json:"l2_cache_hit_rate,omitempty"`
	L3CacheHitRate    float64 `json:"l3_cache_hit_rate,omitempty"`

	// 性能测试结果
	BenchmarkScores   map[string]float64 `json:"benchmark_scores,omitempty"`
}

// GPUMetrics GPU指标
type GPUMetrics struct {
	// 设备信息
	GPUCount          int                `json:"gpu_count"`
	GPUs              []GPUDeviceMetrics `json:"gpus"`

	// 聚合指标
	TotalMemoryMB     int64   `json:"total_memory_mb"`
	AverageUtilization float64 `json:"average_utilization"`
	AverageTemperature float64 `json:"average_temperature"`
	AveragePowerWatts  float64 `json:"average_power_watts"`
}

// GPUDeviceMetrics 单个GPU设备指标
type GPUDeviceMetrics struct {
	Index             int     `json:"index"`
	UUID              string  `json:"uuid"`
	Name              string  `json:"name"`
	DriverVersion     string  `json:"driver_version"`
	CUDAVersion       string  `json:"cuda_version"`

	// 利用率
	GPUUtilization    float64 `json:"gpu_utilization"`
	MemoryUtilization float64 `json:"memory_utilization"`
	EncoderUtilization float64 `json:"encoder_utilization,omitempty"`
	DecoderUtilization float64 `json:"decoder_utilization,omitempty"`

	// 内存
	TotalMemoryMB     int64   `json:"total_memory_mb"`
	UsedMemoryMB      int64   `json:"used_memory_mb"`
	FreeMemoryMB      int64   `json:"free_memory_mb"`

	// 温度和功耗
	TemperatureCelsius float64 `json:"temperature_celsius"`
	PowerUsageWatts   float64 `json:"power_usage_watts"`
	PowerLimitWatts   float64 `json:"power_limit_watts"`

	// 时钟频率
	SMClockMHz        int     `json:"sm_clock_mhz"`
	MemoryClockMHz    int     `json:"memory_clock_mhz"`

	// 性能状态
	PerformanceState  string  `json:"performance_state"`

	// ECC错误
	ECCErrors         int64   `json:"ecc_errors,omitempty"`

	// 性能测试结果
	BenchmarkScores   map[string]float64 `json:"benchmark_scores,omitempty"`
}

// MemoryMetrics 内存指标
type MemoryMetrics struct {
	// 物理内存
	TotalMB           int64   `json:"total_mb"`
	UsedMB            int64   `json:"used_mb"`
	FreeMB            int64   `json:"free_mb"`
	AvailableMB       int64   `json:"available_mb"`
	UsagePercent      float64 `json:"usage_percent"`

	// 缓存
	CachedMB          int64   `json:"cached_mb"`
	BuffersMB         int64   `json:"buffers_mb"`

	// Swap
	SwapTotalMB       int64   `json:"swap_total_mb"`
	SwapUsedMB        int64   `json:"swap_used_mb"`
	SwapFreeMB        int64   `json:"swap_free_mb"`

	// 性能指标
	PageFaults        int64   `json:"page_faults"`
	PageIn            int64   `json:"page_in"`
	PageOut           int64   `json:"page_out"`

	// 性能测试结果
	BandwidthMBs      float64 `json:"bandwidth_mbs,omitempty"`
	LatencyNs         float64 `json:"latency_ns,omitempty"`
}

// NetworkMetrics 网络指标
type NetworkMetrics struct {
	Interfaces        []NetworkInterfaceMetrics `json:"interfaces"`

	// 聚合指标
	TotalRxMB         float64 `json:"total_rx_mb"`
	TotalTxMB         float64 `json:"total_tx_mb"`
	TotalRxPackets    int64   `json:"total_rx_packets"`
	TotalTxPackets    int64   `json:"total_tx_packets"`
	TotalErrors       int64   `json:"total_errors"`
	TotalDropped      int64   `json:"total_dropped"`

	// 性能测试结果
	BandwidthMbps     float64 `json:"bandwidth_mbps,omitempty"`
	LatencyMs         float64 `json:"latency_ms,omitempty"`
	Jitter            float64 `json:"jitter,omitempty"`
	PacketLoss        float64 `json:"packet_loss,omitempty"`
}

// NetworkInterfaceMetrics 网络接口指标
type NetworkInterfaceMetrics struct {
	Name              string  `json:"name"`
	IPAddress         string  `json:"ip_address"`
	MACAddress        string  `json:"mac_address"`
	MTU               int     `json:"mtu"`
	SpeedMbps         int     `json:"speed_mbps"`

	// 流量
	RxBytes           int64   `json:"rx_bytes"`
	TxBytes           int64   `json:"tx_bytes"`
	RxPackets         int64   `json:"rx_packets"`
	TxPackets         int64   `json:"tx_packets"`

	// 错误
	RxErrors          int64   `json:"rx_errors"`
	TxErrors          int64   `json:"tx_errors"`
	RxDropped         int64   `json:"rx_dropped"`
	TxDropped         int64   `json:"tx_dropped"`
}

// StorageMetrics 存储指标
type StorageMetrics struct {
	Devices           []StorageDeviceMetrics `json:"devices"`

	// 聚合指标
	TotalCapacityGB   float64 `json:"total_capacity_gb"`
	TotalUsedGB       float64 `json:"total_used_gb"`
	TotalFreeGB       float64 `json:"total_free_gb"`
	AverageUsagePercent float64 `json:"average_usage_percent"`

	// 性能测试结果
	SequentialReadMBs  float64 `json:"sequential_read_mbs,omitempty"`
	SequentialWriteMBs float64 `json:"sequential_write_mbs,omitempty"`
	RandomReadIOPS     int64   `json:"random_read_iops,omitempty"`
	RandomWriteIOPS    int64   `json:"random_write_iops,omitempty"`
	LatencyMs          float64 `json:"latency_ms,omitempty"`
}

// StorageDeviceMetrics 存储设备指标
type StorageDeviceMetrics struct {
	Device            string  `json:"device"`
	MountPoint        string  `json:"mount_point"`
	FileSystem        string  `json:"file_system"`
	Type              string  `json:"type"`  // ssd, hdd, nvme

	// 容量
	TotalGB           float64 `json:"total_gb"`
	UsedGB            float64 `json:"used_gb"`
	FreeGB            float64 `json:"free_gb"`
	UsagePercent      float64 `json:"usage_percent"`

	// I/O统计
	ReadOps           int64   `json:"read_ops"`
	WriteOps          int64   `json:"write_ops"`
	ReadMB            float64 `json:"read_mb"`
	WriteMB           float64 `json:"write_mb"`
	IOUtilization     float64 `json:"io_utilization"`
}

// ApplicationMetrics 应用级指标
type ApplicationMetrics struct {
	// 训练指标（ML/DL场景）
	Training          *TrainingMetrics    `json:"training,omitempty"`

	// 推理指标
	Inference         *InferenceMetrics   `json:"inference,omitempty"`

	// HPC指标
	HPC               *HPCMetrics         `json:"hpc,omitempty"`
}

// TrainingMetrics 训练指标
type TrainingMetrics struct {
	ModelName         string  `json:"model_name"`
	Framework         string  `json:"framework"`
	Epochs            int     `json:"epochs"`
	BatchSize         int     `json:"batch_size"`
	LearningRate      float64 `json:"learning_rate"`

	// 性能指标
	TrainLoss         float64 `json:"train_loss"`
	TrainAccuracy     float64 `json:"train_accuracy"`
	ValidLoss         float64 `json:"valid_loss,omitempty"`
	ValidAccuracy     float64 `json:"valid_accuracy,omitempty"`

	// 速度指标
	SamplesPerSecond  float64 `json:"samples_per_second"`
	IterationsPerSecond float64 `json:"iterations_per_second"`
	TrainingTimeSeconds float64 `json:"training_time_seconds"`

	// GPU利用率
	GPUUtilization    float64 `json:"gpu_utilization"`
	GPUMemoryUsage    float64 `json:"gpu_memory_usage"`

	// 收敛性
	Converged         bool    `json:"converged"`
	BestEpoch         int     `json:"best_epoch,omitempty"`
}

// InferenceMetrics 推理指标
type InferenceMetrics struct {
	ModelName         string  `json:"model_name"`
	Framework         string  `json:"framework"`
	BatchSize         int     `json:"batch_size"`

	// 延迟指标
	LatencyP50Ms      float64 `json:"latency_p50_ms"`
	LatencyP90Ms      float64 `json:"latency_p90_ms"`
	LatencyP95Ms      float64 `json:"latency_p95_ms"`
	LatencyP99Ms      float64 `json:"latency_p99_ms"`

	// 吞吐量
	ThroughputQPS     float64 `json:"throughput_qps"`

	// 资源利用率
	GPUUtilization    float64 `json:"gpu_utilization"`
	CPUUtilization    float64 `json:"cpu_utilization"`
	MemoryUsageMB     int64   `json:"memory_usage_mb"`
}

// HPCMetrics HPC指标
type HPCMetrics struct {
	Application       string  `json:"application"`  // LINPACK, LAMMPS, GROMACS, etc.
	ProblemSize       string  `json:"problem_size"`
	MPIProcesses      int     `json:"mpi_processes"`

	// 性能指标
	PerformanceGFLOPS float64 `json:"performance_gflops,omitempty"`
	PerformanceNsPerDay float64 `json:"performance_ns_per_day,omitempty"`
	TimeStepsPerSecond float64 `json:"time_steps_per_second,omitempty"`

	// 并行效率
	ScalingEfficiency float64 `json:"scaling_efficiency,omitempty"`
	CommunicationOverhead float64 `json:"communication_overhead,omitempty"`
}

// BusinessMetrics 业务指标
type BusinessMetrics struct {
	// 成本指标
	ComputeCost       float64 `json:"compute_cost"`
	StorageCost       float64 `json:"storage_cost"`
	NetworkCost       float64 `json:"network_cost"`
	TotalCost         float64 `json:"total_cost"`
	Currency          string  `json:"currency"`

	// 资源利用指标
	GPUHours          float64 `json:"gpu_hours,omitempty"`
	CPUHours          float64 `json:"cpu_hours"`

	// 效率指标
	CostPerSample     float64 `json:"cost_per_sample,omitempty"`
	CostPerEpoch      float64 `json:"cost_per_epoch,omitempty"`
	CostPerHour       float64 `json:"cost_per_hour"`
}

// QualityMetrics 质量指标
type QualityMetrics struct {
	// 测试结果
	Status            string  `json:"status"`  // PASSED, FAILED, PARTIAL
	SuccessRate       float64 `json:"success_rate"`
	ErrorCount        int     `json:"error_count"`
	WarningCount      int     `json:"warning_count"`

	// 稳定性
	StabilityScore    float64 `json:"stability_score,omitempty"`
	ResilienceScore   float64 `json:"resilience_score,omitempty"`

	// 性能得分
	OverallScore      float64 `json:"overall_score"`
	PerformanceGrade  string  `json:"performance_grade"`  // A, B, C, D, F

	// 对比基准
	BaselineComparison *BaselineComparison `json:"baseline_comparison,omitempty"`
}

// BaselineComparison 基准对比
type BaselineComparison struct {
	BaselineName      string             `json:"baseline_name"`
	ComparisonResults map[string]float64 `json:"comparison_results"`  // metric_name -> improvement_percent
	BetterThan        []string           `json:"better_than"`
	WorseThan         []string           `json:"worse_than"`
	Summary           string             `json:"summary"`
}

// MetricsCollector 指标采集器接口
type MetricsCollector interface {
	CollectSystemMetrics() (*SystemMetrics, error)
	CollectCPUMetrics() (*CPUMetrics, error)
	CollectGPUMetrics() (*GPUMetrics, error)
	CollectMemoryMetrics() (*MemoryMetrics, error)
	CollectNetworkMetrics() (*NetworkMetrics, error)
	CollectStorageMetrics() (*StorageMetrics, error)
	CollectApplicationMetrics() (*ApplicationMetrics, error)
}

// ExportJSON 导出为JSON
func (m *CoreMetrics) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

// CompareWithBaseline 与基准对比
func (m *CoreMetrics) CompareWithBaseline(baseline *CoreMetrics) *BaselineComparison {
	comparison := &BaselineComparison{
		BaselineName:      baseline.TestName,
		ComparisonResults: make(map[string]float64),
		BetterThan:        make([]string, 0),
		WorseThan:         make([]string, 0),
	}

	// 对比CPU性能
	if m.CPU != nil && baseline.CPU != nil {
		for metric, value := range m.CPU.BenchmarkScores {
			if baselineValue, exists := baseline.CPU.BenchmarkScores[metric]; exists {
				improvement := ((value - baselineValue) / baselineValue) * 100
				comparison.ComparisonResults[fmt.Sprintf("cpu_%s", metric)] = improvement

				if improvement > 5 {
					comparison.BetterThan = append(comparison.BetterThan, fmt.Sprintf("cpu_%s", metric))
				} else if improvement < -5 {
					comparison.WorseThan = append(comparison.WorseThan, fmt.Sprintf("cpu_%s", metric))
				}
			}
		}
	}

	// 对比GPU性能
	if m.GPU != nil && baseline.GPU != nil && len(m.GPU.GPUs) > 0 && len(baseline.GPU.GPUs) > 0 {
		for metric, value := range m.GPU.GPUs[0].BenchmarkScores {
			if baselineValue, exists := baseline.GPU.GPUs[0].BenchmarkScores[metric]; exists {
				improvement := ((value - baselineValue) / baselineValue) * 100
				comparison.ComparisonResults[fmt.Sprintf("gpu_%s", metric)] = improvement

				if improvement > 5 {
					comparison.BetterThan = append(comparison.BetterThan, fmt.Sprintf("gpu_%s", metric))
				} else if improvement < -5 {
					comparison.WorseThan = append(comparison.WorseThan, fmt.Sprintf("gpu_%s", metric))
				}
			}
		}
	}

	// 生成总结
	if len(comparison.BetterThan) > len(comparison.WorseThan) {
		comparison.Summary = fmt.Sprintf("性能整体优于基准，%d项指标提升，%d项指标下降",
			len(comparison.BetterThan), len(comparison.WorseThan))
	} else if len(comparison.BetterThan) < len(comparison.WorseThan) {
		comparison.Summary = fmt.Sprintf("性能整体弱于基准，%d项指标提升，%d项指标下降",
			len(comparison.BetterThan), len(comparison.WorseThan))
	} else {
		comparison.Summary = "性能与基准持平"
	}

	return comparison
}
