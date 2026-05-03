import { test, expect, Page } from '@playwright/test';

/**
 * E2E Tests for Workflow Monitor Page
 *
 * Tests v1/v2 API fallback, pagination, and enhanced features
 */

const WORKFLOW_MONITOR_URL = '/dashboard/workflows/monitor';

// Mock v2 API responses
const mockV2WorkflowsResponse = {
  data: {
    workflows: [
      {
        id: 'wf-001',
        name: 'Test Workflow 1',
        status: 'running',
        phase: 'Running',
        workflow_type: 'ml-training',
        created_at: '2026-05-07T10:00:00Z',
        updated_at: '2026-05-07T10:30:00Z',
      },
      {
        id: 'wf-002',
        name: 'Test Workflow 2',
        status: 'completed',
        phase: 'Succeeded',
        workflow_type: 'benchmark',
        created_at: '2026-05-07T09:00:00Z',
        updated_at: '2026-05-07T09:45:00Z',
      },
    ],
    total: 42,
    page: 1,
    per_page: 20,
  },
};

// Mock v1 API responses
const mockV1WorkflowsResponse = {
  workflows: [
    {
      id: 'wf-001',
      name: 'Test Workflow 1',
      status: 'Running',
      created_at: '2026-05-07T10:00:00Z',
    },
    {
      id: 'wf-002',
      name: 'Test Workflow 2',
      status: 'Succeeded',
      created_at: '2026-05-07T09:00:00Z',
    },
  ],
  total: 10,
};

test.describe('Workflow Monitor Page - v2 API Mode', () => {
  test.beforeEach(async ({ page }) => {
    // Mock v2 API responses
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route('**/api/v2/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowsResponse),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should detect v2 API and show indicator', async ({ page }) => {
    // Wait for v2 API detection
    await page.waitForTimeout(1000);

    // Check for v2 indicator
    const v2Indicator = page.getByText(/v2 API 已启用|Using v2 API/i);
    await expect(v2Indicator).toBeVisible();
  });

  test('should display workflows in table', async ({ page }) => {
    // Check table is visible
    const table = page.locator('table').first();
    await expect(table).toBeVisible();

    // Check workflow names are displayed
    await expect(page.getByText('Test Workflow 1')).toBeVisible();
    await expect(page.getByText('Test Workflow 2')).toBeVisible();
  });

  test('should show enhanced status with phase', async ({ page }) => {
    // Wait for enhanced status components
    await page.waitForTimeout(500);

    // Check for phase information (v2 feature)
    const runningPhase = page.getByText('Running').first();
    await expect(runningPhase).toBeVisible();
  });

  test('should show server-side pagination', async ({ page }) => {
    // Check pagination shows total count
    const totalText = page.getByText(/Total 42 workflows/i);
    await expect(totalText).toBeVisible();

    // Check pagination controls
    const pagination = page.locator('.ant-pagination');
    await expect(pagination).toBeVisible();
  });

  test('should show delete button (v2 only)', async ({ page }) => {
    // Wait for table to load
    await page.waitForTimeout(500);

    // Check delete button exists (v2 feature)
    const deleteButtons = page.getByRole('button', { name: /delete/i });
    const count = await deleteButtons.count();
    expect(count).toBeGreaterThan(0);
  });

  test('should handle search with server-side filtering', async ({ page }) => {
    // Mock search response
    await page.route('**/api/v2/workflows?*search=*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({
          data: {
            workflows: [mockV2WorkflowsResponse.data.workflows[0]],
            total: 1,
            page: 1,
            per_page: 20,
          },
        }),
      });
    });

    // Type in search box
    const searchInput = page.getByPlaceholder(/search workflows/i);
    await searchInput.fill('Test Workflow 1');
    await searchInput.press('Enter');

    // Wait for search request
    await page.waitForTimeout(1000);

    // Should only show one result
    await expect(page.getByText('Test Workflow 1')).toBeVisible();
    await expect(page.getByText('Test Workflow 2')).not.toBeVisible();
  });

  test('should refresh workflows on button click', async ({ page }) => {
    let requestCount = 0;

    await page.route('**/api/v2/workflows*', async (route) => {
      requestCount++;
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowsResponse),
      });
    });

    const initialRequests = requestCount;

    // Click refresh button
    const refreshButton = page.getByRole('button', { name: /refresh/i });
    await refreshButton.click();

    // Wait for request
    await page.waitForTimeout(500);

    // Should have made another request
    expect(requestCount).toBeGreaterThan(initialRequests);
  });

  test('should handle pagination page change', async ({ page }) => {
    // Mock page 2 response
    await page.route('**/api/v2/workflows?*page=2*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({
          data: {
            workflows: [
              {
                id: 'wf-003',
                name: 'Test Workflow 3',
                status: 'pending',
                phase: 'Pending',
                created_at: '2026-05-07T11:00:00Z',
              },
            ],
            total: 42,
            page: 2,
            per_page: 20,
          },
        }),
      });
    });

    // Click next page
    const nextButton = page.locator('.ant-pagination-next');
    await nextButton.click();

    // Wait for new data
    await page.waitForTimeout(1000);

    // Should show page 2 data
    await expect(page.getByText('Test Workflow 3')).toBeVisible();
  });
});

