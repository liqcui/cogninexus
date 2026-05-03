/**
 * Atomic Step Service
 * 原子步骤服务
 */

import axios from 'axios';
import type {
  AtomicStep,
  AtomicStepsListResponse,
  AtomicStepCategory,
  AtomicStepStatistics,
} from '@/types/atomic-step';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

class AtomicStepService {
  /**
   * 获取所有原子步骤
   */
  async listSteps(category?: AtomicStepCategory): Promise<AtomicStep[]> {
    try {
      const params = category ? { category } : {};
      const response = await axios.get<AtomicStep[]>(
        `${API_BASE_URL}/api/v1/workflow/atomic-steps`,
        { params }
      );
      return response.data;
    } catch (error) {
      console.error('Failed to fetch atomic steps:', error);
      throw error;
    }
  }

  /**
   * 获取单个原子步骤详情
   */
  async getStep(stepId: string): Promise<AtomicStep> {
    try {
      const response = await axios.get<AtomicStep>(
        `${API_BASE_URL}/api/v1/workflow/atomic-steps/${stepId}`
      );
      return response.data;
    } catch (error) {
      console.error(`Failed to fetch atomic step ${stepId}:`, error);
      throw error;
    }
  }

  /**
   * 获取原子步骤统计信息
   */
  async getStatistics(): Promise<AtomicStepStatistics> {
    try {
      const steps = await this.listSteps();

      const by_category: Record<string, number> = {};
      let gpu_required_count = 0;
      let total_duration = 0;
      let duration_count = 0;

      steps.forEach((step) => {
        // 按分类统计
        if (!by_category[step.category]) {
          by_category[step.category] = 0;
        }
        by_category[step.category]++;

        // GPU需求统计
        if (step.gpu_required) {
          gpu_required_count++;
        }

        // 时长统计
        if (step.estimated_duration_minutes) {
          total_duration += step.estimated_duration_minutes;
          duration_count++;
        }
      });

      return {
        total_steps: steps.length,
        by_category: by_category as Record<AtomicStepCategory, number>,
        gpu_required_count,
        average_duration_minutes: duration_count > 0 ? total_duration / duration_count : 0,
      };
    } catch (error) {
      console.error('Failed to fetch statistics:', error);
      throw error;
    }
  }

  /**
   * 搜索原子步骤
   */
  async searchSteps(query: string): Promise<AtomicStep[]> {
    try {
      const allSteps = await this.listSteps();
      const lowerQuery = query.toLowerCase();

      return allSteps.filter(
        (step) =>
          step.name.toLowerCase().includes(lowerQuery) ||
          step.display_name.toLowerCase().includes(lowerQuery) ||
          step.description.toLowerCase().includes(lowerQuery) ||
          step.tags?.some((tag) => tag.toLowerCase().includes(lowerQuery))
      );
    } catch (error) {
      console.error('Failed to search atomic steps:', error);
      throw error;
    }
  }

  /**
   * 按分类获取步骤数量
   */
  async getCategoryCounts(): Promise<Record<AtomicStepCategory, number>> {
    try {
      const steps = await this.listSteps();
      const counts: Record<string, number> = {};

      steps.forEach((step) => {
        if (!counts[step.category]) {
          counts[step.category] = 0;
        }
        counts[step.category]++;
      });

      return counts as Record<AtomicStepCategory, number>;
    } catch (error) {
      console.error('Failed to get category counts:', error);
      throw error;
    }
  }

  /**
   * 生成Argo Workflow YAML (单个步骤)
   */
  generateWorkflowYAML(step: AtomicStep, parameters?: Record<string, any>): string {
    const yaml = `apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: ${step.name}-
spec:
  entrypoint: main
  templates:
  - name: main
    container:
      image: ${step.container.image}${step.container.command ? `
      command: ${JSON.stringify(step.container.command)}` : ''}${step.container.args ? `
      args: ${JSON.stringify(step.container.args)}` : ''}${step.container.env && step.container.env.length > 0 ? `
      env:${step.container.env.map(env => `
      - name: ${env.name}
        value: "${env.value}"`).join('')}` : ''}${step.resources.requests || step.resources.limits ? `
    resources:${step.resources.requests ? `
      requests:${step.resources.requests.cpu ? `
        cpu: "${step.resources.requests.cpu}"` : ''}${step.resources.requests.memory ? `
        memory: "${step.resources.requests.memory}"` : ''}${step.resources.requests.gpu ? `
        nvidia.com/gpu: "${step.resources.requests.gpu}"` : ''}` : ''}${step.resources.limits ? `
      limits:${step.resources.limits.cpu ? `
        cpu: "${step.resources.limits.cpu}"` : ''}${step.resources.limits.memory ? `
        memory: "${step.resources.limits.memory}"` : ''}${step.resources.limits.gpu ? `
        nvidia.com/gpu: "${step.resources.limits.gpu}"` : ''}` : ''}` : ''}
`;
    return yaml;
  }
}

export const atomicStepService = new AtomicStepService();
