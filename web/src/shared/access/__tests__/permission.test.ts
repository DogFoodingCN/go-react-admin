import { describe, it, expect } from 'vitest'
import {
  checkPermission,
  checkAnyPermission,
  checkAllPermissions,
  checkPermissionWithGuard,
} from '../usePermission'
import {
  expandWithMenuAncestors,
  buildTreeFromFlat,
  buildResourceMap,
} from '@/platform/iam/resource-utils'
import type { ResourceItem, RoleItem } from '@/platform/iam/api'
import { partializeAuth } from '@/shared/auth/auth-store'
import { getIamTabFromPath, filterUserRolesByTenant, canSaveTenantRoles } from '@/platform/iam/pages/iam-tab-utils'

// ─── checkPermission ─────────────────────────────────────────────────────────

describe('checkPermission', () => {
  it('returns false when permissions list is empty', () => {
    expect(checkPermission([], 'platform:iam:read')).toBe(false)
  })

  it('returns true when permission matches exactly', () => {
    expect(checkPermission(['platform:iam:read'], 'platform:iam:read')).toBe(true)
  })

  it('returns false when permission does not match', () => {
    expect(checkPermission(['platform:iam:write'], 'platform:iam:read')).toBe(false)
  })

  it('returns false for partial prefix match', () => {
    expect(checkPermission(['platform:iam'], 'platform:iam:read')).toBe(false)
  })

  it('returns true when list has multiple permissions and one matches', () => {
    expect(
      checkPermission(['platform:iam:write', 'platform:iam:read'], 'platform:iam:read'),
    ).toBe(true)
  })

  it('bypasses check and returns true when isSuperAdmin is true', () => {
    expect(checkPermission([], 'platform:iam:read', true)).toBe(true)
  })

  it('bypasses check for super admin even with non-empty permissions list', () => {
    expect(checkPermission(['other:code'], 'platform:iam:delete', true)).toBe(true)
  })
})

// ─── checkAnyPermission ───────────────────────────────────────────────────────

describe('checkAnyPermission', () => {
  it('returns false when permissions is empty', () => {
    expect(checkAnyPermission([], ['a', 'b'])).toBe(false)
  })

  it('returns true when at least one code matches', () => {
    expect(checkAnyPermission(['a', 'c'], ['b', 'c'])).toBe(true)
  })

  it('returns false when no code matches', () => {
    expect(checkAnyPermission(['a', 'b'], ['c', 'd'])).toBe(false)
  })

  it('returns true for empty codes list when not super admin', () => {
    // vacuously false (some over empty is false)
    expect(checkAnyPermission(['a'], [])).toBe(false)
  })

  it('bypasses when isSuperAdmin is true', () => {
    expect(checkAnyPermission([], ['x', 'y'], true)).toBe(true)
  })
})

// ─── checkAllPermissions ──────────────────────────────────────────────────────

describe('checkAllPermissions', () => {
  it('returns false when permissions is empty', () => {
    expect(checkAllPermissions([], ['a', 'b'])).toBe(false)
  })

  it('returns true when all codes are present', () => {
    expect(checkAllPermissions(['a', 'b', 'c'], ['a', 'b'])).toBe(true)
  })

  it('returns false when only some codes are present', () => {
    expect(checkAllPermissions(['a'], ['a', 'b'])).toBe(false)
  })

  it('returns true for empty codes list (vacuously true)', () => {
    expect(checkAllPermissions([], [])).toBe(true)
  })

  it('bypasses when isSuperAdmin is true', () => {
    expect(checkAllPermissions([], ['x', 'y', 'z'], true)).toBe(true)
  })
})

// ─── buildTreeFromFlat ────────────────────────────────────────────────────────

function makeResource(overrides: Partial<ResourceItem> & Pick<ResourceItem, 'id' | 'type'>): ResourceItem {
  return {
    parent_id: null,
    name: overrides.id,
    code: overrides.id,
    path: '',
    component: '',
    icon: '',
    visible: true,
    method: '',
    api_path: '',
    sort: 0,
    status: 'active',
    description: '',
    created_at: '',
    updated_at: '',
    ...overrides,
  }
}

