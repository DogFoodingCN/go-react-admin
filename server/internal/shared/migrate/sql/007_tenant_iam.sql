-- 007_tenant_iam.sql
-- Seed tenant IAM resources (tenant:iam:*), assign to super admin,
-- append to all built-in tenant_admin roles, and create tenant_admin + tenant_reader
-- for all existing tenants that do not already have them.

-- ─── 1. Tenant IAM top-level menu ───────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, path, icon, sort, status)
VALUES
  ('10000000-0000-0000-0000-000000000007', NULL, 'menu', '租户权限', 'tenant:iam:menu', '/tenant/iam', 'SafetyOutlined', 70, 'active')
ON CONFLICT (code) DO NOTHING;

-- ─── 2. Tenant IAM sub-menus ────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, path, icon, sort, status)
VALUES
  ('10000000-0000-0000-0000-000000000071', '10000000-0000-0000-0000-000000000007', 'menu', '用户管理', 'tenant:iam:user:menu', '/tenant/iam/users', 'TeamOutlined',              71, 'active'),
  ('10000000-0000-0000-0000-000000000072', '10000000-0000-0000-0000-000000000007', 'menu', '角色管理', 'tenant:iam:role:menu', '/tenant/iam/roles', 'SafetyCertificateOutlined', 72, 'active')
ON CONFLICT (code) DO NOTHING;

-- ─── 3. Tenant IAM API resources ────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, method, api_path, sort, status)
VALUES
  -- Users
  ('20000000-0000-0000-0000-000000000701', '10000000-0000-0000-0000-000000000071', 'api', '租户用户列表',     'tenant:iam:user:read',          'GET',  '/api/v1/tenant/iam/users',                701, 'active'),
  ('20000000-0000-0000-0000-000000000702', '10000000-0000-0000-0000-000000000071', 'api', '获取用户角色',     'tenant:iam:user:role:read',     'GET',  '/api/v1/tenant/iam/users/:id/roles',      702, 'active'),
  ('20000000-0000-0000-0000-000000000703', '10000000-0000-0000-0000-000000000071', 'api', '分配用户角色',     'tenant:iam:user:role:assign',   'PUT',  '/api/v1/tenant/iam/users/:id/roles',      703, 'active'),
  -- Roles
  ('20000000-0000-0000-0000-000000000704', '10000000-0000-0000-0000-000000000072', 'api', '租户角色列表',     'tenant:iam:role:read',          'GET',  '/api/v1/tenant/iam/roles',                704, 'active'),
  ('20000000-0000-0000-0000-000000000705', '10000000-0000-0000-0000-000000000072', 'api', '创建租户角色',     'tenant:iam:role:create',        'POST', '/api/v1/tenant/iam/roles',                705, 'active'),
  ('20000000-0000-0000-0000-000000000706', '10000000-0000-0000-0000-000000000072', 'api', '更新租户角色',     'tenant:iam:role:update',        'PATCH','/api/v1/tenant/iam/roles/:id',            706, 'active'),
  ('20000000-0000-0000-0000-000000000707', '10000000-0000-0000-0000-000000000072', 'api', '删除租户角色',     'tenant:iam:role:delete',        'DELETE','/api/v1/tenant/iam/roles/:id',           707, 'active'),
  ('20000000-0000-0000-0000-000000000708', '10000000-0000-0000-0000-000000000072', 'api', '角色资源列表',     'tenant:iam:role:resource:read', 'GET',  '/api/v1/tenant/iam/roles/:id/resources',  708, 'active'),
  ('20000000-0000-0000-0000-000000000709', '10000000-0000-0000-0000-000000000072', 'api', '分配角色资源',     'tenant:iam:role:resource:assign','PUT', '/api/v1/tenant/iam/roles/:id/resources',  709, 'active')
ON CONFLICT (code) DO NOTHING;

