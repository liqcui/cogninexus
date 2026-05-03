# Platform Service API Reference

**Version**: v0.2.0
**Base URL**: `http://localhost:8081` (Development) | `https://api.cogninexus.io` (Production via Gateway)
**Status**: Production Ready

---

## Overview

Platform Service is a consolidated service combining three modules:
- **Auth Module**: Authentication & Authorization
- **Tenant Module**: Multi-tenant & User Management
- **Settings Module**: System Configuration

All endpoints use **JSON** for request/response format.

---

## Authentication

Most endpoints require JWT authentication. Include the token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

### Token Lifecycle

- **Access Token**: Expires in 15 minutes
- **Refresh Token**: Expires in 7 days
- **Auto-refresh**: Frontend automatically refreshes tokens before expiry

---

## Auth Module API

### POST /api/v1/auth/register

Register a new user and create a tenant.

**Request:**
```json
{
  "username": "alice",
  "email": "alice@example.com",
  "password": "SecurePass123!",
  "tenant_name": "Alice Corporation"
}
```

**Response:** `201 Created`
```json
{
  "user": {
    "id": "usr_12345",
    "username": "alice",
    "email": "alice@example.com",
    "tenant_id": "tnt_67890",
    "created_at": "2026-05-05T10:00:00Z"
  },
  "tenant": {
    "id": "tnt_67890",
    "name": "Alice Corporation",
    "created_at": "2026-05-05T10:00:00Z"
  },
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 900
}
```

**Errors:**
- `400`: Invalid request (weak password, invalid email)
- `409`: User already exists

---

### POST /api/v1/auth/login

Authenticate user and receive access tokens.

**Request:**
```json
{
  "username": "alice",
  "password": "SecurePass123!"
}
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "usr_12345",
    "username": "alice",
    "email": "alice@example.com",
    "tenant_id": "tnt_67890",
    "role": "admin"
  }
}
```

**Errors:**
- `400`: Invalid request
- `401`: Invalid credentials
- `429`: Too many failed attempts

---

### POST /api/v1/auth/refresh

Refresh access token using refresh token.

**Request:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

**Errors:**
- `401`: Invalid or expired refresh token

---

### POST /api/v1/auth/logout

🔒 **Protected** - Logout current user and invalidate tokens.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "message": "logout successful"
}
```

**Errors:**
- `401`: Invalid or missing token

---

### GET /api/v1/auth/me

🔒 **Protected** - Get current authenticated user information.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "id": "usr_12345",
  "username": "alice",
  "email": "alice@example.com",
  "tenant_id": "tnt_67890",
  "tenant_name": "Alice Corporation",
  "role": "admin",
  "permissions": ["read", "write", "admin"],
  "created_at": "2026-05-05T10:00:00Z",
  "updated_at": "2026-05-05T10:00:00Z"
}
```

**Errors:**
- `401`: Invalid or missing token

---

## Tenant Module API

### GET /api/v1/tenants

🔒 **Protected** - List all tenants (admin only).

**Query Parameters:**
- `limit` (optional): Number of results (default: 20, max: 100)
- `offset` (optional): Pagination offset (default: 0)
- `search` (optional): Search by name

**Example:**
```
GET /api/v1/tenants?limit=10&offset=0&search=corp
```

