import type { UserRole } from '../types/api';

export const USER_ROLES: readonly UserRole[] = ['admin', 'operator', 'viewer'];

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Admin',
  operator: 'Operator',
  viewer: 'Viewer',
};

const ROLE_BADGE_VARIANTS: Record<UserRole, 'primary' | 'success' | 'neutral'> = {
  admin: 'primary',
  operator: 'success',
  viewer: 'neutral',
};

export function getRoleLabel(role: UserRole): string {
  return ROLE_LABELS[role];
}

export function getRoleBadgeVariant(role: UserRole): 'primary' | 'success' | 'neutral' {
  return ROLE_BADGE_VARIANTS[role];
}
