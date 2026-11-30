import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { ProTable } from '@ant-design/pro-components'
import type { ActionType, ProColumns } from '@ant-design/pro-components'
import {
  App,
  Button,
  Checkbox,
  Divider,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  Tabs,
  Tree,
  Typography,
} from 'antd'
import type { DataNode } from 'antd/es/tree'
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  TeamOutlined,
} from '@ant-design/icons'
import { PageContainer } from '@/shared/ui/PageContainer'
import { EmptyState } from '@/shared/ui/EmptyState'
import { Access } from '@/shared/access/Access'
import { getApiErrorMessage } from '@/shared/setup/api'
import {
  createResource,
  createRole,
  deleteResource,
  deleteRole,
  getRoleResources,
  getResourceTree,
  getUserRoles,
  listResources,
  listRoles,
  listUsers,
  setRoleResources,
  setUserRoles,
  updateResource,
  updateRole,
} from '@/platform/iam/api'
import type { ResourceItem, ResourceNode, RoleItem, UserItem } from '@/platform/iam/api'
import {
  buildResourceMap,
  buildTreeFromFlat,
  expandWithMenuAncestors,
} from '@/platform/iam/resource-utils'

import { getIamTabFromPath, filterUserRolesByTenant, canSaveTenantRoles } from './iam-tab-utils'
import { useAuthStore } from '@/shared/auth/auth-store'
import { useTenantStore } from '@/shared/tenant/tenant-store'

// ─── Helpers ─────────────────────────────────────────────────────────────────

function resourceNodesToDataNodes(nodes: ResourceNode[]): DataNode[] {
  return nodes.map((n) => ({
    key: n.id,
    title: (
      <span>
        <Tag color={n.type === 'menu' ? 'blue' : n.type === 'api' ? 'green' : 'orange'}>
          {n.type}
        </Tag>
        {n.name} <Typography.Text type="secondary" style={{ fontSize: 12 }}>({n.code})</Typography.Text>
      </span>
    ),
    children: n.children?.length ? resourceNodesToDataNodes(n.children) : undefined,
  }))
}

// ─── Users Tab ───────────────────────────────────────────────────────────────

