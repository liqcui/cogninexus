/**
 * Metrics Type Definitions
 * 指标相关类型定义
 */

// 系统指标
export interface SystemMetrics {
  hostname: string;
  os_type: string;
  os_version: string;
  kernel_version: string;
  architecture: string;
  uptime_seconds: number;
  load_average: [number, number, number];
  process_count: number;
  thread_count: number;
}

// CPU指标
export interface CPUMetrics {
  model_name: string;
  cores: number;
  threads: number;
  frequency_mhz: number;
  usage_percent: number;
  user_percent: number;
  system_percent: number;
  idle_percent: number;
  iowait_percent: number;
  context_switches: number;
  interrupts: number;
  l1_cache_hit_rate?: number;
  l2_cache_hit_rate?: number;
  l3_cache_hit_rate?: number;
  benchmark_scores?: Record<string, number>;
}

// GPU设备指标
export interface GPUDeviceMetrics {
  index: number;
  uuid: string;
  name: string;
  driver_version: string;
  cuda_version: string;
  gpu_utilization: number;
  memory_utilization: number;
  total_memory_mb: number;
  used_memory_mb: number;
  free_memory_mb: number;
  temperature_celsius: number;
  power_usage_watts: number;
  power_limit_watts: number;
  sm_clock_mhz: number;
  memory_clock_mhz: number;
  performance_state: string;
  ecc_errors?: number;
  benchmark_scores?: Record<string, number>;
}

// GPU指标
export interface GPUMetrics {
  gpu_count: number;
  gpus: GPUDeviceMetrics[];
  total_memory_mb: number;
  average_utilization: number;
  average_temperature: number;
  average_power_watts: number;
}

// 内存指标
export interface MemoryMetrics {
  total_mb: number;
  used_mb: number;
  free_mb: number;
  available_mb: number;
  usage_percent: number;
  cached_mb: number;
  buffers_mb: number;
  swap_total_mb: number;
  swap_used_mb: number;
  swap_free_mb: number;
  page_faults: number;
  page_in: number;
  page_out: number;
  bandwidth_mbs?: number;
  latency_ns?: number;
}

// 网络接口指标
export interface NetworkInterfaceMetrics {
  name: string;
  ip_address: string;
  mac_address: string;
  mtu: number;
  speed_mbps: number;
  rx_bytes: number;
  tx_bytes: number;
  rx_packets: number;
  tx_packets: number;
  rx_errors: number;
  tx_errors: number;
  rx_dropped: number;
  tx_dropped: number;
}

// 网络指标
export interface NetworkMetrics {
  interfaces: NetworkInterfaceMetrics[];
  total_rx_mb: number;
  total_tx_mb: number;
  total_rx_packets: number;
  total_tx_packets: number;
  total_errors: number;
  total_dropped: number;
  bandwidth_mbps?: number;
  latency_ms?: number;
  jitter?: number;
  packet_loss?: number;
}

// 存储设备指标
export interface StorageDeviceMetrics {
  device: string;
  mount_point: string;
  file_system: string;
  type: string;
  total_gb: number;
  used_gb: number;
  free_gb: number;
  usage_percent: number;
  read_ops: number;
  write_ops: number;
  read_mb: number;
  write_mb: number;
  io_utilization: number;
}

// 存储指标
export interface StorageMetrics {
  devices: StorageDeviceMetrics[];
  total_capacity_gb: number;
  total_used_gb: number;
  total_free_gb: number;
  average_usage_percent: number;
  sequential_read_mbs?: number;
  sequential_write_mbs?: number;
  random_read_iops?: number;
  random_write_iops?: number;
  latency_ms?: number;
}

// 训练指标
export interface TrainingMetrics {
  model_name: string;
  framework: string;
  epochs: number;
  batch_size: number;
  learning_rate: number;
  train_loss: number;
  train_accuracy: number;
  valid_loss?: number;
  valid_accuracy?: number;
  samples_per_second: number;
  iterations_per_second: number;
  training_time_seconds: number;
  gpu_utilization: number;
  gpu_memory_usage: number;
  converged: boolean;
  best_epoch?: number;
}

// 推理指标
export interface InferenceMetrics {
  model_name: string;
  framework: string;
  batch_size: number;
  latency_p50_ms: number;
  latency_p90_ms: number;
  latency_p95_ms: number;
  latency_p99_ms: number;
  throughput_qps: number;
  gpu_utilization: number;
  cpu_utilization: number;
  memory_usage_mb: number;
}

// HPC指标
export interface HPCMetrics {
  application: string;
  problem_size: string;
  mpi_processes: number;
  performance_gflops?: number;
  performance_ns_per_day?: number;
  time_steps_per_second?: number;
  scaling_efficiency?: number;
  communication_overhead?: number;
}

// 应用指标
export interface ApplicationMetrics {
  training?: TrainingMetrics;
  inference?: InferenceMetrics;
  hpc?: HPCMetrics;
}

// 业务指标
export interface BusinessMetrics {
  compute_cost: number;
  storage_cost: number;
  network_cost: number;
  total_cost: number;
  currency: string;
  gpu_hours?: number;
  cpu_hours: number;
  cost_per_sample?: number;
  cost_per_epoch?: number;
  cost_per_hour: number;
}

// 基准对比
export interface BaselineComparison {
  baseline_name: string;
  comparison_results: Record<string, number>;
  better_than: string[];
  worse_than: string[];
  summary: string;
}