**Response:** `200 OK`
```json
{
  "tenants": [
    {
      "id": "tnt_67890",
      "name": "Alice Corporation",
      "description": "Enterprise tenant",
      "status": "active",
      "created_at": "2026-05-05T10:00:00Z",
      "user_count": 15,
      "resource_quota": {
        "max_gpus": 10,
        "max_users": 50
      }
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

---

### POST /api/v1/tenants

🔒 **Protected** - Create a new tenant (admin only).

**Request:**
```json
{
  "name": "Beta Corporation",
  "description": "Development tenant",
  "resource_quota": {
    "max_gpus": 5,
    "max_users": 20
  }
}
```

**Response:** `201 Created`
```json
{
  "tenant": {
    "id": "tnt_11111",
    "name": "Beta Corporation",
    "description": "Development tenant",
    "status": "active",
    "resource_quota": {
      "max_gpus": 5,
      "max_users": 20
    },
    "created_at": "2026-05-05T11:00:00Z"
  },
  "message": "Tenant created successfully"
}
```

**Errors:**
- `400`: Invalid request
- `409`: Tenant name already exists
- `403`: Permission denied

---

### GET /api/v1/tenants/:id

🔒 **Protected** - Get tenant details.

**Response:** `200 OK`
```json
{
  "tenant": {
    "id": "tnt_67890",
    "name": "Alice Corporation",
    "description": "Enterprise tenant",
    "status": "active",
    "resource_quota": {
      "max_gpus": 10,
      "max_users": 50
    },
    "current_usage": {
      "gpus_in_use": 3,
      "users": 15,
      "jobs_running": 5
    },
    "created_at": "2026-05-05T10:00:00Z",
    "updated_at": "2026-05-05T10:00:00Z"
  }
}
```

**Errors:**
- `404`: Tenant not found
- `403`: Permission denied

---

### PATCH /api/v1/tenants/:id

🔒 **Protected** - Update tenant (admin only).

**Request:**
```json
{
  "name": "Alice Corp Updated",
  "description": "Updated description",
  "resource_quota": {
    "max_gpus": 20,
    "max_users": 100
  }
}
```

**Response:** `200 OK`
```json
{
  "tenant": {
    "id": "tnt_67890",
    "name": "Alice Corp Updated",
    "description": "Updated description",
    "updated_at": "2026-05-05T12:00:00Z"
  },
  "message": "Tenant updated successfully"
}
```

---

### GET /api/v1/tenants/:id/statistics

🔒 **Protected** - Get tenant usage statistics.

**Response:** `200 OK`
```json
{
  "tenant_id": "tnt_67890",
  "total_users": 15,
  "active_users": 12,
  "total_jobs": 150,
  "running_jobs": 5,
  "completed_jobs": 140,
  "failed_jobs": 5,
  "gpu_usage": {
    "total_allocated": 10,
    "currently_in_use": 3,
    "utilization_percent": 30
  },
  "billing": {
    "total_cost": 5420.50,
    "current_month": 320.00
  },
  "period": {
    "start": "2026-05-01T00:00:00Z",
    "end": "2026-05-05T23:59:59Z"
  }
}
```

---

## User Management API

### GET /api/v1/users

🔒 **Protected** - List users in current tenant.

**Query Parameters:**
- `limit`, `offset`, `search`, `role`

**Response:** `200 OK`
```json
{
  "users": [
    {
      "id": "usr_12345",
      "username": "alice",
      "email": "alice@example.com",
      "role": "admin",
      "status": "active",
      "created_at": "2026-05-05T10:00:00Z"
    }
  ],
  "total": 15,
  "limit": 20,
  "offset": 0
}
```

---

### POST /api/v1/users

🔒 **Protected** - Create user in current tenant (admin only).

**Request:**
```json
{
  "username": "bob",
  "email": "bob@example.com",
  "password": "SecurePass123!",
  "role": "user"
}
```

**Response:** `201 Created`
```json
{
  "user": {
    "id": "usr_22222",
    "username": "bob",
    "email": "bob@example.com",
    "role": "user",
    "tenant_id": "tnt_67890",
    "created_at": "2026-05-05T13:00:00Z"
  },
  "message": "User created successfully"
}
```

---

### GET /api/v1/users/:id

🔒 **Protected** - Get user details.

### PATCH /api/v1/users/:id

🔒 **Protected** - Update user.

### DELETE /api/v1/users/:id

🔒 **Protected** - Delete user (admin only).

---

## Role Management API

### GET /api/v1/roles

🔒 **Protected** - List roles in current tenant.

**Response:** `200 OK`
```json
{
  "roles": [
    {
      "id": "role_admin",
      "name": "admin",
      "description": "Full administrative access",
      "permissions": ["*"]
    },
    {
      "id": "role_user",
      "name": "user",
      "description": "Standard user access",
      "permissions": ["read", "write"]
    }
  ],
  "total": 2
}
```

---

### POST /api/v1/roles

🔒 **Protected** - Create custom role (admin only).

**Request:**
```json
{
  "name": "developer",
  "description": "Developer role with job management",
  "permissions": ["jobs:read", "jobs:write", "workflows:read", "workflows:write"]
}
```

---

## Invitation API

### POST /api/v1/invitations

🔒 **Protected** - Invite user to tenant (admin only).

**Request:**
```json
{
  "email": "charlie@example.com",
  "role": "user",
  "message": "Join our team!"
}
```

**Response:** `201 Created`
```json
{
  "invitation": {
    "id": "inv_33333",
    "email": "charlie@example.com",
    "role": "user",
    "status": "pending",
    "expires_at": "2026-05-12T13:00:00Z",
    "invitation_link": "https://cogninexus.io/invite/inv_33333"
  },
  "message": "Invitation sent successfully"
}
```

---

### POST /api/v1/invitations/accept

Accept invitation and create user account.

**Request:**
```json
{
  "invitation_id": "inv_33333",
  "username": "charlie",
  "password": "SecurePass123!"
}
```

**Response:** `200 OK`
```json
{
  "user": {
    "id": "usr_44444",
    "username": "charlie",
    "email": "charlie@example.com",
    "tenant_id": "tnt_67890",
    "role": "user"
  },
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "message": "Invitation accepted successfully"
}
```

---

## Settings Module API

### GET /api/v1/settings/llm-providers

🔒 **Protected** - List all LLM providers.

**Response:** `200 OK`
```json
{
  "providers": [
    {
      "id": "deepseek-chat",
      "name": "DeepSeek Chat",
      "provider": "deepseek",
      "model": "deepseek-chat",
      "base_url": "https://api.deepseek.com",
      "temperature": 0.7,
      "max_tokens": 4096,
      "timeout": 60,
      "enabled": true,
      "is_default": true,
      "estimated_response_time": "2-5s"
    },
    {
      "id": "ollama-llama3",
      "name": "Local Llama 3",
      "provider": "local",
      "model": "llama3",
      "base_url": "http://localhost:11434",
      "temperature": 0.7,
      "max_tokens": 2048,
      "timeout": 30,
      "enabled": true,
      "is_default": false,
      "estimated_response_time": "1-3s"
    }
  ]
}
```

---

### GET /api/v1/settings/llm-providers/:id

🔒 **Protected** - Get specific LLM provider.

**Response:** `200 OK`
```json
{
  "id": "deepseek-chat",
  "name": "DeepSeek Chat",
  "provider": "deepseek",
  "model": "deepseek-chat",
  "api_key": "sk-***hidden***",
  "base_url": "https://api.deepseek.com",
  "temperature": 0.7,
  "max_tokens": 4096,
  "timeout": 60,
  "enabled": true,
  "is_default": true,
  "description": "Primary LLM for workflow generation",
  "created_at": "2026-05-01T00:00:00Z",
  "updated_at": "2026-05-05T10:00:00Z"
}
```

---

### POST /api/v1/settings/llm-providers

🔒 **Protected** - Create new LLM provider (admin only).

**Request:**
```json
{
  "name": "Claude Sonnet",
  "provider": "anthropic",
  "model": "claude-sonnet-4",
  "api_key": "sk-ant-xxxxx",
  "base_url": "https://api.anthropic.com",
  "temperature": 0.7,
  "max_tokens": 8192,
  "timeout": 90,
  "enabled": true,
  "description": "Anthropic Claude for complex reasoning"
}
```

**Response:** `201 Created`
```json
{
  "id": "anthropic-claude-sonnet",
  "name": "Claude Sonnet",
  "provider": "anthropic",
  "model": "claude-sonnet-4",
  "created_at": "2026-05-05T14:00:00Z"
}
```

**Validation:**
- `name`: Required, 1-100 characters
- `provider`: Required, one of: openai, anthropic, deepseek, local
- `model`: Required
- `temperature`: 0.0-2.0
- `max_tokens`: 1-100000
- `timeout`: 1-300 seconds

---

### PUT /api/v1/settings/llm-providers/:id

🔒 **Protected** - Update LLM provider (admin only).

**Request:**
```json
{
  "name": "DeepSeek Chat Updated",
  "temperature": 0.8,
  "max_tokens": 8192,
  "enabled": true
}
```

**Response:** `200 OK`

---

### DELETE /api/v1/settings/llm-providers/:id

🔒 **Protected** - Delete LLM provider (admin only).

**Response:** `204 No Content`

**Errors:**
- `400`: Cannot delete default provider
- `404`: Provider not found
- `403`: Permission denied

---

### POST /api/v1/settings/llm-providers/:id/set-default

🔒 **Protected** - Set provider as default (admin only).

**Response:** `200 OK`
```json
{
  "id": "ollama-llama3",
  "is_default": true,
  "message": "Provider set as default"
}
```

---

## Error Responses

All error responses follow this format:

```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Invalid email format",
    "details": {
      "field": "email",
      "value": "invalid-email"
    }
  }
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `INVALID_REQUEST` | Malformed request body or parameters |
| 401 | `UNAUTHORIZED` | Missing or invalid authentication token |
| 403 | `FORBIDDEN` | Insufficient permissions |
| 404 | `NOT_FOUND` | Resource not found |
| 409 | `CONFLICT` | Resource already exists |
| 429 | `RATE_LIMIT_EXCEEDED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |
| 503 | `SERVICE_UNAVAILABLE` | Service temporarily unavailable |

---

## Rate Limiting

Platform Service implements rate limiting to prevent abuse:

- **Authentication endpoints**: 5 requests/minute per IP
- **General endpoints**: 100 requests/second per user
- **LLM provider operations**: 10 requests/minute per tenant

Rate limit headers:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1683291600
```

