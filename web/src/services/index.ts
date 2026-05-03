import { apiClient } from './api';
import type {
  User,
  Tenant,
  GPUNode,
  GPU,
  Job,
  Workflow,
  Alert,
  Bill,
  Image,
  AuditLog,
  Statistics,
  PaginatedResponse,
  CreateJobForm,
  CreateWorkflowForm,
} from '@/types';

// GPU Service
export const gpuService = {
  getNodes: (params?: any) => apiClient.get<PaginatedResponse<GPUNode>>('/api/v1/gpu/nodes', { params }),
  getNode: (id: string) => apiClient.get<{ node: GPUNode }>(`/api/v1/gpu/nodes/${id}`),
  getDevices: (params?: any) => apiClient.get<PaginatedResponse<GPU>>('/api/v1/gpu/devices', { params }),
  getUtilization: (params?: any) => apiClient.get('/api/v1/gpu/utilization', { params }),
  syncNodes: () => apiClient.post('/api/v1/gpu/sync'),
};

// Job Service
export const jobService = {
  create: (data: CreateJobForm) => apiClient.post<{ job: Job }>('/api/v1/jobs', data),
  list: (params?: any) => apiClient.get<PaginatedResponse<Job>>('/api/v1/jobs', { params }),
  get: (id: string) => apiClient.get<{ job: Job }>(`/api/v1/jobs/${id}`),
  cancel: (id: string) => apiClient.post(`/api/v1/jobs/${id}/cancel`),
  delete: (id: string) => apiClient.delete(`/api/v1/jobs/${id}`),
  getLogs: (id: string, params?: any) => apiClient.get(`/api/v1/jobs/${id}/logs`, { params }),
  getStatistics: () => apiClient.get<Statistics>('/api/v1/jobs/statistics'),
};

// Workflow Service
export const workflowService = {
  create: (data: CreateWorkflowForm) => apiClient.post<{ workflow: Workflow }>('/api/v1/workflows', data),
  list: (params?: any) => apiClient.get<PaginatedResponse<Workflow>>('/api/v1/workflows', { params }),
  get: (id: string) => apiClient.get<{ workflow: Workflow }>(`/api/v1/workflows/${id}`),
  stop: (id: string) => apiClient.post(`/api/v1/workflows/${id}/stop`),
  retry: (id: string) => apiClient.post(`/api/v1/workflows/${id}/retry`),
  delete: (id: string) => apiClient.delete(`/api/v1/workflows/${id}`),
  getDAG: (id: string) => apiClient.get(`/api/v1/workflows/${id}/dag`),
  getLogs: (id: string, nodeId: string) => apiClient.get(`/api/v1/workflows/${id}/logs/${nodeId}`),
  getStatistics: () => apiClient.get<Statistics>('/api/v1/workflows/statistics'),

  // Templates
  createTemplate: (data: any) => apiClient.post('/api/v1/workflow-templates', data),
  listTemplates: (params?: any) => apiClient.get('/api/v1/workflow-templates', { params }),
  getTemplate: (id: string) => apiClient.get(`/api/v1/workflow-templates/${id}`),
  deleteTemplate: (id: string) => apiClient.delete(`/api/v1/workflow-templates/${id}`),
};

// Monitoring Service
export const monitorService = {
  queryMetrics: (data: any) => apiClient.post('/api/v1/metrics/query', data),
  getGPUMetrics: (params?: any) => apiClient.get('/api/v1/metrics/gpu', { params }),
  getSystemMetrics: (params?: any) => apiClient.get('/api/v1/metrics/system', { params }),
  getServiceMetrics: (serviceName: string, params?: any) =>
    apiClient.get(`/api/v1/metrics/service/${serviceName}`, { params }),

  // Alerts
  listAlerts: (params?: any) => apiClient.get<PaginatedResponse<Alert>>('/api/v1/alerts', { params }),
  getAlert: (id: string) => apiClient.get<{ alert: Alert }>(`/api/v1/alerts/${id}`),
  acknowledgeAlert: (id: string) => apiClient.post(`/api/v1/alerts/${id}/acknowledge`),
  getAlertStatistics: () => apiClient.get('/api/v1/alerts/statistics'),

  // Alert Rules
  createAlertRule: (data: any) => apiClient.post('/api/v1/alert-rules', data),
  listAlertRules: (params?: any) => apiClient.get('/api/v1/alert-rules', { params }),
  updateAlertRule: (id: string, data: any) => apiClient.patch(`/api/v1/alert-rules/${id}`, data),
  deleteAlertRule: (id: string) => apiClient.delete(`/api/v1/alert-rules/${id}`),
};