describe('buildTreeFromFlat', () => {
  it('builds a single-level tree for root-only items', () => {
    const flat = [
      makeResource({ id: 'a', type: 'menu', sort: 1 }),
      makeResource({ id: 'b', type: 'menu', sort: 2 }),
    ]
    const tree = buildTreeFromFlat(flat)
    expect(tree).toHaveLength(2)
    expect(tree[0].id).toBe('a')
    expect(tree[1].id).toBe('b')
    expect(tree[0].children).toBeUndefined()
  })

  it('nests children under their parent', () => {
    const flat = [
      makeResource({ id: 'parent', type: 'menu' }),
      makeResource({ id: 'child', type: 'button', parent_id: 'parent' }),
    ]
    const tree = buildTreeFromFlat(flat)
    expect(tree).toHaveLength(1)
    expect(tree[0].children).toHaveLength(1)
    expect(tree[0].children![0].id).toBe('child')
  })

  it('sorts children by sort field', () => {
    const flat = [
      makeResource({ id: 'root', type: 'menu' }),
      makeResource({ id: 'c2', type: 'api', parent_id: 'root', sort: 20 }),
      makeResource({ id: 'c1', type: 'api', parent_id: 'root', sort: 10 }),
    ]
    const tree = buildTreeFromFlat(flat)
    expect(tree[0].children![0].id).toBe('c1')
    expect(tree[0].children![1].id).toBe('c2')
  })

  it('places items with unknown parent_id at root', () => {
    const flat = [
      makeResource({ id: 'orphan', type: 'api', parent_id: 'nonexistent' }),
    ]
    const tree = buildTreeFromFlat(flat)
    expect(tree).toHaveLength(1)
    expect(tree[0].id).toBe('orphan')
  })
})

// ─── expandWithMenuAncestors ──────────────────────────────────────────────────

describe('expandWithMenuAncestors', () => {
  it('returns empty array for no checked ids', () => {
    const result = expandWithMenuAncestors([], new Map())
    expect(result).toEqual([])
  })

  it('includes checked ids even with no ancestors', () => {
    const flat = [makeResource({ id: 'btn1', type: 'button' })]
    const tree = buildTreeFromFlat(flat)
    const rmap = buildResourceMap(tree)
    const result = expandWithMenuAncestors(['btn1'], rmap)
    expect(result).toContain('btn1')
  })

  it('adds menu ancestors for checked non-menu resources', () => {
    const flat = [
      makeResource({ id: 'menu1', type: 'menu' }),
      makeResource({ id: 'api1', type: 'api', parent_id: 'menu1' }),
    ]
    const tree = buildTreeFromFlat(flat)
    const realMap = buildResourceMap(tree)
    const result = expandWithMenuAncestors(['api1'], realMap)
    expect(result).toContain('api1')
    expect(result).toContain('menu1')
  })

  it('does NOT add non-menu ancestors', () => {
    // api parent of button — should not add api ancestor
    const flat = [
      makeResource({ id: 'api1', type: 'api' }),
      makeResource({ id: 'btn1', type: 'button', parent_id: 'api1' }),
    ]
    const tree = buildTreeFromFlat(flat)
    const realMap = buildResourceMap(tree)
    const result = expandWithMenuAncestors(['btn1'], realMap)
    expect(result).toContain('btn1')
    expect(result).not.toContain('api1')
  })

  it('deduplicates ancestors shared by multiple checked items', () => {
    const flat = [
      makeResource({ id: 'menu1', type: 'menu' }),
      makeResource({ id: 'api1', type: 'api', parent_id: 'menu1' }),
      makeResource({ id: 'btn1', type: 'button', parent_id: 'menu1' }),
    ]
    const tree = buildTreeFromFlat(flat)
    const realMap = buildResourceMap(tree)
    const result = expandWithMenuAncestors(['api1', 'btn1'], realMap)
    const menu1Occurrences = result.filter((id) => id === 'menu1')
    expect(menu1Occurrences).toHaveLength(1)
  })
})

// ─── checkPermissionWithGuard ─────────────────────────────────────────────────

