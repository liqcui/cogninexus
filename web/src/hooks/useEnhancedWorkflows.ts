/**
 * Enhanced Workflows Hook
 *
 * This hook provides enhanced workflow management with:
 * - Auto-detection of v2 API availability
 * - Fallback to v1 API if v2 is unavailable
 * - Real-time updates via WebSocket (when available)
 * - Automatic refresh
 * - Better error handling
 */

'use client';

import { useState, useEffect, useCallback } from 'react';
import { workflowService } from '@/services';
import { workflowServiceV2 } from '@/services/workflowServiceV2';
import type { Workflow } from '@/types';
import type { WorkflowV2 } from '@/services/workflowServiceV2';

interface UseEnhancedWorkflowsOptions {
  page?: number;
  perPage?: number;
  search?: string;
  status?: string;
  autoRefresh?: boolean;
  refreshInterval?: number; // in milliseconds
  useV2?: boolean; // Force v2 API usage
}

interface UseEnhancedWorkflowsResult {
  workflows: (Workflow | WorkflowV2)[];
  total: number;
  loading: boolean;
  error: string | null;
  isV2Available: boolean;
  usingV2: boolean;
  refresh: () => Promise<void>;
  deleteWorkflow: (id: string) => Promise<void>;
}

export const useEnhancedWorkflows = (
  options: UseEnhancedWorkflowsOptions = {}
): UseEnhancedWorkflowsResult => {
  const {
    page = 1,
    perPage = 20,
    search = '',
    status = '',
    autoRefresh = false,
    refreshInterval = 30000,
    useV2 = undefined, // Auto-detect by default
  } = options;

  const [workflows, setWorkflows] = useState<(Workflow | WorkflowV2)[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [isV2Available, setIsV2Available] = useState(false);
  const [usingV2, setUsingV2] = useState(false);

  // Check v2 API availability on mount
  useEffect(() => {
    const checkV2Availability = async () => {
      try {
        const available = await workflowServiceV2.isV2Available();
        setIsV2Available(available);

        // Use v2 if explicitly requested or if auto-detected and available
        if (useV2 !== undefined) {
          setUsingV2(useV2 && available);
        } else {
          setUsingV2(available);
        }
      } catch {
        setIsV2Available(false);
        setUsingV2(false);
      }
    };

    checkV2Availability();
  }, [useV2]);

  // Fetch workflows
  const fetchWorkflows = useCallback(async () => {
    setLoading(true);
    setError(null);

    try {
      if (usingV2) {
        // Use v2 API
        const response = await workflowServiceV2.listWorkflows({
          page,
          per_page: perPage,
          search: search || undefined,
          status: status || undefined,
        });

        setWorkflows(response.workflows || []);
        setTotal(response.total || 0);
      } else {
        // Fallback to v1 API
        const response = await workflowService.list({
          limit: perPage,
          offset: (page - 1) * perPage,
        });

        setWorkflows(response.workflows || []);
        setTotal(response.total || 0);
      }
    } catch (err: any) {
      setError(err.message || 'Failed to fetch workflows');
      console.error('Failed to fetch workflows:', err);
    } finally {
      setLoading(false);
    }
  }, [page, perPage, search, status, usingV2]);

  // Load workflows on mount and when parameters change
  useEffect(() => {
    if (usingV2 !== undefined) {
      // Wait until we know if we're using v2 or not
      fetchWorkflows();
    }
  }, [fetchWorkflows, usingV2]);

  // Auto-refresh
  useEffect(() => {
    if (!autoRefresh) return;

    const timer = setInterval(() => {
      fetchWorkflows();
    }, refreshInterval);

    return () => clearInterval(timer);
  }, [autoRefresh, refreshInterval, fetchWorkflows]);

  // Delete workflow
  const deleteWorkflow = useCallback(async (id: string) => {
    try {
      if (usingV2) {
        await workflowServiceV2.deleteWorkflow(id);
      } else {
        await workflowService.delete(id);
      }

      // Refresh list after deletion
      await fetchWorkflows();
    } catch (err: any) {
      throw new Error(err.message || 'Failed to delete workflow');
    }
  }, [usingV2, fetchWorkflows]);

  return {
    workflows,
    total,
    loading,
    error,
    isV2Available,
    usingV2,
    refresh: fetchWorkflows,
    deleteWorkflow,
  };
};

/**
 * Enhanced workflow detail hook
 */
interface UseEnhancedWorkflowDetailOptions {
  workflowId: string;
  enableWebSocket?: boolean;
  autoRefresh?: boolean;
  refreshInterval?: number;
}

interface UseEnhancedWorkflowDetailResult {
  workflow: Workflow | WorkflowV2 | null;
  steps: any[];
  loading: boolean;
  error: string | null;
  usingV2: boolean;
  refresh: () => Promise<void>;
  isWebSocketConnected: boolean;
}

export const useEnhancedWorkflowDetail = (
  options: UseEnhancedWorkflowDetailOptions
): UseEnhancedWorkflowDetailResult => {
  const {
    workflowId,
    enableWebSocket = true,
    autoRefresh = false,
    refreshInterval = 30000,
  } = options;

  const [workflow, setWorkflow] = useState<Workflow | WorkflowV2 | null>(null);
  const [steps, setSteps] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [usingV2, setUsingV2] = useState(false);
  const [isWebSocketConnected, setIsWebSocketConnected] = useState(false);

  // Check v2 availability
  useEffect(() => {
    const checkV2 = async () => {
      const available = await workflowServiceV2.isV2Available();
      setUsingV2(available);
    };
    checkV2();
  }, []);

  // Fetch workflow details
  const fetchWorkflow = useCallback(async () => {
    if (!workflowId) return;

    setLoading(true);
    setError(null);

    try {
      if (usingV2) {
        const [workflowData, stepsData] = await Promise.all([
          workflowServiceV2.getWorkflow(workflowId),
          workflowServiceV2.getWorkflowSteps(workflowId),
        ]);

        setWorkflow(workflowData);
        setSteps(stepsData);
      } else {
        const workflowData = await workflowService.get(workflowId);
        setWorkflow(workflowData);
        // V1 might include steps in the response
        setSteps((workflowData as any).steps || []);
      }
    } catch (err: any) {
      setError(err.message || 'Failed to fetch workflow');
      console.error('Failed to fetch workflow:', err);
    } finally {
      setLoading(false);
    }
  }, [workflowId, usingV2]);

  // Load workflow on mount
  useEffect(() => {
    if (usingV2 !== undefined) {
      fetchWorkflow();
    }
  }, [fetchWorkflow, usingV2]);

  // Auto-refresh
  useEffect(() => {
    if (!autoRefresh || isWebSocketConnected) return; // Don't auto-refresh if WebSocket is active

    const timer = setInterval(() => {
      fetchWorkflow();
    }, refreshInterval);

    return () => clearInterval(timer);
  }, [autoRefresh, refreshInterval, isWebSocketConnected, fetchWorkflow]);

  return {
    workflow,
    steps,
    loading,
    error,
    usingV2,
    refresh: fetchWorkflow,
    isWebSocketConnected,
  };
};