// 质量指标
export interface QualityMetrics {
  status: 'PASSED' | 'FAILED' | 'PARTIAL';
  success_rate: number;
  error_count: number;
  warning_count: number;
  stability_score?: number;
  resilience_score?: number;
  overall_score: number;
  performance_grade: 'A' | 'B' | 'C' | 'D' | 'F';
  baseline_comparison?: BaselineComparison;
}

// 核心指标集合
export interface CoreMetrics {
  test_id: string;
  test_name: string;
  test_category: string;
  timestamp: string;
  system?: SystemMetrics;
  cpu?: CPUMetrics;
  gpu?: GPUMetrics;
  memory?: MemoryMetrics;
  network?: NetworkMetrics;
  storage?: StorageMetrics;
  application?: ApplicationMetrics;
  business?: BusinessMetrics;
  quality?: QualityMetrics;
}

// 基准值
export interface BenchmarkValue {
  metric_name: string;
  min_value?: number;
  typical_value: number;
  max_value?: number;
  unit: string;
  higher_is_better: boolean;
  description: string;
  grade?: Record<string, number>;
}

// 行业标准
export interface IndustryStandard {
  name: string;
  version: string;
  category: string;
  description: string;
  source: string;
  updated_at: string;
  benchmarks: Record<string, BenchmarkValue>;
  recommendations?: string[];
}

// 对比结果
export interface ComparisonResult {
  metric_name: string;
  test_value: number;
  standard_value: number;
  difference: number;
  difference_abs: number;
  status: 'EXCELLENT' | 'GOOD' | 'AVERAGE' | 'BELOW_AVERAGE' | 'POOR';
  grade: 'A' | 'B' | 'C' | 'D' | 'F';
  meets_standard: boolean;
  analysis: string;
}

// 优化建议
export interface Recommendation {
  priority: 'HIGH' | 'MEDIUM' | 'LOW';
  category: 'HARDWARE' | 'SOFTWARE' | 'CONFIG' | 'ARCHITECTURE';
  title: string;
  description: string;
  impact_level: 'CRITICAL' | 'MAJOR' | 'MINOR';
  estimated_gain: string;
  implementation_effort: 'EASY' | 'MEDIUM' | 'HARD';
  steps?: string[];
  references?: string[];
}

// 标准对比结果
export interface StandardsComparison {
  test_metrics: Record<string, number>;
  standards: IndustryStandard[];
  comparison_results: Record<string, ComparisonResult>;
  overall_grade: 'A' | 'B' | 'C' | 'D' | 'F';
  summary: string;
  recommendations: Recommendation[];
}

// 瓶颈
export interface Bottleneck {
  component: string;
  severity: 'CRITICAL' | 'HIGH' | 'MEDIUM' | 'LOW';
  utilization_percent: number;
  description: string;
  impact_on_performance: number;
  suggested_actions: string[];
}

// 异常
export interface Anomaly {
  type: 'SPIKE' | 'DROP' | 'OSCILLATION' | 'TREND';
  component: string;
  severity: 'CRITICAL' | 'HIGH' | 'MEDIUM' | 'LOW';
  detected_at: string;
  description: string;
  possible_causes: string[];
  suggested_actions: string[];
}

// 利用率详情
export interface UtilizationDetail {
  average: number;
  peak?: number;
  valley?: number;
  status: 'OPTIMAL' | 'UNDERUTILIZED' | 'OVERUTILIZED';
  efficiency?: number;
  recommendation: string;
}

// 资源利用率分析
export interface ResourceUtilizationAnalysis {
  cpu?: UtilizationDetail;
  gpu?: UtilizationDetail;
  memory?: UtilizationDetail;
  network?: UtilizationDetail;
  storage?: UtilizationDetail;
  overall_score: number;
}

// 性能分析
export interface PerformanceAnalysis {
  bottlenecks: Bottleneck[];
  resource_utilization?: ResourceUtilizationAnalysis;
  efficiency_score: number;
  anomalies: Anomaly[];
}

// 优化建议
export interface OptimizationSuggestion {
  id: string;
  category: 'HYPERPARAMETER' | 'ARCHITECTURE' | 'DATA' | 'INFRASTRUCTURE';
  priority: 'HIGH' | 'MEDIUM' | 'LOW';
  title: string;
  description: string;
  current_config?: Record<string, any>;
  suggested_config?: Record<string, any>;
  expected_improvement: string;
  confidence: number;
  implementation_complexity: 'EASY' | 'MEDIUM' | 'HARD';
  ai_reasoning: string;
}

// 风险评估
export interface RiskAssessment {
  risk: string;
  probability: 'HIGH' | 'MEDIUM' | 'LOW';
  impact: 'CRITICAL' | 'MAJOR' | 'MINOR';
  mitigation: string;
  monitoring_metrics?: string[];
}

// 实施阶段
export interface ImplementationPhase {
  phase_number: number;
  name: string;
  description: string;
  estimated_time: string;
  tasks: string[];
  success_criteria: string[];
  dependencies?: number[];
}

// 实施计划
export interface ImplementationPlan {
  phases: ImplementationPhase[];
  total_estimated_time: string;
  prerequisites: string[];
  rollback_strategy: string;
}

// AI优化建议
export interface AIOptimizationSuggestion {
  analysis?: PerformanceAnalysis;
  suggestions: OptimizationSuggestion[];
  expected_improvements: Record<string, number>;
  risks: RiskAssessment[];
  implementation_plan?: ImplementationPlan;
}
