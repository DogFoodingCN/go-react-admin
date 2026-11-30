import { Empty } from 'antd'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { useAuthStore } from '@/shared/auth/auth-store'
import type { MenuNode } from '@/platform/iam/api'
import { BasicLayout } from '@/app/layouts/BasicLayout'
import { RequireAuth } from '@/shared/auth/RequireAuth'
import { SetupGate } from '@/shared/setup/SetupGate'
import { RequirePermission } from '@/shared/access/RequirePermission'
import { LoginPage } from '@/platform/auth/pages/LoginPage'
import { SetupPage } from '@/platform/setup/pages/SetupPage'
import { DashboardPage } from '@/platform/dashboard/pages/DashboardPage'
import { TenantListPage } from '@/platform/tenant/pages/TenantListPage'
import { AppListPage } from '@/platform/app/pages/AppListPage'
import { IamPage } from '@/platform/iam/pages/IamPage'
import { AuditPage } from '@/platform/audit/pages/AuditPage'
import { DemoListPage } from '@/apps/demo/pages/DemoListPage'

function firstMenuPath(nodes: MenuNode[]): string | null {
  for (const node of nodes) {
    if (node.path) return node.path
    const child = firstMenuPath(node.children ?? [])
    if (child) return child
  }
  return null
}

function HomeRedirect() {
  const loaded = useAuthStore((s) => s.authorizationLoaded)
  const menuTree = useAuthStore((s) => s.menuTree)
  if (!loaded) return null
  const path = firstMenuPath(menuTree)
  if (!path) {
    return <Empty description="当前账号没有可访问的菜单" style={{ marginTop: 80 }} />
  }
  return <Navigate to={path} replace />
}

export function AppRouter() {
  return (
    <BrowserRouter>
      <SetupGate>
        <Routes>
          <Route path="/setup" element={<SetupPage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route
            path="/"
            element={
              <RequireAuth>
                <BasicLayout />
              </RequireAuth>
            }
          >
            <Route index element={<HomeRedirect />} />
            {/* Dashboard: open to all authenticated users */}
            <Route
              path="platform/dashboard"
              element={
                <RequirePermission code="platform:dashboard">
                  <DashboardPage />
                </RequirePermission>
              }
            />
            {/* Protected routes: require specific menu permission codes */}
            <Route
              path="platform/tenants"
              element={
                <RequirePermission code="platform:tenant:menu">
                  <TenantListPage />
                </RequirePermission>
              }
            />
            <Route
              path="platform/apps"
              element={
                <RequirePermission code="platform:app:menu">
                  <AppListPage />
                </RequirePermission>
              }
            />
            {/* IAM: index + sub-paths (/users, /roles, /resources) all render IamPage;
                the page reads pathname to activate the correct tab. */}
            <Route path="platform/iam">
              <Route
                index
                element={
                  <RequirePermission code="platform:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
              <Route
                path="users"
                element={
                  <RequirePermission code="platform:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
              <Route
                path="roles"
                element={
                  <RequirePermission code="platform:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
              <Route
                path="resources"
                element={
                  <RequirePermission code="platform:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
            </Route>
            <Route path="tenant/iam">
              <Route
                index
                element={
                  <RequirePermission code="tenant:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
              <Route
                path="users"
                element={
                  <RequirePermission code="tenant:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
              <Route
                path="roles"
                element={
                  <RequirePermission code="tenant:iam:menu">
                    <IamPage />
                  </RequirePermission>
                }
              />
            </Route>
            <Route
              path="platform/audit"
              element={
                <RequirePermission code="platform:audit:menu">
                  <AuditPage />
                </RequirePermission>
              }
            />
            <Route
              path="apps/demo/list"
              element={
                <RequirePermission code="demo:menu">
                  <DemoListPage />
                </RequirePermission>
              }
            />
            <Route
              path="apps/demo"
              element={<Navigate to="/apps/demo/list" replace />}
            />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </SetupGate>
    </BrowserRouter>
  )
}
