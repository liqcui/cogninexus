/**
 * Dashboard API Service
 * 统一管理Dashboard页面的后端API调用
 */

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
const AI_SERVICE_BASE = process.env.NEXT_PUBLIC_AI_SERVICE_URL || 'http://localhost:8093';

// ============================================================================
// Authentication Helper
// ============================================================================

/**
 * Get authentication headers with JWT token
 * @returns Headers object with Authorization header if token exists
 */
function getAuthHeaders(): HeadersInit {
  const token = localStorage.getItem('access_token');
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  return headers;
}

// ============================================================================
// 监控告警 API
// ============================================================================

export interface MonitoringStats {
  system_availability: number;
  gpu_utilization: number;
  alerts_count: number;
  avg_response_time: number;
}

export interface AlertRule {
  id: string;
  name: string;
  metric: string;
  condition: string;
  threshold: number;
  severity: 'critical' | 'warning' | 'info';
  enabled: boolean;
  notify_channels: string[];
  created_at: string;
  updated_at: string;
}

export interface AlertHistory {
  id: string;
  rule_id: string;
  rule_name: string;
  severity: string;
  message: string;
  status: 'active' | 'acknowledged' | 'resolved';
  acknowledged_by?: string;
  timestamp: string;
}

export const monitoringAPI = {
  // 获取监控统计
  async getStats(): Promise<MonitoringStats> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/stats`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch monitoring stats');
    return response.json();
  },

  // 获取告警规则列表
  async getAlertRules(): Promise<AlertRule[]> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-rules`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch alert rules');
    const data = await response.json();
    return data.rules || [];
  },

  // 创建告警规则
  async createAlertRule(rule: Omit<AlertRule, 'id' | 'created_at' | 'updated_at'>): Promise<AlertRule> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-rules`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(rule),
    });
    if (!response.ok) throw new Error('Failed to create alert rule');
    return response.json();
  },

  // 更新告警规则
  async updateAlertRule(id: string, rule: Partial<AlertRule>): Promise<AlertRule> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-rules/${id}`, {
      method: 'PUT',
      headers: getAuthHeaders(),
      body: JSON.stringify(rule),
    });
    if (!response.ok) throw new Error('Failed to update alert rule');
    return response.json();
  },

  // 删除告警规则
  async deleteAlertRule(id: string): Promise<void> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-rules/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to delete alert rule');
  },

  // 获取告警历史
  async getAlertHistory(params?: { limit?: number; offset?: number }): Promise<{ history: AlertHistory[]; total: number }> {
    const query = new URLSearchParams({
      limit: (params?.limit || 100).toString(),
      offset: (params?.offset || 0).toString(),
    });
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-history?${query}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch alert history');
    return response.json();
  },

  // 导出告警历史
  async exportAlertHistory(format: 'csv' | 'json' = 'csv'): Promise<Blob> {
    const response = await fetch(`${API_BASE}/api/v1/monitoring/alert-history/export?format=${format}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to export alert history');
    return response.blob();
  },
};

// ============================================================================
// 计费管理 API
// ============================================================================

export interface BillingStats {
  total_cost: number;
  gpu_cost: number;
  storage_cost: number;
  network_cost: number;
}

export interface BillingTrend {
  month: string;
  gpu_cost: number;
  storage_cost: number;
  network_cost: number;
  total_cost: number;
}

export interface ResourceDetail {
  type: string;
  name: string;
  usage: string;
  cost: number;
}

export interface OptimizationSuggestion {
  type: 'saving' | 'warning' | 'info';
  title: string;
  description: string;
  impact: 'high' | 'medium' | 'low';
  saving: number;
}

export const billingAPI = {
  // 获取计费统计
  async getStats(): Promise<BillingStats> {
    const response = await fetch(`${API_BASE}/api/v1/billing/stats`);
    if (!response.ok) throw new Error('Failed to fetch billing stats');
    return response.json();
  },

  // 获取费用趋势
  async getTrend(months: number = 6): Promise<BillingTrend[]> {
    const response = await fetch(`${API_BASE}/api/v1/billing/trend?months=${months}`);
    if (!response.ok) throw new Error('Failed to fetch billing trend');
    const data = await response.json();
    return data.trend || [];
  },

  // 获取资源详情
  async getResourceDetails(): Promise<ResourceDetail[]> {
    const response = await fetch(`${API_BASE}/api/v1/billing/resources`);
    if (!response.ok) throw new Error('Failed to fetch resource details');
    const data = await response.json();
    return data.resources || [];
  },

  // 获取优化建议
  async getOptimizationSuggestions(): Promise<OptimizationSuggestion[]> {
    const response = await fetch(`${API_BASE}/api/v1/billing/optimization`);
    if (!response.ok) throw new Error('Failed to fetch optimization suggestions');
    const data = await response.json();
    return data.suggestions || [];
  },

  // 导出账单
  async exportBilling(params: { start_date?: string; end_date?: string; format?: 'csv' | 'pdf' }): Promise<Blob> {
    const query = new URLSearchParams(params as any);
    const response = await fetch(`${API_BASE}/api/v1/billing/export?${query}`);
    if (!response.ok) throw new Error('Failed to export billing');
    return response.blob();
  },
};

// ============================================================================
// AI洞察 API
// ============================================================================

export interface AIGatewayStats {
  supported_models: number;
  total_calls: number;
  avg_latency: number;
  availability: number;
}

export interface AIModelDetail {
  name: string;
  provider: string;
  calls: number;
  avg_latency: number;
  availability: number;
  status: string;
}

export interface AIPerformanceMetrics {
  timestamp: string;
  p50_latency: number;
  p95_latency: number;
  p99_latency: number;
}

export interface AICostAnalysis {
  total_cost: number;
  avg_cost_per_call: number;
  token_consumption: number;
  model_costs: { model: string; cost: number }[];
}

export interface PopularPrompt {
  prompt: string;
  usage: number;
  avg_tokens: number;
  success_rate: number;
  category: string;
}

export interface ErrorAnalysis {
  error_type: string;
  count: number;
  solution: string;
}

export const aiGatewayAPI = {
  // 获取AI统计
  async getStats(): Promise<AIGatewayStats> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/stats`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch AI gateway stats');
    return response.json();
  },

  // 获取模型详情
  async getModelDetails(): Promise<AIModelDetail[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/models`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch model details');
    const data = await response.json();
    return data.models || [];
  },

  // 获取性能指标 (Note: backend uses 'days' parameter instead of 'hours')
  async getPerformanceMetrics(hours: number = 24): Promise<AIPerformanceMetrics[]> {
    const days = Math.ceil(hours / 24);
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/trend?days=${days}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch performance metrics');
    const data = await response.json();
    return data.metrics || [];
  },

  // 获取成本分析
  async getCostAnalysis(): Promise<AICostAnalysis> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/cost`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch cost analysis');
    return response.json();
  },

  // 获取热门提示词
  async getPopularPrompts(limit: number = 5): Promise<PopularPrompt[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/prompts?limit=${limit}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch popular prompts');
    const data = await response.json();
    return data.prompts || [];
  },

  // 获取错误分析
  async getErrorAnalysis(): Promise<ErrorAnalysis[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/errors`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch error analysis');
    const data = await response.json();
    return data.errors || [];
  },
};

// ============================================================================
// 报告中心 API
// ============================================================================

export interface Report {
  id: string;
  workflow_id: string;
  workflow_name: string;
  type: string;
  status: string;
  created_at: string;
  size: string;
  formats: string[];
}

export interface ReportTemplate {
  id: string;
  name: string;
  description: string;
  type: string;
  sections: string[];
}

export interface ScheduledReport {
  id: string;
  name: string;
  template_id: string;
  workflow_id: string;
  frequency: string;
  next_run: string;
  recipients: string[];
  status: 'active' | 'paused';
}

export const reportsAPI = {
  // 获取报告列表
  async getReports(params?: { type?: string; limit?: number; offset?: number }): Promise<{ reports: Report[]; total: number }> {
    const query = new URLSearchParams({
      limit: (params?.limit || 50).toString(),
      offset: (params?.offset || 0).toString(),
      ...(params?.type && { type: params.type }),
    });
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/history?${query}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch reports');
    return response.json();
  },

  // 生成报告
  async generateReport(params: {
    template_id: string;
    workflow_id: string;
    name: string;
    formats: string[];
    sections?: string[];
  }): Promise<{ report_id: string; status: string }> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/generate`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(params),
    });
    if (!response.ok) throw new Error('Failed to generate report');
    return response.json();
  },

  // 下载报告 (Note: This may still need to route to workflow-service if it's workflow-specific)
  async downloadReport(workflowId: string, format: string): Promise<Blob> {
    const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflows/${workflowId}/report?format=${format.toLowerCase()}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to download report');
    return response.blob();
  },

  // 获取报告模板
  async getTemplates(): Promise<ReportTemplate[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/templates`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch report templates');
    const data = await response.json();
    return data.templates || [];
  },

  // 创建模板
  async createTemplate(template: Omit<ReportTemplate, 'id'>): Promise<ReportTemplate> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/templates`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(template),
    });
    if (!response.ok) throw new Error('Failed to create template');
    return response.json();
  },

  // 获取定时报告
  async getScheduledReports(): Promise<ScheduledReport[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/scheduled`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch scheduled reports');
    const data = await response.json();
    return data.scheduled || [];
  },

  // 创建定时报告
  async createScheduledReport(report: Omit<ScheduledReport, 'id'>): Promise<ScheduledReport> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/scheduled`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(report),
    });
    if (!response.ok) throw new Error('Failed to create scheduled report');
    return response.json();
  },

  // 更新定时报告状态
  async updateScheduledReportStatus(id: string, status: 'active' | 'paused'): Promise<void> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/scheduled/${id}`, {
      method: 'PUT',
      headers: getAuthHeaders(),
      body: JSON.stringify({ status }),
    });
    if (!response.ok) throw new Error('Failed to update scheduled report status');
  },

  // 删除定时报告
  async deleteScheduledReport(id: string): Promise<void> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/scheduled/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to delete scheduled report');
  },

  // 对比报告
  async compareReports(reportIds: string[]): Promise<any> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/compare`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ report_ids: reportIds }),
    });
    if (!response.ok) throw new Error('Failed to compare reports');
    return response.json();
  },
};