test.describe('Workflow Monitor Page - v1 API Fallback', () => {
  test.beforeEach(async ({ page }) => {
    // Mock v2 API unavailable
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.abort('failed');
    });

    // Mock v1 API response
    await page.route('**/api/v1/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV1WorkflowsResponse),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');
  });

  test('should fall back to v1 API when v2 unavailable', async ({ page }) => {
    // Wait for API detection
    await page.waitForTimeout(1000);

    // Should NOT show v2 indicator
    const v2Indicator = page.getByText(/v2 API 已启用/i);
    await expect(v2Indicator).not.toBeVisible();
  });

  test('should display workflows using v1 API', async ({ page }) => {
    // Check workflows are still displayed
    await expect(page.getByText('Test Workflow 1')).toBeVisible();
    await expect(page.getByText('Test Workflow 2')).toBeVisible();
  });

  test('should use client-side pagination', async ({ page }) => {
    // Check total count shows v1 data
    const totalText = page.getByText(/Total 10 workflows/i);
    await expect(totalText).toBeVisible();
  });

  test('should NOT show delete button (v1 mode)', async ({ page }) => {
    await page.waitForTimeout(500);

    // Delete button should not be visible in v1 mode
    const deleteButtons = page.getByRole('button', { name: /delete/i });
    const count = await deleteButtons.count();
    expect(count).toBe(0);
  });

  test('should show standard status tags (not enhanced)', async ({ page }) => {
    // Check for standard tag format
    const statusTag = page.locator('.ant-tag').first();
    await expect(statusTag).toBeVisible();
  });
});

test.describe('Workflow Monitor Page - Error Handling', () => {
  test('should show error message when API fails', async ({ page }) => {
    // Mock v2 detection success
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    // Mock API error
    await page.route('**/api/v2/workflows*', async (route) => {
      await route.fulfill({
        status: 500,
        body: JSON.stringify({ error: 'Internal Server Error' }),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');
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

    await page.route('**/api/v2/workflows*', async (route) => {
      if (errorOnFirstCall) {
        errorOnFirstCall = false;
        await route.fulfill({
          status: 500,
          body: JSON.stringify({ error: 'Server Error' }),
        });
      } else {
        await route.fulfill({
          status: 200,
          body: JSON.stringify(mockV2WorkflowsResponse),
        });
      }
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForTimeout(1000);

    // Click refresh/retry
    const refreshButton = page.getByRole('button', { name: /refresh/i });
    await refreshButton.click();

    await page.waitForTimeout(1000);

    // Should show workflows after retry
    await expect(page.getByText('Test Workflow 1')).toBeVisible();
  });
});

test.describe('Workflow Monitor Page - Auto-Refresh', () => {
  test('should auto-refresh every 5 seconds', async ({ page }) => {
    let requestCount = 0;

    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route('**/api/v2/workflows*', async (route) => {
      requestCount++;
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowsResponse),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');

    const initialRequests = requestCount;

    // Wait for auto-refresh (5 seconds + buffer)
    await page.waitForTimeout(6000);

    // Should have made at least one more request
    expect(requestCount).toBeGreaterThan(initialRequests);
  });
});

test.describe('Workflow Monitor Page - Statistics', () => {
  test('should display correct statistics', async ({ page }) => {
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route('**/api/v2/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify(mockV2WorkflowsResponse),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForTimeout(1000);

    // Check statistics cards
    const totalCard = page.getByText(/Total Workflows/i);
    await expect(totalCard).toBeVisible();

    const runningCard = page.getByText(/Running/i).first();
    await expect(runningCard).toBeVisible();

    const succeededCard = page.getByText(/Succeeded/i).first();
    await expect(succeededCard).toBeVisible();
  });
});
