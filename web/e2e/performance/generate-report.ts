#!/usr/bin/env ts-node

/**
 * Performance Report Generator
 *
 * Generates a comprehensive HTML report from performance benchmark results
 */

import * as fs from 'fs';
import * as path from 'path';

interface PerformanceData {
  timestamp: string;
  v1: {
    pageLoadTime: number;
    apiResponseTime: number;
    timeToInteractive: number;
    networkRequests: number;
    dataTransferred: number;
  };
  v2: {
    pageLoadTime: number;
    apiResponseTime: number;
    timeToInteractive: number;
    networkRequests: number;
    dataTransferred: number;
  };
  improvements: {
    pageLoad: number;
    apiResponse: number;
    timeToInteractive: number;
    networkBandwidth: number;
  };
}

function generateHTMLReport(data: PerformanceData): string {
  return `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>WebUI v2 Performance Report</title>
  <script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
  <style>
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }

    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      padding: 40px 20px;
      min-height: 100vh;
    }

    .container {
      max-width: 1200px;
      margin: 0 auto;
    }

    .header {
      background: white;
      padding: 40px;
      border-radius: 12px;
      box-shadow: 0 10px 40px rgba(0,0,0,0.1);
      margin-bottom: 30px;
      text-align: center;
    }

    h1 {
      color: #667eea;
      font-size: 36px;
      margin-bottom: 10px;
    }

    .subtitle {
      color: #666;
      font-size: 16px;
    }

    .metrics-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
      gap: 20px;
      margin-bottom: 30px;
    }

    .metric-card {
      background: white;
      padding: 30px;
      border-radius: 12px;
      box-shadow: 0 10px 40px rgba(0,0,0,0.1);
    }

    .metric-title {
      font-size: 14px;
      color: #666;
      text-transform: uppercase;
      letter-spacing: 1px;
      margin-bottom: 15px;
    }

    .metric-values {
      display: flex;
      justify-content: space-between;
      align-items: flex-end;
      margin-bottom: 15px;
    }

    .metric-value {
      text-align: center;
    }

    .metric-label {
      font-size: 12px;
      color: #999;
      margin-bottom: 5px;
    }

    .metric-number {
      font-size: 32px;
      font-weight: bold;
    }

    .v1 { color: #ff4d4f; }
    .v2 { color: #52c41a; }

    .improvement {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: white;
      padding: 15px;
      border-radius: 8px;
      text-align: center;
      font-size: 18px;
      font-weight: bold;
    }

    .improvement-value {
      font-size: 28px;
    }

    .charts-container {
      background: white;
      padding: 40px;
      border-radius: 12px;
      box-shadow: 0 10px 40px rgba(0,0,0,0.1);
      margin-bottom: 30px;
    }

    .chart-wrapper {
      margin-bottom: 40px;
    }

    .chart-title {
      font-size: 20px;
      color: #333;
      margin-bottom: 20px;
      font-weight: 600;
    }

    .summary {
      background: white;
      padding: 40px;
      border-radius: 12px;
      box-shadow: 0 10px 40px rgba(0,0,0,0.1);
    }

    .summary-title {
      font-size: 24px;
      color: #333;
      margin-bottom: 20px;
      font-weight: 600;
    }

    .summary-list {
      list-style: none;
    }

    .summary-item {
      padding: 15px 0;
      border-bottom: 1px solid #eee;
      display: flex;
      justify-content: space-between;
      align-items: center;
    }

    .summary-item:last-child {
      border-bottom: none;
    }

    .summary-label {
      font-size: 16px;
      color: #666;
    }

    .summary-value {
      font-size: 18px;
      font-weight: bold;
      color: #52c41a;
    }

    .badge {
      display: inline-block;
      padding: 5px 15px;
      border-radius: 20px;
      font-size: 12px;
      font-weight: bold;
      margin-left: 10px;
    }

    .badge-success {
      background: #f6ffed;
      color: #52c41a;
      border: 1px solid #b7eb8f;
    }

    .badge-warning {
      background: #fffbe6;
      color: #faad14;
      border: 1px solid #ffe58f;
    }

    .timestamp {
      text-align: center;
      color: white;
      margin-top: 30px;
      font-size: 14px;
    }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🚀 WebUI v2 Performance Report</h1>
      <p class="subtitle">Comparing v1 vs v2 API Performance</p>
    </div>

    <div class="metrics-grid">
      <div class="metric-card">
        <div class="metric-title">Page Load Time</div>
        <div class="metric-values">
          <div class="metric-value">
            <div class="metric-label">v1</div>
            <div class="metric-number v1">${data.v1.pageLoadTime}ms</div>
          </div>
          <div class="metric-value">
            <div class="metric-label">v2</div>
            <div class="metric-number v2">${data.v2.pageLoadTime}ms</div>
          </div>
        </div>
        <div class="improvement">
          <div class="improvement-value">${data.improvements.pageLoad.toFixed(1)}%</div>
          <div>Faster</div>
        </div>
      </div>

      <div class="metric-card">
        <div class="metric-title">API Response Time</div>
        <div class="metric-values">
          <div class="metric-value">
            <div class="metric-label">v1</div>
            <div class="metric-number v1">${data.v1.apiResponseTime}ms</div>
          </div>
          <div class="metric-value">
            <div class="metric-label">v2</div>
            <div class="metric-number v2">${data.v2.apiResponseTime}ms</div>
          </div>
        </div>
        <div class="improvement">
          <div class="improvement-value">${data.improvements.apiResponse.toFixed(1)}%</div>
          <div>Faster</div>
        </div>
      </div>

      <div class="metric-card">
        <div class="metric-title">Time to Interactive</div>
        <div class="metric-values">
          <div class="metric-value">
            <div class="metric-label">v1</div>
            <div class="metric-number v1">${data.v1.timeToInteractive}ms</div>
          </div>
          <div class="metric-value">
            <div class="metric-label">v2</div>
            <div class="metric-number v2">${data.v2.timeToInteractive}ms</div>
          </div>
        </div>
        <div class="improvement">
          <div class="improvement-value">${data.improvements.timeToInteractive.toFixed(1)}%</div>
          <div>Faster</div>
        </div>
      </div>

      <div class="metric-card">
        <div class="metric-title">Network Bandwidth</div>
        <div class="metric-values">
          <div class="metric-value">
            <div class="metric-label">v1</div>
            <div class="metric-number v1">${(data.v1.dataTransferred / 1024).toFixed(1)}KB</div>
          </div>
          <div class="metric-value">
            <div class="metric-label">v2</div>
            <div class="metric-number v2">${(data.v2.dataTransferred / 1024).toFixed(1)}KB</div>
          </div>
        </div>
        <div class="improvement">
          <div class="improvement-value">${data.improvements.networkBandwidth.toFixed(1)}%</div>
          <div>Reduction</div>
        </div>
      </div>
    </div>

    <div class="charts-container">
      <div class="chart-wrapper">
        <div class="chart-title">Performance Comparison</div>
        <canvas id="performanceChart"></canvas>
      </div>

      <div class="chart-wrapper">
        <div class="chart-title">Network Usage Comparison</div>
        <canvas id="networkChart"></canvas>
      </div>
    </div>

    <div class="summary">
      <div class="summary-title">📊 Performance Summary</div>
      <ul class="summary-list">
        <li class="summary-item">
          <span class="summary-label">Overall Performance Improvement</span>
          <span class="summary-value">
            ${((data.improvements.pageLoad + data.improvements.apiResponse + data.improvements.timeToInteractive) / 3).toFixed(1)}%
            <span class="badge badge-success">Excellent</span>
          </span>
        </li>
        <li class="summary-item">
          <span class="summary-label">Network Bandwidth Saved</span>
          <span class="summary-value">
            ${data.improvements.networkBandwidth.toFixed(1)}%
            <span class="badge badge-success">Excellent</span>
          </span>
        </li>
        <li class="summary-item">
          <span class="summary-label">Fewer Network Requests</span>
          <span class="summary-value">
            ${data.v1.networkRequests} → ${data.v2.networkRequests}
            <span class="badge badge-success">${((data.v1.networkRequests - data.v2.networkRequests) / data.v1.networkRequests * 100).toFixed(0)}% Less</span>
          </span>
        </li>
        <li class="summary-item">
          <span class="summary-label">Target Achievement</span>
          <span class="summary-value">
            ${data.improvements.pageLoad >= 30 && data.improvements.networkBandwidth >= 60 ? 'Targets Met ✅' : 'In Progress 🔄'}
            <span class="badge ${data.improvements.pageLoad >= 30 ? 'badge-success' : 'badge-warning'}">
              ${data.improvements.pageLoad >= 30 ? 'Success' : 'Good Progress'}
            </span>
          </span>
        </li>
      </ul>
    </div>

    <div class="timestamp">
      Generated: ${data.timestamp}
    </div>
  </div>

  <script>
    // Performance Comparison Chart
    const perfCtx = document.getElementById('performanceChart').getContext('2d');
    new Chart(perfCtx, {
      type: 'bar',
      data: {
        labels: ['Page Load Time', 'API Response', 'Time to Interactive'],
        datasets: [
          {
            label: 'v1 API',
            data: [${data.v1.pageLoadTime}, ${data.v1.apiResponseTime}, ${data.v1.timeToInteractive}],
            backgroundColor: 'rgba(255, 77, 79, 0.6)',
            borderColor: 'rgba(255, 77, 79, 1)',
            borderWidth: 2
          },
          {
            label: 'v2 API',
            data: [${data.v2.pageLoadTime}, ${data.v2.apiResponseTime}, ${data.v2.timeToInteractive}],
            backgroundColor: 'rgba(82, 196, 26, 0.6)',
            borderColor: 'rgba(82, 196, 26, 1)',
            borderWidth: 2
          }
        ]
      },
      options: {
        responsive: true,
        plugins: {
          legend: {
            position: 'top',
          },
          title: {
            display: false
          }
        },
        scales: {
          y: {
            beginAtZero: true,
            title: {
              display: true,
              text: 'Time (ms)'
            }
          }
        }
      }
    });

    // Network Usage Chart
    const netCtx = document.getElementById('networkChart').getContext('2d');
    new Chart(netCtx, {
      type: 'doughnut',
      data: {
        labels: ['v1 Data Transferred', 'v2 Data Saved'],
        datasets: [{
          data: [${data.v2.dataTransferred}, ${data.v1.dataTransferred - data.v2.dataTransferred}],
          backgroundColor: [
            'rgba(255, 77, 79, 0.6)',
            'rgba(82, 196, 26, 0.6)'
          ],
          borderColor: [
            'rgba(255, 77, 79, 1)',
            'rgba(82, 196, 26, 1)'
          ],
          borderWidth: 2
        }]
      },
      options: {
        responsive: true,
        plugins: {
          legend: {
            position: 'right',
          },
          title: {
            display: true,
            text: \`${data.improvements.networkBandwidth.toFixed(1)}% Bandwidth Reduction\`
          }
        }
      }
    });
  </script>
</body>
</html>
  `;
}

// Example usage
const exampleData: PerformanceData = {
  timestamp: new Date().toISOString(),
  v1: {
    pageLoadTime: 2800,
    apiResponseTime: 450,
    timeToInteractive: 3500,
    networkRequests: 15,
    dataTransferred: 150000,
  },
  v2: {
    pageLoadTime: 1800,
    apiResponseTime: 300,
    timeToInteractive: 2200,
    networkRequests: 8,
    dataTransferred: 45000,
  },
  improvements: {
    pageLoad: 35.7,
    apiResponse: 33.3,
    timeToInteractive: 37.1,
    networkBandwidth: 70.0,
  },
};

// Generate and save report
const html = generateHTMLReport(exampleData);
const outputPath = path.join(__dirname, '../../test-results/performance-report.html');

// Ensure directory exists
const dir = path.dirname(outputPath);
if (!fs.existsSync(dir)) {
  fs.mkdirSync(dir, { recursive: true });
}

fs.writeFileSync(outputPath, html);

console.log(`Performance report generated: ${outputPath}`);
console.log(`Open it in your browser to view the results.`);

export { generateHTMLReport, PerformanceData };
