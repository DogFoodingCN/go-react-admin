# Server 模块地图

栈：方案 A。分层重构后均为 **example/stub**（无真实业务）。

## 装配

| 模块 | 路径 | 状态 |
|------|------|------|
| module 接口 | `internal/module` | ready |
| bootstrap | `internal/bootstrap` | ready |
| config | `internal/config` | ready |

## Shared

| 模块 | 路径 | 状态 |
|------|------|------|
| middleware | `internal/shared/middleware` | ready |
| authjwt | `internal/shared/authjwt` | ready |
| ctx | `internal/shared/ctx` | ready |
| db | `internal/shared/db` | ready |
| migrate | `internal/shared/migrate` | ready（版本化 SQL、同会话 advisory lock、重复执行幂等） |
| response / errors / pagination | `internal/shared/*` | ready |

## Platform（均含 module + handler/service/repo）

| 模块 | 路径前缀 | HTTP | 状态 |
|------|----------|------|------|
| setup | `internal/platform/setup` | `GET/POST /api/v1/setup/*` | ready（status / test-connection / initialize；缺库则 CREATE DATABASE；AutoMigrate） |
| db ensure | `internal/shared/db` | `OpenEnsuring` / `EnsureDatabase` | ready（Setup 测连与初始化用） |
| auth | `internal/platform/auth` | `POST /api/v1/auth/login` | ready（有 platform_users 时 bcrypt；无 DB 仍 stub） |
| tenant | `internal/platform/tenant` | `GET/POST /api/v1/platform/tenants` · `GET/PATCH /:id` | ready（DB 空时 stub） |
| app | `internal/platform/app` | `GET /api/v1/platform/apps` | example |
| iam | `internal/platform/iam` | `/api/v1/platform/iam/me` · `/resources/*` · `/roles/*` · `/users/*/roles` | ready（菜单/API/按钮资源树、双作用域角色、用户授权、审计） |
| audit | `internal/platform/audit` | `GET /api/v1/platform/audit` | example |
| setting | — | — | planned |

## Apps

| app_code | 路径 | HTTP | 状态 |
|----------|------|------|------|
| demo | `internal/apps/demo` | `/api/v1/apps/demo/items/*` | ready（租户角色 + API 权限中间件） |

## RBAC 安全边界

- 平台路由只使用平台角色鉴权；租户路由只使用当前租户角色鉴权。
- 内置平台超管拥有全部有效资源，角色本身不可修改、停用或删除。
- 非超管只能委派自己持有的角色和资源，且不能删除目标已有的更高权限。
- 启动及首次 Setup 均自动执行 RBAC 迁移；空库和重复执行已用 PostgreSQL 验证。
