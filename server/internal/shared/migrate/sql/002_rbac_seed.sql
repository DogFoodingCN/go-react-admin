-- 002_rbac_seed.sql
-- Built-in platform super_admin role, system IAM resources, role_resources, user backfill.
-- All inserts use ON CONFLICT DO NOTHING for idempotency.

-- ─── 1. Built-in platform super admin role ───────────────────────────────────
INSERT INTO roles (id, scope_type, tenant_id, name, code, description, status, built_in)
VALUES ('00000000-0000-0000-0000-000000000001',
        'platform', NULL,
        '平台超级管理员', 'platform_super_admin',
        '内置平台超管，自动拥有所有有效资源', 'active', TRUE)
ON CONFLICT (id) DO NOTHING;

-- ─── 2. System IAM resources ─────────────────────────────────────────────────

-- ── 2.1 Top-level menus ──────────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, path, icon, sort, status)
VALUES
  ('10000000-0000-0000-0000-000000000001', NULL, 'menu', '工作台',       'platform:dashboard',   '/platform/dashboard',  'DashboardOutlined',    10, 'active'),
  ('10000000-0000-0000-0000-000000000002', NULL, 'menu', '租户管理',     'platform:tenant:menu', '/platform/tenants',    'GlobalOutlined',       20, 'active'),
  ('10000000-0000-0000-0000-000000000003', NULL, 'menu', '应用管理',     'platform:app:menu',    '/platform/apps',       'AppstoreOutlined',     30, 'active'),
  ('10000000-0000-0000-0000-000000000004', NULL, 'menu', '权限管理',     'platform:iam:menu',    '/platform/iam',        'SafetyOutlined',       40, 'active'),
  ('10000000-0000-0000-0000-000000000005', NULL, 'menu', '审计日志',     'platform:audit:menu',  '/platform/audit',      'AuditOutlined',        50, 'active'),
  ('10000000-0000-0000-0000-000000000006', NULL, 'menu', 'Demo 应用',    'demo:menu',            '/apps/demo',           'ExperimentOutlined',   60, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.2 IAM sub-menus ────────────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, path, icon, sort, status)
