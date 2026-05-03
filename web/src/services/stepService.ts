import axios from 'axios';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export interface ParameterDefinition {
  name: string;
  type: string;
  description: string;
  default?: any;
  required: boolean;
}

export interface OutputDefinition {
  name: string;
  type: string;
  description: string;
  path?: string;
}

export interface ResourceRequirements {
  cpu?: string;
  memory?: string;
  gpu?: number;
}

export interface StepDefinition {
  id: string;
  name: string;
  type: string;
  icon: string;
  category: string;
  image: string;
  command: string[];
  args: string[];
  parameters: ParameterDefinition[];
  outputs: OutputDefinition[];
  env?: Record<string, string>;
  resources?: ResourceRequirements;
  is_custom: boolean;
  tenant_id?: string;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateStepRequest {
  name: string;
  type: string;
  icon?: string;
  category: string;
  image: string;
  command: string[];
  args?: string[];
  parameters?: ParameterDefinition[];
  outputs?: OutputDefinition[];
  env?: Record<string, string>;
  resources?: ResourceRequirements;
}

export interface ListStepsResponse {
  steps: StepDefinition[];
  total: number;
}

class StepService {
  private baseUrl = `${API_BASE_URL}/api/v1/workflow/steps`;

  async createStep(step: CreateStepRequest): Promise<StepDefinition> {
    const response = await axios.post<StepDefinition>(this.baseUrl, step);
    return response.data;
  }

  async listSteps(category?: string): Promise<StepDefinition[]> {
    const params = category ? { category } : {};
    const response = await axios.get<ListStepsResponse>(this.baseUrl, { params });
    return response.data.steps || [];
  }

  async getStep(id: string): Promise<StepDefinition> {
    const response = await axios.get<StepDefinition>(`${this.baseUrl}/${id}`);
    return response.data;
  }

  async updateStep(id: string, updates: Partial<CreateStepRequest>): Promise<StepDefinition> {
    const response = await axios.put<StepDefinition>(`${this.baseUrl}/${id}`, updates);
    return response.data;
  }

  async deleteStep(id: string): Promise<void> {
    await axios.delete(`${this.baseUrl}/${id}`);
  }
}

export const stepService = new StepService();
