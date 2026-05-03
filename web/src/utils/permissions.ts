/**
 * RBAC Permission System
 * 基于角色的访问控制系统
 */

// ============================================================================
// 角色定义
// ============================================================================

export enum Role {
  SUPER_ADMIN = 'super_admin',
  ADMIN = 'admin',
  DEVELOPER = 'developer',
  OPERATOR = 'operator',
  VIEWER = 'viewer',
}

// ============================================================================
// 权限定义
// ============================================================================

export enum Permission {
  // 工作流权限
  WORKFLOW_VIEW = 'workflow:view',
  WORKFLOW_CREATE = 'workflow:create',
  WORKFLOW_EDIT = 'workflow:edit',
  WORKFLOW_DELETE = 'workflow:delete',
  WORKFLOW_EXECUTE = 'workflow:execute',

  // GPU资源权限
  GPU_VIEW = 'gpu:view',
  GPU_ALLOCATE = 'gpu:allocate',
  GPU_RELEASE = 'gpu:release',
  GPU_CONFIGURE = 'gpu:configure',

  // 监控告警权限
  MONITORING_VIEW = 'monitoring:view',
  MONITORING_MANAGE_RULES = 'monitoring:manage_rules',
  MONITORING_EXPORT = 'monitoring:export',

  // 计费权限
  BILLING_VIEW = 'billing:view',
  BILLING_EXPORT = 'billing:export',
  BILLING_MANAGE = 'billing:manage',

  // AI洞察权限
  AI_INSIGHTS_VIEW = 'ai_insights:view',
  AI_INSIGHTS_EXPORT = 'ai_insights:export',

  // 报告权限
  REPORTS_VIEW = 'reports:view',
  REPORTS_GENERATE = 'reports:generate',
  REPORTS_MANAGE_TEMPLATES = 'reports:manage_templates',
  REPORTS_MANAGE_SCHEDULED = 'reports:manage_scheduled',
  REPORTS_EXPORT = 'reports:export',

  // AI助手权限
  AI_ASSISTANT_USE = 'ai_assistant:use',

  // 系统设置权限
  SETTINGS_VIEW = 'settings:view',
  SETTINGS_EDIT = 'settings:edit',

  // 用户管理权限
  USERS_VIEW = 'users:view',
  USERS_MANAGE = 'users:manage',
}

// ============================================================================
// 角色-权限映射
// ============================================================================

