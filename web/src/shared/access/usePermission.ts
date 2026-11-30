import { useAuthStore } from '@/shared/auth/auth-store'

// ─── Pure functions (testable without React) ─────────────────────────────────

/**
 * Check exact permission code match.
 * The current request view already scopes permissions, including super admins.
 */
export function checkPermission(permissions: string[], code: string): boolean {
  return permissions.includes(code)
}

/**
 * Like checkPermission, but also gates on authorizationLoaded.
 * Returns false when authorization hasn't loaded yet (page refresh, token/tenant change).
 */
export function checkPermissionWithGuard(
  permissions: string[],
  code: string,
  authorizationLoaded = true,
): boolean {
  if (!authorizationLoaded) return false
  return checkPermission(permissions, code)
}

/**
 * Returns true if the user has ANY of the given permission codes.
 */
export function checkAnyPermission(permissions: string[], codes: string[]): boolean {
  return codes.some((c) => permissions.includes(c))
}

/**
 * Returns true only if the user has ALL of the given permission codes.
 */
export function checkAllPermissions(permissions: string[], codes: string[]): boolean {
  return codes.every((c) => permissions.includes(c))
}

// ─── React hooks ─────────────────────────────────────────────────────────────

/** Returns true if the current view grants the exact permission code.
 *  Returns false when authorization hasn't loaded yet. */
export function usePermission(code: string): boolean {
  const permissions = useAuthStore((s) => s.permissions)
  const authorizationLoaded = useAuthStore((s) => s.authorizationLoaded)
  return checkPermissionWithGuard(permissions, code, authorizationLoaded)
}

/** Returns true if user has ANY of the given permission codes.
 *  Returns false when authorization hasn't loaded yet. */
export function useHasAnyPermission(codes: string[]): boolean {
  const permissions = useAuthStore((s) => s.permissions)
  const authorizationLoaded = useAuthStore((s) => s.authorizationLoaded)
  if (!authorizationLoaded) return false
  return checkAnyPermission(permissions, codes)
}

/** Returns true only if user has ALL of the given permission codes.
 *  Returns false when authorization hasn't loaded yet. */
export function useHasAllPermissions(codes: string[]): boolean {
  const permissions = useAuthStore((s) => s.permissions)
  const authorizationLoaded = useAuthStore((s) => s.authorizationLoaded)
  if (!authorizationLoaded) return false
  return checkAllPermissions(permissions, codes)
}
