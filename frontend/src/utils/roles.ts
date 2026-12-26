import type { UserRole } from '../types/api';

export const USER_ROLES: readonly UserRole[] = ['admin', 'operator', 'viewer'];

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Admin',
  operator: 'Operator',
  viewer: 'Viewer',
};

const ROLE_BADGE_VARIANTS: Record<UserRole, 'neutral'> = {
  admin: 'neutral',
  operator: 'neutral',
  viewer: 'neutral',
};

export function getRoleLabel(role: UserRole): string {
  return ROLE_LABELS[role];
}

export function getRoleBadgeVariant(role: UserRole): 'neutral' {
  return ROLE_BADGE_VARIANTS[role];
}