// Billing Service
export const billingService = {
  recordUsage: (data: any) => apiClient.post('/api/v1/usage', data),
  listUsage: (params?: any) => apiClient.get('/api/v1/usage', { params }),

  generateBill: (data: any) => apiClient.post('/api/v1/bills/generate', data),
  listBills: (params?: any) => apiClient.get<PaginatedResponse<Bill>>('/api/v1/bills', { params }),
  getBill: (id: string) => apiClient.get<{ bill: Bill }>(`/api/v1/bills/${id}`),
  payBill: (id: string) => apiClient.post(`/api/v1/bills/${id}/pay`),

  getCostReport: (params?: any) => apiClient.get('/api/v1/reports/cost', { params }),
  getStatistics: () => apiClient.get<Statistics>('/api/v1/statistics'),
};

// Image Service
export const imageService = {
  // Registries
  createRegistry: (data: any) => apiClient.post('/api/v1/registries', data),
  listRegistries: (params?: any) => apiClient.get('/api/v1/registries', { params }),
  getRegistry: (id: string) => apiClient.get(`/api/v1/registries/${id}`),
  updateRegistry: (id: string, data: any) => apiClient.patch(`/api/v1/registries/${id}`, data),
  deleteRegistry: (id: string) => apiClient.delete(`/api/v1/registries/${id}`),

  // Images
  registerImage: (data: any) => apiClient.post('/api/v1/images', data),
  listImages: (params?: any) => apiClient.get<PaginatedResponse<Image>>('/api/v1/images', { params }),
  getImage: (id: string) => apiClient.get<{ image: Image }>(`/api/v1/images/${id}`),
  scanImage: (id: string) => apiClient.post(`/api/v1/images/${id}/scan`),
  getScanResults: (id: string) => apiClient.get(`/api/v1/images/${id}/scan-results`),
  deleteImage: (id: string) => apiClient.delete(`/api/v1/images/${id}`),

  getStatistics: () => apiClient.get('/api/v1/statistics'),
};

// Audit Service
export const auditService = {
  listLogs: (params?: any) => apiClient.get<PaginatedResponse<AuditLog>>('/api/v1/logs', { params }),

  createComplianceRule: (data: any) => apiClient.post('/api/v1/compliance-rules', data),
  listComplianceRules: (params?: any) => apiClient.get('/api/v1/compliance-rules', { params }),

  listViolations: (params?: any) => apiClient.get('/api/v1/violations', { params }),

  generateComplianceReport: (data: any) => apiClient.post('/api/v1/reports/compliance', data),
  getStatistics: () => apiClient.get('/api/v1/statistics'),
};

// Tenant Service
export const tenantService = {
  create: (data: any) => apiClient.post<{ tenant: Tenant }>('/api/v1/tenants', data),
  list: (params?: any) => apiClient.get<PaginatedResponse<Tenant>>('/api/v1/tenants', { params }),
  get: (id: string) => apiClient.get<{ tenant: Tenant }>(`/api/v1/tenants/${id}`),
  update: (id: string, data: any) => apiClient.patch(`/api/v1/tenants/${id}`, data),
  getStatistics: (id: string) => apiClient.get<Statistics>(`/api/v1/tenants/${id}/statistics`),

  // Users
  createUser: (data: any) => apiClient.post<{ user: User }>('/api/v1/users', data),
  listUsers: (params?: any) => apiClient.get<PaginatedResponse<User>>('/api/v1/users', { params }),
  getUser: (id: string) => apiClient.get<{ user: User }>(`/api/v1/users/${id}`),
  updateUser: (id: string, data: any) => apiClient.patch(`/api/v1/users/${id}`, data),
  deleteUser: (id: string) => apiClient.delete(`/api/v1/users/${id}`),

  // Roles
  createRole: (data: any) => apiClient.post('/api/v1/roles', data),
  listRoles: (params?: any) => apiClient.get('/api/v1/roles', { params }),
  getRole: (id: string) => apiClient.get(`/api/v1/roles/${id}`),
  updateRole: (id: string, data: any) => apiClient.patch(`/api/v1/roles/${id}`, data),
  deleteRole: (id: string) => apiClient.delete(`/api/v1/roles/${id}`),

  // Invitations
  inviteUser: (data: any) => apiClient.post('/api/v1/invitations', data),
  acceptInvitation: (data: any) => apiClient.post('/api/v1/invitations/accept', data),
};

// Export all services
export {
  apiClient,
};

export { wizardService } from './wizardService';
export { loopService } from './loopService';
export { atomicStepService } from './atomicStepService';
