/**
 * Permission Guard Components
 * 权限控制包装组件
 */

import { ReactNode } from 'react';
import { Result, Button } from 'antd';
import { LockOutlined } from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import { Permission, PermissionChecker, usePermissions, Role } from '@/utils/permissions';
import { useAuthStore } from '@/store/auth';

// ============================================================================
// PermissionGuard - 权限检查包装组件
// ============================================================================

interface PermissionGuardProps {
  children: ReactNode;
  permissions: Permission | Permission[]; // 所需权限
  requireAll?: boolean; // true: 需要所有权限, false: 需要任一权限（默认）
  fallback?: ReactNode; // 无权限时显示的内容
  showDenied?: boolean; // 是否显示拒绝访问页面（默认true）
}

export function PermissionGuard({
  children,
  permissions,
  requireAll = false,
  fallback,
  showDenied = true,
}: PermissionGuardProps) {
  const { user } = useAuthStore();
  const router = useRouter();
  const checker = usePermissions(user?.role as Role || null);

  const permissionsArray = Array.isArray(permissions) ? permissions : [permissions];

  const hasPermission = requireAll
    ? checker.hasAllPermissions(...permissionsArray)
    : checker.hasAnyPermission(...permissionsArray);

  if (!hasPermission) {
    if (fallback) {
      return <>{fallback}</>;
    }

    if (showDenied) {
      return (
        <Result
          status="403"
          title="403"
          subTitle="抱歉，您没有权限访问此页面"
          icon={<LockOutlined style={{ fontSize: 72, color: '#ff4d4f' }} />}
          extra={
            <Button type="primary" onClick={() => router.push('/dashboard')}>
              返回首页
            </Button>
          }
        />
      );
    }

    return null;
  }

  return <>{children}</>;
}

// ============================================================================
// FeatureGuard - 功能级权限控制
// ============================================================================

interface FeatureGuardProps {
  children: ReactNode;
  feature: 'create' | 'edit' | 'delete' | 'export' | 'manage';
  permissions: Permission[];
  fallback?: ReactNode;
}

export function FeatureGuard({
  children,
  feature,
  permissions,
  fallback = null,
}: FeatureGuardProps) {
  const { user } = useAuthStore();
  const checker = usePermissions(user?.role as Role || null);

  const hasPermission = checker.hasAnyPermission(...permissions);

  if (!hasPermission) {
    return <>{fallback}</>;
  }

  return <>{children}</>;
}

// ============================================================================
// RoleGuard - 基于角色的访问控制
// ============================================================================

interface RoleGuardProps {
  children: ReactNode;
  allowedRoles: Role[];
  fallback?: ReactNode;
  showDenied?: boolean;
}

export function RoleGuard({
  children,
  allowedRoles,
  fallback,
  showDenied = true,
}: RoleGuardProps) {
  const { user } = useAuthStore();
  const router = useRouter();

  const userRole = user?.role as Role;
  const isAllowed = allowedRoles.includes(userRole);

  if (!isAllowed) {
    if (fallback) {
      return <>{fallback}</>;
    }

    if (showDenied) {
      return (
        <Result
          status="403"
          title="403"
          subTitle={`此功能仅限${allowedRoles.join('、')}角色访问`}
          icon={<LockOutlined style={{ fontSize: 72, color: '#ff4d4f' }} />}
          extra={
            <Button type="primary" onClick={() => router.push('/dashboard')}>
              返回首页
            </Button>
          }
        />
      );
    }

    return null;
  }

  return <>{children}</>;
}

// ============================================================================
// HOC - withPermission
// ============================================================================

export function withPermission<P extends object>(
  Component: React.ComponentType<P>,
  permissions: Permission | Permission[],
  requireAll: boolean = false
) {
  return function PermissionWrappedComponent(props: P) {
    return (
      <PermissionGuard permissions={permissions} requireAll={requireAll}>
        <Component {...props} />
      </PermissionGuard>
    );
  };
}

// ============================================================================
// HOC - withRole
// ============================================================================

export function withRole<P extends object>(
  Component: React.ComponentType<P>,
  allowedRoles: Role[]
) {
  return function RoleWrappedComponent(props: P) {
    return (
      <RoleGuard allowedRoles={allowedRoles}>
        <Component {...props} />
      </RoleGuard>
    );
  };
}

// ============================================================================
// Conditional Render Components
// ============================================================================

interface IfHasPermissionProps {
  children: ReactNode;
  permission: Permission | Permission[];
  requireAll?: boolean;
  fallback?: ReactNode;
}

export function IfHasPermission({
  children,
  permission,
  requireAll = false,
  fallback = null,
}: IfHasPermissionProps) {
  const { user } = useAuthStore();
  const checker = usePermissions(user?.role as Role || null);

  const permissions = Array.isArray(permission) ? permission : [permission];
  const hasPermission = requireAll
    ? checker.hasAllPermissions(...permissions)
    : checker.hasAnyPermission(...permissions);

  return hasPermission ? <>{children}</> : <>{fallback}</>;
}

interface IfHasRoleProps {
  children: ReactNode;
  role: Role | Role[];
  fallback?: ReactNode;
}

export function IfHasRole({ children, role, fallback = null }: IfHasRoleProps) {
  const { user } = useAuthStore();
  const userRole = user?.role as Role;

  const roles = Array.isArray(role) ? role : [role];
  const hasRole = roles.includes(userRole);

  return hasRole ? <>{children}</> : <>{fallback}</>;
}
