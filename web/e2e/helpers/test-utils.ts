import { Page } from '@playwright/test';

/**
 * Test utilities for E2E tests
 */

/**
 * Mock v2 API as available
 */
export async function mockV2ApiAvailable(page: Page) {
  await page.route('**/api/v2/public/templates', async (route) => {
    await route.fulfill({
      status: 200,
      body: JSON.stringify({ templates: [] }),
    });
  });
}

/**
 * Mock v2 API as unavailable
 */
export async function mockV2ApiUnavailable(page: Page) {
  await page.route('**/api/v2/public/templates', async (route) => {
    await route.abort('failed');
  });
}

/**
 * Mock WebSocket connection
 */
export async function mockWebSocketConnection(page: Page, workflowId: string) {
  // Mock WebSocket endpoint
  await page.route(`**/api/v2/ws/workflows/${workflowId}`, async (route) => {
    // WebSocket connections can't be fully mocked in Playwright
    // But we can simulate the REST endpoint that checks availability
    await route.fulfill({
      status: 101, // Switching Protocols
      headers: {
        'Upgrade': 'websocket',
        'Connection': 'Upgrade',
      },
    });
  });
}

/**
 * Wait for v2 API detection
 */
export async function waitForV2Detection(page: Page, timeout: number = 2000) {
  await page.waitForTimeout(timeout);
}

/**
 * Mock workflow list response
 */
export interface MockWorkflow {
  id: string;
  name: string;
  status: string;
  phase?: string;
  created_at?: string;
  updated_at?: string;
}

export async function mockWorkflowListV2(
  page: Page,
  workflows: MockWorkflow[],
  total?: number
) {
  await page.route('**/api/v2/workflows*', async (route) => {
    await route.fulfill({
      status: 200,
      body: JSON.stringify({
        data: {
          workflows,
          total: total || workflows.length,
          page: 1,
          per_page: 20,
        },
      }),
    });
  });
}

export async function mockWorkflowListV1(page: Page, workflows: MockWorkflow[]) {
  await page.route('**/api/v1/workflows*', async (route) => {
    await route.fulfill({
      status: 200,
      body: JSON.stringify({
        workflows,
        total: workflows.length,
      }),
    });
  });
}

/**
 * Mock workflow detail response
 */
export async function mockWorkflowDetailV2(
  page: Page,
  workflowId: string,
  workflow: MockWorkflow,
  steps: any[] = []
) {
  await page.route(`**/api/v2/workflows/${workflowId}`, async (route) => {
    await route.fulfill({
      status: 200,
      body: JSON.stringify({
        data: { workflow },
      }),
    });
  });

  await page.route(`**/api/v2/workflows/${workflowId}/steps`, async (route) => {
    await route.fulfill({
      status: 200,
      body: JSON.stringify({
        data: { steps, total: steps.length },
      }),
    });
  });
}

/**
 * Get request count for a specific endpoint
 */
export function createRequestCounter(page: Page, urlPattern: string) {
  let count = 0;

  page.route(urlPattern, async (route) => {
    count++;
    await route.continue();
  });

  return {
    getCount: () => count,
    reset: () => { count = 0; },
  };
}

/**
 * Simulate network delay
 */
export async function mockWithDelay(
  page: Page,
  urlPattern: string,
  delayMs: number,
  responseBody: any
) {
  await page.route(urlPattern, async (route) => {
    await new Promise(resolve => setTimeout(resolve, delayMs));
    await route.fulfill({
      status: 200,
      body: JSON.stringify(responseBody),
    });
  });
}

/**
 * Mock API error
 */
export async function mockApiError(
  page: Page,
  urlPattern: string,
  statusCode: number = 500,
  errorMessage: string = 'Internal Server Error'
) {
  await page.route(urlPattern, async (route) => {
    await route.fulfill({
      status: statusCode,
      body: JSON.stringify({ error: errorMessage }),
    });
  });
}

/**
 * Check if element has animation
 */
export async function hasAnimation(page: Page, selector: string) {
  return await page.evaluate((sel) => {
    const element = document.querySelector(sel);
    if (!element) return false;
    const styles = window.getComputedStyle(element);
    return styles.animationName !== 'none';
  }, selector);
}

/**
 * Take screenshot with timestamp
 */
export async function takeTimestampedScreenshot(page: Page, name: string) {
  const timestamp = new Date().toISOString().replace(/[:.]/g, '-');
  await page.screenshot({
    path: `test-results/screenshots/${name}-${timestamp}.png`,
    fullPage: true,
  });
}
