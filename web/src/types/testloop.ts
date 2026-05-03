/**
 * Test Loop Type Definitions
 * 测试闭环相关类型定义
 */

import { CoreMetrics, StandardsComparison, AIOptimizationSuggestion } from './metrics';

// 阶段结果
export interface StageResult {
  stage: string;
  status: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
  duration?: string;
  output?: any;
  error?: string;
}

// 测试执行结果
export interface TestExecutionResult {
  workflow_name: string;
  status: 'Pending' | 'Running' | 'Succeeded' | 'Failed' | 'Error';
  duration: string;
  output_artifacts: Record<string, string>;
  output_parameters?: Record<string, string>;
}

// 完整闭环结果
export interface CompleteLoopResult {
  template_id: string;
  test_case_id: string;
  status: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
  start_time: string;
  end_time: string;
  total_duration: string;
  stages: StageResult[];
  test_results?: TestExecutionResult;
  core_metrics?: CoreMetrics;
  analysis?: Record<string, any>;
  standards_comparison?: StandardsComparison;
  ai_suggestions?: AIOptimizationSuggestion;
  report?: Record<string, any>;
}

// 执行测试闭环请求
export interface ExecuteTestLoopRequest {
  template_id: string;
  test_case_id: string;
  parameters: Record<string, any>;
}

// 独立执行测试用例请求
export interface ExecuteIndependentTestRequest {
  template_id: string;
  test_case_id: string;
  parameters: Record<string, any>;
}

// 标准对比请求
export interface CompareWithStandardsRequest {
  test_metrics: Record<string, number>;
  category?: string;
}

// 闭环执行状态
export interface LoopStatus {
  loop_id: string;
  status: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
  current_stage?: string;
  progress: number; // 0-100
  message?: string;
}
