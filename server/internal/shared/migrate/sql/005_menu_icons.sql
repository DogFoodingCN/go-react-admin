-- 005_menu_icons.sql
-- Give each built-in navigation entry a distinct semantic icon.

UPDATE iam_resources
SET icon = CASE code
  WHEN 'platform:dashboard'         THEN 'DashboardOutlined'
  WHEN 'platform:tenant:menu'       THEN 'GlobalOutlined'
  WHEN 'platform:app:menu'          THEN 'AppstoreOutlined'
  WHEN 'platform:iam:menu'          THEN 'SafetyOutlined'
  WHEN 'platform:iam:user:menu'     THEN 'TeamOutlined'
  WHEN 'platform:iam:role:menu'     THEN 'SafetyCertificateOutlined'
  WHEN 'platform:iam:resource:menu' THEN 'ApartmentOutlined'
  WHEN 'platform:audit:menu'        THEN 'AuditOutlined'
  WHEN 'demo:menu'                  THEN 'ExperimentOutlined'
  ELSE icon
END,
updated_at = NOW()
WHERE type = 'menu'
  AND code IN (
    'platform:dashboard',
    'platform:tenant:menu',
    'platform:app:menu',
    'platform:iam:menu',
    'platform:iam:user:menu',
    'platform:iam:role:menu',
    'platform:iam:resource:menu',
    'platform:audit:menu',
    'demo:menu'
  );
