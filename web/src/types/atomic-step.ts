/**
 * Atomic Step Type Definitions
 * 原子步骤类型定义
 */

// 原子步骤分类
export type AtomicStepCategory =
  | 'data'         // 数据处理
  | 'training'     // 训练相关
  | 'evaluation'   // 评估相关
  | 'benchmark'    // 基准测试
  | 'analysis'     // 分析相关
  | 'stability';   // 稳定性测试

// 环境变量
export interface EnvVar {
  name: string;
  value: string;
}

// 卷挂载
export interface VolumeMount {
  name: string;
  mount_path: string;
  sub_path?: string;
  read_only?: boolean;
}

// 容器模板
export interface ContainerTemplate {
  image: string;
  command?: string[];
  args?: string[];
  env?: EnvVar[];
  working_dir?: string;
  volume_mounts?: VolumeMount[];
  image_pull_policy?: 'Always' | 'IfNotPresent' | 'Never';
}

// 参数输入
export interface ParameterInput {
  name: string;
  display_name: string;
  description: string;
  required: boolean;
  default_value?: any;
  type: string; // string, number, boolean
}

// 制品输入
export interface ArtifactInput {
  name: string;
  display_name: string;
  description: string;
  path: string;
  required: boolean;
  optional: boolean;
}

// 步骤输入
export interface StepInputs {
  parameters?: ParameterInput[];
  artifacts?: ArtifactInput[];
}

// 参数输出
export interface ParameterOutput {
  name: string;
  display_name: string;
  description: string;
  value_from: {
    path?: string;
    expression?: string;
    default?: string;
  };
}

// S3制品配置
export interface S3Artifact {
  key: string;
  bucket?: string;
  endpoint?: string;
}

// 归档策略
export interface ArchiveStrategy {
  none?: boolean;
  tar?: {
    compression_level?: number;
  };
  zip?: boolean;
}

// 制品输出
export interface ArtifactOutput {
  name: string;
  display_name: string;
  description: string;
  path: string;
  archive?: ArchiveStrategy;
  s3?: S3Artifact;
}

// 步骤输出
export interface StepOutputs {
  parameters?: ParameterOutput[];
  artifacts?: ArtifactOutput[];
}

// 资源规格
export interface ResourceSpec {
  cpu?: string;    // "1", "2000m"
  memory?: string; // "1Gi", "512Mi"
  gpu?: string;    // "1", "2"
  storage?: string; // "10Gi"
}

// 资源需求
export interface ResourceRequirements {
  requests?: ResourceSpec;
  limits?: ResourceSpec;
}

// 参数定义
export interface ParameterDefinition {
  name: string;
  default_value?: string;
  description: string;
}

// 可视化节点信息
export interface VisualNodeInfo {
  icon?: string;  // 图标 emoji
  color?: string; // 颜色 (十六进制)
}

// 原子步骤定义
export interface AtomicStep {
  // 基础信息
  id: string;
  name: string;
  display_name: string;
  category: AtomicStepCategory;
  description: string;
  version?: string;
  author?: string;
  tags?: string[];

  // Argo Workflow容器定义
  container: ContainerTemplate;

  // 输入输出定义
  inputs: StepInputs;
  outputs: StepOutputs;

  // 资源需求
  resources: ResourceRequirements;

  // 可配置参数
  parameters?: ParameterDefinition[];

  // 可视化信息
  visual_node?: VisualNodeInfo;

  // 元数据
  gpu_required?: boolean;
  privileged_required?: boolean;
  estimated_duration_minutes?: number;
  created_at?: string;
  updated_at?: string;
}

// 原子步骤列表响应
export interface AtomicStepsListResponse {
  steps: AtomicStep[];
  total: number;
  category_counts?: Record<AtomicStepCategory, number>;
}

// 原子步骤分类信息
export interface AtomicStepCategoryInfo {
  id: AtomicStepCategory;
  name: string;
  display_name: string;
  description: string;
  icon: string;
  color: string;
  count: number;
}

// 原子步骤统计
export interface AtomicStepStatistics {
  total_steps: number;
  by_category: Record<AtomicStepCategory, number>;
  gpu_required_count: number;
  average_duration_minutes: number;
}
