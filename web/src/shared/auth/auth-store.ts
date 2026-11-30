import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { MeResponse, MenuNode, RoleItem, TenantRef } from '@/platform/iam/api'

export type IamUser = {
  userId: string
  userName: string
  displayName: string
  tenantId?: string
}

type AuthState = {
  token: string | null
  userName: string | null
  iamUser: IamUser | null
  isSuperAdmin: boolean
  roles: RoleItem[]
  permissions: string[]
  menuTree: MenuNode[]
  view: 'platform' | 'tenant' | 'none'
  canAccessPlatform: boolean
  tenants: TenantRef[]
  defaultTenantId: string
  /** True once /me completes (success or fail-closed). False at startup and when token/tenant changes. */
  authorizationLoaded: boolean
  /** Same lifecycle as authorizationLoaded; set true by setMe (success) or clearAuthorization (fail-closed). */
  meLoaded: boolean

  setAuth: (token: string, userName: string) => void
  setMe: (me: MeResponse) => void
  /** Mark authorization as loading and clear stale data (call before fetching /me on tenant change). */
  startAuthorizationLoad: () => void
  /** Fail-closed: /me failed — clears roles/permissions/menu, sets loaded=true (guard unblocks, permissions empty). */
  clearAuthorization: () => void
  /** Full logout: clears everything including token and userName. */
  clearAuth: () => void
}

/** Used by the persist middleware and exported for unit testing. */
export function partializeAuth(
  state: AuthState,
): { token: string | null; userName: string | null } {
  return { token: state.token, userName: state.userName }
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      userName: null,
      iamUser: null,
      isSuperAdmin: false,
      roles: [],
      permissions: [],
      menuTree: [],
      view: 'none',
      canAccessPlatform: false,
      tenants: [],
      defaultTenantId: '',
      authorizationLoaded: false,
      meLoaded: false,

      setAuth: (token, userName) =>
        set({
          token,
          userName,
          iamUser: null,
          isSuperAdmin: false,
          roles: [],
          permissions: [],
          menuTree: [],
          view: 'none',
          canAccessPlatform: false,
          tenants: [],
          defaultTenantId: '',
          authorizationLoaded: false,
          meLoaded: false,
        }),

      setMe: (me) =>
        set({
          iamUser: {
            userId: me.user_id,
            userName: me.user_name,
            displayName: me.display_name,
            tenantId: me.tenant_id,
          },
          isSuperAdmin: me.is_super_admin,
          roles: me.roles,
          permissions: me.permissions,
          menuTree: me.menu_tree,
          view: me.view ?? 'none',
          canAccessPlatform: Boolean(me.can_access_platform),
          tenants: me.tenants ?? [],
          defaultTenantId: me.default_tenant_id ?? '',
          userName: me.user_name,
          authorizationLoaded: true,
          meLoaded: true,
        }),

      startAuthorizationLoad: () =>
        set({
          iamUser: null,
          isSuperAdmin: false,
          roles: [],
          permissions: [],
          menuTree: [],
          view: 'none',
          canAccessPlatform: false,
          tenants: [],
          defaultTenantId: '',
          authorizationLoaded: false,
          meLoaded: false,
        }),

      clearAuthorization: () =>
        set({
          iamUser: null,
          isSuperAdmin: false,
          roles: [],
          permissions: [],
          menuTree: [],
          view: 'none',
          canAccessPlatform: false,
          tenants: [],
          defaultTenantId: '',
          authorizationLoaded: true,
          meLoaded: true,
        }),

      clearAuth: () =>
        set({
          token: null,
          userName: null,
          iamUser: null,
          isSuperAdmin: false,
          roles: [],
          permissions: [],
          menuTree: [],
          view: 'none',
          canAccessPlatform: false,
          tenants: [],
          defaultTenantId: '',
          authorizationLoaded: false,
          meLoaded: false,
        }),
    }),
    {
      name: 'gra-auth',
      partialize: partializeAuth,
    },
  ),
)