---

## Pagination

List endpoints support pagination:

**Request:**
```
GET /api/v1/users?limit=20&offset=40
```

**Response:**
```json
{
  "users": [...],
  "total": 150,
  "limit": 20,
  "offset": 40,
  "has_more": true
}
```

---

## Webhooks (Coming Soon)

Platform Service will support webhooks for:
- User registration
- Tenant creation
- Role changes
- LLM provider updates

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

// Login
const login = async (username: string, password: string) => {
  const { data } = await api.post('/auth/login', {
    username,
    password,
  });

  // Store tokens
  localStorage.setItem('access_token', data.access_token);
  localStorage.setItem('refresh_token', data.refresh_token);

  return data.user;
};

// Get current user
const getCurrentUser = async (token: string) => {
  const { data } = await api.get('/auth/me', {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  return data;
};

// List LLM providers
const listLLMProviders = async (token: string) => {
  const { data } = await api.get('/settings/llm-providers', {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  return data.providers;
};
```

### Python

```python
import requests

class PlatformClient:
    def __init__(self, base_url='http://localhost:8000/api/v1'):
        self.base_url = base_url
        self.token = None

    def login(self, username, password):
        response = requests.post(
            f'{self.base_url}/auth/login',
            json={'username': username, 'password': password}
        )
        response.raise_for_status()
        data = response.json()
        self.token = data['access_token']
        return data['user']

    def get_current_user(self):
        response = requests.get(
            f'{self.base_url}/auth/me',
            headers={'Authorization': f'Bearer {self.token}'}
        )
        response.raise_for_status()
        return response.json()

    def list_llm_providers(self):
        response = requests.get(
            f'{self.base_url}/settings/llm-providers',
            headers={'Authorization': f'Bearer {self.token}'}
        )
        response.raise_for_status()
        return response.json()['providers']

# Usage
client = PlatformClient()
user = client.login('alice', 'SecurePass123!')
providers = client.list_llm_providers()
```

---

## Changelog

### v0.2.0 (2026-05-05)
- ✅ Consolidated auth, tenant, and settings services
- ✅ All 28 endpoints functional
- ✅ JWT authentication with auto-refresh
- ✅ Multi-tenant support with RBAC
- ✅ LLM provider management

### v0.1.0 (2026-04-01)
- Initial separate services (auth, tenant, settings)

---

## Support

- **Documentation**: [Platform Service Consolidation](../architecture/PLATFORM_SERVICE_CONSOLIDATION.md)
- **Issues**: https://github.com/liqcui/cogninexus/issues
- **API Playground**: http://localhost:8081/swagger (Coming Soon)