-- ─── 4. Tenant IAM buttons ──────────────────────────────────────────────────
INSERT INTO iam_resources (id, parent_id, type, name, code, sort, status)
VALUES
  ('30000000-0000-0000-0000-000000000701', '10000000-0000-0000-0000-000000000071', 'button', '分配角色', 'tenant:iam:btn:user:role:assign', 701, 'active'),
  ('30000000-0000-0000-0000-000000000702', '10000000-0000-0000-0000-000000000072', 'button', '新建角色', 'tenant:iam:btn:role:create',      702, 'active'),
  ('30000000-0000-0000-0000-000000000703', '10000000-0000-0000-0000-000000000072', 'button', '编辑角色', 'tenant:iam:btn:role:update',      703, 'active'),
  ('30000000-0000-0000-0000-000000000704', '10000000-0000-0000-0000-000000000072', 'button', '删除角色', 'tenant:iam:btn:role:delete',      704, 'active'),
  ('30000000-0000-0000-0000-000000000705', '10000000-0000-0000-0000-000000000072', 'button', '分配资源', 'tenant:iam:btn:role:resource:assign', 705, 'active')
ON CONFLICT (code) DO NOTHING;

-- ─── 5. Assign all new tenant:iam resources to built-in super admin role ──────
INSERT INTO role_resources (role_id, resource_id)
SELECT '00000000-0000-0000-0000-000000000001', id
FROM iam_resources
WHERE code LIKE 'tenant:iam:%'
ON CONFLICT (role_id, resource_id) DO NOTHING;

-- ─── 6. Append tenant:iam resources to all built-in tenant_admin roles ────────
INSERT INTO role_resources (role_id, resource_id)
SELECT r.id, res.id
FROM roles r
CROSS JOIN iam_resources res
WHERE r.code = 'tenant_admin'
  AND r.scope_type = 'tenant'
  AND res.code LIKE 'tenant:iam:%'
  AND res.status = 'active'
ON CONFLICT (role_id, resource_id) DO NOTHING;

-- ─── 7. Create tenant_admin + tenant_reader for every existing active tenant ──
-- Only insert if they don't already exist (idempotent via ON CONFLICT DO NOTHING).

-- tenant_admin roles for existing tenants
INSERT INTO roles (id, scope_type, tenant_id, name, code, description, status, built_in, created_at, updated_at)
SELECT
    gen_random_uuid()::TEXT,
    'tenant',
    t.id,
    '租户管理员',
    'tenant_admin',
    '内置租户管理员，自动拥有全部租户资源',
    'active',
    TRUE,
    NOW(),
    NOW()
FROM tenants t
WHERE t.status = 'active'
  AND NOT EXISTS (
    SELECT 1 FROM roles r2
    WHERE r2.scope_type = 'tenant'
      AND r2.tenant_id = t.id
      AND r2.code = 'tenant_admin'
  );

-- Assign all active non-platform resources to each new tenant_admin role
INSERT INTO role_resources (role_id, resource_id)
SELECT r.id, res.id
FROM roles r
JOIN iam_resources res ON res.status = 'active' AND res.code NOT LIKE 'platform:%'
WHERE r.code = 'tenant_admin'
  AND r.scope_type = 'tenant'
  AND r.built_in = TRUE
ON CONFLICT (role_id, resource_id) DO NOTHING;

-- tenant_reader roles for existing tenants
INSERT INTO roles (id, scope_type, tenant_id, name, code, description, status, built_in, created_at, updated_at)
SELECT
    gen_random_uuid()::TEXT,
    'tenant',
    t.id,
    '租户只读',
    'tenant_reader',
    '内置租户只读角色，只能访问菜单和只读接口',
    'active',
    TRUE,
    NOW(),
    NOW()
FROM tenants t
WHERE t.status = 'active'
  AND NOT EXISTS (
    SELECT 1 FROM roles r2
    WHERE r2.scope_type = 'tenant'
      AND r2.tenant_id = t.id
      AND r2.code = 'tenant_reader'
  );

-- Assign non-platform menus and :read APIs to each tenant_reader role
INSERT INTO role_resources (role_id, resource_id)
SELECT r.id, res.id
FROM roles r
JOIN iam_resources res ON res.status = 'active'
  AND res.code NOT LIKE 'platform:%'
  AND (res.type = 'menu' OR (res.type = 'api' AND res.code LIKE '%:read'))
WHERE r.code = 'tenant_reader'
  AND r.scope_type = 'tenant'
  AND r.built_in = TRUE
ON CONFLICT (role_id, resource_id) DO NOTHING;
