import {
  ApartmentOutlined,
  AppstoreOutlined,
  AuditOutlined,
  ClusterOutlined,
  DashboardOutlined,
  ExperimentOutlined,
  GlobalOutlined,
  SafetyCertificateFilled,
  SafetyCertificateOutlined,
  SafetyOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons'
import React from 'react'
import type { MenuDataItem } from '@ant-design/pro-components'
import type { MenuNode } from '@/platform/iam/api'

// Map icon-name strings (from backend) to React icon nodes
export const ICON_MAP: Record<string, React.ReactNode> = {
  ApartmentOutlined: React.createElement(ApartmentOutlined),
  DashboardOutlined: React.createElement(DashboardOutlined),
  ClusterOutlined: React.createElement(ClusterOutlined),
  AppstoreOutlined: React.createElement(AppstoreOutlined),
  GlobalOutlined: React.createElement(GlobalOutlined),
  TeamOutlined: React.createElement(TeamOutlined),
  AuditOutlined: React.createElement(AuditOutlined),
  ExperimentOutlined: React.createElement(ExperimentOutlined),
  SafetyCertificateFilled: React.createElement(SafetyCertificateFilled),
  SafetyCertificateOutlined: React.createElement(SafetyCertificateOutlined),
  SafetyOutlined: React.createElement(SafetyOutlined),
  UserOutlined: React.createElement(UserOutlined),
}

const MENU_CODE_ICON_MAP: Record<string, React.ReactNode> = {
  'platform:dashboard': ICON_MAP.DashboardOutlined,
  'platform:tenant:menu': ICON_MAP.GlobalOutlined,
  'platform:app:menu': ICON_MAP.AppstoreOutlined,
  'platform:iam:menu': ICON_MAP.SafetyOutlined,
  'platform:iam:user:menu': ICON_MAP.TeamOutlined,
  'platform:iam:role:menu': ICON_MAP.SafetyCertificateOutlined,
  'platform:iam:resource:menu': ICON_MAP.ApartmentOutlined,
  'platform:audit:menu': ICON_MAP.AuditOutlined,
  'demo:menu': ICON_MAP.ExperimentOutlined,
}

/** Convert backend menu nodes to ProLayout route items (recursive). */
export function menuNodesToRoutes(nodes: MenuNode[]): MenuDataItem[] {
  return nodes
    .filter((n) => n.visible)
    .sort((a, b) => a.sort - b.sort)
    .map((n) => ({
      path: n.path,
      name: n.name,
      icon: ICON_MAP[n.icon] ?? MENU_CODE_ICON_MAP[n.code] ?? ICON_MAP.AppstoreOutlined,
      children: n.children?.length ? menuNodesToRoutes(n.children) : undefined,
    }))
}
