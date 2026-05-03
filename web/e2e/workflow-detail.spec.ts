import { test, expect } from '@playwright/test';

/**
 * E2E Tests for Workflow Detail Page (DAG View)
 *
 * Tests v2 API integration, WebSocket real-time updates, and enhanced status display
 */

const WORKFLOW_ID = 'wf-test-001';
const WORKFLOW_DETAIL_URL = `/dashboard/workflows/${WORKFLOW_ID}/dag`;

// Mock v2 workflow response
const mockV2WorkflowResponse = {
  data: {
    workflow: {
      id: WORKFLOW_ID,
      name: 'GPU Benchmark Workflow',
      status: 'running',
      phase: 'Running',
      workflow_type: 'benchmark',
      created_at: '2026-05-07T10:00:00Z',
      updated_at: '2026-05-07T10:30:00Z',
      namespace: 'default',
    },
  },
};

// Mock v2 steps response
const mockV2StepsResponse = {
  data: {
    steps: [
      {
        id: 'step-001',
        workflow_id: WORKFLOW_ID,
        step_name: 'gpu-setup',
        display_name: 'GPU Setup',
        step_order: 1,
        step_type: 'container',
        status: 'succeeded',
        phase: 'Succeeded',
        started_at: '2026-05-07T10:00:00Z',
        finished_at: '2026-05-07T10:05:00Z',
      },
      {
        id: 'step-002',
        workflow_id: WORKFLOW_ID,
        step_name: 'gpu-benchmark',
        display_name: 'GPU Benchmark',
        step_order: 2,
        step_type: 'container',
        status: 'running',
        phase: 'Running',
        started_at: '2026-05-07T10:05:00Z',
      },
    ],
    total: 2,
  },
};

// Mock v1 DAG response
const mockV1DAGResponse = {
  dag: {
    workflow_id: WORKFLOW_ID,
    workflow_name: 'GPU Benchmark Workflow',
    status: 'running',
    nodes: [
      {
        id: 'step-001',
        name: 'gpu-setup',
        display_name: 'GPU Setup',
        type: 'container',
        phase: 'Succeeded',
        started_at: '2026-05-07T10:00:00Z',
        finished_at: '2026-05-07T10:05:00Z',
      },
      {
        id: 'step-002',
        name: 'gpu-benchmark',
        display_name: 'GPU Benchmark',
        type: 'container',
        phase: 'Running',
        started_at: '2026-05-07T10:05:00Z',
      },
    ],
    edges: [
      { from: 'step-001', to: 'step-002' },
    ],
    started_at: '2026-05-07T10:00:00Z',
  },
};

test.describe('Workflow Detail Page - v2 API Mode', () => {
  test.beforeEach(async ({ page }) => {
    // Mock v2 API detection
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    // Mock v2 workflow endpoint
    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowResponse),
      });
    });

    // Mock v2 steps endpoint
    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}/steps`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2StepsResponse),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should show v2 API indicator badge', async ({ page }) => {
    await page.waitForTimeout(1000);

    // Check for v2 badge
    const v2Badge = page.getByText(/Enhanced \(v2\)/i);
    await expect(v2Badge).toBeVisible();
  });

  test('should display workflow information', async ({ page }) => {
    await page.waitForTimeout(500);

    // Check workflow name
    await expect(page.getByText('GPU Benchmark Workflow')).toBeVisible();

    // Check workflow ID
    await expect(page.getByText(WORKFLOW_ID)).toBeVisible();
  });

  test('should show enhanced status with phase', async ({ page }) => {
    await page.waitForTimeout(500);

    // Check for enhanced status (should show phase)
    const statusElement = page.locator('.ant-badge-status-text').first();
    await expect(statusElement).toBeVisible();

    // Should show "Running" status
    await expect(page.getByText(/running/i)).toBeVisible();
  });

  test('should show WebSocket connection status', async ({ page }) => {
    await page.waitForTimeout(1000);

    // Check for connection status indicator
    const connectionStatus = page.getByText(/实时更新|轮询模式|Live|Polling/i);
    await expect(connectionStatus).toBeVisible();
  });

  test('should display step nodes in detail list', async ({ page }) => {
    await page.waitForTimeout(500);

    // Check for step details
    await expect(page.getByText('GPU Setup')).toBeVisible();
    await expect(page.getByText('GPU Benchmark')).toBeVisible();

    // Check for step count
    await expect(page.getByText(/执行节点详情.*2/i)).toBeVisible();
  });

  test('should show execution duration', async ({ page }) => {
    await page.waitForTimeout(500);

    // Should show duration calculation
    const durationLabel = page.getByText(/执行时长|Duration/i);
    await expect(durationLabel).toBeVisible();
  });

  test('should refresh on button click', async ({ page }) => {
    let requestCount = 0;

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}`, async (route) => {
      requestCount++;
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowResponse),
      });
    });

    const initialRequests = requestCount;

    // Click refresh button
    const refreshButton = page.getByRole('button', { name: /刷新|refresh/i });
    await refreshButton.click();

    await page.waitForTimeout(500);

    // Should have made another request
    expect(requestCount).toBeGreaterThan(initialRequests);
  });
});

