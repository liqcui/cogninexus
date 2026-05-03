import { test, expect } from '@playwright/test';

/**
 * Performance Benchmarks: v1 vs v2 API
 *
 * Measures and compares performance metrics between v1 and v2 APIs
 */

const WORKFLOW_MONITOR_URL = '/dashboard/workflows/monitor';
const WORKFLOW_DETAIL_URL = '/dashboard/workflows/wf-test-001/dag';

// Performance thresholds
const THRESHOLDS = {
  PAGE_LOAD_V1: 3000, // 3 seconds
  PAGE_LOAD_V2: 2000, // 2 seconds (30% faster target)
  API_RESPONSE_V1: 500, // 500ms
  API_RESPONSE_V2: 350, // 350ms (30% faster target)
  TIME_TO_INTERACTIVE_V1: 4000, // 4 seconds
  TIME_TO_INTERACTIVE_V2: 2500, // 2.5 seconds (37% faster target)
};

interface PerformanceMetrics {
  pageLoadTime: number;
  apiResponseTime: number;
  timeToInteractive: number;
  networkRequests: number;
  totalDataTransferred: number;
  domNodeCount: number;
  memoryUsage: number;
}

/**
 * Measure page load performance
 */
async function measurePageLoad(
  testName: string,
  setupFn: (page: any) => Promise<void>
): Promise<PerformanceMetrics> {
  return await test.step(`Measure ${testName}`, async () => {
    const { chromium } = await import('@playwright/test');
    const browser = await chromium.launch();
    const context = await browser.newContext();
    const page = await context.newPage();

    const metrics: PerformanceMetrics = {
      pageLoadTime: 0,
      apiResponseTime: 0,
      timeToInteractive: 0,
      networkRequests: 0,
      totalDataTransferred: 0,
      domNodeCount: 0,
      memoryUsage: 0,
    };

    // Track API response time
    let apiStartTime = 0;
    page.on('request', (request) => {
      if (request.url().includes('/api/')) {
        apiStartTime = Date.now();
        metrics.networkRequests++;
      }
    });

    page.on('response', async (response) => {
      if (response.url().includes('/api/') && apiStartTime > 0) {
        metrics.apiResponseTime = Date.now() - apiStartTime;

        // Track data transferred
        const headers = response.headers();
        const contentLength = headers['content-length'];
        if (contentLength) {
          metrics.totalDataTransferred += parseInt(contentLength, 10);
        }
      }
    });

    // Setup mocks
    await setupFn(page);

    // Measure page load time
    const startTime = Date.now();
    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');
    metrics.pageLoadTime = Date.now() - startTime;

    // Measure time to interactive
    const tti = await page.evaluate(() => {
      return new Promise<number>((resolve) => {
        // Wait for main thread to be idle
        const checkIdle = () => {
          if (document.readyState === 'complete') {
            setTimeout(() => resolve(performance.now()), 100);
          } else {
            requestAnimationFrame(checkIdle);
          }
        };
        checkIdle();
      });
    });
    metrics.timeToInteractive = tti;

    // Measure DOM nodes
    metrics.domNodeCount = await page.evaluate(() => {
      return document.querySelectorAll('*').length;
    });

    // Measure memory usage (if available)
    const jsHeap = await page.evaluate(() => {
      return (performance as any).memory?.usedJSHeapSize || 0;
    });
    metrics.memoryUsage = jsHeap;

    await browser.close();

    return metrics;
  });
}