export const RolePermissions: Record<Role, Permission[]> = {
  [Role.SUPER_ADMIN]: [
    // 超级管理员拥有所有权限
    ...Object.values(Permission),
  ],

  [Role.ADMIN]: [
    // 管理员权限（除用户管理外的所有权限）
    Permission.WORKFLOW_VIEW,
    Permission.WORKFLOW_CREATE,
    Permission.WORKFLOW_EDIT,
    Permission.WORKFLOW_DELETE,
    Permission.WORKFLOW_EXECUTE,
    Permission.GPU_VIEW,
    Permission.GPU_ALLOCATE,
    Permission.GPU_RELEASE,
    Permission.GPU_CONFIGURE,
    Permission.MONITORING_VIEW,
    Permission.MONITORING_MANAGE_RULES,
    Permission.MONITORING_EXPORT,
    Permission.BILLING_VIEW,
    Permission.BILLING_EXPORT,
    Permission.BILLING_MANAGE,
    Permission.AI_INSIGHTS_VIEW,
    Permission.AI_INSIGHTS_EXPORT,
    Permission.REPORTS_VIEW,
    Permission.REPORTS_GENERATE,
    Permission.REPORTS_MANAGE_TEMPLATES,
    Permission.REPORTS_MANAGE_SCHEDULED,
    Permission.REPORTS_EXPORT,
    Permission.AI_ASSISTANT_USE,
    Permission.SETTINGS_VIEW,
    Permission.SETTINGS_EDIT,
    Permission.USERS_VIEW,
  ],

  [Role.DEVELOPER]: [
    // 开发者权限（工作流、GPU、监控、AI助手）
    Permission.WORKFLOW_VIEW,
    Permission.WORKFLOW_CREATE,
    Permission.WORKFLOW_EDIT,
    Permission.WORKFLOW_EXECUTE,
    Permission.GPU_VIEW,
    Permission.GPU_ALLOCATE,
    Permission.GPU_RELEASE,
    Permission.MONITORING_VIEW,
    Permission.BILLING_VIEW,
    Permission.AI_INSIGHTS_VIEW,
    Permission.REPORTS_VIEW,
    Permission.REPORTS_GENERATE,
    Permission.AI_ASSISTANT_USE,
    Permission.SETTINGS_VIEW,
  ],

  [Role.OPERATOR]: [
    // 运维人员权限（监控、GPU管理、报告）
    Permission.WORKFLOW_VIEW,
    Permission.WORKFLOW_EXECUTE,
    Permission.GPU_VIEW,
    Permission.GPU_ALLOCATE,
    Permission.GPU_RELEASE,
    Permission.MONITORING_VIEW,
    Permission.MONITORING_MANAGE_RULES,
    Permission.MONITORING_EXPORT,
    Permission.BILLING_VIEW,
    Permission.AI_INSIGHTS_VIEW,
    Permission.REPORTS_VIEW,
    Permission.REPORTS_GENERATE,
    Permission.AI_ASSISTANT_USE,
    Permission.SETTINGS_VIEW,
  ],

  [Role.VIEWER]: [
    // 查看者权限（只读）
    Permission.WORKFLOW_VIEW,
    Permission.GPU_VIEW,
    Permission.MONITORING_VIEW,
    Permission.BILLING_VIEW,
    Permission.AI_INSIGHTS_VIEW,
    Permission.REPORTS_VIEW,
    Permission.AI_ASSISTANT_USE,
    Permission.SETTINGS_VIEW,
  ],
};

// ============================================================================
// 权限检查函数
// ============================================================================

export class PermissionChecker {
  private userRole: Role;
  private permissions: Set<Permission>;

  constructor(userRole: Role) {
    this.userRole = userRole;
    this.permissions = new Set(RolePermissions[userRole] || []);
  }

  /**
   * 检查是否拥有指定权限
   */
  hasPermission(permission: Permission): boolean {
    return this.permissions.has(permission);
  }

  /**
   * 检查是否拥有所有指定权限
   */
  hasAllPermissions(...permissions: Permission[]): boolean {
    return permissions.every((p) => this.hasPermission(p));
  }

  /**
   * 检查是否拥有任一指定权限
   */
  hasAnyPermission(...permissions: Permission[]): boolean {
    return permissions.some((p) => this.hasPermission(p));
  }

  /**
   * 获取用户角色
   */
  getRole(): Role {
    return this.userRole;
  }

  /**
   * 检查是否为管理员
   */
  isAdmin(): boolean {
    return this.userRole === Role.ADMIN || this.userRole === Role.SUPER_ADMIN;
  }

  /**
   * 检查是否为超级管理员
   */
  isSuperAdmin(): boolean {
    return this.userRole === Role.SUPER_ADMIN;
  }

  /**
   * 获取所有权限
   */
  getAllPermissions(): Permission[] {
    return Array.from(this.permissions);
  }
}

// ============================================================================
// 功能访问检查
// ============================================================================

export interface FeatureAccess {
  canView: boolean;
  canCreate: boolean;
  canEdit: boolean;
  canDelete: boolean;
  canExport: boolean;
  canManage: boolean;
}

export function getWorkflowAccess(checker: PermissionChecker): FeatureAccess {
  return {
    canView: checker.hasPermission(Permission.WORKFLOW_VIEW),
    canCreate: checker.hasPermission(Permission.WORKFLOW_CREATE),
    canEdit: checker.hasPermission(Permission.WORKFLOW_EDIT),
    canDelete: checker.hasPermission(Permission.WORKFLOW_DELETE),
    canExport: true, // 所有用户都可以导出
    canManage: checker.hasAnyPermission(
      Permission.WORKFLOW_CREATE,
      Permission.WORKFLOW_EDIT,
      Permission.WORKFLOW_DELETE
    ),
  };
}

