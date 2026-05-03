// Core types for CogniNexus frontend

export interface User {
  id: string;
  tenant_id: string;
  username: string;
  email: string;
  full_name: string;
  phone_number?: string;
  status: 'active' | 'inactive' | 'locked';
  roles: string[];
  last_login_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Tenant {
  id: string;
  name: string;
  display_name: string;
  description?: string;
  contact_email: string;
  contact_phone?: string;
  status: 'active' | 'suspended' | 'deleted';
  gpu_quota: number;
  storage_quota_gb: number;
  user_limit: number;
  created_at: string;
  updated_at: string;
}

export interface GPUNode {
  id: string;
  name: string;
  gpu_count: number;
  gpu_model: string;
  driver_version: string;
  cuda_version: string;
  total_memory_gb: number;
  status: 'ready' | 'not_ready' | 'unknown';
  labels: Record<string, string>;
  created_at: string;
}

export interface GPU {
  id: string;
  node_id: string;
  gpu_index: number;
  uuid: string;
  model: string;
  memory_gb: number;
  status: 'available' | 'allocated' | 'error';
  allocated_to_pod?: string;
  mig_enabled: boolean;
}

export interface Job {
  id: string;
  tenant_id: string;
  user_id: string;
  name: string;
  type: 'training' | 'inference' | 'notebook' | 'batch';
  image: string;
  command?: string[];
  gpu_count: number;
  priority: number;
  status: 'pending' | 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled';
  pod_name?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Workflow {
  id: string;
  tenant_id: string;
  user_id: string;
  name: string;
  argo_workflow_name: string;
  argo_namespace: string;
  status: 'pending' | 'running' | 'succeeded' | 'failed' | 'error';
  spec: any;
  created_at: string;
  updated_at: string;
}

export interface Alert {
  id: string;
  tenant_id: string;
  rule_id: string;
  rule_name: string;
  severity: 'critical' | 'warning' | 'info';
  status: 'firing' | 'resolved' | 'acknowledged';
  message: string;
  labels: Record<string, string>;
  annotations: Record<string, string>;
  starts_at: string;
  ends_at?: string;
  resolved_at?: string;
  acknowledged_at?: string;
}

export interface Bill {
  id: string;
  tenant_id: string;
  billing_month: string;
  total_cost: number;
  gpu_cost: number;
  storage_cost: number;
  network_cost: number;
  status: 'pending' | 'due' | 'paid' | 'overdue' | 'canceled';
  due_date: string;
  paid_at?: string;
  created_at: string;
}

export interface Image {
  id: string;
  tenant_id: string;
  registry_id: string;
  name: string;
  tag: string;
  digest: string;
  size_bytes: number;
  pushed_at: string;
  scan_status?: 'pending' | 'scanning' | 'completed' | 'failed';
  vulnerabilities_count?: number;
  created_at: string;
}

export interface AuditLog {
  id: string;
  tenant_id: string;
  user_id: string;
  username: string;
  action: string;
  resource_type: string;
  resource_id?: string;
  status: 'success' | 'failure';
  ip_address: string;
  method: string;
  path: string;
  status_code: number;
  duration: number;
  created_at: string;
}

export interface Statistics {
  total_gpus?: number;
  available_gpus?: number;
  allocated_gpus?: number;
  total_jobs?: number;
  running_jobs?: number;
  total_users?: number;
  active_users?: number;
  total_cost?: number;
  gpu_utilization?: number;
  storage_utilization?: number;
}

// API Response types
export interface ApiResponse<T> {
  data?: T;
  error?: string;
  message?: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  limit: number;
  offset: number;
}

// Form types
export interface LoginForm {
  username: string;
  password: string;
}

export interface RegisterForm {
  username: string;
  email: string;
  password: string;
  full_name: string;
  tenant_name?: string;
}

export interface CreateJobForm {
  name: string;
  type: 'training' | 'inference' | 'notebook' | 'batch';
  image: string;
  command?: string;
  gpu_count: number;
  priority?: number;
  env_vars?: Record<string, string>;
}

export interface CreateWorkflowForm {
  name: string;
  template_id?: string;
  parameters?: Record<string, any>;
}