test.describe('Performance Benchmarks: v1 vs v2 API', () => {
  let v1Metrics: PerformanceMetrics;
  let v2Metrics: PerformanceMetrics;

  test('Benchmark: Workflow Monitor Page - v1 API', async ({ page }) => {
    v1Metrics = await measurePageLoad('v1 API', async (p) => {
      // Mock v2 unavailable (force v1)
      await p.route('**/api/v2/public/templates', async (route: any) => {
        await route.abort('failed');
      });

      // Mock v1 API
      await p.route('**/api/v1/workflows*', async (route: any) => {
        const workflows = Array.from({ length: 20 }, (_, i) => ({
          id: `wf-${i}`,
          name: `Workflow ${i}`,
          status: i % 3 === 0 ? 'Running' : i % 3 === 1 ? 'Succeeded' : 'Failed',
          created_at: new Date().toISOString(),
        }));

        await route.fulfill({
          status: 200,
          body: JSON.stringify({ workflows, total: 100 }),
        });
      });
    });

    console.log('v1 Metrics:', v1Metrics);

    // Verify v1 meets baseline thresholds
    expect(v1Metrics.pageLoadTime).toBeLessThan(THRESHOLDS.PAGE_LOAD_V1);
    expect(v1Metrics.apiResponseTime).toBeLessThan(THRESHOLDS.API_RESPONSE_V1);
    expect(v1Metrics.timeToInteractive).toBeLessThan(THRESHOLDS.TIME_TO_INTERACTIVE_V1);
  });

  test('Benchmark: Workflow Monitor Page - v2 API', async ({ page }) => {
    v2Metrics = await measurePageLoad('v2 API', async (p) => {
      // Mock v2 available
      await p.route('**/api/v2/public/templates', async (route: any) => {
        await route.fulfill({
          status: 200,
          body: JSON.stringify({ templates: [] }),
        });
      });

      // Mock v2 API with pagination
      await p.route('**/api/v2/workflows*', async (route: any) => {
        const workflows = Array.from({ length: 20 }, (_, i) => ({
          id: `wf-${i}`,
          name: `Workflow ${i}`,
          status: i % 3 === 0 ? 'running' : i % 3 === 1 ? 'completed' : 'failed',
          phase: i % 3 === 0 ? 'Running' : i % 3 === 1 ? 'Succeeded' : 'Failed',
          workflow_type: 'benchmark',
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
        }));

        await route.fulfill({
          status: 200,
          body: JSON.stringify({
            data: { workflows, total: 100, page: 1, per_page: 20 },
          }),
        });
      });
    });

    console.log('v2 Metrics:', v2Metrics);

    // Verify v2 meets improved thresholds
    expect(v2Metrics.pageLoadTime).toBeLessThan(THRESHOLDS.PAGE_LOAD_V2);
    expect(v2Metrics.apiResponseTime).toBeLessThan(THRESHOLDS.API_RESPONSE_V2);
    expect(v2Metrics.timeToInteractive).toBeLessThan(THRESHOLDS.TIME_TO_INTERACTIVE_V2);
  });

  test('Compare: v2 should be faster than v1', async () => {
    test.skip(!v1Metrics || !v2Metrics, 'Metrics not collected');

    console.log('\n=== Performance Comparison ===');
    console.log(`Page Load Time: v1=${v1Metrics.pageLoadTime}ms, v2=${v2Metrics.pageLoadTime}ms`);
    console.log(`API Response: v1=${v1Metrics.apiResponseTime}ms, v2=${v2Metrics.apiResponseTime}ms`);
    console.log(`Time to Interactive: v1=${v1Metrics.timeToInteractive}ms, v2=${v2Metrics.timeToInteractive}ms`);
    console.log(`Network Requests: v1=${v1Metrics.networkRequests}, v2=${v2Metrics.networkRequests}`);
    console.log(`Data Transferred: v1=${v1Metrics.totalDataTransferred}B, v2=${v2Metrics.totalDataTransferred}B`);
    console.log(`DOM Nodes: v1=${v1Metrics.domNodeCount}, v2=${v2Metrics.domNodeCount}`);
    console.log(`Memory Usage: v1=${(v1Metrics.memoryUsage / 1024 / 1024).toFixed(2)}MB, v2=${(v2Metrics.memoryUsage / 1024 / 1024).toFixed(2)}MB`);

    // Calculate improvements
    const pageLoadImprovement = ((v1Metrics.pageLoadTime - v2Metrics.pageLoadTime) / v1Metrics.pageLoadTime * 100).toFixed(1);
    const apiImprovement = ((v1Metrics.apiResponseTime - v2Metrics.apiResponseTime) / v1Metrics.apiResponseTime * 100).toFixed(1);
    const ttiImprovement = ((v1Metrics.timeToInteractive - v2Metrics.timeToInteractive) / v1Metrics.timeToInteractive * 100).toFixed(1);

    console.log('\n=== Improvements ===');
    console.log(`Page Load Time: ${pageLoadImprovement}% faster`);
    console.log(`API Response: ${apiImprovement}% faster`);
    console.log(`Time to Interactive: ${ttiImprovement}% faster`);

    // Verify improvements meet targets (30% faster)
    expect(parseFloat(pageLoadImprovement)).toBeGreaterThan(20); // At least 20% improvement
    expect(parseFloat(apiImprovement)).toBeGreaterThan(20);
    expect(parseFloat(ttiImprovement)).toBeGreaterThan(20);

    // v2 should use fewer network requests (pagination)
    expect(v2Metrics.networkRequests).toBeLessThanOrEqual(v1Metrics.networkRequests);
  });
});