function UsersTab() {
  const { message } = App.useApp()
  const isSuperAdmin = useAuthStore((s) => s.isSuperAdmin)
  const currentTenantId = useTenantStore((s) => s.tenantId)
  const actionRef = useRef<ActionType>(null)
  const [assignTarget, setAssignTarget] = useState<UserItem | null>(null)
  const [assignModalOpen, setAssignModalOpen] = useState(false)

  // Platform scope — only loaded / shown for super admins
  const [allPlatformRoles, setAllPlatformRoles] = useState<RoleItem[]>([])
  const [checkedPlatformIds, setCheckedPlatformIds] = useState<string[]>([])

  // Tenant scope — roles loaded on-demand after tenant_id is provided
  const [allTenantRoles, setAllTenantRoles] = useState<RoleItem[]>([])
  const [checkedTenantIds, setCheckedTenantIds] = useState<string[]>([])
  const [tenantScopeId, setTenantScopeId] = useState<string>('')
  /**
   * Tracks the tenant_id whose roles were most recently loaded successfully.
   * Saving tenant roles is only allowed when tenantScopeId === loadedTenantId.
   */
  const [loadedTenantId, setLoadedTenantId] = useState<string | null>(null)
  const [loadingTenantRoles, setLoadingTenantRoles] = useState(false)
  // Cached full user-roles list so we can filter per tenant when tenant_id changes
  const [cachedUserRoles, setCachedUserRoles] = useState<RoleItem[]>([])

  const [loadingAssign, setLoadingAssign] = useState(false)
  const [savingPlatform, setSavingPlatform] = useState(false)
  const [savingTenant, setSavingTenant] = useState(false)

  /**
   * Load roles for a specific tenant and pre-check those the user already has.
   * On success, sets loadedTenantId so that saving becomes permitted.
   */
  const loadTenantRolesForId = async (tenantId: string, userRoles: RoleItem[]) => {
    setLoadingTenantRoles(true)
    setAllTenantRoles([])
    setCheckedTenantIds([])
    setLoadedTenantId(null)
    try {
      const roles = await listRoles({ scope_type: 'tenant', tenant_id: tenantId })
      setAllTenantRoles(roles.list)
      setCheckedTenantIds(filterUserRolesByTenant(userRoles, tenantId))
      setLoadedTenantId(tenantId)
    } catch (err) {
      message.error(getApiErrorMessage(err, '加载租户角色失败'))
    } finally {
      setLoadingTenantRoles(false)
    }
  }

  const openAssignModal = async (user: UserItem) => {
    setAssignTarget(user)
    setLoadingAssign(true)
    setAssignModalOpen(true)
    // Reset all sections
    setAllPlatformRoles([])
    setCheckedPlatformIds([])
    setAllTenantRoles([])
    setCheckedTenantIds([])
    setTenantScopeId('')
    setCachedUserRoles([])
    setLoadedTenantId(null)
    try {
      if (isSuperAdmin && !currentTenantId) {
        // Super admin: load platform roles + user roles in parallel
        const [platformRoles, userRoles] = await Promise.all([
          listRoles({ scope_type: 'platform' }),
          getUserRoles(user.id),
        ])
        setAllPlatformRoles(platformRoles.list)
        setCachedUserRoles(userRoles)
        setCheckedPlatformIds(
          userRoles.filter((r) => r.scope_type === 'platform').map((r) => r.id),
        )
        // Pre-fill tenant_id from first existing tenant role and auto-load
        const firstTenantRole = userRoles.find((r) => r.scope_type === 'tenant')
        if (firstTenantRole?.tenant_id) {
          setTenantScopeId(firstTenantRole.tenant_id)
          void loadTenantRolesForId(firstTenantRole.tenant_id, userRoles)
        }
      } else {
        // Non-super admin: only fetch user roles; tenant is fixed to current tenant
        const userRoles = await getUserRoles(user.id)
        setCachedUserRoles(userRoles)
        const fixedTenantId = currentTenantId ?? ''
        setTenantScopeId(fixedTenantId)
        if (fixedTenantId) {
          void loadTenantRolesForId(fixedTenantId, userRoles)
        }
      }
    } catch (err) {
      message.error(getApiErrorMessage(err, '加载角色失败'))
    } finally {
      setLoadingAssign(false)
    }
  }

  const handleSavePlatformRoles = async () => {
    if (!assignTarget) return
    setSavingPlatform(true)
    try {
      await setUserRoles(assignTarget.id, {
        scope_type: 'platform',
        role_ids: checkedPlatformIds,
      })
      message.success('平台角色分配已保存')
    } catch (err) {
      message.error(getApiErrorMessage(err, '保存平台角色失败'))
    } finally {
      setSavingPlatform(false)
    }
  }

  const handleSaveTenantRoles = async () => {
    if (!assignTarget) return
    if (!tenantScopeId.trim()) {
      message.warning('请输入目标租户 ID')
      return
    }
    // Guard: must query first after any tenant input change
    if (!canSaveTenantRoles(tenantScopeId, loadedTenantId)) {
      void message.warning('租户 ID 已变更，请先点击查询加载角色后再保存')
      return
    }
    setSavingTenant(true)
    try {
      await setUserRoles(assignTarget.id, {
        scope_type: 'tenant',
        tenant_id: tenantScopeId.trim(),
        role_ids: checkedTenantIds,
      })
      message.success('租户角色分配已保存')
    } catch (err) {
      message.error(getApiErrorMessage(err, '保存租户角色失败'))
    } finally {
      setSavingTenant(false)
    }
  }

  const userColumns: ProColumns<UserItem>[] = [
    { title: '用户名', dataIndex: 'username', width: 160 },
    { title: '显示名', dataIndex: 'display_name', width: 160 },
    {
      title: '内置角色',
      dataIndex: 'role',
      width: 140,
      render: (_, row) =>
        row.role ? <Tag color="processing">{row.role}</Tag> : <Typography.Text type="secondary">—</Typography.Text>,
    },
    {
      title: '操作',
      valueType: 'option',
      width: 120,
      render: (_, row) => [
        <Access key="assign" code="platform:iam:btn:user:role:assign">
          <a onClick={() => void openAssignModal(row)}>
            <TeamOutlined /> 分配角色
          </a>
        </Access>,
      ],
    },
  ]

  return (
    <>
      <ProTable<UserItem>
        actionRef={actionRef}
        rowKey="id"
        search={false}
        columns={userColumns}
        pagination={{ pageSize: 10 }}
        locale={{ emptyText: <EmptyState description="暂无用户" /> }}
        toolBarRender={false}
        request={async (params) => {
          try {
            const res = await listUsers({ keyword: (params as Record<string, string>).keyword })
            return { data: res.list, total: res.total, success: true }
          } catch (err) {
            message.error(getApiErrorMessage(err, '加载用户失败'))
            return { data: [], total: 0, success: false }
          }
        }}
      />

      <Modal
        title={`分配角色 · ${assignTarget?.username ?? ''}`}
        open={assignModalOpen}
        onCancel={() => setAssignModalOpen(false)}
        footer={null}
        width={580}
      >
        {loadingAssign ? (
          <Spin style={{ display: 'block', margin: '32px auto' }} />
        ) : (
          <>
            {/* Platform scope — super admin only */}
            {isSuperAdmin && !currentTenantId && (
              <>
                <Typography.Title level={5} style={{ marginTop: 0 }}>平台角色</Typography.Title>
                <Checkbox.Group
                  value={checkedPlatformIds}
                  onChange={(vals) => setCheckedPlatformIds(vals as string[])}
                  style={{ display: 'flex', flexDirection: 'column', gap: 8 }}
                >
                  {allPlatformRoles.map((r) => (
                    <Checkbox key={r.id} value={r.id}>
                      {r.name}
                      <Typography.Text type="secondary" style={{ marginLeft: 8, fontSize: 12 }}>
                        {r.code}
                      </Typography.Text>
                    </Checkbox>
                  ))}
                  {allPlatformRoles.length === 0 && (
                    <Typography.Text type="secondary">暂无平台角色</Typography.Text>
                  )}
                </Checkbox.Group>
                <div style={{ marginTop: 8, textAlign: 'right' }}>
                  <Button
                    type="primary"
                    size="small"
                    loading={savingPlatform}
                    onClick={() => void handleSavePlatformRoles()}
                  >
                    保存平台角色
                  </Button>
                </div>
                <Divider style={{ margin: '16px 0' }} />
              </>
            )}

            {/* Tenant scope */}
            <Typography.Title level={5} style={isSuperAdmin ? undefined : { marginTop: 0 }}>租户角色</Typography.Title>
            <Form.Item
              label="目标租户 ID"
              style={{ marginBottom: 12 }}
            >
              {isSuperAdmin ? (
                /* Super admin: free-form input + search button */
                <Space.Compact style={{ maxWidth: 400 }}>
                  <Input
                    value={tenantScopeId}
                    onChange={(e) => {
                      setTenantScopeId(e.target.value)
                      // Changing tenant input immediately invalidates loaded roles
                      setAllTenantRoles([])
                      setCheckedTenantIds([])
                      setLoadedTenantId(null)
                    }}
                    placeholder="输入租户 UUID"
                  />
                  <Button
                    icon={<SearchOutlined />}
                    loading={loadingTenantRoles}
                    onClick={() => {
                      if (!tenantScopeId.trim()) {
                        void message.warning('请先输入目标租户 ID')
                        return
                      }
                      void loadTenantRolesForId(tenantScopeId.trim(), cachedUserRoles)
                    }}
                  >
                    查询
                  </Button>
                </Space.Compact>
              ) : (
                /* Non-super admin: fixed to current tenant, read-only */
                <Input value={tenantScopeId} disabled style={{ maxWidth: 400 }} />
              )}
            </Form.Item>
            {loadingTenantRoles ? (
              <Spin size="small" style={{ display: 'block', margin: '8px 0' }} />
            ) : (
              <Checkbox.Group
                value={checkedTenantIds}
                onChange={(vals) => setCheckedTenantIds(vals as string[])}
                style={{ display: 'flex', flexDirection: 'column', gap: 8 }}
              >
                {allTenantRoles.map((r) => (
                  <Checkbox key={r.id} value={r.id}>
                    {r.name}
                    <Typography.Text type="secondary" style={{ marginLeft: 8, fontSize: 12 }}>
                      {r.code}
                    </Typography.Text>
                  </Checkbox>
                ))}
                {allTenantRoles.length === 0 && !loadingTenantRoles && (
                  <Typography.Text type="secondary">
                    {tenantScopeId
                      ? isSuperAdmin
                        ? '该租户暂无角色，请先查询'
                        : '该租户暂无可用角色'
                      : '请输入租户 ID 后点击查询'}
                  </Typography.Text>
                )}
              </Checkbox.Group>
            )}
            <div style={{ marginTop: 8, textAlign: 'right' }}>
              <Button
                type="primary"
                size="small"
                loading={savingTenant}
                disabled={!canSaveTenantRoles(tenantScopeId, loadedTenantId)}
                onClick={() => void handleSaveTenantRoles()}
              >
                保存租户角色
              </Button>
            </div>
          </>
        )}
      </Modal>
    </>
  )
}

