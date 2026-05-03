/**
 * API Configuration
 *
 * All API requests should go through the API Gateway.
 * The gateway automatically routes requests to the appropriate backend service.
 */

// API Gateway base URL
// Development: http://localhost:8000
// Production: https://api.cogninexus.com
export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3000';

// API version prefix (all endpoints use /api/v1)
export const API_VERSION = '/api/v1';

// Full API URL with version
export const API_URL = `${API_BASE_URL}${API_VERSION}`;

/**
 * Get full API endpoint URL
 * @param path - API path (e.g., '/auth/login', '/gpu/nodes')
 * @returns Full URL (e.g., 'http://localhost:8000/api/v1/auth/login')
 */
export function getApiUrl(path: string): string {
  // Remove leading slash if present
  const cleanPath = path.startsWith('/') ? path.slice(1) : path;
  return `${API_URL}/${cleanPath}`;
}

/**
 * Common API endpoints
 */
export const API_ENDPOINTS = {
  // Auth endpoints
  AUTH: {
    LOGIN: getApiUrl('auth/login'),
    REGISTER: getApiUrl('auth/register'),
    LOGOUT: getApiUrl('auth/logout'),
    REFRESH: getApiUrl('auth/refresh'),
    ME: getApiUrl('auth/me'),
  },

  // GPU endpoints
  GPU: {
    NODES: getApiUrl('gpu/nodes'),
    POOLS: getApiUrl('gpu/pools'),
    ALLOCATIONS: getApiUrl('gpu/allocations'),
  },

  // Workflow endpoints
  WORKFLOWS: {
    LIST: getApiUrl('workflows'),
    CREATE: getApiUrl('workflows'),
    GET: (id: string) => getApiUrl(`workflows/${id}`),
    UPDATE: (id: string) => getApiUrl(`workflows/${id}`),
    DELETE: (id: string) => getApiUrl(`workflows/${id}`),
    EXECUTE: (id: string) => getApiUrl(`workflows/${id}/execute`),
    DAG: (id: string) => getApiUrl(`workflows/${id}/dag`),
  },

  // LLM Settings endpoints
  SETTINGS: {
    LLM_PROVIDERS: getApiUrl('settings/llm-providers'),
    LLM_PROVIDER: (id: string) => getApiUrl(`settings/llm-providers/${id}`),
    SET_DEFAULT: (id: string) => getApiUrl(`settings/llm-providers/${id}/set-default`),
  },

  // AI endpoints
  AI: {
    CHAT: getApiUrl('ai/chat'),
    MODELS: getApiUrl('ai/models'),
  },

  // Job endpoints
  JOBS: {
    LIST: getApiUrl('jobs'),
    CREATE: getApiUrl('jobs'),
    GET: (id: string) => getApiUrl(`jobs/${id}`),
    CANCEL: (id: string) => getApiUrl(`jobs/${id}/cancel`),
  },

  // Dashboard endpoints
  DASHBOARD: {
    STATS: getApiUrl('dashboard/stats'),
  },
};

/**
 * Example usage:
 *
 * import { API_ENDPOINTS, getApiUrl } from '@/config/api';
 *
 * // Using predefined endpoints
 * const response = await fetch(API_ENDPOINTS.AUTH.LOGIN, {
 *   method: 'POST',
 *   body: JSON.stringify({ username, password })
 * });
 *
 * // Using dynamic endpoint
 * const workflowUrl = API_ENDPOINTS.WORKFLOWS.GET('workflow-123');
 *
 * // Using custom path
 * const customUrl = getApiUrl('custom/endpoint');
 */
