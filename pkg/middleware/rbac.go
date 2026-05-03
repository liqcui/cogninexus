package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Role 角色定义
type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleAdmin      Role = "admin"
	RoleDeveloper  Role = "developer"
	RoleOperator   Role = "operator"
	RoleViewer     Role = "viewer"
)

// Permission 权限定义
type Permission string

const (
	// 工作流权限
	PermissionWorkflowView    Permission = "workflow:view"
	PermissionWorkflowCreate  Permission = "workflow:create"
	PermissionWorkflowEdit    Permission = "workflow:edit"
	PermissionWorkflowDelete  Permission = "workflow:delete"
	PermissionWorkflowExecute Permission = "workflow:execute"

	// GPU权限
	PermissionGPUView      Permission = "gpu:view"
	PermissionGPUAllocate  Permission = "gpu:allocate"
	PermissionGPURelease   Permission = "gpu:release"
	PermissionGPUConfigure Permission = "gpu:configure"

	// 监控权限
	PermissionMonitoringView        Permission = "monitoring:view"
	PermissionMonitoringManageRules Permission = "monitoring:manage_rules"
	PermissionMonitoringExport      Permission = "monitoring:export"

	// 计费权限
	PermissionBillingView   Permission = "billing:view"
	PermissionBillingExport Permission = "billing:export"
	PermissionBillingManage Permission = "billing:manage"

	// AI洞察权限
	PermissionAIInsightsView   Permission = "ai_insights:view"
	PermissionAIInsightsExport Permission = "ai_insights:export"

	// 报告权限
	PermissionReportsView             Permission = "reports:view"
	PermissionReportsGenerate         Permission = "reports:generate"
	PermissionReportsManageTemplates  Permission = "reports:manage_templates"
	PermissionReportsManageScheduled  Permission = "reports:manage_scheduled"
	PermissionReportsExport           Permission = "reports:export"

	// AI助手权限
	PermissionAIAssistantUse Permission = "ai_assistant:use"

	// 系统设置权限
	PermissionSettingsView Permission = "settings:view"
	PermissionSettingsEdit Permission = "settings:edit"

	// 用户管理权限
	PermissionUsersView   Permission = "users:view"
	PermissionUsersManage Permission = "users:manage"
)

// RolePermissions 角色权限映射
var RolePermissions = map[Role][]Permission{
	RoleSuperAdmin: {
		// 超级管理员拥有所有权限
		PermissionWorkflowView, PermissionWorkflowCreate, PermissionWorkflowEdit, PermissionWorkflowDelete, PermissionWorkflowExecute,
		PermissionGPUView, PermissionGPUAllocate, PermissionGPURelease, PermissionGPUConfigure,
		PermissionMonitoringView, PermissionMonitoringManageRules, PermissionMonitoringExport,
		PermissionBillingView, PermissionBillingExport, PermissionBillingManage,
		PermissionAIInsightsView, PermissionAIInsightsExport,
		PermissionReportsView, PermissionReportsGenerate, PermissionReportsManageTemplates, PermissionReportsManageScheduled, PermissionReportsExport,
		PermissionAIAssistantUse,
		PermissionSettingsView, PermissionSettingsEdit,
		PermissionUsersView, PermissionUsersManage,
	},
	RoleAdmin: {
		PermissionWorkflowView, PermissionWorkflowCreate, PermissionWorkflowEdit, PermissionWorkflowDelete, PermissionWorkflowExecute,
		PermissionGPUView, PermissionGPUAllocate, PermissionGPURelease, PermissionGPUConfigure,
		PermissionMonitoringView, PermissionMonitoringManageRules, PermissionMonitoringExport,
		PermissionBillingView, PermissionBillingExport, PermissionBillingManage,
		PermissionAIInsightsView, PermissionAIInsightsExport,
		PermissionReportsView, PermissionReportsGenerate, PermissionReportsManageTemplates, PermissionReportsManageScheduled, PermissionReportsExport,
		PermissionAIAssistantUse,
		PermissionSettingsView, PermissionSettingsEdit,
		PermissionUsersView,
	},
	RoleDeveloper: {
		PermissionWorkflowView, PermissionWorkflowCreate, PermissionWorkflowEdit, PermissionWorkflowExecute,
		PermissionGPUView, PermissionGPUAllocate, PermissionGPURelease,
		PermissionMonitoringView,
		PermissionBillingView,
		PermissionAIInsightsView,
		PermissionReportsView, PermissionReportsGenerate,
		PermissionAIAssistantUse,
		PermissionSettingsView,
	},
	RoleOperator: {
		PermissionWorkflowView, PermissionWorkflowExecute,
		PermissionGPUView, PermissionGPUAllocate, PermissionGPURelease,
		PermissionMonitoringView, PermissionMonitoringManageRules, PermissionMonitoringExport,
		PermissionBillingView,
		PermissionAIInsightsView,
		PermissionReportsView, PermissionReportsGenerate,
		PermissionAIAssistantUse,
		PermissionSettingsView,
	},
	RoleViewer: {
		PermissionWorkflowView,
		PermissionGPUView,
		PermissionMonitoringView,
		PermissionBillingView,
		PermissionAIInsightsView,
		PermissionReportsView,
		PermissionAIAssistantUse,
		PermissionSettingsView,
	},
}