describe('checkPermissionWithGuard', () => {
  it('returns false when authorizationLoaded is false, regardless of permissions', () => {
    expect(checkPermissionWithGuard(['platform:iam:read'], 'platform:iam:read', false, false)).toBe(false)
  })

  it('returns false when authorizationLoaded is false even for super admin', () => {
    expect(checkPermissionWithGuard([], 'platform:iam:read', true, false)).toBe(false)
  })

  it('behaves like checkPermission when authorizationLoaded is true', () => {
    expect(checkPermissionWithGuard(['platform:iam:read'], 'platform:iam:read', false, true)).toBe(true)
    expect(checkPermissionWithGuard([], 'platform:iam:read', false, true)).toBe(false)
    expect(checkPermissionWithGuard([], 'platform:iam:read', true, true)).toBe(true)
  })

  it('defaults authorizationLoaded to true (backward compat)', () => {
    expect(checkPermissionWithGuard(['a'], 'a')).toBe(true)
    expect(checkPermissionWithGuard([], 'a')).toBe(false)
  })
})

// ─── partializeAuth ───────────────────────────────────────────────────────────

describe('partializeAuth (persist partialize)', () => {
  it('only includes token and userName', () => {
    const fakeState = {
      token: 'my-token',
      userName: 'alice',
      iamUser: { userId: '1', userName: 'alice', displayName: 'Alice' },
      isSuperAdmin: true,
      roles: [{ id: 'r1' } as RoleItem],
      permissions: ['platform:iam:read'],
      menuTree: [],
      authorizationLoaded: true,
      meLoaded: true,
      setAuth: () => undefined,
      setMe: () => undefined,
      startAuthorizationLoad: () => undefined,
      clearAuthorization: () => undefined,
      clearAuth: () => undefined,
    }
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const result = partializeAuth(fakeState as any)
    expect(result).toEqual({ token: 'my-token', userName: 'alice' })
    expect(result).not.toHaveProperty('iamUser')
    expect(result).not.toHaveProperty('isSuperAdmin')
    expect(result).not.toHaveProperty('roles')
    expect(result).not.toHaveProperty('permissions')
    expect(result).not.toHaveProperty('menuTree')
    expect(result).not.toHaveProperty('authorizationLoaded')
    expect(result).not.toHaveProperty('meLoaded')
  })

  it('handles null token and userName', () => {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const result = partializeAuth({ token: null, userName: null } as any)
    expect(result).toEqual({ token: null, userName: null })
  })
})

// ─── filterUserRolesByTenant ──────────────────────────────────────────────────

function makeRole(overrides: Partial<RoleItem> & Pick<RoleItem, 'id' | 'scope_type'>): RoleItem {
  return {
    tenant_id: null,
    name: overrides.id,
    code: overrides.id,
    description: '',
    status: 'active',
    built_in: false,
    created_at: '',
    updated_at: '',
    ...overrides,
  }
}

describe('filterUserRolesByTenant', () => {
  it('returns empty array when no roles match the tenant', () => {
    const roles = [makeRole({ id: 'r1', scope_type: 'platform' })]
    expect(filterUserRolesByTenant(roles, 'tenant-123')).toEqual([])
  })

  it('returns only IDs of tenant roles matching the specified tenant', () => {
    const roles = [
      makeRole({ id: 'r1', scope_type: 'tenant', tenant_id: 'tenant-123' }),
      makeRole({ id: 'r2', scope_type: 'tenant', tenant_id: 'tenant-456' }),
      makeRole({ id: 'r3', scope_type: 'platform' }),
    ]
    expect(filterUserRolesByTenant(roles, 'tenant-123')).toEqual(['r1'])
  })

  it('returns multiple IDs when user has multiple roles in the same tenant', () => {
    const roles = [
      makeRole({ id: 'r1', scope_type: 'tenant', tenant_id: 'tenant-abc' }),
      makeRole({ id: 'r2', scope_type: 'tenant', tenant_id: 'tenant-abc' }),
    ]
    expect(filterUserRolesByTenant(roles, 'tenant-abc')).toEqual(['r1', 'r2'])
  })

  it('returns empty array for empty roles list', () => {
    expect(filterUserRolesByTenant([], 'tenant-xyz')).toEqual([])
  })
})

// ─── canSaveTenantRoles ───────────────────────────────────────────────────────