VALUES
  ('10000000-0000-0000-0000-000000000041', '10000000-0000-0000-0000-000000000004', 'menu', '用户管理',   'platform:iam:user:menu',     '/platform/iam/users',     'TeamOutlined',              41, 'active'),
  ('10000000-0000-0000-0000-000000000042', '10000000-0000-0000-0000-000000000004', 'menu', '角色管理',   'platform:iam:role:menu',     '/platform/iam/roles',     'SafetyCertificateOutlined', 42, 'active'),
  ('10000000-0000-0000-0000-000000000043', '10000000-0000-0000-0000-000000000004', 'menu', '资源管理',   'platform:iam:resource:menu', '/platform/iam/resources', 'ApartmentOutlined',         43, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.3 Tenant API resources ─────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  ('20000000-0000-0000-0000-000000000021', '10000000-0000-0000-0000-000000000002', 'api', '租户列表',  'platform:tenant:read',   'GET',   '/api/v1/platform/tenants',       21, 'active'),
  ('20000000-0000-0000-0000-000000000022', '10000000-0000-0000-0000-000000000002', 'api', '创建租户',  'platform:tenant:create', 'POST',  '/api/v1/platform/tenants',       22, 'active'),
  ('20000000-0000-0000-0000-000000000023', '10000000-0000-0000-0000-000000000002', 'api', '更新租户',  'platform:tenant:update', 'PATCH', '/api/v1/platform/tenants/:id',   23, 'active')
ON CONFLICT (code) DO NOTHING;

-- Tenant buttons
INSERT INTO iam_resources (id, parent_id, type, name, code, sort, status)
VALUES
  ('30000000-0000-0000-0000-000000000021', '10000000-0000-0000-0000-000000000002', 'button', '新建租户', 'platform:tenant:btn:create', 21, 'active'),
  ('30000000-0000-0000-0000-000000000022', '10000000-0000-0000-0000-000000000002', 'button', '编辑租户', 'platform:tenant:btn:update', 22, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.4 App API resources ────────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  ('20000000-0000-0000-0000-000000000031', '10000000-0000-0000-0000-000000000003', 'api', '应用列表',  'platform:app:read',   'GET',    '/api/v1/platform/apps',       31, 'active'),
  ('20000000-0000-0000-0000-000000000032', '10000000-0000-0000-0000-000000000003', 'api', '创建应用',  'platform:app:create', 'POST',   '/api/v1/platform/apps',       32, 'active'),
  ('20000000-0000-0000-0000-000000000033', '10000000-0000-0000-0000-000000000003', 'api', '更新应用',  'platform:app:update', 'PATCH',  '/api/v1/platform/apps/:id',   33, 'active'),
  ('20000000-0000-0000-0000-000000000034', '10000000-0000-0000-0000-000000000003', 'api', '删除应用',  'platform:app:delete', 'DELETE', '/api/v1/platform/apps/:id',   34, 'active')
ON CONFLICT (code) DO NOTHING;

INSERT INTO iam_resources (id, parent_id, type, name, code, sort, status)
VALUES
  ('30000000-0000-0000-0000-000000000031', '10000000-0000-0000-0000-000000000003', 'button', '新建应用', 'platform:app:btn:create', 31, 'active'),
  ('30000000-0000-0000-0000-000000000032', '10000000-0000-0000-0000-000000000003', 'button', '编辑应用', 'platform:app:btn:update', 32, 'active'),
  ('30000000-0000-0000-0000-000000000033', '10000000-0000-0000-0000-000000000003', 'button', '删除应用', 'platform:app:btn:delete', 33, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.5 IAM API resources ────────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  ('20000000-0000-0000-0000-000000000041', '10000000-0000-0000-0000-000000000041', 'api', '用户列表',         'platform:iam:user:read',          'GET',  '/api/v1/platform/iam/users',              41, 'active'),
  ('20000000-0000-0000-0000-000000000042', '10000000-0000-0000-0000-000000000041', 'api', '获取用户角色',     'platform:iam:user:role:read',     'GET',  '/api/v1/platform/iam/users/:id/roles',    42, 'active'),
  ('20000000-0000-0000-0000-000000000043', '10000000-0000-0000-0000-000000000041', 'api', '分配用户角色',     'platform:iam:user:role:assign',   'PUT',  '/api/v1/platform/iam/users/:id/roles',    43, 'active'),
  ('20000000-0000-0000-0000-000000000044', '10000000-0000-0000-0000-000000000042', 'api', '角色列表',         'platform:iam:role:read',          'GET',  '/api/v1/platform/iam/roles',              44, 'active'),
  ('20000000-0000-0000-0000-000000000045', '10000000-0000-0000-0000-000000000042', 'api', '创建角色',         'platform:iam:role:create',        'POST', '/api/v1/platform/iam/roles',              45, 'active'),
  ('20000000-0000-0000-0000-000000000046', '10000000-0000-0000-0000-000000000042', 'api', '更新角色',         'platform:iam:role:update',        'PATCH','/api/v1/platform/iam/roles/:id',          46, 'active'),
  ('20000000-0000-0000-0000-000000000047', '10000000-0000-0000-0000-000000000042', 'api', '删除角色',         'platform:iam:role:delete',        'DELETE','/api/v1/platform/iam/roles/:id',         47, 'active'),
  ('20000000-0000-0000-0000-000000000048', '10000000-0000-0000-0000-000000000042', 'api', '角色资源列表',     'platform:iam:role:resource:read', 'GET',  '/api/v1/platform/iam/roles/:id/resources',48, 'active'),
  ('20000000-0000-0000-0000-000000000049', '10000000-0000-0000-0000-000000000042', 'api', '分配角色资源',     'platform:iam:role:resource:assign','PUT', '/api/v1/platform/iam/roles/:id/resources',49, 'active'),
  ('20000000-0000-0000-0000-000000000050', '10000000-0000-0000-0000-000000000043', 'api', '资源列表',         'platform:iam:resource:read',      'GET',  '/api/v1/platform/iam/resources',          50, 'active'),
  ('20000000-0000-0000-0000-000000000051', '10000000-0000-0000-0000-000000000043', 'api', '创建资源',         'platform:iam:resource:create',    'POST', '/api/v1/platform/iam/resources',          51, 'active'),
  ('20000000-0000-0000-0000-000000000052', '10000000-0000-0000-0000-000000000043', 'api', '更新资源',         'platform:iam:resource:update',    'PATCH','/api/v1/platform/iam/resources/:id',      52, 'active'),
  ('20000000-0000-0000-0000-000000000053', '10000000-0000-0000-0000-000000000043', 'api', '删除资源',         'platform:iam:resource:delete',    'DELETE','/api/v1/platform/iam/resources/:id',     53, 'active')
ON CONFLICT (code) DO NOTHING;

-- IAM buttons
INSERT INTO iam_resources (id, parent_id, type, name, code, sort, status)
VALUES
  ('30000000-0000-0000-0000-000000000041', '10000000-0000-0000-0000-000000000041', 'button', '分配角色', 'platform:iam:btn:user:role:assign',      41, 'active'),
  ('30000000-0000-0000-0000-000000000042', '10000000-0000-0000-0000-000000000042', 'button', '新建角色', 'platform:iam:btn:role:create',           42, 'active'),
  ('30000000-0000-0000-0000-000000000043', '10000000-0000-0000-0000-000000000042', 'button', '编辑角色', 'platform:iam:btn:role:update',           43, 'active'),
  ('30000000-0000-0000-0000-000000000044', '10000000-0000-0000-0000-000000000042', 'button', '删除角色', 'platform:iam:btn:role:delete',           44, 'active'),
  ('30000000-0000-0000-0000-000000000045', '10000000-0000-0000-0000-000000000042', 'button', '分配资源', 'platform:iam:btn:role:resource:assign',  45, 'active'),
  ('30000000-0000-0000-0000-000000000046', '10000000-0000-0000-0000-000000000043', 'button', '新建资源', 'platform:iam:btn:resource:create',       46, 'active'),
  ('30000000-0000-0000-0000-000000000047', '10000000-0000-0000-0000-000000000043', 'button', '编辑资源', 'platform:iam:btn:resource:update',       47, 'active'),
  ('30000000-0000-0000-0000-000000000048', '10000000-0000-0000-0000-000000000043', 'button', '删除资源', 'platform:iam:btn:resource:delete',       48, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.6 Audit API resources ──────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  ('20000000-0000-0000-0000-000000000061', '10000000-0000-0000-0000-000000000005', 'api', '审计日志', 'platform:audit:read', 'GET', '/api/v1/platform/audit', 61, 'active')
ON CONFLICT (code) DO NOTHING;

-- ── 2.7 Demo API resources ───────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  ('20000000-0000-0000-0000-000000000071', '10000000-0000-0000-0000-000000000006', 'api', 'Demo列表',   'demo:item:read',   'GET',    '/api/v1/apps/demo/items',       71, 'active'),
  ('20000000-0000-0000-0000-000000000072', '10000000-0000-0000-0000-000000000006', 'api', '创建Demo',  'demo:item:create', 'POST',   '/api/v1/apps/demo/items',       72, 'active'),
  ('20000000-0000-0000-0000-000000000073', '10000000-0000-0000-0000-000000000006', 'api', '更新Demo',  'demo:item:update', 'PATCH',  '/api/v1/apps/demo/items/:id',   73, 'active'),
  ('20000000-0000-0000-0000-000000000074', '10000000-0000-0000-0000-000000000006', 'api', '删除Demo',  'demo:item:delete', 'DELETE', '/api/v1/apps/demo/items/:id',   74, 'active')
ON CONFLICT (code) DO NOTHING;

INSERT INTO iam_resources (id, parent_id, type, name, code, sort, status)
VALUES
  ('30000000-0000-0000-0000-000000000071', '10000000-0000-0000-0000-000000000006', 'button', '新建Demo', 'demo:btn:item:create', 71, 'active'),
  ('30000000-0000-0000-0000-000000000072', '10000000-0000-0000-0000-000000000006', 'button', '编辑Demo', 'demo:btn:item:update', 72, 'active'),
  ('30000000-0000-0000-0000-000000000073', '10000000-0000-0000-0000-000000000006', 'button', '删除Demo', 'demo:btn:item:delete', 73, 'active')
ON CONFLICT (code) DO NOTHING;

-- ─── 3. Assign ALL resources to the built-in super admin role ─────────────────
INSERT INTO role_resources (role_id, resource_id)
SELECT '00000000-0000-0000-0000-000000000001', id
FROM iam_resources
ON CONFLICT (role_id, resource_id) DO NOTHING;

-- ─── 4. Backfill: users with role='super_admin' get the built-in role ─────────
INSERT INTO user_roles (user_id, role_id)
SELECT pu.id, '00000000-0000-0000-0000-000000000001'
FROM platform_users pu
WHERE pu.role = 'super_admin'
ON CONFLICT (user_id, role_id) DO NOTHING;
