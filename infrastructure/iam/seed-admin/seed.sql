-- Runs on one connection inside the seed command's transaction.
SET @seed_user = (SELECT id FROM user WHERE username = 'superadmin' AND deleted_at IS NULL);
SET @seed_client = (SELECT id FROM oidc_client WHERE client_id = 'banking-frontend' AND deleted_at IS NULL AND is_active = TRUE);

INSERT INTO permission (id, name, module)
SELECT UUID(), p.name, p.module FROM (
 SELECT 'user:create' AS name, 'user' AS module
 UNION ALL SELECT 'user:read', 'user'
 UNION ALL SELECT 'user:update', 'user'
 UNION ALL SELECT 'user:delete', 'user'
 UNION ALL SELECT 'user:assign_role', 'user'
 UNION ALL SELECT 'role:create', 'role'
 UNION ALL SELECT 'role:read', 'role'
 UNION ALL SELECT 'role:update', 'role'
 UNION ALL SELECT 'role:delete', 'role'
 UNION ALL SELECT 'role:assign_permission', 'role'
 UNION ALL SELECT 'permission:create', 'permission'
 UNION ALL SELECT 'permission:read', 'permission'
 UNION ALL SELECT 'permission:update', 'permission'
 UNION ALL SELECT 'permission:delete', 'permission'
) p WHERE NOT EXISTS (SELECT 1 FROM permission existing WHERE existing.name = p.name AND existing.module = p.module AND existing.deleted_at IS NULL);

INSERT INTO role (id, name, description)
SELECT UUID(), 'super_admin', 'IAM administration with all active IAM permissions'
WHERE NOT EXISTS (SELECT 1 FROM role WHERE name = 'super_admin' AND deleted_at IS NULL);
SET @seed_role = (SELECT MIN(id) FROM role WHERE name = 'super_admin' AND deleted_at IS NULL);

INSERT INTO role_has_permission (id, role_id, permission_id)
SELECT UUID(), @seed_role, p.id FROM permission p WHERE p.deleted_at IS NULL
AND NOT EXISTS (SELECT 1 FROM role_has_permission a WHERE a.role_id = @seed_role AND a.permission_id = p.id AND a.deleted_at IS NULL);

INSERT INTO user_has_role (id, user_id, role_id)
SELECT UUID(), @seed_user, @seed_role
WHERE NOT EXISTS (SELECT 1 FROM user_has_role WHERE user_id = @seed_user AND role_id = @seed_role AND deleted_at IS NULL);

INSERT INTO oidc_client_role (id, oidc_client_id, name, description, is_active)
SELECT UUID(), @seed_client, 'example_viewer', 'Read example items and notes', TRUE
WHERE NOT EXISTS (SELECT 1 FROM oidc_client_role WHERE oidc_client_id = @seed_client AND name = 'example_viewer');

INSERT INTO oidc_client_role_has_permission (id, oidc_client_id, oidc_client_role_id, oidc_client_permission_id)
SELECT UUID(), @seed_client, r.id, p.id FROM oidc_client_role r
JOIN oidc_client_permission p ON p.oidc_client_id = r.oidc_client_id
WHERE r.oidc_client_id = @seed_client AND r.name = 'example_viewer' AND r.deleted_at IS NULL AND r.is_active = TRUE
AND p.name IN ('item:read', 'note:read') AND p.deleted_at IS NULL AND p.is_active = TRUE
AND NOT EXISTS (SELECT 1 FROM oidc_client_role_has_permission a WHERE a.oidc_client_role_id = r.id AND a.oidc_client_permission_id = p.id);

INSERT INTO user_has_oidc_client_role (id, oidc_client_id, user_id, oidc_client_role_id)
SELECT UUID(), @seed_client, @seed_user, r.id FROM oidc_client_role r
WHERE r.oidc_client_id = @seed_client AND r.name = 'example_editor' AND r.deleted_at IS NULL AND r.is_active = TRUE
AND NOT EXISTS (SELECT 1 FROM user_has_oidc_client_role a WHERE a.user_id = @seed_user AND a.oidc_client_role_id = r.id);