// ─── Roles Tab ────────────────────────────────────────────────────────────────

type RoleFormValues = {
  name: string
  code: string
  scope_type: string
  tenant_id?: string
  description?: string
}

function RolesTab() {
  const { message } = App.useApp()
  const actionRef = useRef<ActionType>(null)
  const [roleModalOpen, setRoleModalOpen] = useState(false)
  const [editingRole, setEditingRole] = useState<RoleItem | null>(null)
  const [form] = Form.useForm<RoleFormValues>()
  const [scopeType, setScopeType] = useState<string>('platform')

  // Resource assignment modal
  const [resModalOpen, setResModalOpen] = useState(false)
  const [resTarget, setResTarget] = useState<RoleItem | null>(null)
  const [resTree, setResTree] = useState<DataNode[]>([])
  const [resResourceMap, setResResourceMap] = useState<Map<string, ResourceNode>>(new Map())
  const [checkedResKeys, setCheckedResKeys] = useState<string[]>([])
  const [loadingRes, setLoadingRes] = useState(false)

  const openRoleModal = (role: RoleItem | null) => {
    setEditingRole(role)
    if (role) {
      setScopeType(role.scope_type)
      form.setFieldsValue({
        name: role.name,
        code: role.code,
        scope_type: role.scope_type,
        tenant_id: role.tenant_id ?? undefined,
        description: role.description,
      })
    } else {
      setScopeType('platform')
      form.resetFields()
    }
    setRoleModalOpen(true)
  }

  const handleSaveRole = async () => {
    const values = await form.validateFields()
    try {
      if (editingRole) {
        await updateRole(editingRole.id, { name: values.name, description: values.description })
        message.success('角色已更新')
      } else {
        await createRole({
          scope_type: values.scope_type,
          tenant_id: values.scope_type === 'tenant' ? values.tenant_id : undefined,
          name: values.name,
          code: values.code,
          description: values.description,
        })
        message.success('角色已创建')
      }
      setRoleModalOpen(false)
      void actionRef.current?.reload()
    } catch (err) {
      message.error(getApiErrorMessage(err, '保存失败'))
    }
  }

  const handleDeleteRole = async (id: string) => {
    try {
      await deleteRole(id)
      message.success('角色已删除')
      void actionRef.current?.reload()
    } catch (err) {
      message.error(getApiErrorMessage(err, '删除失败'))
    }
  }

  const openResModal = async (role: RoleItem) => {
    setResTarget(role)
    setLoadingRes(true)
    setResModalOpen(true)
    try {
      const [tree, assigned] = await Promise.all([
        getResourceTree(),
        getRoleResources(role.id),
      ])
      const rmap = buildResourceMap(tree)
      setResResourceMap(rmap)
      setResTree(resourceNodesToDataNodes(tree))
      setCheckedResKeys(assigned.map((r) => r.id))
    } catch (err) {
      message.error(getApiErrorMessage(err, '加载资源失败'))
    } finally {
      setLoadingRes(false)
    }
  }

  const handleSaveRes = async () => {
    if (!resTarget) return
    try {
      // Expand checked keys with required menu ancestors (no tree propagation)
      const finalIds = expandWithMenuAncestors(checkedResKeys, resResourceMap)
      await setRoleResources(resTarget.id, finalIds)
      message.success('资源分配已保存')
      setResModalOpen(false)
    } catch (err) {
      message.error(getApiErrorMessage(err, '保存失败'))
    }
  }

  const roleColumns: ProColumns<RoleItem>[] = [
    { title: '角色名', dataIndex: 'name', width: 160 },
    {
      title: '角色码',
      dataIndex: 'code',
      width: 200,
      render: (_, row) => <Typography.Text copyable>{row.code}</Typography.Text>,
    },
    {
      title: '作用域',
      dataIndex: 'scope_type',
      width: 100,
      render: (_, row) => (
        <Tag color={row.scope_type === 'platform' ? 'purple' : 'blue'}>{row.scope_type}</Tag>
      ),
    },
    {
      title: '租户',
      dataIndex: 'tenant_id',
      width: 220,
      ellipsis: true,
      render: (_, row) =>
        row.tenant_id ? (
          <Typography.Text copyable style={{ fontSize: 12 }}>{row.tenant_id}</Typography.Text>
        ) : (
          <Typography.Text type="secondary">—</Typography.Text>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (_, row) =>
        row.status === 'active' ? <Tag color="success">启用</Tag> : <Tag>停用</Tag>,
    },
    {
      title: '内置',
      dataIndex: 'built_in',
      width: 70,
      render: (_, row) => (row.built_in ? <Tag>内置</Tag> : null),
    },
    {
      title: '操作',
      valueType: 'option',
      width: 200,
      render: (_, row) => [
        <Access key="res" code="platform:iam:btn:role:resource:assign">
          <a key="res" onClick={() => void openResModal(row)}>
            <SafetyCertificateOutlined /> 分配资源
          </a>
        </Access>,
        <Access key="edit" code="platform:iam:btn:role:update">
          <a key="edit" onClick={() => openRoleModal(row)}>
            <EditOutlined /> 编辑
          </a>
        </Access>,
        <Access key="del" code="platform:iam:btn:role:delete">
          {!row.built_in && (
            <Popconfirm
              key="del"
              title="确认删除角色？"
              description="删除后不可恢复，已分配此角色的用户将受到影响。"
              onConfirm={() => void handleDeleteRole(row.id)}
              okText="删除"
              cancelText="取消"
              okButtonProps={{ danger: true }}
            >
              <a style={{ color: '#ff4d4f' }}>
                <DeleteOutlined /> 删除
              </a>
            </Popconfirm>
          )}
        </Access>,
      ],
    },
  ]

  return (
    <>
      <ProTable<RoleItem>
        actionRef={actionRef}
        rowKey="id"
        search={false}
        columns={roleColumns}
        pagination={{ pageSize: 10 }}
        locale={{ emptyText: <EmptyState description="暂无角色" /> }}
        toolBarRender={() => [
          <Access key="create" code="platform:iam:btn:role:create">
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => openRoleModal(null)}
            >
              新建角色
            </Button>
          </Access>,
        ]}
        request={async () => {
          try {
            const res = await listRoles()
            return { data: res.list, total: res.total, success: true }
          } catch (err) {
            message.error(getApiErrorMessage(err, '加载角色失败'))
            return { data: [], total: 0, success: false }
          }
        }}
      />

      {/* Create / Edit Role Modal */}
      <Modal
        title={editingRole ? '编辑角色' : '新建角色'}
        open={roleModalOpen}
        onOk={() => void handleSaveRole()}
        onCancel={() => setRoleModalOpen(false)}
        okText="保存"
        cancelText="取消"
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="角色名" rules={[{ required: true }]}>
            <Input placeholder="如：平台只读员" />
          </Form.Item>
          <Form.Item
            name="code"
            label="角色码"
            rules={[{ required: true }]}
            tooltip="创建后不可修改；命名示例：platform:auditor"
          >
            <Input placeholder="如：platform:auditor" disabled={!!editingRole} />
          </Form.Item>
          <Form.Item name="scope_type" label="作用域" rules={[{ required: true }]}>
            <Select
              disabled={!!editingRole}
              onChange={(val) => setScopeType(val as string)}
            >
              <Select.Option value="platform">platform（平台）</Select.Option>
              <Select.Option value="tenant">tenant（租户）</Select.Option>
            </Select>
          </Form.Item>
          {scopeType === 'tenant' && (
            <Form.Item
              name="tenant_id"
              label="租户 ID"
              rules={[{ required: true, message: '租户角色必须填写租户 ID' }]}
            >
              <Input placeholder="租户 UUID" disabled={!!editingRole} />
            </Form.Item>
          )}
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} placeholder="可选备注" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Assign Resources Modal */}
      <Modal
        title={`分配资源 · ${resTarget?.name ?? ''}`}
        open={resModalOpen}
        onOk={() => void handleSaveRes()}
        onCancel={() => setResModalOpen(false)}
        okText="保存"
        cancelText="取消"
        width={560}
      >
        <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 8, fontSize: 12 }}>
          勾选资源后，系统自动补充所需 menu 类型祖先节点。父子节点独立勾选，不联动。
        </Typography.Text>
        {loadingRes ? (
          <Spin style={{ display: 'block', margin: '32px auto' }} />
        ) : (
          <Tree
            checkable
            checkStrictly
            defaultExpandAll
            treeData={resTree}
            checkedKeys={checkedResKeys}
            onCheck={(checked) => {
              const keys = Array.isArray(checked)
                ? checked
                : (checked as { checked: React.Key[]; halfChecked: React.Key[] }).checked
              setCheckedResKeys(keys as string[])
            }}
            style={{ maxHeight: 420, overflowY: 'auto' }}
          />
        )}
      </Modal>
    </>
  )
}

