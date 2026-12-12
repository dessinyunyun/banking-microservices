-- Run through the IAM-owned admin binary after IAM migrations.
-- Insert-only registration: never overwrite an existing application's configuration.
SET @client_id = 'b0000000-0000-4000-8000-000000000001';
INSERT INTO oidc_client (id, client_id, access_token_audience, name, is_active)
SELECT @client_id, 'banking-frontend', 'banking-api', 'Banking Microservices', TRUE
WHERE NOT EXISTS (SELECT 1 FROM oidc_client WHERE client_id = 'banking-frontend');
SET @client_id = (SELECT id FROM oidc_client WHERE client_id = 'banking-frontend' AND deleted_at IS NULL);
INSERT INTO oidc_client_redirect_uri (id, oidc_client_id, uri)
SELECT UUID(), @client_id, 'http://iam.localhost:5174/auth/callback'
WHERE NOT EXISTS (SELECT 1 FROM oidc_client_redirect_uri WHERE oidc_client_id = @client_id AND uri = 'http://iam.localhost:5174/auth/callback');
INSERT INTO oidc_client_post_logout_redirect_uri (id, oidc_client_id, uri)
SELECT UUID(), @client_id, 'http://iam.localhost:5174/auth/signed-out'
WHERE NOT EXISTS (SELECT 1 FROM oidc_client_post_logout_redirect_uri WHERE oidc_client_id = @client_id AND uri = 'http://iam.localhost:5174/auth/signed-out');
INSERT INTO oidc_client_scope (id, oidc_client_id, scope)
SELECT UUID(), @client_id, 'openid'
WHERE NOT EXISTS (SELECT 1 FROM oidc_client_scope WHERE oidc_client_id = @client_id AND scope = 'openid');
INSERT INTO oidc_client_role (id, oidc_client_id, name, description, is_active)
SELECT UUID(), @client_id, 'example_editor', 'Read and create example items and notes', TRUE
WHERE NOT EXISTS (SELECT 1 FROM oidc_client_role WHERE oidc_client_id = @client_id AND name = 'example_editor');
INSERT INTO oidc_client_permission (id, oidc_client_id, name, is_active)
SELECT UUID(), @client_id, p.name, TRUE FROM (
 SELECT 'item:read' AS name UNION ALL SELECT 'item:create' UNION ALL SELECT 'note:read' UNION ALL SELECT 'note:create'
) p WHERE NOT EXISTS (SELECT 1 FROM oidc_client_permission existing WHERE existing.oidc_client_id = @client_id AND existing.name = p.name);
INSERT INTO oidc_client_role_has_permission (id, oidc_client_id, oidc_client_role_id, oidc_client_permission_id)
SELECT UUID(), @client_id, r.id, p.id FROM oidc_client_role r
JOIN oidc_client_permission p ON p.oidc_client_id = r.oidc_client_id
WHERE r.oidc_client_id = @client_id AND r.name = 'example_editor'
AND p.name IN ('item:read', 'item:create', 'note:read', 'note:create')
AND NOT EXISTS (SELECT 1 FROM oidc_client_role_has_permission link WHERE link.oidc_client_role_id = r.id AND link.oidc_client_permission_id = p.id);
