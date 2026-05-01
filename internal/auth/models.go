package auth

import "time"

// User represents a user in the system
type User struct {
	ID           string                 `json:"id"`
	Username     string                 `json:"username"`
	Email        string                 `json:"email"`
	PasswordHash string                 `json:"-"` // Never expose password hash
	TenantID     string                 `json:"tenant_id"`
	Status       string                 `json:"status"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	LastLoginAt  *time.Time             `json:"last_login_at,omitempty"`
}

// Tenant represents an organization/tenant
type Tenant struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	ContactEmail   string                 `json:"contact_email"`
	GPUQuota       int                    `json:"gpu_quota"`
	StorageQuotaGB int                    `json:"storage_quota_gb"`
	Status         string                 `json:"status"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// Role represents a user role
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	TenantID    string    `json:"tenant_id,omitempty"`
	IsSystem    bool      `json:"is_system"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Session represents an active user session
type Session struct {
	UserID       string
	Username     string
	TenantID     string
	Roles        []string
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"` // seconds
	TokenType    string    `json:"token_type"`
	User         *UserInfo `json:"user"`
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Username     string `json:"username" binding:"required,min=3,max=64"`
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8"`
	TenantName   string `json:"tenant_name" binding:"required,min=2"`
	ContactEmail string `json:"contact_email" binding:"omitempty,email"`
}

// RegisterResponse represents a registration response
type RegisterResponse struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Message  string `json:"message"`
}

// RefreshRequest represents a token refresh request
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshResponse represents a token refresh response
type RefreshResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // seconds
	TokenType   string `json:"token_type"`
}

// UserInfo represents user information returned in responses
type UserInfo struct {
	ID        string   `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	TenantID  string   `json:"tenant_id"`
	Roles     []string `json:"roles"`
	Status    string   `json:"status"`
	CreatedAt string   `json:"created_at"`
}