// ============================================================================
// AI助手 API
// ============================================================================

export interface ChatMessage {
  role: 'user' | 'assistant';
  content: string;
  timestamp?: string;
}

export interface ChatResponse {
  response: string;
  metadata?: {
    type?: string;
    related_workflows?: string[];
    suggestions?: string[];
  };
}

export const aiAssistantAPI = {
  // 发送聊天消息
  async sendMessage(message: string, history: ChatMessage[]): Promise<ChatResponse> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-assistant/ai-assistant/chat`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ message, history }),
    });
    if (!response.ok) throw new Error('Failed to send message to AI assistant');
    return response.json();
  },

  // 获取对话历史
  async getChatHistory(limit: number = 50): Promise<ChatMessage[]> {
    const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-assistant/ai-assistant/history?limit=${limit}`, {
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to fetch chat history');
    const data = await response.json();
    return data.history || [];
  },

  // 清空对话 (Note: Backend expects sessionId - this signature may need updating)
  async clearHistory(sessionId?: string): Promise<void> {
    // TODO: Backend expects DELETE /api/v1/ai-assistant/ai-assistant/sessions/:sessionId
    // Current implementation doesn't match backend API
    const endpoint = sessionId
      ? `${AI_SERVICE_BASE}/api/v1/ai-assistant/ai-assistant/sessions/${sessionId}`
      : `${AI_SERVICE_BASE}/api/v1/ai-assistant/ai-assistant/history`;
    const response = await fetch(endpoint, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    });
    if (!response.ok) throw new Error('Failed to clear chat history');
  },
};

// ============================================================================
// 错误处理工具
// ============================================================================

export class APIError extends Error {
  constructor(
    message: string,
    public statusCode?: number,
    public response?: any
  ) {
    super(message);
    this.name = 'APIError';
  }
}

export async function handleAPIError(error: any): Promise<never> {
  if (error instanceof Response) {
    const statusCode = error.status;
    let message = `API Error: ${error.statusText}`;
    try {
      const data = await error.json();
      message = data.message || data.error || message;
    } catch {}
    throw new APIError(message, statusCode);
  }
  throw error;
}
