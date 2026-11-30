-- 006_role_default_member.sql
-- Change platform_users.role default from 'super_admin' to 'member'.
-- Existing rows are NOT changed; only new rows created without an explicit role
-- will now default to 'member' instead of 'super_admin'.

ALTER TABLE platform_users ALTER COLUMN role SET DEFAULT 'member';
