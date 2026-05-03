import axios from 'axios';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export interface DAGNode {
  id: string;
  step_def_id: string;
  name: string;
  display_name: string;
  parameters: Record<string, any>;
  dependencies: string[];
}

export interface DAGEdge {
  source: string;
  target: string;
}

export interface CreateWorkflowFromDAGRequest {
  name: string;
  nodes: DAGNode[];
  edges: DAGEdge[];
  parameters?: Record<string, any>;
}

export interface Workflow {
  id: string;
  name: string;
  status: string;
  argo_workflow_name?: string;
  created_at: string;
  updated_at: string;
  dag?: {
    nodes: DAGNode[];
    edges: DAGEdge[];
  };
}

export interface WorkflowTemplate {
  id: string;
  name: string;
  description?: string;
  category?: string;
  dag: {
    nodes: DAGNode[];
    edges: DAGEdge[];
  };
  created_at?: string;
}

export interface WorkflowNode {
  id: string;
  name: string;
  display_name: string;
  type: string;
  phase: string;
  message?: string;
  started_at?: string;
  finished_at?: string;
}

export interface WorkflowDAG {
  nodes: WorkflowNode[];
  edges: Array<{ source: string; target: string }>;
}

class WorkflowService {
  private baseUrl = `${API_BASE_URL}/api/v1/workflows`;

  async createFromDAG(request: CreateWorkflowFromDAGRequest): Promise<Workflow> {
    const response = await axios.post<{ workflow: Workflow }>(`${this.baseUrl}/from-dag`, request);
    return response.data.workflow;
  }

  async getWorkflow(id: string): Promise<Workflow> {
    const response = await axios.get<Workflow>(`${this.baseUrl}/${id}`);
    return response.data;
  }

  async getWorkflowDAG(id: string): Promise<WorkflowDAG> {
    const response = await axios.get<{ dag: WorkflowDAG }>(`${this.baseUrl}/${id}/dag`);
    return response.data.dag;
  }

  async listWorkflows(params?: {
    status?: string;
    limit?: number;
    offset?: number;
  }): Promise<Workflow[]> {
    const response = await axios.get<{ workflows: Workflow[] }>(this.baseUrl, { params });
    return response.data.workflows || [];
  }

  async deleteWorkflow(id: string): Promise<void> {
    await axios.delete(`${this.baseUrl}/${id}`);
  }

  async stopWorkflow(id: string): Promise<void> {
    await axios.post(`${this.baseUrl}/${id}/stop`);
  }

  async retryWorkflow(id: string): Promise<void> {
    await axios.post(`${this.baseUrl}/${id}/retry`);
  }

  async listTemplates(): Promise<WorkflowTemplate[]> {
    const response = await axios.get<{ templates: WorkflowTemplate[] }>(`${API_BASE_URL}/api/v1/workflow/templates`);
    return response.data.templates || [];
  }

  async getTemplate(id: string): Promise<WorkflowTemplate> {
    const response = await axios.get<WorkflowTemplate>(`${API_BASE_URL}/api/v1/workflow/templates/${id}`);
    return response.data;
  }
}

export const workflowService = new WorkflowService();
