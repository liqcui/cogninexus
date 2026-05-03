/**
 * Workflow Service V2 - Enhanced API client for v2 endpoints
 *
 * This service provides enhanced functionality using v2 API while
 * maintaining backward compatibility with v1.
 */

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8081';

export interface WorkflowV2 {
  id: string;
  name: string;
  status: string;
  phase: string;
  workflow_type: string;
  source_type: string;
  namespace: string;
  created_at: string;
  updated_at: string;
  argo_workflow_name?: string;
  argo_uid?: string;
  tenant_id?: string;
}

export interface WorkflowStepV2 {
  id: string;
  workflow_id: string;
  step_name: string;
  display_name: string;
  step_order: number;
  step_type: string;
  status: string;
  phase?: string;
  argo_template_name?: string;
  atomic_step_id?: string;
  container_spec?: any;
  parameters?: Record<string, any>;
  inputs?: any;
  outputs?: any;
  resources?: any;
  dependencies?: string[];
}

export interface PaginatedResponse<T> {
  data: T;
  total: number;
  page: number;
  per_page: number;
}

export interface WorkflowListResponse {
  workflows: WorkflowV2[];
  total: number;
  page: number;
  per_page: number;
}

export interface WorkflowDetailResponse {
  workflow: WorkflowV2;
}

export interface WorkflowStepsResponse {
  steps: WorkflowStepV2[];
  total: number;
}

export interface WorkflowDAGResponse {
  nodes: Array<{
    id: string;
    name: string;
    type: string;
    status?: string;
    dependencies?: string[];
  }>;
  edges: Array<{
    from: string;
    to: string;
  }>;
}

class WorkflowServiceV2 {
  private baseURL: string;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
  }

  /**
   * Get authentication token from localStorage
   */
  private getAuthToken(): string | null {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem('access_token');
  }

  /**
   * Make authenticated request to v2 API
   */
  private async makeRequest<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const token = this.getAuthToken();
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...options.headers,
    };

    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(`${this.baseURL}${endpoint}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Request failed' }));
      throw new Error(error.error || `HTTP ${response.status}`);
    }

    return response.json();
  }

  /**
   * List workflows with pagination
   */
  async listWorkflows(params: {
    page?: number;
    per_page?: number;
    search?: string;
    status?: string;
    workflow_type?: string;
  } = {}): Promise<WorkflowListResponse> {
    const queryParams = new URLSearchParams();

    if (params.page) queryParams.append('page', params.page.toString());
    if (params.per_page) queryParams.append('per_page', params.per_page.toString());
    if (params.search) queryParams.append('search', params.search);
    if (params.status) queryParams.append('status', params.status);
    if (params.workflow_type) queryParams.append('workflow_type', params.workflow_type);

    const response = await this.makeRequest<{ data: WorkflowListResponse }>(
      `/api/v2/workflows?${queryParams.toString()}`
    );

    return response.data;
  }

  /**
   * Get workflow by ID
   */
  async getWorkflow(id: string): Promise<WorkflowV2> {
    const response = await this.makeRequest<{ data: WorkflowDetailResponse }>(
      `/api/v2/workflows/${id}`
    );
    return response.data.workflow;
  }

  /**
   * Get workflow steps
   */
  async getWorkflowSteps(id: string): Promise<WorkflowStepV2[]> {
    const response = await this.makeRequest<{ data: WorkflowStepsResponse }>(
      `/api/v2/workflows/${id}/steps`
    );
    return response.data.steps;
  }

  /**
   * Get workflow DAG
   */
  async getWorkflowDAG(id: string): Promise<WorkflowDAGResponse> {
    const response = await this.makeRequest<{ data: WorkflowDAGResponse }>(
      `/api/v2/workflows/${id}/dag`
    );
    return response.data;
  }

  /**
   * Delete workflow
   */
  async deleteWorkflow(id: string): Promise<void> {
    await this.makeRequest(`/api/v2/workflows/${id}`, {
      method: 'DELETE',
    });
  }

  /**
   * Build workflow from template
   */
  async buildFromTemplate(data: {
    template_id: string;
    workflow_name: string;
    namespace?: string;
    parameters?: Record<string, any>;
  }): Promise<WorkflowV2> {
    const response = await this.makeRequest<{ data: { workflow: WorkflowV2 } }>(
      '/api/v2/workflows/build/from-template',
      {
        method: 'POST',
        body: JSON.stringify(data),
      }
    );
    return response.data.workflow;
  }

  /**
   * Build workflow from atomic step
   */
  async buildFromAtomic(data: {
    atomic_step_id: string;
    workflow_name: string;
    namespace?: string;
    parameters?: Record<string, any>;
  }): Promise<WorkflowV2> {
    const response = await this.makeRequest<{ data: { workflow: WorkflowV2 } }>(
      '/api/v2/workflows/build/from-atomic',
      {
        method: 'POST',
        body: JSON.stringify(data),
      }
    );
    return response.data.workflow;
  }

  /**
   * Build workflow from DAG
   */
  async buildFromDAG(data: {
    workflow_name: string;
    namespace?: string;
    steps: Array<{
      name: string;
      atomic_step_id: string;
      dependencies?: string[];
      parameters?: Record<string, any>;
    }>;
  }): Promise<WorkflowV2> {
    const response = await this.makeRequest<{ data: { workflow: WorkflowV2 } }>(
      '/api/v2/workflows/build/from-dag',
      {
        method: 'POST',
        body: JSON.stringify(data),
      }
    );
    return response.data.workflow;
  }

  /**
   * Check if v2 API is available
   */
  async isV2Available(): Promise<boolean> {
    try {
      await fetch(`${this.baseURL}/api/v2/public/templates`);
      return true;
    } catch {
      return false;
    }
  }
}

// Export singleton instance
export const workflowServiceV2 = new WorkflowServiceV2();

// Export class for testing
export default WorkflowServiceV2;
