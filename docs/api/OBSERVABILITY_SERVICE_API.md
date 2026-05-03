# Observability Service API Reference

**Version**: v0.3.0
**Base URL**: `http://localhost:8086` (Development) | `https://api.cogninexus.io` (Production via Gateway)
**Status**: Production Ready
**Port**: 8086

---

## Overview

Observability Service is a consolidated service combining two modules:
- **Monitor Module**: Metrics collection, alerting, and notification management
- **Dashboard Module**: Real-time statistics and visualization data

All endpoints use **JSON** for request/response format.

---

## Table of Contents

1. [Authentication](#authentication)
2. [Monitor Module API](#monitor-module-api)
   - [Metrics Endpoints](#metrics-endpoints)
   - [Alert Rules](#alert-rules)
   - [Alerts](#alerts)
   - [Notification Channels](#notification-channels)
   - [System Health](#system-health)
3. [Dashboard Module API](#dashboard-module-api)
4. [Error Responses](#error-responses)
5. [SDK Examples](#sdk-examples)

---

## Authentication

All endpoints require JWT authentication. Include the token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

### Token Information
- Tokens are issued by Platform Service (port 8091)
- Access Token expires in 15 minutes
- Refresh Token expires in 7 days

---

## Monitor Module API

### Metrics Endpoints

#### POST /api/v1/metrics/query

🔒 **Protected** - Execute custom PromQL query.

**Request:**
```json
{
  "query": "rate(http_requests_total[5m])",
  "time": "2026-05-05T10:00:00Z",
  "timeout": "30s"
}
```

**Query Types:**
- **Instant Query**: Single point-in-time value
- **Range Query**: Time series over a range

**Request (Range Query):**
```json
{
  "query": "gpu_utilization{job='dcgm-exporter'}",
  "start": "2026-05-05T09:00:00Z",
  "end": "2026-05-05T10:00:00Z",
  "step": "15s"
}
```

**Response:** `200 OK`
```json
{
  "results": {
    "resultType": "vector",
    "result": [
      {
        "metric": {
          "__name__": "http_requests_total",
          "job": "api-server",
          "status": "200"
        },
        "value": [1683291600, "42.5"]
      }
    ]
  }
}
```

**PromQL Examples:**
```promql
# GPU utilization
avg(DCGM_FI_DEV_GPU_UTIL)

# Memory usage by node
sum by (node) (node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes)

# Request rate by service
rate(http_requests_total{service="job-manager"}[5m])

# Error rate
sum(rate(http_requests_total{status=~"5.."}[5m]))
```

**Errors:**
- `400`: Invalid PromQL query
- `408`: Query timeout
- `500`: Prometheus unavailable

---

#### GET /api/v1/metrics/gpu

🔒 **Protected** - Get GPU metrics summary.

**Query Parameters:**
- `node_id` (optional): Filter by specific GPU node

**Example:**
```
GET /api/v1/metrics/gpu?node_id=gpu-node-1
```

**Response:** `200 OK`
```json
{
  "metrics": {
    "total_gpus": 16,
    "gpus_in_use": 10,
    "average_utilization": 67.5,
    "average_memory_used": 75.2,
    "average_temperature": 68.5,
    "average_power_usage": 185.3,
    "by_node": [
      {
        "node_id": "gpu-node-1",
        "node_name": "cn-gpu-1",
        "gpu_count": 8,
        "utilization": 72.3,
        "memory_used_percent": 80.5,
        "temperature": 70.2,
        "power_usage_watts": 195.5,
        "timestamp": "2026-05-05T10:00:00Z"
      }
    ]
  },
  "timestamp": "2026-05-05T10:00:00Z"
}
```

**Metrics Collected (via DCGM Exporter):**
- `DCGM_FI_DEV_GPU_UTIL` - GPU utilization (%)
- `DCGM_FI_DEV_MEM_COPY_UTIL` - Memory utilization (%)
- `DCGM_FI_DEV_GPU_TEMP` - GPU temperature (°C)
- `DCGM_FI_DEV_POWER_USAGE` - Power usage (Watts)
- `DCGM_FI_DEV_FB_USED` - Frame buffer used (MB)

---

#### GET /api/v1/metrics/system

🔒 **Protected** - Get system-level metrics.

**Response:** `200 OK`
```json
{
  "metrics": {
    "cpu": {
      "usage_percent": 45.2,
      "cores": 64,
      "load_average": [2.5, 2.3, 2.1]
    },
    "memory": {
      "total_bytes": 274877906944,
      "used_bytes": 165726543257,
      "available_bytes": 109151363687,
      "usage_percent": 60.3
    },
    "disk": {
      "total_bytes": 1099511627776,
      "used_bytes": 549755813888,
      "available_bytes": 549755813888,
      "usage_percent": 50.0
    },
    "network": {
      "bytes_sent": 1234567890,
      "bytes_received": 9876543210,
      "packets_sent": 1234567,
      "packets_received": 7654321
    },
    "node_count": 4,
    "pod_count": 87
  },
  "timestamp": "2026-05-05T10:00:00Z"
}
```

---

#### GET /api/v1/metrics/service/:name

🔒 **Protected** - Get service-specific metrics.

**Path Parameters:**
- `name`: Service name (e.g., `job-manager`, `gpu-resource`, `workflow`)

**Example:**
```
GET /api/v1/metrics/service/job-manager
```

**Response:** `200 OK`
```json
{
  "service": "job-manager",
  "metrics": {
    "request_rate": 125.5,
    "error_rate": 0.02,
    "average_latency_ms": 45.3,
    "p95_latency_ms": 120.5,
    "p99_latency_ms": 250.8,
    "active_connections": 42,
    "cpu_usage_percent": 35.2,
    "memory_usage_mb": 512.5,
    "uptime_seconds": 3600
  },
  "timestamp": "2026-05-05T10:00:00Z"
}
```

**Available Services:**
- `platform-service`
- `observability-service`
- `gpu-resource-service`
- `job-manager-service`
- `scheduler-service`
- `workflow-service`
- `billing-service`

---

### Alert Rules

#### POST /api/v1/alert-rules

🔒 **Protected** - Create alert rule.

**Request:**
```json
{
  "name": "High GPU Temperature",
  "description": "Alert when GPU temperature exceeds 80°C",
  "severity": "warning",
  "metric": "DCGM_FI_DEV_GPU_TEMP",
  "condition": ">",
  "threshold": 80,
  "duration": "5m",
  "labels": {
    "component": "gpu",
    "team": "infrastructure"
  },
  "notification_channels": ["slack-alerts", "email-ops"],
  "enabled": true
}
```

**Severity Levels:**
- `info`: Informational
- `warning`: Warning (non-critical)
- `error`: Error (requires attention)
- `critical`: Critical (immediate action required)

**Condition Operators:**
- `>`: Greater than
- `>=`: Greater than or equal
- `<`: Less than
- `<=`: Less than or equal
- `==`: Equal
- `!=`: Not equal

**Response:** `201 Created`
```json
{
  "id": "rule_12345",
  "name": "High GPU Temperature",
  "severity": "warning",
  "metric": "DCGM_FI_DEV_GPU_TEMP",
  "condition": ">",
  "threshold": 80,
  "duration": "5m",
  "enabled": true,
  "created_at": "2026-05-05T10:00:00Z"
}
```

**Common Alert Rules:**
```json
// High Memory Usage
{
  "name": "High Memory Usage",
  "metric": "node_memory_MemAvailable_bytes",
  "condition": "<",
  "threshold": 1073741824,  // 1GB
  "duration": "5m"
}

// High Error Rate
{
  "name": "High API Error Rate",
  "metric": "rate(http_requests_total{status=~\"5..\"}[5m])",
  "condition": ">",
  "threshold": 0.05,  // 5%
  "duration": "2m"
}

// GPU Offline
{
  "name": "GPU Device Offline",
  "metric": "up{job='dcgm-exporter'}",
  "condition": "==",
  "threshold": 0,
  "duration": "1m"
}
```

**Errors:**
- `400`: Invalid metric or condition
- `409`: Alert rule name already exists

---

#### GET /api/v1/alert-rules

🔒 **Protected** - List all alert rules.

**Query Parameters:**
- `limit`, `offset`: Pagination
- `severity`: Filter by severity
- `enabled`: Filter by enabled status (true/false)

**Example:**
```
GET /api/v1/alert-rules?severity=critical&enabled=true
```

**Response:** `200 OK`
```json
{
  "rules": [
    {
      "id": "rule_12345",
      "name": "High GPU Temperature",
      "severity": "warning",
      "metric": "DCGM_FI_DEV_GPU_TEMP",
      "threshold": 80,
      "enabled": true,
      "firing_count": 2,
      "last_triggered": "2026-05-05T09:45:00Z"
    }
  ],
  "total": 1
}
```

---

#### GET /api/v1/alert-rules/:id

🔒 **Protected** - Get alert rule details.

**Response:** `200 OK`
```json
{
  "id": "rule_12345",
  "name": "High GPU Temperature",
  "description": "Alert when GPU temperature exceeds 80°C",
  "severity": "warning",
  "metric": "DCGM_FI_DEV_GPU_TEMP",
  "condition": ">",
  "threshold": 80,
  "duration": "5m",
  "labels": {
    "component": "gpu",
    "team": "infrastructure"
  },
  "notification_channels": ["slack-alerts", "email-ops"],
  "enabled": true,
  "firing_count": 2,
  "last_triggered": "2026-05-05T09:45:00Z",
  "created_at": "2026-05-05T08:00:00Z",
  "updated_at": "2026-05-05T09:00:00Z"
}
```

---

#### PATCH /api/v1/alert-rules/:id

🔒 **Protected** - Update alert rule.

**Request:**
```json
{
  "threshold": 85,
  "enabled": false,
  "notification_channels": ["slack-alerts"]
}
```

**Response:** `200 OK`

---

#### DELETE /api/v1/alert-rules/:id

🔒 **Protected** - Delete alert rule.

**Response:** `204 No Content`

---

### Alerts

#### GET /api/v1/alerts

🔒 **Protected** - List active and historical alerts.

**Query Parameters:**
- `limit`, `offset`: Pagination
- `status`: Filter by status (`firing`, `resolved`, `acknowledged`)
- `severity`: Filter by severity
- `rule_id`: Filter by alert rule ID
- `start_time`, `end_time`: Time range filter

**Example:**
```
GET /api/v1/alerts?status=firing&severity=critical
```

**Response:** `200 OK`
```json
{
  "alerts": [
    {
      "id": "alert_67890",
      "rule_id": "rule_12345",
      "rule_name": "High GPU Temperature",
      "severity": "warning",
      "status": "firing",
      "message": "GPU temperature is 82°C (threshold: 80°C)",
      "labels": {
        "gpu_id": "GPU-0",
        "node": "gpu-node-1"
      },
      "value": 82,
      "threshold": 80,
      "started_at": "2026-05-05T09:45:00Z",
      "resolved_at": null,
      "acknowledged_at": null,
      "acknowledged_by": null
    }
  ],
  "total": 1
}
```

**Alert Statuses:**
- `firing`: Alert is currently active
- `acknowledged`: Alert acknowledged by operator
- `resolved`: Alert condition no longer met

---

#### GET /api/v1/alerts/:id

🔒 **Protected** - Get alert details.

**Response:** `200 OK`
```json
{
  "id": "alert_67890",
  "rule_id": "rule_12345",
  "rule_name": "High GPU Temperature",
  "severity": "warning",
  "status": "firing",
  "message": "GPU temperature is 82°C (threshold: 80°C)",
  "labels": {
    "gpu_id": "GPU-0",
    "node": "gpu-node-1",
    "component": "gpu"
  },
  "value": 82,
  "threshold": 80,
  "started_at": "2026-05-05T09:45:00Z",
  "resolved_at": null,
  "acknowledged_at": null,
  "acknowledged_by": null,
  "notification_sent": true,
  "history": [
    {
      "timestamp": "2026-05-05T09:45:00Z",
      "action": "triggered",
      "value": 82
    },
    {
      "timestamp": "2026-05-05T09:50:00Z",
      "action": "notification_sent",
      "channels": ["slack-alerts", "email-ops"]
    }
  ]
}
```

---

#### POST /api/v1/alerts/:id/acknowledge

🔒 **Protected** - Acknowledge alert.

**Request:**
```json
{
  "note": "Investigating GPU cooling issue"
}
```

**Response:** `200 OK`
```json
{
  "id": "alert_67890",
  "status": "acknowledged",
  "acknowledged_at": "2026-05-05T10:00:00Z",
  "acknowledged_by": "usr_12345",
  "note": "Investigating GPU cooling issue"
}
```

**Effect:**
- Stops sending duplicate notifications
- Marks alert as "under investigation"
- Does not silence the alert (will fire again if condition persists)

---

#### GET /api/v1/alerts/statistics

🔒 **Protected** - Get alert statistics.

**Query Parameters:**
- `period`: Time period (`24h`, `7d`, `30d`, `90d`)

**Example:**
```
GET /api/v1/alerts/statistics?period=7d
```

**Response:** `200 OK`
```json
{
  "period": "7d",
  "total_alerts": 45,
  "firing": 3,
  "acknowledged": 2,
  "resolved": 40,
  "by_severity": {
    "info": 10,
    "warning": 25,
    "error": 8,
    "critical": 2
  },
  "top_rules": [
    {
      "rule_id": "rule_12345",
      "rule_name": "High GPU Temperature",
      "count": 12
    }
  ],
  "average_resolution_time": "15m30s",
  "start_time": "2026-04-28T10:00:00Z",
  "end_time": "2026-05-05T10:00:00Z"
}
```

---

### Notification Channels

#### POST /api/v1/notification-channels

🔒 **Protected** - Create notification channel.

**Request (Slack):**
```json
{
  "name": "slack-alerts",
  "type": "slack",
  "config": {
    "webhook_url": "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX",
    "channel": "#alerts",
    "username": "CogniNexus Monitor"
  },
  "enabled": true
}
```

**Request (Email):**
```json
{
  "name": "email-ops",
  "type": "email",
  "config": {
    "recipients": ["ops@example.com", "oncall@example.com"],
    "smtp_host": "smtp.example.com",
    "smtp_port": 587,
    "username": "alerts@example.com"
  },
  "enabled": true
}
```

**Request (Webhook):**
```json
{
  "name": "webhook-pagerduty",
  "type": "webhook",
  "config": {
    "url": "https://events.pagerduty.com/v2/enqueue",
    "method": "POST",
    "headers": {
      "Authorization": "Token token=YOUR_INTEGRATION_KEY"
    }
  },
  "enabled": true
}
```

**Request (DingTalk):**
```json
{
  "name": "dingtalk-team",
  "type": "dingtalk",
  "config": {
    "webhook_url": "https://oapi.dingtalk.com/robot/send?access_token=XXXX",
    "secret": "SEC1234567890",
    "at_mobiles": ["13800138000"]
  },
  "enabled": true
}
```

**Supported Channel Types:**
- `slack`: Slack webhooks
- `email`: SMTP email
- `webhook`: Custom HTTP webhooks
- `dingtalk`: DingTalk (钉钉)
- `wechat`: WeChat Work (企业微信)
- `pagerduty`: PagerDuty integration

**Response:** `201 Created`
```json
{
  "id": "channel_123",
  "name": "slack-alerts",
  "type": "slack",
  "enabled": true,
  "created_at": "2026-05-05T10:00:00Z"
}
```

---

#### GET /api/v1/notification-channels

🔒 **Protected** - List notification channels.

**Response:** `200 OK`
```json
{
  "channels": [
    {
      "id": "channel_123",
      "name": "slack-alerts",
      "type": "slack",
      "enabled": true,
      "last_used": "2026-05-05T09:50:00Z",
      "success_count": 42,
      "failure_count": 1
    }
  ],
  "total": 1
}
```

---

#### DELETE /api/v1/notification-channels/:id

🔒 **Protected** - Delete notification channel.

**Response:** `204 No Content`

**Errors:**
- `409`: Channel is referenced by active alert rules

---

### System Health

#### GET /api/v1/health

Get monitoring system health status.

**Response:** `200 OK`
```json
{
  "status": "healthy",
  "components": {
    "prometheus": {
      "status": "healthy",
      "url": "http://prometheus:9090",
      "response_time_ms": 15
    },
    "database": {
      "status": "healthy",
      "connections": 5,
      "max_connections": 100
    },
    "alert_evaluator": {
      "status": "running",
      "rules_evaluated": 25,
      "last_evaluation": "2026-05-05T10:00:00Z"
    }
  },
  "timestamp": "2026-05-05T10:00:00Z"
}
```

**Component Statuses:**
- `healthy`: Operating normally
- `degraded`: Partial functionality
- `unhealthy`: Not operational

---

## Dashboard Module API

### GET /api/v1/dashboard/stats

🔒 **Protected** - Get real-time dashboard statistics.

**Response:** `200 OK`
```json
{
  "total_gpus": 16,
  "available_gpus": 6,
  "running_jobs": 8,
  "active_workflows": 3,
  "timestamp": "2026-05-05T10:00:00Z"
}
```

**Data Sources:**
- GPU stats: Direct database queries to `gpus` table
- Job stats: Direct database queries to `jobs` table
- Workflow stats: Direct database queries to `workflows` table

**Performance:**
- **Response time**: < 100ms (direct database queries)
- **Cache**: 30-second TTL at API Gateway level
- **No inter-service calls**: All data from single database

**Compared to Old Architecture:**
- Old: Dashboard → HTTP → GPU Service (150ms)
- Old: Dashboard → HTTP → Job Service (120ms)
- Old: Dashboard → HTTP → Workflow Service (130ms)
- **Total old latency**: ~400ms
- **New latency**: ~80ms (80% improvement)

---

## Error Responses

All error responses follow this format:

```json
{
  "error": {
    "code": "METRIC_QUERY_FAILED",
    "message": "Failed to execute PromQL query",
    "details": {
      "query": "invalid_metric{",
      "reason": "parse error"
    }
  }
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `INVALID_REQUEST` | Malformed request or invalid parameters |
| 401 | `UNAUTHORIZED` | Missing or invalid authentication token |
| 403 | `FORBIDDEN` | Insufficient permissions |
| 404 | `NOT_FOUND` | Resource not found |
| 408 | `QUERY_TIMEOUT` | Metrics query timeout |
| 409 | `CONFLICT` | Resource conflict (e.g., duplicate name) |
| 500 | `INTERNAL_ERROR` | Server error |
| 503 | `PROMETHEUS_UNAVAILABLE` | Prometheus/VictoriaMetrics unavailable |

---

## Rate Limiting

- **Metrics queries**: 60 requests/minute per user
- **Alert operations**: 30 requests/minute per user
- **Dashboard stats**: Unlimited (cached at gateway)

Rate limit headers:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 55
X-RateLimit-Reset: 1683291660
```

---

## SDK Examples

### JavaScript/TypeScript

```typescript
import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8000/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Set auth token
api.defaults.headers.common['Authorization'] = `Bearer ${token}`;

// Get dashboard stats
const getDashboardStats = async () => {
  const { data } = await api.get('/dashboard/stats');
  return data;
};

// Query GPU metrics
const getGPUMetrics = async () => {
  const { data } = await api.get('/metrics/gpu');
  return data.metrics;
};

// Execute custom PromQL
const queryMetrics = async (query: string) => {
  const { data } = await api.post('/metrics/query', {
    query,
    time: new Date().toISOString(),
  });
  return data.results;
};

// Create alert rule
const createAlertRule = async (rule: AlertRule) => {
  const { data } = await api.post('/alert-rules', rule);
  return data;
};

// List active alerts
const getActiveAlerts = async () => {
  const { data } = await api.get('/alerts?status=firing');
  return data.alerts;
};

// Acknowledge alert
const acknowledgeAlert = async (alertId: string, note: string) => {
  const { data } = await api.post(`/alerts/${alertId}/acknowledge`, {
    note,
  });
  return data;
};
```

### Python

```python
import requests
from datetime import datetime

class ObservabilityClient:
    def __init__(self, base_url='http://localhost:8000/api/v1', token=None):
        self.base_url = base_url
        self.token = token
        self.headers = {
            'Content-Type': 'application/json',
            'Authorization': f'Bearer {token}'
        }

    def get_dashboard_stats(self):
        """Get dashboard statistics"""
        response = requests.get(
            f'{self.base_url}/dashboard/stats',
            headers=self.headers
        )
        response.raise_for_status()
        return response.json()

    def get_gpu_metrics(self, node_id=None):
        """Get GPU metrics"""
        params = {'node_id': node_id} if node_id else {}
        response = requests.get(
            f'{self.base_url}/metrics/gpu',
            headers=self.headers,
            params=params
        )
        response.raise_for_status()
        return response.json()['metrics']

    def query_metrics(self, query, time=None):
        """Execute PromQL query"""
        payload = {
            'query': query,
            'time': time or datetime.utcnow().isoformat() + 'Z'
        }
        response = requests.post(
            f'{self.base_url}/metrics/query',
            headers=self.headers,
            json=payload
        )
        response.raise_for_status()
        return response.json()['results']

    def create_alert_rule(self, name, metric, condition, threshold, **kwargs):
        """Create alert rule"""
        payload = {
            'name': name,
            'metric': metric,
            'condition': condition,
            'threshold': threshold,
            **kwargs
        }
        response = requests.post(
            f'{self.base_url}/alert-rules',
            headers=self.headers,
            json=payload
        )
        response.raise_for_status()
        return response.json()

    def get_active_alerts(self):
        """Get active alerts"""
        response = requests.get(
            f'{self.base_url}/alerts',
            headers=self.headers,
            params={'status': 'firing'}
        )
        response.raise_for_status()
        return response.json()['alerts']

    def acknowledge_alert(self, alert_id, note):
        """Acknowledge alert"""
        payload = {'note': note}
        response = requests.post(
            f'{self.base_url}/alerts/{alert_id}/acknowledge',
            headers=self.headers,
            json=payload
        )
        response.raise_for_status()
        return response.json()

# Usage
client = ObservabilityClient(token='your-jwt-token')

# Dashboard stats
stats = client.get_dashboard_stats()
print(f"GPUs available: {stats['available_gpus']}/{stats['total_gpus']}")

# GPU metrics
gpu_metrics = client.get_gpu_metrics()
print(f"Average GPU utilization: {gpu_metrics['average_utilization']}%")

# Custom query
results = client.query_metrics('avg(DCGM_FI_DEV_GPU_UTIL)')

# Create alert
rule = client.create_alert_rule(
    name='High GPU Temp',
    metric='DCGM_FI_DEV_GPU_TEMP',
    condition='>',
    threshold=80,
    severity='warning',
    duration='5m'
)

# Active alerts
alerts = client.get_active_alerts()
for alert in alerts:
    print(f"{alert['severity']}: {alert['message']}")
```

### Curl Examples

```bash
# Get dashboard stats
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8000/api/v1/dashboard/stats

# Get GPU metrics
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8000/api/v1/metrics/gpu

# Query metrics
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"avg(DCGM_FI_DEV_GPU_UTIL)"}' \
  http://localhost:8000/api/v1/metrics/query

# Create alert rule
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High GPU Temperature",
    "metric": "DCGM_FI_DEV_GPU_TEMP",
    "condition": ">",
    "threshold": 80,
    "severity": "warning",
    "duration": "5m"
  }' \
  http://localhost:8000/api/v1/alert-rules

# List active alerts
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8000/api/v1/alerts?status=firing"

# Acknowledge alert
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"note":"Investigating cooling issue"}' \
  http://localhost:8000/api/v1/alerts/alert_67890/acknowledge
```

---

## Changelog

### v0.3.0 (2026-05-05)
- ✅ Consolidated monitor and dashboard services
- ✅ 20 total endpoints (19 monitor + 1 dashboard)
- ✅ Direct database queries for dashboard (80% latency reduction)
- ✅ Prometheus/VictoriaMetrics integration
- ✅ DCGM GPU metrics collection
- ✅ Multi-channel notifications (Slack, Email, Webhook, DingTalk)
- ✅ Background alert evaluation loop (30s interval)

### v0.2.0 (2026-04-01)
- Initial separate services (monitor, dashboard)

---

## Support

- **Documentation**: [Observability Service Consolidation](../architecture/OBSERVABILITY_SERVICE_CONSOLIDATION.md)
- **Kubernetes Deployment**: [deployments/kubernetes/base/observability-service.yaml](../../deployments/kubernetes/base/observability-service.yaml)
- **Helm Chart**: [deployments/helm/cogninexus/templates/observability-service-deployment.yaml](../../deployments/helm/cogninexus/templates/observability-service-deployment.yaml)
- **Issues**: https://github.com/liqcui/cogninexus/issues
- **API Playground**: http://localhost:8086/swagger (Coming Soon)