test.describe('Network Usage Benchmarks', () => {
  test('Measure: Network bandwidth for large dataset', async ({ page }) => {
    let v1DataTransferred = 0;
    let v2DataTransferred = 0;

    // Test with 100 workflows
    const workflows = Array.from({ length: 100 }, (_, i) => ({
      id: `wf-${i}`,
      name: `Workflow ${i}`,
      status: 'running',
      phase: 'Running',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }));

    // Measure v1 (returns all 100)
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.abort('failed');
    });

    page.on('response', async (response) => {
      if (response.url().includes('/api/v1/workflows')) {
        const body = await response.text();
        v1DataTransferred = body.length;
      }
    });

    await page.route('**/api/v1/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({ workflows, total: 100 }),
      });
    });

    await page.goto(WORKFLOW_MONITOR_URL);
    await page.waitForLoadState('networkidle');

    console.log(`v1 Data Transferred: ${(v1DataTransferred / 1024).toFixed(2)} KB`);

    // Measure v2 (returns 20 with pagination)
    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    page.on('response', async (response) => {
      if (response.url().includes('/api/v2/workflows')) {
        const body = await response.text();
        v2DataTransferred = body.length;
      }
    });

    await page.route('**/api/v2/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({
          data: {
            workflows: workflows.slice(0, 20), // Only first page
            total: 100,
            page: 1,
            per_page: 20,
          },
        }),
      });
    });

    await page.reload();
    await page.waitForLoadState('networkidle');

    console.log(`v2 Data Transferred: ${(v2DataTransferred / 1024).toFixed(2)} KB`);

    const reduction = ((v1DataTransferred - v2DataTransferred) / v1DataTransferred * 100).toFixed(1);
    console.log(`Network Bandwidth Reduction: ${reduction}%`);

    // v2 should transfer significantly less data (60-80% reduction)
    expect(v2DataTransferred).toBeLessThan(v1DataTransferred * 0.5);
    expect(parseFloat(reduction)).toBeGreaterThan(50); // At least 50% reduction
  });
});

test.describe('WebSocket Performance', () => {
  test('Measure: WebSocket connection overhead', async ({ page }) => {
    let wsConnectionTime = 0;
    let pollingOverhead = 0;

    await page.route('**/api/v2/public/templates', async (route) => {
      await route.fulfill({ status: 200, body: JSON.stringify({ templates: [] }) });
    });

    await page.route('**/api/v2/workflows*', async (route) => {
      await route.fulfill({
        status: 200,
        body: JSON.stringify({
          data: { workflows: [], total: 0, page: 1, per_page: 20 },
        }),
      });
    });

    // Measure WebSocket connection time
    const wsStartTime = Date.now();
    await page.goto(`/dashboard/workflows/wf-001/dag`);
    await page.waitForLoadState('networkidle');

    // Wait for WebSocket indicator (or timeout)
    try {
      await page.waitForSelector('text=/实时更新|Live/i', { timeout: 3000 });
      wsConnectionTime = Date.now() - wsStartTime;
    } catch {
      // WebSocket failed, using polling
      wsConnectionTime = -1;
    }

    console.log(`WebSocket Connection Time: ${wsConnectionTime}ms`);

    // Measure polling overhead (5 seconds worth of requests)
    let pollingRequests = 0;
    page.on('request', (request) => {
      if (request.url().includes('/api/')) {
        pollingRequests++;
      }
    });

    await page.waitForTimeout(5000);

    console.log(`Polling Requests (5s): ${pollingRequests}`);

    // WebSocket should connect quickly
    if (wsConnectionTime > 0) {
      expect(wsConnectionTime).toBeLessThan(2000); // < 2 seconds
    }

    // Polling should make ~1 request per 5 seconds
    expect(pollingRequests).toBeLessThan(3); // Allow some buffer
  });
});