describe('canSaveTenantRoles', () => {
  it('returns false when loadedTenantId is null (no query yet)', () => {
    expect(canSaveTenantRoles('tenant-123', null)).toBe(false)
  })

  it('returns false when tenantScopeId is empty', () => {
    expect(canSaveTenantRoles('', 'tenant-123')).toBe(false)
  })

  it('returns false when tenantScopeId is only whitespace', () => {
    expect(canSaveTenantRoles('   ', 'tenant-123')).toBe(false)
  })

  it('returns false when tenantScopeId does not match loadedTenantId', () => {
    expect(canSaveTenantRoles('tenant-456', 'tenant-123')).toBe(false)
  })

  it('returns true when trimmed tenantScopeId matches loadedTenantId', () => {
    expect(canSaveTenantRoles('tenant-123', 'tenant-123')).toBe(true)
  })

  it('returns true even when tenantScopeId has surrounding whitespace', () => {
    expect(canSaveTenantRoles('  tenant-abc  ', 'tenant-abc')).toBe(true)
  })

  it('returns false when both are empty string', () => {
    expect(canSaveTenantRoles('', '')).toBe(false)
  })
})

// ─── getIamTabFromPath ────────────────────────────────────────────────────────

describe('getIamTabFromPath', () => {
  it('returns "users" for /platform/iam index', () => {
    expect(getIamTabFromPath('/platform/iam')).toBe('users')
  })

  it('returns "users" for /platform/iam/users', () => {
    expect(getIamTabFromPath('/platform/iam/users')).toBe('users')
  })

  it('returns "roles" for /platform/iam/roles', () => {
    expect(getIamTabFromPath('/platform/iam/roles')).toBe('roles')
  })

  it('returns "resources" for /platform/iam/resources', () => {
    expect(getIamTabFromPath('/platform/iam/resources')).toBe('resources')
  })

  it('returns "users" for unknown sub-paths', () => {
    expect(getIamTabFromPath('/platform/iam/unknown')).toBe('users')
  })
})

// ─── menu fail-closed ─────────────────────────────────────────────────────────
// When /me returns empty menu, the UI should show empty navigation (not static list).
// This is enforced by BasicLayout using menuTree from auth-store directly.
// We test the helper that converts menu nodes to routes.

import { menuNodesToRoutes } from '@/app/layouts/menu-utils'
import type { MenuNode } from '@/platform/iam/api'

function makeMenuNode(overrides: Partial<MenuNode> & Pick<MenuNode, 'id' | 'path'>): MenuNode {
  return {
    code: overrides.id ?? '',
    name: overrides.id ?? '',
    icon: '',
    sort: 0,
    visible: true,
    children: [],
    ...overrides,
  }
}

describe('menuNodesToRoutes (fail-closed menu)', () => {
  it('returns empty array for empty menu tree', () => {
    expect(menuNodesToRoutes([])).toEqual([])
  })

  it('filters out invisible nodes', () => {
    const nodes: MenuNode[] = [
      makeMenuNode({ id: 'vis', path: '/vis', visible: true }),
      makeMenuNode({ id: 'invis', path: '/invis', visible: false }),
    ]
    const routes = menuNodesToRoutes(nodes)
    expect(routes).toHaveLength(1)
    expect(routes[0].path).toBe('/vis')
  })

  it('sorts by sort field ascending', () => {
    const nodes: MenuNode[] = [
      makeMenuNode({ id: 'b', path: '/b', sort: 20 }),
      makeMenuNode({ id: 'a', path: '/a', sort: 10 }),
    ]
    const routes = menuNodesToRoutes(nodes)
    expect(routes[0].path).toBe('/a')
    expect(routes[1].path).toBe('/b')
  })

  it('recursively converts children', () => {
    const nodes: MenuNode[] = [
      makeMenuNode({
        id: 'parent',
        path: '/parent',
        children: [makeMenuNode({ id: 'child', path: '/child' })],
      }),
    ]
    const routes = menuNodesToRoutes(nodes)
    expect(routes[0].children).toHaveLength(1)
    expect(routes[0].children![0].path).toBe('/child')
  })

  it('sets children to undefined when node has no children', () => {
    const nodes: MenuNode[] = [makeMenuNode({ id: 'lone', path: '/lone', children: [] })]
    const routes = menuNodesToRoutes(nodes)
    expect(routes[0].children).toBeUndefined()
  })
})
