import type { ReactNode } from 'react'
import { usePermission } from '@/shared/access/usePermission'
import { useAuthStore } from '@/shared/auth/auth-store'
import { ForbiddenResult } from '@/shared/ui/ForbiddenResult'

type RequirePermissionProps = {
  /** Permission code required to view the content. */
  code: string
  children: ReactNode
}

/**
 * Route-level permission guard.
 * Returns null while authorization is loading (guard closed, no 403 flash).
 * Shows <ForbiddenResult /> (403) when loaded but permission is absent.
 * Permissions already follow the current request view.
 */
export function RequirePermission({ code, children }: RequirePermissionProps) {
  const authorizationLoaded = useAuthStore((s) => s.authorizationLoaded)
  const allowed = usePermission(code)
  // Not yet loaded → show nothing (guard closed); never flash stale 403
  if (!authorizationLoaded) return null
  if (!allowed) return <ForbiddenResult />
  return <>{children}</>
}
