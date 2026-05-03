import { apiClient } from './api';

// Loop Configuration Types
export interface LoopConfiguration {
  enable_result_analysis: boolean;
  enable_standards_compare: boolean;
  enable_defaults_compare: boolean;
  enable_ai_optimization: boolean;
  enable_report_generation: boolean;
  report_formats: string[];
}

export interface CreateWorkflowWithLoopRequest {
  template_id: string;
  workflow_name: string;
  parameters: Record<string, any>;
  loop_config?: LoopConfiguration;
}

export interface LoopExecutionStatus {
  workflow_id: string;
  loop_id: string;
  current_stage: string;
  completed_stages: string[];
  total_stages: number;
  progress: number;
  status: 'running' | 'completed' | 'failed' | 'partial';
  started_at: string;
  completed_at?: string;
  error?: string;

  // Stage results
  test_result?: Record<string, any>;
  metrics?: any;
  analysis?: Record<string, any>;
  standards_comparison?: any;
  defaults_comparison?: any;
  ai_optimization?: any;
  reports?: {
    pdf_url?: string;
    html_url?: string;
    json_data?: string;
    created_at: string;
  };
}

export interface AnalysisResult {
  workflow_id: string;
  performance_score: number;
  performance_level: string;
  issues: any[];
  recommendations: any[];
  predictions: Record<string, any>;
}

export interface StandardsComparison {
  workflow_id: string;
  standard_name: string;
  comparisons: any[];
  overall_grade: string;
}

export interface OptimizationSuggestions {
  workflow_id: string;
  suggestions: any[];
  implementation_plan: Record<string, any>;
  estimated_improvement: Record<string, any>;
}

export const loopService = {
  /**
   * Create workflow with loop configuration
   */
  createWorkflowWithLoop: async (
    request: CreateWorkflowWithLoopRequest
  ): Promise<LoopExecutionStatus> => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflows/with-loop`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(request),
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`Failed to create workflow with loop: ${error}`);
    }

    return response.json();
  },

  /**
   * Get loop execution status
   */
  getLoopStatus: async (workflowId: string): Promise<LoopExecutionStatus> => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflows/${workflowId}/loop-status`
    );

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`Failed to get loop status: ${error}`);
    }

    return response.json();
  },

  /**
   * Download report
   */
  downloadReport: async (
    workflowId: string,
    format: 'html' | 'pdf' | 'json' = 'html'
  ): Promise<Blob> => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflows/${workflowId}/report?format=${format}`
    );

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`Failed to download report: ${error}`);
    }

    return response.blob();
  },

  /**
   * Get report URL for viewing
   */
  getReportUrl: (workflowId: string, format: 'html' | 'pdf' | 'json' = 'html'): string => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    return `${WORKFLOW_API_BASE}/api/v1/workflows/${workflowId}/report?format=${format}`;
  },

  /**
   * Regenerate report
   */
  regenerateReport: async (
    workflowId: string,
    formats: string[]
  ): Promise<any> => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflows/${workflowId}/regenerate-report`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ formats }),
      }
    );

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`Failed to regenerate report: ${error}`);
    }

    return response.json();
  },

  /**
   * Get AI analysis results for a workflow
   */
  async getAnalysis(workflowId: string): Promise<AnalysisResult> {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8081';
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflow-loop/${workflowId}/analysis`);

    if (!response.ok) {
      throw new Error('Failed to get analysis');
    }

    return response.json();
  },

  /**
   * Get standards comparison results
   */
  async getComparison(workflowId: string): Promise<StandardsComparison> {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8081';
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflow-loop/${workflowId}/comparison`);

    if (!response.ok) {
      throw new Error('Failed to get comparison');
    }

    return response.json();
  },

  /**
   * Get optimization recommendations
   */
  async getRecommendations(workflowId: string): Promise<OptimizationSuggestions> {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8081';
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflow-loop/${workflowId}/recommendations`);

    if (!response.ok) {
      throw new Error('Failed to get recommendations');
    }

    return response.json();
  },
};
