/**
 * AI Feature Type Definitions
 * AI功能类型定义
 */

// LLM Provider Types
export type LLMProvider = 'openai' | 'anthropic' | 'deepseek' | 'local';

// Message Types
export interface Message {
  role: 'system' | 'user' | 'assistant';
  content: string;
}

// AI Parameter Definition
export interface AIParameterDef {
  name: string;
  display_name: string;
  type: string;
  default_value?: any;
  description: string;
  required: boolean;
  min?: number;
  max?: number;
  options?: string[];
}

// AI Workflow Step
export interface AIWorkflowStep {
  name: string;
  type: string;
  image?: string;
  command?: string[];
  args?: string[];
  dependencies?: string[];
  resources?: Record<string, string>;
}

// AI Test Case
export interface AITestCase {
  id: string;
  name: string;
  description: string;
  parameters: Record<string, any>;
  expected: string;
}

// Generate Template Response
export interface GenerateTemplateResponse {
  template_name: string;
  category: string;
  description: string;
  parameters: AIParameterDef[];
  workflow_steps: AIWorkflowStep[];
  test_cases: AITestCase[];
  reasoning: string;
  suggestions: string[];
  yaml_template: string;
}

// Generate Template Request
export interface GenerateTemplateRequest {
  user_input: string;
}

// Interactive Session Response
export interface InteractiveSessionResponse {
  session_id: string;
  response: string;
}

// Interactive Session Request
export interface StartInteractiveSessionRequest {
  initial_input: string;
}

export interface ContinueInteractiveSessionRequest {
  session_id: string;
  user_input: string;
}

export interface ContinueInteractiveSessionResponse {
  response: string;
  template?: GenerateTemplateResponse;
  completed: boolean;
}

// AI Analysis Types
export interface Bottleneck {
  component: string;
  severity: 'HIGH' | 'MEDIUM' | 'LOW';
  description: string;
  impact: string;
}

export interface Anomaly {
  metric: string;
  value: number;
  expected_range: string;
  description: string;
}

export interface ResourceUtilization {
  cpu: {
    average: number;
    peak: number;
    efficiency: string;
  };
  gpu: {
    average: number;
    peak: number;
    efficiency: string;
  };
  memory: {
    average: number;
    peak: number;
    efficiency: string;
  };
}

export interface PerformanceAnalysis {
  bottlenecks: Bottleneck[];
  efficiency_score: number;
  anomalies: Anomaly[];
  resource_utilization: ResourceUtilization;
}

// Optimization Suggestion
export interface OptimizationSuggestion {
  category: 'HYPERPARAMETER' | 'ARCHITECTURE' | 'DATA' | 'INFRASTRUCTURE';
  priority: 'HIGH' | 'MEDIUM' | 'LOW';
  title: string;
  description: string;
  current_config: Record<string, any>;
  suggested_config: Record<string, any>;
  expected_improvement: number;
  confidence: number;
  implementation_complexity: 'EASY' | 'MEDIUM' | 'HARD';
  reasoning: string;
}

// Expected Improvements
export interface ExpectedImprovements {
  throughput?: number;
  latency?: number;
  gpu_utilization?: number;
  cost_reduction?: number;
  accuracy?: number;
}

// Risk Assessment
export interface Risk {
  description: string;
  probability: 'HIGH' | 'MEDIUM' | 'LOW';
  impact: 'HIGH' | 'MEDIUM' | 'LOW';
  mitigation: string;
}

// Implementation Phase
export interface ImplementationPhase {
  phase_name: string;
  estimated_time: string;
  tasks: string[];
  success_criteria: string[];
  prerequisites: string[];
}

// Implementation Plan
export interface ImplementationPlan {
  phases: ImplementationPhase[];
  total_estimated_time: string;
  rollback_strategy: string;
}

// AI Optimization Suggestion (Complete)
export interface AIOptimizationSuggestion {
  analysis: PerformanceAnalysis;
  suggestions: OptimizationSuggestion[];
  expected_improvements: ExpectedImprovements;
  risks: Risk[];
  implementation_plan: ImplementationPlan;
}

// Analyze Test Results Request
export interface AnalyzeTestResultsRequest {
  core_metrics: any; // CoreMetrics from metrics types
  standards_comparison?: any; // StandardsComparison from metrics types
}

// Optimize Parameters Request
export interface OptimizeParametersRequest {
  current_config: Record<string, any>;
  performance_metrics?: any;
  goal: string;
}

// Optimize Parameters Response
export interface OptimizeParametersResponse {
  optimized_config: Record<string, any>;
  reasoning: string;
  expected_impact: string;
}

// Ask AI Request
export interface AskAIRequest {
  question: string;
  core_metrics?: any;
}

// Ask AI Response
export interface AskAIResponse {
  answer: string;
}

// Chat Request
export interface ChatRequest {
  messages: Message[];
  stream?: boolean;
}

// Chat Response
export interface ChatResponse {
  response: string;
}

// Conversation Context
export interface ConversationContext {
  session_id: string;
  user_intent: string;
  current_step: string;
  messages: Message[];
  collected_data: Record<string, any>;
  created_at: string;
  updated_at: string;
}

// Intent Analysis
export interface IntentAnalysis {
  template_type: string;
  action: string;
  constraints: Record<string, any>;
  confidence: number;
}
