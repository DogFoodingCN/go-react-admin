import type { ReactNode } from 'react'
import { usePermission } from '@/shared/access/usePermission'

type AccessProps = {
  /** Permission code to check. */
  code: string
  /** Rendered if the user lacks the permission. Defaults to null. */
  fallback?: ReactNode
  children: ReactNode
}

/**
 * Renders children only when the current user has the given permission code.
 * Super admins always pass. Use `fallback` to render an alternative element.
 */
export function Access({ code, fallback = null, children }: AccessProps) {
  const allowed = usePermission(code)
  return <>{allowed ? children : fallback}</>
}
