import { apiClient } from './apiClient';

const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

export interface WizardStep {
  id: string;
  title: string;
  description: string;
  icon?: string;
  order: number;
  optional: boolean;
  parameters: string[];
  validation: boolean;
  help_text?: string;
}

export interface ParameterDefinition {
  name: string;
  display_name: string;
  type: string;
  required: boolean;
  default_value?: any;
  options?: ParameterOption[];
  validation?: ParameterValidation;
  description: string;
  placeholder?: string;
  help_text?: string;
  group?: string;
  order: number;
}

export interface ParameterOption {
  label: string;
  value: any;
  description?: string;
  icon?: string;
  recommended?: boolean;
}

export interface ParameterValidation {
  required: boolean;
  min?: number;
  max?: number;
  min_length?: number;
  max_length?: number;
  pattern?: string;
  error_message?: string;
}

export interface WizardConfiguration {
  steps: WizardStep[];
  review_step?: ReviewStepConfig;
  submit_button?: ButtonConfig;
  cancel_button?: ButtonConfig;
  save_draft_button?: ButtonConfig;
}

export interface ReviewStepConfig {
  title: string;
  description: string;
  sections: ReviewSection[];
}

export interface ReviewSection {
  title: string;
  parameters: string[];
  collapsed: boolean;
}

export interface ButtonConfig {
  text: string;
  icon?: string;
  color?: string;
  variant?: string;
}

export interface TemplateRequirements {
  min_cpu?: string;
  min_memory?: string;
  min_storage?: string;
  gpu_required: boolean;
  min_gpu_count?: number;
  gpu_memory?: string;
  privileged_mode: boolean;
  network_required: boolean;
}

export interface ResourceEstimate {
  estimated_duration: string;
  cpu_usage?: string;
  memory_usage?: string;
  gpu_usage?: string;
  storage_usage?: string;
}

export interface WizardConfig {
  template_id: string;
  template_name: string;
  wizard_config: WizardConfiguration;
  parameters: ParameterDefinition[];
  requirements?: TemplateRequirements;
  resource_estimate?: ResourceEstimate;
}

export interface ValidationResult {
  valid: boolean;
  errors?: Record<string, string>;
}

export interface WizardSubmission {
  template_id: string;
  workflow_name: string;
  parameters: Record<string, any>;
}

export interface WizardSubmissionResult {
  message: string;
  template_id: string;
  workflow_name: string;
  spec: string;
  parameters: Record<string, any>;
}

class WizardService {
  /**
   * Get wizard configuration for a template
   */
  async getWizardConfig(templateId: string): Promise<WizardConfig> {
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflow/wizard/${templateId}/config`
    );

    if (!response.ok) {
      throw new Error(`Failed to fetch wizard config: ${response.statusText}`);
    }

    return response.json();
  }

  /**
   * Validate wizard step parameters
   */
  async validateStep(
    templateId: string,
    stepId: string,
    parameters: Record<string, any>
  ): Promise<ValidationResult> {
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflow/wizard/${templateId}/steps/${stepId}/validate`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(parameters),
      }
    );

    if (!response.ok) {
      throw new Error(`Failed to validate step: ${response.statusText}`);
    }

    return response.json();
  }

  /**
   * Submit wizard to create workflow
   */
  async submitWizard(submission: WizardSubmission): Promise<WizardSubmissionResult> {
    const response = await fetch(
      `${WORKFLOW_API_BASE}/api/v1/workflow/wizard/submit`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(submission),
      }
    );

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`Failed to submit wizard: ${error}`);
    }

    return response.json();
  }

  /**
   * Create workflow from wizard result
   */
  async createWorkflow(workflowName: string, spec: string, description?: string): Promise<any> {
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflows`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        name: workflowName,
        spec: JSON.parse(spec),
        description: description || `Created via wizard`,
      }),
    });

    if (!response.ok) {
      throw new Error(`Failed to create workflow: ${response.statusText}`);
    }

    return response.json();
  }
}

export const wizardService = new WizardService();
