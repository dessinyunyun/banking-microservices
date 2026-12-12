-- Development seed aligned with the canonical IAM migrations 000001 through 000010.
-- This seed creates only one application user: the super administrator.
-- Use the banking iam-seed command for a generated development password.

SET @seed_actor = 'system';
SET @super_admin_role_name = 'super_admin';
SET @super_admin_username = 'superadmin';
SET @super_admin_email = 'admin@example.com';
SET @project_a_client_id = 'project-a';
SET @project_a_access_token_audience = 'project-a-api';
SET @project_a_redirect_uri = 'http://localhost:5174/auth/callback';
SET @project_a_post_logout_uri = 'http://localhost:5174/auth/signed-out';
SET @project_a_admin_role_name = 'project_admin';
SET @project_b_client_id = 'project-b';
SET @project_b_access_token_audience = 'project-b-api';
SET @project_b_redirect_uri = 'http://localhost:5175/auth/callback';
SET @project_b_post_logout_uri = 'http://localhost:5175/auth/signed-out';
SET @inventory_client_id = 'inventory';
SET @inventory_access_token_audience = 'inventory-api';
SET @inventory_redirect_uri = 'http://localhost:5174/auth/callback';
SET @inventory_post_logout_uri = 'http://localhost:5174/auth/signed-out';
SET @inventory_admin_role_name = 'inventory_admin';