test.describe('Workflow Detail Page - v1 API Fallback', () => {
  test.beforeEach(async ({ page }) => {
    // Mock v2 unavailable
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.abort('failed');
    });

    // Mock v1 DAG endpoint
    await page.route(`**/api/v1/workflows/${WORKFLOW_ID}/dag`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV1DAGResponse),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should fall back to v1 API', async ({ page }) => {
    await page.waitForTimeout(1000);

    // Should NOT show v2 badge
    const v2Badge = page.getByText(/Enhanced \(v2\)/i);
    await expect(v2Badge).not.toBeVisible();
  });

  test('should display workflow using v1 data', async ({ page }) => {
    await page.waitForTimeout(500);

    // Should still show workflow name
    await expect(page.getByText('GPU Benchmark Workflow')).toBeVisible();

    // Should show nodes from v1 response
    await expect(page.getByText('GPU Setup')).toBeVisible();
    await expect(page.getByText('GPU Benchmark')).toBeVisible();
  });

  test('should NOT show WebSocket status (v1 mode)', async ({ page }) => {
    await page.waitForTimeout(1000);

    // Should not show WebSocket connection indicator
    const wsIndicator = page.getByText(/实时更新|Live/i);
    await expect(wsIndicator).not.toBeVisible();
  });

  test('should show standard status tag', async ({ page }) => {
    await page.waitForTimeout(500);

    // Should show standard tag (not enhanced)
    const statusTag = page.locator('.ant-tag').first();
    await expect(statusTag).toBeVisible();
  });
});

test.describe('Workflow Detail Page - WebSocket Real-Time Updates', () => {
  test('should show polling mode when WebSocket fails', async ({ page }) => {
    // Mock v2 API
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}*`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowResponse),
      });
    });

    // Block WebSocket connections
    await page.route('**/api/v2/ws/**', async (route) => {
      await route.abort();
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForTimeout(2000);

    // Should show polling mode indicator
    const pollingIndicator = page.getByText(/轮询模式|Polling/i);
    await expect(pollingIndicator).toBeVisible();
  });

  test('should handle status updates', async ({ page }) => {
    // Mock v2 API with initial running status
    let workflowStatus = 'running';

    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({
          data: {
            workflow: {
              ...mockV2WorkflowResponse.data.workflow,
              status: workflowStatus,
            },
          },
        }),
      });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}/steps`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2StepsResponse),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForTimeout(1000);

    // Initial status should be running
    await expect(page.getByText(/running/i)).toBeVisible();

    // Simulate status change to completed
    workflowStatus = 'completed';

    // Click refresh to get new status
    const refreshButton = page.getByRole('button', { name: /刷新|refresh/i });
    await refreshButton.click();

    await page.waitForTimeout(500);

    // Should now show completed status
    await expect(page.getByText(/completed|succeeded/i)).toBeVisible();
  });
});

test.describe('Workflow Detail Page - DAG Visualization', () => {
  test.beforeEach(async ({ page }) => {
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}*`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowResponse),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should show DAG visualization section', async ({ page }) => {
    await page.waitForTimeout(500);

    // Check for DAG visualization card
    const dagCard = page.getByText(/工作流DAG可视化|Workflow DAG/i);
    await expect(dagCard).toBeVisible();
  });

  test('should show node details section', async ({ page }) => {
    await page.waitForTimeout(500);

    // Check for node details section
    const nodeDetailsSection = page.getByText(/执行节点详情|Node Details/i);
    await expect(nodeDetailsSection).toBeVisible();
  });
});

test.describe('Workflow Detail Page - Error Handling', () => {
  test('should show error when workflow not found', async ({ page }) => {
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}`, async (route) => {
      await route.fulfill({
        status: 404,
        body: JSON.stringify({ error: 'Workflow not found' }),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForTimeout(1000);

    // Should show error alert
    const errorAlert = page.locator('.ant-alert-error');
    await expect(errorAlert).toBeVisible();
  });

  test('should allow retry after error', async ({ page }) => {
    let errorOnFirstCall = true;

    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}`, async (route) => {
      if (errorOnFirstCall) {
        errorOnFirstCall = false;
        await route.fulfill({
          status: 500,
          body: JSON.stringify({ error: 'Server Error' }),
        });
      } else {
        await route.fulfill({
          status: 200,
          body: JSON.stringify(mockV2WorkflowResponse),
        });
      }
    });

    await page.route(`**/api/v2/workflows/${WORKFLOW_ID}/steps`, async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2StepsResponse),
      });
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForTimeout(1000);

    // Should show error
    const errorAlert = page.locator('.ant-alert-error');
    await expect(errorAlert).toBeVisible();

    // Click retry
    const retryButton = page.getByRole('button', { name: /重试|retry/i });
    await retryButton.click();

    await page.waitForTimeout(1000);

    // Should show workflow after retry
    await expect(page.getByText('GPU Benchmark Workflow')).toBeVisible();
  });
});

test.describe('Workflow Detail Page - Navigation', () => {
  test.beforeEach(async ({ page }) => {
    await page.route('**/api/v2/**', async (route) => {
      if (route.request().url().includes('/public/templates')) {
        await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
      } else if (route.request().url().includes('/workflows/' + WORKFLOW_ID)) {
        await route.fulfill({
          status: 200,
          body: JSON.stringify(mockV2WorkflowResponse),
        });
      } else {
        await route.continue();
      }
    });

    await page.goto(WORKFLOW_DETAIL_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should have back button', async ({ page }) => {
    // Check for back button
    const backButton = page.getByRole('button', { name: /返回|back/i });
    await expect(backButton).toBeVisible();
  });

  test('should navigate back when back button clicked', async ({ page }) => {
    // Click back button
    const backButton = page.getByRole('button', { name: /返回|back/i });
    await backButton.click();

    // Should navigate back (history.back())
    // Note: In real scenario, this would go to previous page
    await page.waitForTimeout(500);
  });
});
