CREATE TEMPORARY TABLE migration_000010_permission (
    name VARCHAR(100) NOT NULL,
    module VARCHAR(50) NOT NULL,
    description TEXT NULL,
    PRIMARY KEY (name, module)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO migration_000010_permission (name, module, description) VALUES
    ('application:read', 'application', 'Read registered OIDC applications'),
    ('application_role:read', 'application_role', 'Read application role'),
    ('application_role:create', 'application_role', 'Create application role'),
    ('application_role:update', 'application_role', 'Update application role'),
    ('application_role:delete', 'application_role', 'Delete application role'),
    ('application_permission:read', 'application_permission', 'Read application permission'),
    ('application_permission:create', 'application_permission', 'Create application permission'),
    ('application_permission:update', 'application_permission', 'Update application permission'),
    ('application_permission:delete', 'application_permission', 'Delete application permission'),
    ('application_authorization:assign', 'application_authorization', 'Assign application authorization');

-- Reuse one historical row when no active permission exists. This preserves
-- its stable identity and creation audit while reactivating the system grant.
CREATE TEMPORARY TABLE migration_000010_permission_to_restore (
    permission_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (permission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO migration_000010_permission_to_restore (permission_id)
SELECT MIN(historical.id)
FROM migration_000010_permission baseline
JOIN permission historical
  ON historical.name = baseline.name
 AND historical.module = baseline.module
 AND historical.deleted_at IS NOT NULL
WHERE NOT EXISTS (
    SELECT 1
    FROM permission active
    WHERE active.name = baseline.name
      AND active.module = baseline.module
      AND active.deleted_at IS NULL
)
GROUP BY baseline.name, baseline.module;

UPDATE permission permission
JOIN migration_000010_permission_to_restore restore
  ON restore.permission_id = permission.id
JOIN migration_000010_permission baseline
  ON baseline.name = permission.name
 AND baseline.module = permission.module
SET permission.description = baseline.description,
    permission.updated_at = CURRENT_TIMESTAMP,
    permission.updated_by = 'system',
    permission.deleted_at = NULL,
    permission.deleted_by = NULL;

INSERT INTO permission (id, name, module, description, created_by, created_at)
SELECT UUID(), baseline.name, baseline.module, baseline.description, 'system', CURRENT_TIMESTAMP
FROM migration_000010_permission baseline
WHERE NOT EXISTS (
    SELECT 1
    FROM permission active
    WHERE active.name = baseline.name
      AND active.module = baseline.module
      AND active.deleted_at IS NULL
);

-- Resolve one active identity for each baseline permission. Existing active
-- duplicates are not rewritten by this upgrade, but this migration never adds
-- another one and grants only the deterministic resolved row.
CREATE TEMPORARY TABLE migration_000010_resolved_permission (
    permission_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (permission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO migration_000010_resolved_permission (permission_id)
SELECT MIN(active.id)
FROM migration_000010_permission baseline
JOIN permission active
  ON active.name = baseline.name
 AND active.module = baseline.module
 AND active.deleted_at IS NULL
GROUP BY baseline.name, baseline.module;

-- Restore an existing historical grant before creating a new relationship.
-- Only already-active legacy super_admin role participate in this upgrade.
CREATE TEMPORARY TABLE migration_000010_grant_to_restore (
    relation_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (relation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO migration_000010_grant_to_restore (relation_id)
SELECT MIN(historical.id)
FROM role legacy_role
CROSS JOIN migration_000010_resolved_permission permission
JOIN role_has_permission historical
  ON historical.role_id = legacy_role.id
 AND historical.permission_id = permission.permission_id
 AND historical.deleted_at IS NOT NULL
WHERE legacy_role.name = 'super_admin'
  AND legacy_role.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM role_has_permission active
      WHERE active.role_id = legacy_role.id
        AND active.permission_id = permission.permission_id
        AND active.deleted_at IS NULL
  )
GROUP BY legacy_role.id, permission.permission_id;

UPDATE role_has_permission relation
JOIN migration_000010_grant_to_restore restore
  ON restore.relation_id = relation.id
SET relation.updated_at = CURRENT_TIMESTAMP,
    relation.updated_by = 'system',
    relation.deleted_at = NULL,
    relation.deleted_by = NULL;

INSERT INTO role_has_permission (
    id,
    role_id,
    permission_id,
    created_by,
    created_at
)
SELECT UUID(), legacy_role.id, permission.permission_id, 'system', CURRENT_TIMESTAMP
FROM role legacy_role
CROSS JOIN migration_000010_resolved_permission permission
WHERE legacy_role.name = 'super_admin'
  AND legacy_role.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM role_has_permission active
      WHERE active.role_id = legacy_role.id
        AND active.permission_id = permission.permission_id
        AND active.deleted_at IS NULL
  );

DROP TEMPORARY TABLE migration_000010_grant_to_restore;
DROP TEMPORARY TABLE migration_000010_resolved_permission;
DROP TEMPORARY TABLE migration_000010_permission_to_restore;
DROP TEMPORARY TABLE migration_000010_permission;
