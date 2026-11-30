import type { RoleItem } from '@/platform/iam/api'

/**
 * Map IAM page pathname to the active tab key.
 * /platform/iam/roles      → 'roles'
 * /platform/iam/resources  → 'resources'
 * anything else            → 'users'
 */
export function getIamTabFromPath(pathname: string): 'users' | 'roles' | 'resources' {
  if (pathname.endsWith('/roles')) return 'roles'
  if (pathname.endsWith('/resources')) return 'resources'
  return 'users'
}

/**
 * Filter a user's roles to only those belonging to a specific tenant,
 * returning the matching role IDs.
 */
export function filterUserRolesByTenant(userRoles: RoleItem[], tenantId: string): string[] {
  return userRoles
    .filter((r) => r.scope_type === 'tenant' && r.tenant_id === tenantId)
    .map((r) => r.id)
}

/**
 * Returns true when it is safe to save tenant roles:
 * the current tenant input must match the most recently successfully-loaded tenant_id.
 * Prevents saving roles for a tenant that was never queried after the last input change.
 */
export function canSaveTenantRoles(tenantScopeId: string, loadedTenantId: string | null): boolean {
  const trimmed = tenantScopeId.trim()
  return trimmed.length > 0 && trimmed === loadedTenantId
}
