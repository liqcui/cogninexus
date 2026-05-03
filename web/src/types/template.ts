/**
 * Template Type Definitions
 * 模板相关类型定义
 */

// 模板分类
export interface TemplateCategory {
  id: string;
  name: string;
  display_name: string;
  description: string;
  icon: string;
  color: string;
  order: number;
  count: number;
  tags: string[];
}

// 参数选项
export interface ParameterOption {
  label: string;
  value: any;
  description?: string;
  icon?: string;
  recommended?: boolean;
}

// 参数验证规则
export interface ParameterValidation {
  required: boolean;
  min?: number;
  max?: number;
  min_length?: number;
  max_length?: number;
  pattern?: string;
  custom_rules?: string[];
  error_message?: string;
}

// 条件显示
export interface ConditionalDisplay {
  depends_on: string;
  condition: 'equals' | 'not_equals' | 'contains' | 'greater_than' | 'less_than';
  value: any;
}

// 参数定义
export interface ParameterDefinition {
  name: string;
  display_name: string;
  type: 'text' | 'number' | 'boolean' | 'select' | 'multiselect' | 'slider' | 'textarea' | 'checkbox';
  required: boolean;
  default_value?: any;
  options?: ParameterOption[];
  validation?: ParameterValidation;
  description: string;
  placeholder?: string;
  help_text?: string;
  group?: string;
  order: number;
  conditional?: ConditionalDisplay;
}

// 输出定义
export interface OutputDefinition {
  name: string;
  display_name: string;
  type: 'parameter' | 'artifact' | 'metric';
  data_type: string;
  description: string;
  format?: string;
}

// 测试用例定义
export interface TestCaseDefinition {
  id: string;
  name: string;
  display_name: string;
  description: string;
  category: string;
  tags: string[];
  independent: boolean; // 是否可独立执行
  parameters: Record<string, any>;
  expected_outputs: string[];
  estimated_duration: string;
  icon?: string;
}

// 模板要求
export interface TemplateRequirements {
  min_cpu?: string;
  min_memory?: string;
  min_storage?: string;
  gpu_required: boolean;
  min_gpu_count?: number;
  gpu_memory?: string;
  privileged_mode: boolean;
  network_required: boolean;
  kubernetes_version?: string;
}

// 模板兼容性
export interface TemplateCompatibility {
  platform_versions: string[];
  gpu_models?: string[];
  os_support: string[];
  dependencies: Record<string, string>;
}

// 成本估算
export interface CostEstimate {
  compute_cost: number;
  storage_cost: number;
  network_cost: number;
  total_cost: number;
  currency: string;
  billing_unit: string;
}

// 资源估算
export interface ResourceEstimate {
  estimated_duration: string;
  cpu_usage: string;
  memory_usage: string;
  gpu_usage?: string;
  storage_usage: string;
  network_usage?: string;
  estimated_cost?: CostEstimate;
}

// 按钮配置
export interface ButtonConfig {
  text: string;
  icon?: string;
  color?: string;
  variant?: string;
}

// 审核部分
export interface ReviewSection {
  title: string;
  parameters: string[];
  collapsed: boolean;
}

// 审核步骤配置
export interface ReviewStepConfig {
  title: string;
  description: string;
  sections: ReviewSection[];
}

// 向导步骤
export interface WizardStep {
  id: string;
  title: string;
  description: string;
  icon?: string;
  order: number;
  optional: boolean;
  parameters: string[]; // 参数名称列表
  validation: boolean;
  help_text?: string;
}

// 向导配置
export interface WizardConfiguration {
  steps: WizardStep[];
  review_step?: ReviewStepConfig;
  submit_button?: ButtonConfig;
  cancel_button?: ButtonConfig;
  save_draft_button?: ButtonConfig;
}

// 模板卡片 (UI展示用)
export interface TemplateCard {
  // 基础信息
  id: string;
  name: string;
  display_name: string;
  category: string;
  type: string;
  version: string;

  // 描述信息
  description: string;
  long_description?: string;
  features?: string[];
  use_cases?: string[];

  // 视觉信息
  icon: string;
  color: string;
  screenshots?: string[];
  tags: string[];

  // 元数据
  author: string;
  created_at: string;
  updated_at: string;
  downloads: number;
  rating: number;
  rating_count: number;
  featured: boolean;
  verified: boolean;

  // 技术要求
  requirements?: TemplateRequirements;
  compatibility?: TemplateCompatibility;

  // 配置信息
  parameters: ParameterDefinition[];
  outputs?: OutputDefinition[];
  test_cases?: TestCaseDefinition[];

  // 资源估算
  resource_estimate?: ResourceEstimate;

  // 向导配置
  wizard_config?: WizardConfiguration;
}

// 目录统计
export interface CatalogStatistics {
  total_templates: number;
  total_categories: number;
  total_downloads: number;
  featured_count: number;
  verified_count: number;
  category_breakdown: Record<string, number>;
  popular_templates: string[];
  recent_updates: string[];
}

// 模板目录
export interface TemplateCatalog {
  categories: TemplateCategory[];
  templates: TemplateCard[];
  statistics?: CatalogStatistics;
}
