-- 003_rbac_constraints.sql
-- Add FK constraints, CHECK constraints, and performance indexes to RBAC tables.
-- All changes use IF NOT EXISTS / DO NOTHING patterns for upgrade safety.

-- ─── 1. CHECK constraints ────────────────────────────────────────────────────

-- Validate scope_type values on roles.
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_roles_scope_type'
  ) THEN
    ALTER TABLE roles ADD CONSTRAINT chk_roles_scope_type
      CHECK (scope_type IN ('platform', 'tenant'));
  END IF;
END $$;

-- Validate status values on roles.
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_roles_status'
  ) THEN
    ALTER TABLE roles ADD CONSTRAINT chk_roles_status
      CHECK (status IN ('active', 'disabled'));
  END IF;
END $$;

-- Tenant roles must have a tenant_id; platform roles must not.
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_roles_tenant_scope'
  ) THEN
    ALTER TABLE roles ADD CONSTRAINT chk_roles_tenant_scope
      CHECK (
        (scope_type = 'tenant' AND tenant_id IS NOT NULL) OR
        (scope_type = 'platform' AND tenant_id IS NULL)
      );
  END IF;
END $$;

-- Validate type values on iam_resources.
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_iam_resources_type'
  ) THEN
    ALTER TABLE iam_resources ADD CONSTRAINT chk_iam_resources_type
      CHECK (type IN ('menu', 'api', 'button'));
  END IF;
END $$;

-- Validate status values on iam_resources.
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_iam_resources_status'
  ) THEN
    ALTER TABLE iam_resources ADD CONSTRAINT chk_iam_resources_status
      CHECK (status IN ('active', 'disabled'));
  END IF;
END $$;

-- ─── 2. FK constraints ───────────────────────────────────────────────────────

-- iam_resources.parent_id → iam_resources.id (self-referential tree)
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_iam_resources_parent'
  ) THEN
    ALTER TABLE iam_resources ADD CONSTRAINT fk_iam_resources_parent
      FOREIGN KEY (parent_id) REFERENCES iam_resources(id)
      ON DELETE RESTRICT;
  END IF;
END $$;

-- role_resources.role_id → roles.id
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_role_resources_role'
  ) THEN
    ALTER TABLE role_resources ADD CONSTRAINT fk_role_resources_role
      FOREIGN KEY (role_id) REFERENCES roles(id)
      ON DELETE CASCADE;
  END IF;
END $$;

-- role_resources.resource_id → iam_resources.id
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_role_resources_resource'
  ) THEN
    ALTER TABLE role_resources ADD CONSTRAINT fk_role_resources_resource
      FOREIGN KEY (resource_id) REFERENCES iam_resources(id)
      ON DELETE CASCADE;
  END IF;
END $$;

-- user_roles.role_id → roles.id
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_user_roles_role'
  ) THEN
    ALTER TABLE user_roles ADD CONSTRAINT fk_user_roles_role
      FOREIGN KEY (role_id) REFERENCES roles(id)
      ON DELETE CASCADE;
  END IF;
END $$;

-- user_roles.user_id → platform_users.id
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_user_roles_user'
  ) THEN
    ALTER TABLE user_roles ADD CONSTRAINT fk_user_roles_user
      FOREIGN KEY (user_id) REFERENCES platform_users(id)
      ON DELETE CASCADE;
  END IF;
END $$;

-- ─── 3. Performance indexes ──────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_roles_scope_type       ON roles (scope_type);
CREATE INDEX IF NOT EXISTS idx_roles_tenant_id        ON roles (tenant_id) WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_roles_status           ON roles (status);
CREATE INDEX IF NOT EXISTS idx_iam_resources_parent   ON iam_resources (parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_iam_resources_type     ON iam_resources (type);
CREATE INDEX IF NOT EXISTS idx_iam_resources_status   ON iam_resources (status);
CREATE INDEX IF NOT EXISTS idx_role_resources_role    ON role_resources (role_id);
CREATE INDEX IF NOT EXISTS idx_role_resources_res     ON role_resources (resource_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_user        ON user_roles (user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role        ON user_roles (role_id);
