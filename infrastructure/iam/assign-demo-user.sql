-- Optional local action: register username "starter" via the existing IAM first.
INSERT INTO user_has_oidc_client_role (id, oidc_client_id, user_id, oidc_client_role_id)
SELECT UUID(), c.id, u.id, r.id
FROM oidc_client c
JOIN oidc_client_role r ON r.oidc_client_id = c.id AND r.name = 'example_editor'
JOIN user u ON u.username = 'starter' AND u.deleted_at IS NULL
WHERE c.client_id = 'banking-frontend' AND c.deleted_at IS NULL AND r.deleted_at IS NULL
AND NOT EXISTS (SELECT 1 FROM user_has_oidc_client_role link WHERE link.oidc_client_id = c.id AND link.user_id = u.id AND link.oidc_client_role_id = r.id);
