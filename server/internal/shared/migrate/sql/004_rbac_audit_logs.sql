-- 004_rbac_audit_logs.sql
-- RBAC audit log table: records every IAM write operation for auditing.

CREATE TABLE IF NOT EXISTS rbac_audit_logs (
    id           VARCHAR(36)  PRIMARY KEY,
    actor_id     VARCHAR(36)  NOT NULL,              -- user who performed the action
    action       VARCHAR(64)  NOT NULL,              -- e.g. role:create, role:update, user_roles:set
    target_type  VARCHAR(32)  NOT NULL,              -- e.g. role, resource, user_roles
    target_id    VARCHAR(36)  NOT NULL,              -- ID of the affected entity
    before_state TEXT         NOT NULL DEFAULT '{}', -- JSON snapshot before change
    after_state  TEXT         NOT NULL DEFAULT '{}', -- JSON snapshot after change
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rbac_audit_actor    ON rbac_audit_logs (actor_id);
CREATE INDEX IF NOT EXISTS idx_rbac_audit_action   ON rbac_audit_logs (action);
CREATE INDEX IF NOT EXISTS idx_rbac_audit_target   ON rbac_audit_logs (target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_rbac_audit_time     ON rbac_audit_logs (created_at DESC);
