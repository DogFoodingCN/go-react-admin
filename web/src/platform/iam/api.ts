import { apiClient } from '@/shared/api/client'
import { useTenantStore } from '@/shared/tenant/tenant-store'
import type { ApiBody } from '@/shared/setup/types'

// ─── Types (mirror server/internal/platform/iam/dto/dto.go) ──────────────────

export type MenuNode = {
  id: string
  code: string
  name: string
  path: string
  icon: string
  sort: number
  visible: boolean
  children?: MenuNode[]
}

export type TenantRef = { id: string; name: string }

export type MeResponse = {
  view?: 'platform' | 'tenant' | 'none'
  user_id: string
  user_name: string
  display_name: string
  tenant_id?: string
  tenant_name?: string
  can_access_platform?: boolean
  is_super_admin: boolean
  tenants?: TenantRef[]
  default_tenant_id?: string
  roles: RoleItem[]
  permissions: string[]
  menu_tree: MenuNode[]
}

function iamRoot() {
  return useTenantStore.getState().tenantId ? '/v1/tenant/iam' : '/v1/platform/iam'
}

export type ResourceItem = {
  id: string
  parent_id: string | null
  type: 'menu' | 'api' | 'button' | string
  name: string
  code: string
  path: string
  component: string
  icon: string
  visible: boolean
  method: string
  api_path: string
  sort: number
  status: 'active' | 'disabled' | string
  description: string
  created_at: string
  updated_at: string
}

export type ResourceNode = ResourceItem & {
  children?: ResourceNode[]
}

export type CreateResourceRequest = {
  parent_id?: string | null
  type: string
  name: string
  code: string
  path?: string
  component?: string
  icon?: string
  visible?: boolean
  method?: string
  api_path?: string
  sort?: number
  description?: string
}

export type UpdateResourceRequest = {
  parent_id?: string | null
  name?: string
  path?: string
  component?: string
  icon?: string
  visible?: boolean
  method?: string
  api_path?: string
  sort?: number
  status?: string
  description?: string
}

export type RoleItem = {
  id: string
  scope_type: string
  tenant_id?: string | null
  name: string
  code: string
  description: string
  status: 'active' | 'disabled' | string
  built_in: boolean
  created_at: string
  updated_at: string
}

export type CreateRoleRequest = {
  scope_type: string
  tenant_id?: string | null
  name: string
  code: string
  description?: string
}

export type UpdateRoleRequest = {
  name?: string
  description?: string
  status?: string
}

export type UserItem = {
  id: string
  username: string
  display_name: string
  role: string
  created_at: string
  updated_at: string
}

type PageResult<T> = {
  list: T[]
  total: number
}

function unwrap<T>(body: ApiBody<T>): T {
  if (body.code !== 0) throw new Error(body.message || '请求失败')
  return body.data as T
}

// ─── /me ─────────────────────────────────────────────────────────────────────

export async function getMe(): Promise<MeResponse> {
  const { data } = await apiClient.get<ApiBody<MeResponse>>('/v1/platform/iam/me')
  return unwrap(data)
}

// ─── Resources ───────────────────────────────────────────────────────────────

export async function listResources(params?: {
  type?: string
  status?: string
}): Promise<PageResult<ResourceItem>> {
  const { data } = await apiClient.get<ApiBody<PageResult<ResourceItem>>>(
    '/v1/platform/iam/resources',
    { params },
  )
  return unwrap(data)
}

export async function getResourceTree(params?: {
  status?: string
}): Promise<ResourceNode[]> {
  const { data } = await apiClient.get<ApiBody<ResourceNode[]>>(
    '/v1/platform/iam/resources/tree',
    { params },
  )
  return unwrap(data)
}

export async function createResource(req: CreateResourceRequest): Promise<ResourceItem> {
  const { data } = await apiClient.post<ApiBody<ResourceItem>>(
    '/v1/platform/iam/resources',
    req,
  )
  return unwrap(data)
}

export async function updateResource(
  id: string,
  req: UpdateResourceRequest,
): Promise<ResourceItem> {
  const { data } = await apiClient.patch<ApiBody<ResourceItem>>(
    `/v1/platform/iam/resources/${id}`,
    req,
  )
  return unwrap(data)
}

export async function deleteResource(id: string): Promise<void> {
  await apiClient.delete(`/v1/platform/iam/resources/${id}`)
}

// ─── Roles ───────────────────────────────────────────────────────────────────

export async function listRoles(params?: {
  scope_type?: string
  tenant_id?: string
  keyword?: string
}): Promise<PageResult<RoleItem>> {
  const { data } = await apiClient.get<ApiBody<PageResult<RoleItem>>>(
    `${iamRoot()}/roles`,
    { params },
  )
  return unwrap(data)
}

export async function createRole(req: CreateRoleRequest): Promise<RoleItem> {
  const { data } = await apiClient.post<ApiBody<RoleItem>>(
    `${iamRoot()}/roles`,
    req,
  )
  return unwrap(data)
}

export async function updateRole(id: string, req: UpdateRoleRequest): Promise<RoleItem> {
  const { data } = await apiClient.patch<ApiBody<RoleItem>>(
    `${iamRoot()}/roles/${id}`,
    req,
  )
  return unwrap(data)
}

export async function deleteRole(id: string): Promise<void> {
  await apiClient.delete(`${iamRoot()}/roles/${id}`)
}

export async function getRoleResources(id: string): Promise<ResourceItem[]> {
  const { data } = await apiClient.get<ApiBody<ResourceItem[]>>(
    `${iamRoot()}/roles/${id}/resources`,
  )
  return unwrap(data)
}

export async function setRoleResources(id: string, resourceIds: string[]): Promise<void> {
  await apiClient.put(`${iamRoot()}/roles/${id}/resources`, {
    resource_ids: resourceIds,
  })
}

// ─── Users ───────────────────────────────────────────────────────────────────

export async function listUsers(params?: {
  keyword?: string
  status?: string
}): Promise<PageResult<UserItem>> {
  const { data } = await apiClient.get<ApiBody<PageResult<UserItem>>>(
    `${iamRoot()}/users`,
    { params },
  )
  return unwrap(data)
}

export async function getUserRoles(id: string): Promise<RoleItem[]> {
  const { data } = await apiClient.get<ApiBody<RoleItem[]>>(
    `${iamRoot()}/users/${id}/roles`,
  )
  return unwrap(data)
}

export type SetUserRolesRequest = {
  scope_type: 'platform' | 'tenant'
  tenant_id?: string | null
  role_ids: string[]
}

export async function setUserRoles(id: string, req: SetUserRolesRequest): Promise<void> {
  await apiClient.put(`${iamRoot()}/users/${id}/roles`, req)
}
