import { useEffect, useRef, useState } from 'react'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { ProLayout } from '@ant-design/pro-components'
import type { MenuDataItem } from '@ant-design/pro-components'
import { App, Avatar, Badge, Button, Dropdown, Empty, Popover, Space, Typography } from 'antd'
import {
  BellOutlined,
  DownOutlined,
  FullscreenOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  RightOutlined,
  SettingOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { useAuthStore } from '@/shared/auth/auth-store'
import { useTenantStore } from '@/shared/tenant/tenant-store'
import { getMe } from '@/platform/iam/api'
import { menuNodesToRoutes } from './menu-utils'

/** Recursively render sidebar menu items with child support. */
function renderMenuItems(
  items: MenuDataItem[],
  pathname: string,
  depth = 0,
): React.ReactNode {
  return items.map((item) => {
    const isDashboard = item.path === '/platform/dashboard'
    const selected = isDashboard
      ? pathname === item.path
      : Boolean(item.path && pathname.startsWith(item.path))
    const hasChildren = Boolean(item.children?.length)

    return (
      <div key={item.path} className={depth > 0 ? 'sidebar-exact-menu__sub' : undefined}>
        <Link
          className={`sidebar-exact-menu__item${selected ? ' is-selected' : ''}`}
          to={item.path || '/'}
          aria-current={selected ? 'page' : undefined}
        >
          <span className="sidebar-exact-menu__icon">{item.icon}</span>
          <span>{item.name}</span>
          {hasChildren ? <DownOutlined className="sidebar-exact-menu__arrow" /> : null}
        </Link>
        {hasChildren && (
          <div className="sidebar-exact-menu__children">
            {renderMenuItems(item.children!, pathname, depth + 1)}
          </div>
        )}
      </div>
    )
  })
}

export function BasicLayout() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const location = useLocation()
  const [collapsed, setCollapsed] = useState(false)
  const userName = useAuthStore((s) => s.userName)
  const token = useAuthStore((s) => s.token)
  const menuTree = useAuthStore((s) => s.menuTree)
  const clearAuth = useAuthStore((s) => s.clearAuth)
  const setMe = useAuthStore((s) => s.setMe)
  const clearAuthorization = useAuthStore((s) => s.clearAuthorization)
  const startAuthorizationLoad = useAuthStore((s) => s.startAuthorizationLoad)
  const tenantName = useTenantStore((s) => s.tenantName)
  const tenantId = useTenantStore((s) => s.tenantId)
  const setTenant = useTenantStore((s) => s.setTenant)
  const clearTenant = useTenantStore((s) => s.clearTenant)
  const canAccessPlatform = useAuthStore((s) => s.canAccessPlatform)
  const tenants = useAuthStore((s) => s.tenants)
  const authorizationLoaded = useAuthStore((s) => s.authorizationLoaded)

  // Request-generation counter: each new fetch increments this; stale callbacks
  // compare their captured gen with the current ref and discard if they differ.
  const fetchGenRef = useRef(0)

  // Single effect: re-fetch /me whenever token or tenantId changes.
  // startAuthorizationLoad clears stale state before every fetch, ensuring
  // guards stay closed until the new /me response arrives.
  useEffect(() => {
    if (!token) return

    startAuthorizationLoad()
    const gen = ++fetchGenRef.current

    getMe()
      .then((me) => {
        if (gen !== fetchGenRef.current) return
        if (!useTenantStore.getState().tenantId && me.view === 'none' && me.default_tenant_id) {
          const match = me.tenants?.find((item) => item.id === me.default_tenant_id)
          setTenant(me.default_tenant_id, match?.name || me.default_tenant_id)
          return
        }
        if (me.view === 'tenant' && me.tenant_name) {
          useTenantStore.setState({ tenantName: me.tenant_name })
        }
        setMe(me)
      })
      .catch(() => {
        if (gen !== fetchGenRef.current) return  // stale
        // /me failed — fail-closed: guard unlocks but permissions are empty
        clearAuthorization()
      })
  // Dependencies: token and tenantId trigger a fresh /me; store actions are stable.
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token, tenantId])

  useEffect(() => {
    if (!authorizationLoaded || menuTree.length === 0) return
    const paths: string[] = []
    const walk = (nodes: typeof menuTree) => {
      for (const node of nodes) {
        if (node.path) paths.push(node.path)
        if (node.children?.length) walk(node.children)
      }
    }
    walk(menuTree)
    const allowed = paths.some(
      (path) => location.pathname === path || location.pathname.startsWith(`${path}/`),
    )
    if (!allowed && paths[0]) navigate(paths[0], { replace: true })
  }, [authorizationLoaded, menuTree, location.pathname, navigate])

  // Fail-closed: authenticated users always use backend menu only.
  // Empty backend menu → empty navigation (never fall back to static list).
  const menuData: MenuDataItem[] = menuNodesToRoutes(menuTree)

  return (
    <div className="app-shell">
      <ProLayout
        title="go-react-admin"
        logo="/brand/logo-mark.svg"
        layout="side"
        navTheme="light"
        siderWidth={240}
        collapsed={collapsed}
        onCollapse={setCollapsed}
        collapsedButtonRender={false}
        headerRender={false}
        fixSiderbar
        token={{
          header: {
            heightLayoutHeader: 64,
            colorBgHeader: '#fff',
            colorHeaderTitle: '#172b4d',
            colorTextMenu: '#172b4d',
          },
          sider: {
            colorMenuBackground: '#071d57',
            colorTextMenu: '#b8c8e8',
            colorTextMenuSelected: '#fff',
            colorBgMenuItemSelected: '#1769e8',
          },
        }}
        location={{ pathname: location.pathname }}
        route={{ path: '/', routes: menuData }}
        contentStyle={{ margin: 0, padding: 0 }}
        menuContentRender={() => (
          <nav className="sidebar-exact-menu" aria-label="主导航">
            {renderMenuItems(menuData, location.pathname)}
          </nav>
        )}
      >
        <div className="shell-main">
          <header className="shell-header">
            <div className="shell-header-left">
              <Button
                type="text"
                className="shell-icon-button"
                aria-label={collapsed ? '展开侧栏' : '收起侧栏'}
                icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                onClick={() => setCollapsed((value) => !value)}
              />
              <div className="shell-breadcrumb">
                <span>
                  {tenantId ? tenantName || '租户' : canAccessPlatform ? '平台' : '未分配'}
                </span>
                <RightOutlined />
                <strong>工作台</strong>
              </div>
            </div>
            <Space size={8}>
              <Dropdown
                trigger={['click']}
                menu={{
                  selectedKeys: [tenantId || 'platform'],
                  onClick: ({ key }) => {
                    startAuthorizationLoad()
                    if (key === 'platform') {
                      clearTenant()
                    } else {
                      const tenant = tenants.find((item) => item.id === key)
                      if (tenant) setTenant(tenant.id, tenant.name)
                    }
                    navigate('/')
                  },
                  items: [
                    ...(canAccessPlatform
                      ? [{ key: 'platform', label: '平台视角' }]
                      : []),
                    ...tenants.map((tenant) => ({ key: tenant.id, label: tenant.name })),
                  ],
                }}
              >
                <button className="shell-tenant-select" type="button">
                  {tenantId ? tenantName || '租户' : canAccessPlatform ? '平台视角' : '选择租户'}{' '}
                  <DownOutlined />
                </button>
              </Dropdown>
              <Popover
                trigger="click"
                placement="bottomRight"
                content={
                  <section className="shell-notification-panel">
                    <header>
                      <Typography.Title level={5}>消息通知</Typography.Title>
                      <Typography.Link>全部已读</Typography.Link>
                    </header>
                    <Empty
                      image={Empty.PRESENTED_IMAGE_SIMPLE}
                      description={
                        <Space direction="vertical" size={2}>
                          <Typography.Text strong>暂无新通知</Typography.Text>
                          <Typography.Text type="secondary">
                            系统消息会在这里显示
                          </Typography.Text>
                        </Space>
                      }
                    />
                  </section>
                }
              >
                <Button
                  type="text"
                  className="shell-icon-button"
                  aria-label="消息通知"
                  icon={
                    <Badge count={0} size="small">
                      <BellOutlined />
                    </Badge>
                  }
                />
              </Popover>
              <span className="shell-header-divider" />
              <Dropdown
                trigger={['click']}
                menu={{
                  items: [
                    {
                      key: 'settings',
                      icon: <SettingOutlined />,
                      label: '个人设置',
                      onClick: () => message.info('个人设置功能待接入'),
                    },
                    { type: 'divider' },
                    {
                      key: 'logout',
                      icon: <LogoutOutlined />,
                      label: '退出登录',
                      onClick: () => {
                        clearAuth()
                        clearTenant()
                        navigate('/login', { replace: true })
                      },
                    },
                  ],
                }}
              >
                <Button type="text" className="shell-user-trigger">
                  <Avatar size={32} icon={<UserOutlined />} />
                  <span className="shell-user-title">
                    <strong>{userName || '未登录'}</strong>
                  </span>
                  <DownOutlined />
                </Button>
              </Dropdown>
              <Button
                type="text"
                className="shell-icon-button"
                aria-label="全屏"
                icon={<FullscreenOutlined />}
                onClick={() => {
                  if (document.fullscreenElement) {
                    void document.exitFullscreen()
                  } else {
                    void document.documentElement.requestFullscreen()
                  }
                }}
              />
            </Space>
          </header>
          <main className={location.pathname === '/platform/dashboard' ? 'shell-content shell-content--dashboard' : 'shell-content'}>
            <Outlet />
          </main>
        </div>
      </ProLayout>
    </div>
  )
}