export function getMonitoringAccess(checker: PermissionChecker): FeatureAccess {
  return {
    canView: checker.hasPermission(Permission.MONITORING_VIEW),
    canCreate: checker.hasPermission(Permission.MONITORING_MANAGE_RULES),
    canEdit: checker.hasPermission(Permission.MONITORING_MANAGE_RULES),
    canDelete: checker.hasPermission(Permission.MONITORING_MANAGE_RULES),
    canExport: checker.hasPermission(Permission.MONITORING_EXPORT),
    canManage: checker.hasPermission(Permission.MONITORING_MANAGE_RULES),
  };
}

export function getBillingAccess(checker: PermissionChecker): FeatureAccess {
  return {
    canView: checker.hasPermission(Permission.BILLING_VIEW),
    canCreate: false,
    canEdit: checker.hasPermission(Permission.BILLING_MANAGE),
    canDelete: false,
    canExport: checker.hasPermission(Permission.BILLING_EXPORT),
    canManage: checker.hasPermission(Permission.BILLING_MANAGE),
  };
}

export function getReportsAccess(checker: PermissionChecker): FeatureAccess {
  return {
    canView: checker.hasPermission(Permission.REPORTS_VIEW),
    canCreate: checker.hasPermission(Permission.REPORTS_GENERATE),
    canEdit: checker.hasPermission(Permission.REPORTS_MANAGE_TEMPLATES),
    canDelete: checker.hasPermission(Permission.REPORTS_MANAGE_TEMPLATES),
    canExport: checker.hasPermission(Permission.REPORTS_EXPORT),
    canManage: checker.hasAnyPermission(
      Permission.REPORTS_MANAGE_TEMPLATES,
      Permission.REPORTS_MANAGE_SCHEDULED
    ),
  };
}

// ============================================================================
// 菜单可见性控制
// ============================================================================

export interface MenuItem {
  key: string;
  path: string;
  requiredPermissions: Permission[];
}

export const DashboardMenuItems: MenuItem[] = [
  {
    key: 'dashboard',
    path: '/dashboard',
    requiredPermissions: [], // 所有人可见
  },
  {
    key: 'gpu',
    path: '/dashboard/gpu',
    requiredPermissions: [Permission.GPU_VIEW],
  },
  {
    key: 'workflows',
    path: '/dashboard/workflows',
    requiredPermissions: [Permission.WORKFLOW_VIEW],
  },
  {
    key: 'jobs',
    path: '/dashboard/jobs',
    requiredPermissions: [Permission.WORKFLOW_VIEW],
  },
  {
    key: 'monitoring',
    path: '/dashboard/monitoring',
    requiredPermissions: [Permission.MONITORING_VIEW],
  },
  {
    key: 'billing',
    path: '/dashboard/billing',
    requiredPermissions: [Permission.BILLING_VIEW],
  },
  {
    key: 'ai-insights',
    path: '/dashboard/ai-insights',
    requiredPermissions: [Permission.AI_INSIGHTS_VIEW],
  },
  {
    key: 'ai-assistant',
    path: '/dashboard/ai-assistant',
    requiredPermissions: [Permission.AI_ASSISTANT_USE],
  },
  {
    key: 'reports',
    path: '/dashboard/reports',
    requiredPermissions: [Permission.REPORTS_VIEW],
  },
  {
    key: 'settings',
    path: '/dashboard/settings',
    requiredPermissions: [Permission.SETTINGS_VIEW],
  },
];

export function getVisibleMenuItems(checker: PermissionChecker): MenuItem[] {
  return DashboardMenuItems.filter((item) => {
    if (item.requiredPermissions.length === 0) return true;
    return checker.hasAnyPermission(...item.requiredPermissions);
  });
}

// ============================================================================
// React Hook for Permissions
// ============================================================================

export function usePermissions(userRole: Role | null) {
  if (!userRole) {
    return new PermissionChecker(Role.VIEWER); // 默认为查看者
  }
  return new PermissionChecker(userRole);
}