// ─── Resources Tab ────────────────────────────────────────────────────────────

type ResourceFormValues = {
  parent_id?: string | null
  type: string
  name: string
  code: string
  path?: string
  icon?: string
  method?: string
  api_path?: string
  sort?: number
  description?: string
  visible?: boolean
  status?: string
}

function ResourcesTab() {
  const { message } = App.useApp()
  const [tree, setTree] = useState<ResourceNode[]>([])
  const [flatList, setFlatList] = useState<ResourceItem[]>([])
  const [loading, setLoading] = useState(false)
  const [resModalOpen, setResModalOpen] = useState(false)
  const [editingRes, setEditingRes] = useState<ResourceItem | null>(null)
  const [form] = Form.useForm<ResourceFormValues>()

  const loadData = async () => {
    setLoading(true)
    try {
      // Use listResources without status filter to include disabled resources
      const flat = await listResources()
      setFlatList(flat.list)
      setTree(buildTreeFromFlat(flat.list))
    } catch (err) {
      message.error(getApiErrorMessage(err, '加载资源失败'))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void loadData()
  }, [])  // eslint-disable-line react-hooks/exhaustive-deps

  const openResModal = (res: ResourceItem | null) => {
    setEditingRes(res)
    if (res) {
      form.setFieldsValue({
        parent_id: res.parent_id ?? undefined,
        type: res.type,
        name: res.name,
        code: res.code,
        path: res.path,
        icon: res.icon,
        method: res.method,
        api_path: res.api_path,
        sort: res.sort,
        description: res.description,
        visible: res.visible,
        status: res.status,
      })
    } else {
      form.resetFields()
    }
    setResModalOpen(true)
  }

  const handleSaveRes = async () => {
    const values = await form.validateFields()
    try {
      if (editingRes) {
        await updateResource(editingRes.id, {
          parent_id: values.parent_id ?? null,
          name: values.name,
          path: values.path,
          icon: values.icon,
          method: values.method,
          api_path: values.api_path,
          sort: values.sort,
          description: values.description,
          visible: values.visible,
          status: values.status,
        })
        message.success('资源已更新')
      } else {
        await createResource({
          parent_id: values.parent_id ?? null,
          type: values.type,
          name: values.name,
          code: values.code,
          path: values.path,
          icon: values.icon,
          method: values.method,
          api_path: values.api_path,
          sort: values.sort,
          description: values.description,
          visible: values.visible,
        })
        message.success('资源已创建')
      }
      setResModalOpen(false)
      void loadData()
    } catch (err) {
      message.error(getApiErrorMessage(err, '保存失败'))
    }
  }

  const handleDelete = async (id: string) => {
    try {
      await deleteResource(id)
      message.success('资源已删除')
      void loadData()
    } catch (err) {
      message.error(getApiErrorMessage(err, '删除失败，可能存在子节点或已被角色引用'))
    }
  }

  const resColumns = [
    {
      title: '名称',
      dataIndex: 'name',
      width: 180,
    },
    {
      title: '类型',
      dataIndex: 'type',
      width: 90,
      render: (_: unknown, row: ResourceItem) => (
        <Tag color={row.type === 'menu' ? 'blue' : row.type === 'api' ? 'green' : 'orange'}>
          {row.type}
        </Tag>
      ),
    },
    {
      title: '权限码',
      dataIndex: 'code',
      render: (_: unknown, row: ResourceItem) => (
        <Typography.Text copyable style={{ fontSize: 12 }}>
          {row.code}
        </Typography.Text>
      ),
    },
    {
      title: '路径/API',
      dataIndex: 'path',
      ellipsis: true,
      render: (_: unknown, row: ResourceItem) => row.path || row.api_path || '—',
    },
    {
      title: '排序',
      dataIndex: 'sort',
      width: 70,
      render: (_: unknown, row: ResourceItem) => row.sort ?? '—',
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (_: unknown, row: ResourceItem) =>
        row.status === 'active' ? <Tag color="success">启用</Tag> : <Tag>停用</Tag>,
    },
    {
      title: '操作',
      key: 'action',
      width: 160,
      render: (_: unknown, row: ResourceItem) => (
        <Space size="middle">
          <Access code="platform:iam:btn:resource:update">
            <a onClick={() => openResModal(row)}>
              <EditOutlined /> 编辑
            </a>
          </Access>
          <Access code="platform:iam:btn:resource:delete">
            <Popconfirm
              title="确认删除？"
              description="有子节点或已被角色引用时将返回冲突错误。"
              onConfirm={() => void handleDelete(row.id)}
              okText="删除"
              cancelText="取消"
              okButtonProps={{ danger: true }}
            >
              <a style={{ color: '#ff4d4f' }}>
                <DeleteOutlined /> 删除
              </a>
            </Popconfirm>
          </Access>
        </Space>
      ),
    },
  ]

  return (
    <>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'flex-end' }}>
        <Access code="platform:iam:btn:resource:create">
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => openResModal(null)}
          >
            新建资源
          </Button>
        </Access>
      </div>

      <Spin spinning={loading}>
        <Table<ResourceNode>
          dataSource={tree}
          rowKey="id"
          columns={resColumns}
          childrenColumnName="children"
          expandable={{ defaultExpandAllRows: true }}
          pagination={false}
          locale={{ emptyText: <EmptyState description="暂无资源" /> }}
          size="small"
        />
      </Spin>

      <Modal
        title={editingRes ? '编辑资源' : '新建资源'}
        open={resModalOpen}
        onOk={() => void handleSaveRes()}
        onCancel={() => setResModalOpen(false)}
        okText="保存"
        cancelText="取消"
        width={560}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="type" label="类型" rules={[{ required: true }]}>
            <Select disabled={!!editingRes}>
              <Select.Option value="menu">menu（菜单）</Select.Option>
              <Select.Option value="api">api（接口）</Select.Option>
              <Select.Option value="button">button（按钮）</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}>
            <Input placeholder="如：用户管理" />
          </Form.Item>
          <Form.Item
            name="code"
            label="权限码"
            rules={[{ required: true }]}
            tooltip="全局唯一，创建后不可修改"
          >
            <Input
              placeholder="如：platform:iam:user:read"
              disabled={!!editingRes}
            />
          </Form.Item>
          <Form.Item name="parent_id" label="父节点">
            <Select allowClear placeholder="根节点（无父节点）">
              {flatList
                .filter((r) => r.type === 'menu' && r.id !== editingRes?.id)
                .map((r) => (
                  <Select.Option key={r.id} value={r.id}>
                    {r.name} ({r.code})
                  </Select.Option>
                ))}
            </Select>
          </Form.Item>
          <Form.Item name="path" label="前端路径（menu 用）">
            <Input placeholder="/platform/iam" />
          </Form.Item>
          <Form.Item name="icon" label="图标名（menu 用）">
            <Input placeholder="TeamOutlined" />
          </Form.Item>
          <Form.Item name="method" label="HTTP 方法（api 用）">
            <Select allowClear>
              {['GET', 'POST', 'PATCH', 'PUT', 'DELETE'].map((m) => (
                <Select.Option key={m} value={m}>
                  {m}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item name="api_path" label="API 路径（api 用）">
            <Input placeholder="/api/v1/platform/iam/users" />
          </Form.Item>
          <Form.Item name="sort" label="排序">
            <InputNumber style={{ width: '100%' }} min={0} />
          </Form.Item>
          {editingRes && (
            <Form.Item name="status" label="状态">
              <Select>
                <Select.Option value="active">启用</Select.Option>
                <Select.Option value="disabled">停用</Select.Option>
              </Select>
            </Form.Item>
          )}
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </>
  )
}

// ─── IamPage ─────────────────────────────────────────────────────────────────

export function IamPage() {
  const location = useLocation()
  const navigate = useNavigate()
  const activeKey = getIamTabFromPath(location.pathname)
  const tenantView = location.pathname.startsWith('/tenant/iam')
  const iamBase = tenantView ? '/tenant/iam' : '/platform/iam'

  const handleTabChange = (key: string) => {
    const tab = key as 'users' | 'roles' | 'resources'
    navigate(`${iamBase}/${tab}`, { replace: true })
  }

  return (
    <PageContainer title="用户角色" description="IAM / RBAC 管理：用户角色分配、角色 CRUD 与资源授权、资源树维护。">
      <Tabs
        activeKey={activeKey}
        onChange={handleTabChange}
        items={[
          {
            key: 'users',
            label: (
              <span>
                <TeamOutlined /> 用户
              </span>
            ),
            children: <UsersTab />,
          },
          {
            key: 'roles',
            label: (
              <span>
                <SafetyCertificateOutlined /> 角色
              </span>
            ),
            children: <RolesTab />,
          },
          ...(tenantView
            ? []
            : [
                {
                  key: 'resources',
                  label: (
                    <span>
                      <EditOutlined /> 资源
                    </span>
                  ),
                  children: <ResourcesTab />,
                },
              ]),
        ]}
      />
    </PageContainer>
  )
}
