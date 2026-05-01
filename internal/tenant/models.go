package tenant

import (
	"time"
)

// Tenant represents a tenant organization
type Tenant struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	DisplayName     string    `json:"display_name"`
	Description     string    `json:"description"`
	ContactEmail    string    `json:"contact_email"`
	ContactPhone    string    `json:"contact_phone"`
	Status          string    `json:"status"` // active, suspended, deleted
	GPUQuota        int       `json:"gpu_quota"`
	StorageQuotaGB  int       `json:"storage_quota_gb"`
	UserLimit       int       `json:"user_limit"`
	Settings        string    `json:"settings"` // JSON settings
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// User represents a user in the system
type User struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	FullName    string    `json:"full_name"`
	PhoneNumber string    `json:"phone_number"`
	Status      string    `json:"status"` // active, inactive, locked
	Roles       []string  `json:"roles"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Role represents a role in the RBAC system
type Role struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Permission represents a permission in the system
type Permission struct {
	ID          string `json:"id"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	Description string `json:"description"`
}

// UserRole represents the many-to-many relationship between users and roles
type UserRole struct {
	UserID    string    `json:"user_id"`
	RoleID    string    `json:"role_id"`
	AssignedBy string   `json:"assigned_by"`
	AssignedAt time.Time `json:"assigned_at"`
}

// RolePermission represents the many-to-many relationship between roles and permissions
type RolePermission struct {
	RoleID       string    `json:"role_id"`
	PermissionID string    `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// TenantInvitation represents an invitation to join a tenant
type TenantInvitation struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	Email     string     `json:"email"`
	RoleID    string     `json:"role_id"`
	Token     string     `json:"token"`
	Status    string     `json:"status"` // pending, accepted, expired, revoked
	InvitedBy string     `json:"invited_by"`
	ExpiresAt time.Time  `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
}

// TenantResourceQuota represents resource quotas for a tenant
type TenantResourceQuota struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	ResourceType     string    `json:"resource_type"` // gpu, cpu, memory, storage
	QuotaLimit       int64     `json:"quota_limit"`
	CurrentUsage     int64     `json:"current_usage"`
	Unit             string    `json:"unit"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CreateTenantRequest represents a request to create a tenant
type CreateTenantRequest struct {
	Name           string `json:"name" binding:"required"`
	DisplayName    string `json:"display_name" binding:"required"`
	Description    string `json:"description"`
	ContactEmail   string `json:"contact_email" binding:"required,email"`
	ContactPhone   string `json:"contact_phone"`
	GPUQuota       int    `json:"gpu_quota"`
	StorageQuotaGB int    `json:"storage_quota_gb"`
	UserLimit      int    `json:"user_limit"`
}

// UpdateTenantRequest represents a request to update a tenant
type UpdateTenantRequest struct {
	DisplayName    string `json:"display_name"`
	Description    string `json:"description"`
	ContactEmail   string `json:"contact_email"`
	ContactPhone   string `json:"contact_phone"`
	GPUQuota       *int   `json:"gpu_quota"`
	StorageQuotaGB *int   `json:"storage_quota_gb"`
	UserLimit      *int   `json:"user_limit"`
	Status         string `json:"status"`
}

// CreateUserRequest represents a request to create a user
type CreateUserRequest struct {
	Username    string   `json:"username" binding:"required"`
	Email       string   `json:"email" binding:"required,email"`
	Password    string   `json:"password" binding:"required,min=8"`
	FullName    string   `json:"full_name" binding:"required"`
	PhoneNumber string   `json:"phone_number"`
	RoleIDs     []string `json:"role_ids"`
}

// UpdateUserRequest represents a request to update a user
type UpdateUserRequest struct {
	Email       string   `json:"email"`
	FullName    string   `json:"full_name"`
	PhoneNumber string   `json:"phone_number"`
	Status      string   `json:"status"`
	RoleIDs     []string `json:"role_ids"`
}

// CreateRoleRequest represents a request to create a role
type CreateRoleRequest struct {
	Name          string   `json:"name" binding:"required"`
	Description   string   `json:"description"`
	PermissionIDs []string `json:"permission_ids"`
}

// UpdateRoleRequest represents a request to update a role
type UpdateRoleRequest struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	PermissionIDs []string `json:"permission_ids"`
}

// InviteUserRequest represents a request to invite a user
type InviteUserRequest struct {
	Email  string `json:"email" binding:"required,email"`
	RoleID string `json:"role_id" binding:"required"`
}

// AcceptInvitationRequest represents a request to accept an invitation
type AcceptInvitationRequest struct {
	Token    string `json:"token" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
}

// ListTenantsRequest represents filters for listing tenants
type ListTenantsRequest struct {
	Status    string `form:"status"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// ListUsersRequest represents filters for listing users
type ListUsersRequest struct {
	Status    string `form:"status"`
	RoleID    string `form:"role_id"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// ListRolesRequest represents filters for listing roles
type ListRolesRequest struct {
	IsSystem  *bool  `form:"is_system"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

// TenantStatistics represents tenant statistics
type TenantStatistics struct {
	TenantID         string  `json:"tenant_id"`
	TotalUsers       int64   `json:"total_users"`
	ActiveUsers      int64   `json:"active_users"`
	TotalRoles       int64   `json:"total_roles"`
	GPUQuota         int     `json:"gpu_quota"`
	GPUUsage         int     `json:"gpu_usage"`
	GPUUtilization   float64 `json:"gpu_utilization"`
	StorageQuotaGB   int     `json:"storage_quota_gb"`
	StorageUsageGB   int64   `json:"storage_usage_gb"`
	StorageUtilization float64 `json:"storage_utilization"`
}

// UserActivity represents user activity summary
type UserActivity struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	TotalLogins int64     `json:"total_logins"`
	LastLoginAt *time.Time `json:"last_login_at"`
	TotalJobs   int64     `json:"total_jobs"`
}

// SetQuotaRequest represents a request to set resource quota
type SetQuotaRequest struct {
	ResourceType string `json:"resource_type" binding:"required"`
	QuotaLimit   int64  `json:"quota_limit" binding:"required"`
	Unit         string `json:"unit"`
}
