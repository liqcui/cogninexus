/**
 * Test Loop Service
 * 测试闭环API服务
 */

import { api } from './api';
import type {
  CompleteLoopResult,
  ExecuteTestLoopRequest,
  ExecuteIndependentTestRequest,
  TestExecutionResult,
  LoopStatus,
  CompareWithStandardsRequest,
} from '../types/testloop';
import type { StandardsComparison, IndustryStandard } from '../types/metrics';

/**
 * 执行完整测试闭环
 */
export const executeTestLoop = async (
  request: ExecuteTestLoopRequest
): Promise<CompleteLoopResult> => {
  return api.post<CompleteLoopResult>('/test-loop/execute', request);
};

/**
 * 获取闭环执行状态
 */
export const getLoopStatus = async (loopId: string): Promise<LoopStatus> => {
  return api.get<LoopStatus>(`/test-loop/${loopId}/status`);
};

/**
 * 导出闭环报告
 */
export const exportLoopReport = async (loopId: string): Promise<any> => {
  return api.get<any>(`/test-loop/${loopId}/report`);
};

/**
 * 独立执行测试用例
 */
export const executeIndependentTest = async (
  request: ExecuteIndependentTestRequest
): Promise<TestExecutionResult> => {
  return api.post<TestExecutionResult>('/test-cases/execute', request);
};

/**
 * 与行业标准对比
 */
export const compareWithStandards = async (
  request: CompareWithStandardsRequest
): Promise<StandardsComparison> => {
  return api.post<StandardsComparison>('/analysis/compare-standards', request);
};

/**
 * 获取行业标准列表
 */
export const getIndustryStandards = async (): Promise<Record<string, IndustryStandard>> => {
  return api.get<Record<string, IndustryStandard>>('/analysis/standards');
};

export default {
  executeTestLoop,
  getLoopStatus,
  exportLoopReport,
  executeIndependentTest,
  compareWithStandards,
  getIndustryStandards,
};