-- Public OIDC client for the first real relying-party application. The fixed
-- registry ID and upserts keep the development seed safe to rerun.
INSERT INTO oidc_client (
    id,
    client_id,
    access_token_audience,
    name,
    is_active,
    created_by,
    created_at
) VALUES (
    '00000000-0000-0000-0000-00000000000a',
    @project_a_client_id,
    @project_a_access_token_audience,
    'Project A',
    TRUE,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    name = 'Project A',
    access_token_audience = @project_a_access_token_audience,
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

SET @project_a_registry_id = (
    SELECT id
    FROM oidc_client
    WHERE client_id = @project_a_client_id
    LIMIT 1
);

INSERT INTO oidc_client_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_a_registry_id,
    @project_a_redirect_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_post_logout_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_a_registry_id,
    @project_a_post_logout_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_scope (
    id,
    oidc_client_id,
    scope,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_a_registry_id,
    'openid',
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

-- Nexus Inventory is a public Authorization Code client. PKCE S256 is
-- enforced by the OIDC service for all browser clients; no secret is stored.
INSERT INTO oidc_client (
    id,
    client_id,
    access_token_audience,
    name,
    is_active,
    created_by,
    created_at
) VALUES (
    '00000000-0000-0000-0000-00000000000c',
    @inventory_client_id,
    @inventory_access_token_audience,
    'Nexus Inventory',
    TRUE,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    name = 'Nexus Inventory',
    access_token_audience = @inventory_access_token_audience,
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

SET @inventory_registry_id = (
    SELECT id
    FROM oidc_client
    WHERE client_id = @inventory_client_id
    LIMIT 1
);

INSERT INTO oidc_client_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @inventory_registry_id,
    @inventory_redirect_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_post_logout_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @inventory_registry_id,
    @inventory_post_logout_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_scope (
    id,
    oidc_client_id,
    scope,
    created_by,
    created_at
) VALUES (
    UUID(),
    @inventory_registry_id,
    'openid',
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

-- Project B is a public client used to prove browser SSO reuse. Its resource
-- audience is reserved now even though this proof frontend does not call an API.
INSERT INTO oidc_client (
    id,
    client_id,
    access_token_audience,
    name,
    is_active,
    created_by,
    created_at
) VALUES (
    '00000000-0000-0000-0000-00000000000b',
    @project_b_client_id,
    @project_b_access_token_audience,
    'Project B',
    TRUE,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    name = 'Project B',
    access_token_audience = @project_b_access_token_audience,
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

SET @project_b_registry_id = (
    SELECT id
    FROM oidc_client
    WHERE client_id = @project_b_client_id
    LIMIT 1
);

INSERT INTO oidc_client_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_b_registry_id,
    @project_b_redirect_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_post_logout_redirect_uri (
    id,
    oidc_client_id,
    uri,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_b_registry_id,
    @project_b_post_logout_uri,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_scope (
    id,
    oidc_client_id,
    scope,
    created_by,
    created_at
) VALUES (
    UUID(),
    @project_b_registry_id,
    'openid',
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

-- Development permission data. Mandatory IAM application-administration
-- permission are installed by migration 000010, not by this mutable seed.
-- Names follow the module:action convention used by backend middleware and
-- frontend route/action guards.
INSERT INTO permission (id, name, module, description, created_by, created_at)
SELECT UUID(), seed.name, seed.module, seed.description, @seed_actor, NOW()
FROM (
    SELECT 'user:create' AS name, 'user' AS module, 'Create user' AS description
    UNION ALL SELECT 'user:read', 'user', 'Read user'
    UNION ALL SELECT 'user:update', 'user', 'Update user'
    UNION ALL SELECT 'user:delete', 'user', 'Delete user'
    UNION ALL SELECT 'user:assign_role', 'user', 'Assign role to user'
    UNION ALL SELECT 'role:create', 'role', 'Create role'
    UNION ALL SELECT 'role:read', 'role', 'Read role'
    UNION ALL SELECT 'role:update', 'role', 'Update role'
    UNION ALL SELECT 'role:delete', 'role', 'Delete role'
    UNION ALL SELECT 'role:assign_permission', 'role', 'Assign permission to role'
    UNION ALL SELECT 'permission:create', 'permission', 'Create permission'
    UNION ALL SELECT 'permission:read', 'permission', 'Read permission'
    UNION ALL SELECT 'permission:update', 'permission', 'Update permission'
    UNION ALL SELECT 'permission:delete', 'permission', 'Delete permission'
) AS seed
WHERE NOT EXISTS (
    SELECT 1
    FROM permission existing
    WHERE existing.name = seed.name COLLATE utf8mb4_unicode_ci
      AND existing.module = seed.module COLLATE utf8mb4_unicode_ci
      AND existing.deleted_at IS NULL
);

-- The only role created by this seed.
INSERT INTO role (id, name, description, created_by, created_at)
SELECT
    UUID(),
    @super_admin_role_name,
    'Full system access with every active permission',
    @seed_actor,
    NOW()
WHERE NOT EXISTS (
    SELECT 1
    FROM role
    WHERE name = @super_admin_role_name COLLATE utf8mb4_unicode_ci
      AND deleted_at IS NULL
);

SET @super_admin_role_id = (
    SELECT id
    FROM role
    WHERE name = @super_admin_role_name COLLATE utf8mb4_unicode_ci
      AND deleted_at IS NULL
    LIMIT 1
);

-- Assign every active permission, including permission added before this seed
-- is rerun, to the super administrator role.
INSERT INTO role_has_permission (
    id,
    role_id,
    permission_id,
    created_by,
    created_at
)
SELECT
    UUID(),
    @super_admin_role_id,
    p.id,
    @seed_actor,
    NOW()
FROM permission p
WHERE p.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM role_has_permission relation
      WHERE relation.role_id = @super_admin_role_id
        AND relation.permission_id = p.id
        AND relation.deleted_at IS NULL
  );

-- Use the banking iam-seed command for a generated development password.
INSERT INTO user (id, username, password, email, created_by, created_at)
SELECT
    UUID(),
    @super_admin_username,
    'DISABLED_USE_BANKING_IAM_SEED',
    @super_admin_email,
    @seed_actor,
    NOW()
WHERE NOT EXISTS (
    SELECT 1
    FROM user
    WHERE username = @super_admin_username COLLATE utf8mb4_unicode_ci
      AND deleted_at IS NULL
);

SET @super_admin_user_id = (
    SELECT id
    FROM user
    WHERE username = @super_admin_username COLLATE utf8mb4_unicode_ci
      AND deleted_at IS NULL
    LIMIT 1
);

-- Restore the seeded user's historical assignment when it is the only matching
-- relationship. This keeps repeated development bootstraps convergent without
-- accumulating a replacement row after an ordinary soft delete.
SET @super_admin_assignment_id_to_restore = (
    SELECT relation.id
    FROM user_has_role relation
    WHERE relation.user_id = @super_admin_user_id
      AND relation.role_id = @super_admin_role_id
      AND relation.deleted_at IS NOT NULL
      AND NOT EXISTS (
          SELECT 1
          FROM user_has_role active
          WHERE active.user_id = @super_admin_user_id
            AND active.role_id = @super_admin_role_id
            AND active.deleted_at IS NULL
      )
    ORDER BY relation.deleted_at DESC, relation.id
    LIMIT 1
);

UPDATE user_has_role
SET updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL
WHERE id = @super_admin_assignment_id_to_restore;

-- Assign the super administrator role to the only seeded user when no
-- historical relationship can be restored.
INSERT INTO user_has_role (id, user_id, role_id, created_by, created_at)
SELECT
    UUID(),
    @super_admin_user_id,
    @super_admin_role_id,
    @seed_actor,
    NOW()
WHERE NOT EXISTS (
    SELECT 1
    FROM user_has_role relation
    WHERE relation.user_id = @super_admin_user_id
      AND relation.role_id = @super_admin_role_id
      AND relation.deleted_at IS NULL
);

-- Project A application authorization is deliberately separate from the
-- legacy IAM administration role and permission above.
INSERT INTO oidc_client_role (
    id,
    oidc_client_id,
    name,
    description,
    is_active,
    created_by,
    created_at
) VALUES (
    '00000000-0000-0000-0000-000000000a01',
    @project_a_registry_id,
    @project_a_admin_role_name,
    'Full Project A application access',
    TRUE,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    description = 'Full Project A application access',
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

SET @project_a_admin_role_id = (
    SELECT id
    FROM oidc_client_role
    WHERE oidc_client_id = @project_a_registry_id
      AND name = @project_a_admin_role_name
    LIMIT 1
);

INSERT INTO oidc_client_permission (
    id,
    oidc_client_id,
    name,
    description,
    is_active,
    created_by,
    created_at
)
SELECT
    UUID(),
    @project_a_registry_id,
    seed.name,
    seed.description,
    TRUE,
    @seed_actor,
    NOW()
FROM (
    SELECT 'project:read' AS name, 'Read projects' AS description
    UNION ALL SELECT 'project:create', 'Create projects'
    UNION ALL SELECT 'project:update', 'Update projects'
    UNION ALL SELECT 'project:delete', 'Delete projects'
    UNION ALL SELECT 'task:read', 'Read project tasks'
    UNION ALL SELECT 'task:create', 'Create project tasks'
    UNION ALL SELECT 'task:update', 'Update project tasks'
    UNION ALL SELECT 'task:delete', 'Delete project tasks'
    UNION ALL SELECT 'tag:read', 'Read tags'
    UNION ALL SELECT 'tag:create', 'Create tags'
    UNION ALL SELECT 'tag:update', 'Update tags'
    UNION ALL SELECT 'tag:delete', 'Delete tags'
    UNION ALL SELECT 'project_settings:read', 'Read project settings'
    UNION ALL SELECT 'project_settings:update', 'Update project settings'
    UNION ALL SELECT 'project_tag:read', 'Read project tag assignments'
    UNION ALL SELECT 'project_tag:assign', 'Assign tags to projects'
    UNION ALL SELECT 'project_tag:remove', 'Remove tags from projects'
) AS seed
ON DUPLICATE KEY UPDATE
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_role_has_permission (
    id,
    oidc_client_id,
    oidc_client_role_id,
    oidc_client_permission_id,
    created_by,
    created_at
)
SELECT
    UUID(),
    @project_a_registry_id,
    @project_a_admin_role_id,
    permission.id,
    @seed_actor,
    NOW()
FROM oidc_client_permission permission
WHERE permission.oidc_client_id = @project_a_registry_id
  AND permission.is_active = TRUE
  AND permission.deleted_at IS NULL
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO user_has_oidc_client_role (
    id,
    oidc_client_id,
    user_id,
    oidc_client_role_id,
    created_by,
    created_at
)
VALUES (
    UUID(),
    @project_a_registry_id,
    @super_admin_user_id,
    @project_a_admin_role_id,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

-- Inventory authorization remains application-scoped. The permissions below
-- mirror the permissions currently enforced by Nexus Inventory routes.
INSERT INTO oidc_client_role (
    id,
    oidc_client_id,
    name,
    description,
    is_active,
    created_by,
    created_at
) VALUES (
    '00000000-0000-0000-0000-000000000c01',
    @inventory_registry_id,
    @inventory_admin_role_name,
    'Full Nexus Inventory application access',
    TRUE,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    description = 'Full Nexus Inventory application access',
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

SET @inventory_admin_role_id = (
    SELECT id
    FROM oidc_client_role
    WHERE oidc_client_id = @inventory_registry_id
      AND name = @inventory_admin_role_name
    LIMIT 1
);

INSERT INTO oidc_client_permission (
    id,
    oidc_client_id,
    name,
    description,
    is_active,
    created_by,
    created_at
)
SELECT
    UUID(),
    @inventory_registry_id,
    seed.name,
    seed.description,
    TRUE,
    @seed_actor,
    NOW()
FROM (
    SELECT 'project:read' AS name, 'Read projects' AS description
    UNION ALL SELECT 'project:create', 'Create projects'
    UNION ALL SELECT 'project:update', 'Update projects'
    UNION ALL SELECT 'project:delete', 'Delete projects'
    UNION ALL SELECT 'task:read', 'Read project tasks'
    UNION ALL SELECT 'task:create', 'Create project tasks'
    UNION ALL SELECT 'task:update', 'Update project tasks'
    UNION ALL SELECT 'task:delete', 'Delete project tasks'
    UNION ALL SELECT 'tag:read', 'Read tags'
    UNION ALL SELECT 'tag:create', 'Create tags'
    UNION ALL SELECT 'tag:update', 'Update tags'
    UNION ALL SELECT 'tag:delete', 'Delete tags'
    UNION ALL SELECT 'project_settings:read', 'Read project settings'
    UNION ALL SELECT 'project_settings:update', 'Update project settings'
    UNION ALL SELECT 'project_tag:read', 'Read project tag assignments'
    UNION ALL SELECT 'project_tag:assign', 'Assign tags to projects'
    UNION ALL SELECT 'project_tag:remove', 'Remove tags from projects'
    UNION ALL SELECT 'warehouse:read', 'Read warehouses'
    UNION ALL SELECT 'warehouse:create', 'Create warehouses'
) AS seed
ON DUPLICATE KEY UPDATE
    description = VALUES(description),
    is_active = TRUE,
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO oidc_client_role_has_permission (
    id,
    oidc_client_id,
    oidc_client_role_id,
    oidc_client_permission_id,
    created_by,
    created_at
)
SELECT
    UUID(),
    @inventory_registry_id,
    @inventory_admin_role_id,
    permission.id,
    @seed_actor,
    NOW()
FROM oidc_client_permission permission
WHERE permission.oidc_client_id = @inventory_registry_id
  AND permission.is_active = TRUE
  AND permission.deleted_at IS NULL
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;

INSERT INTO user_has_oidc_client_role (
    id,
    oidc_client_id,
    user_id,
    oidc_client_role_id,
    created_by,
    created_at
)
VALUES (
    UUID(),
    @inventory_registry_id,
    @super_admin_user_id,
    @inventory_admin_role_id,
    @seed_actor,
    NOW()
)
ON DUPLICATE KEY UPDATE
    updated_by = @seed_actor,
    updated_at = NOW(),
    deleted_by = NULL,
    deleted_at = NULL;