// UserClaims 用户声明
type UserClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     Role   `json:"role"`
	TenantID string `json:"tenant_id"`
}

// RequirePermission 权限检查中间件
func RequirePermission(permissions ...Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文获取用户信息（假设已经通过JWT中间件设置）
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"message": "authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(*UserClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid_user_claims",
				"message": "invalid user information",
			})
			c.Abort()
			return
		}

		// 检查用户角色的权限
		hasPermission := checkPermissions(user.Role, permissions)
		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
				"message": "insufficient permissions",
				"required_permissions": permissions,
				"user_role": user.Role,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRoleType 角色检查中间件 (uses Role type)
func RequireRoleType(allowedRoles ...Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"message": "authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(*UserClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid_user_claims",
				"message": "invalid user information",
			})
			c.Abort()
			return
		}

		// 检查角色
		hasRole := false
		for _, role := range allowedRoles {
			if user.Role == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
				"message": "insufficient role",
				"required_roles": allowedRoles,
				"user_role": user.Role,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// checkPermissions 检查用户角色是否拥有所需权限
func checkPermissions(userRole Role, requiredPermissions []Permission) bool {
	rolePermissions, ok := RolePermissions[userRole]
	if !ok {
		return false
	}

	// 构建权限集合
	permissionSet := make(map[Permission]bool)
	for _, perm := range rolePermissions {
		permissionSet[perm] = true
	}

	// 检查所有必需权限
	for _, required := range requiredPermissions {
		if !permissionSet[required] {
			return false
		}
	}

	return true
}

// HasPermission 检查用户是否拥有指定权限
func HasPermission(user *UserClaims, permission Permission) bool {
	return checkPermissions(user.Role, []Permission{permission})
}

// HasAnyPermission 检查用户是否拥有任一指定权限
func HasAnyPermission(user *UserClaims, permissions ...Permission) bool {
	rolePermissions, ok := RolePermissions[user.Role]
	if !ok {
		return false
	}

	permissionSet := make(map[Permission]bool)
	for _, perm := range rolePermissions {
		permissionSet[perm] = true
	}

	for _, required := range permissions {
		if permissionSet[required] {
			return true
		}
	}

	return false
}

// GetUserPermissions 获取用户的所有权限
func GetUserPermissions(user *UserClaims) []Permission {
	permissions, ok := RolePermissions[user.Role]
	if !ok {
		return []Permission{}
	}
	return permissions
}

// IsAdmin 检查是否为管理员
func IsAdmin(user *UserClaims) bool {
	return user.Role == RoleAdmin || user.Role == RoleSuperAdmin
}

// IsSuperAdmin 检查是否为超级管理员
func IsSuperAdmin(user *UserClaims) bool {
	return user.Role == RoleSuperAdmin
}

// ParseRoleFromString 从字符串解析角色
func ParseRoleFromString(s string) (Role, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "super_admin", "superadmin":
		return RoleSuperAdmin, nil
	case "admin":
		return RoleAdmin, nil
	case "developer", "dev":
		return RoleDeveloper, nil
	case "operator", "ops":
		return RoleOperator, nil
	case "viewer", "view":
		return RoleViewer, nil
	default:
		return "", ErrInvalidRole
	}
}

// ErrInvalidRole 无效角色错误
var ErrInvalidRole = gin.Error{
	Err:  http.ErrNotSupported,
	Type: gin.ErrorTypeBind,
	Meta: "invalid role",
}
