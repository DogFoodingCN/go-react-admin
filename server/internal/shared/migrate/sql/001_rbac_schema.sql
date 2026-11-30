-- 001_rbac_schema.sql
-- RBAC tables: roles, iam_resources, role_resources, user_roles

CREATE TABLE IF NOT EXISTS roles (
    id          VARCHAR(36) PRIMARY KEY,
    scope_type  VARCHAR(16) NOT NULL,
    tenant_id   VARCHAR(36),
    name        VARCHAR(128) NOT NULL,
    code        VARCHAR(64)  NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    status      VARCHAR(16)  NOT NULL DEFAULT 'active',
    built_in    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Platform roles: unique code per platform scope
CREATE UNIQUE INDEX IF NOT EXISTS uq_roles_platform_code
    ON roles (code)
    WHERE scope_type = 'platform';

-- Tenant roles: unique code per tenant
CREATE UNIQUE INDEX IF NOT EXISTS uq_roles_tenant_code
    ON roles (tenant_id, code)
    WHERE scope_type = 'tenant';

CREATE TABLE IF NOT EXISTS iam_resources (
    id          VARCHAR(36)  PRIMARY KEY,
    parent_id   VARCHAR(36),
    type        VARCHAR(16)  NOT NULL,
    name        VARCHAR(128) NOT NULL,
    code        VARCHAR(128) NOT NULL,
    path        VARCHAR(255) NOT NULL DEFAULT '',
    component   VARCHAR(255) NOT NULL DEFAULT '',
    icon        VARCHAR(128) NOT NULL DEFAULT '',
    visible     BOOLEAN      NOT NULL DEFAULT TRUE,
    method      VARCHAR(16)  NOT NULL DEFAULT '',
    api_path    VARCHAR(255) NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    status      VARCHAR(16)  NOT NULL DEFAULT 'active',
    description TEXT         NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_iam_resource_code UNIQUE (code)
);

CREATE TABLE IF NOT EXISTS role_resources (
    role_id     VARCHAR(36) NOT NULL,
    resource_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (role_id, resource_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id VARCHAR(36) NOT NULL,
    role_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (user_id, role_id)
);
