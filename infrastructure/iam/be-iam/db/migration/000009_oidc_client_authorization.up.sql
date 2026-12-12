CREATE TABLE oidc_client_role (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    name VARCHAR(100) COLLATE utf8mb4_bin NOT NULL,
    description TEXT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_role_client_name (oidc_client_id, name),
    UNIQUE KEY uq_oidc_client_role_client_id (oidc_client_id, id),
    KEY idx_oidc_client_role_enabled (oidc_client_id, enabled, deleted_at),
    CONSTRAINT fk_oidc_client_role_client
        FOREIGN KEY (oidc_client_id) REFERENCES oidc_client (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oidc_client_permission (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    name VARCHAR(100) COLLATE utf8mb4_bin NOT NULL,
    description TEXT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_permission_client_name (oidc_client_id, name),
    UNIQUE KEY uq_oidc_client_permission_client_id (oidc_client_id, id),
    KEY idx_oidc_client_permission_enabled (oidc_client_id, enabled, deleted_at),
    CONSTRAINT fk_oidc_client_permission_client
        FOREIGN KEY (oidc_client_id) REFERENCES oidc_client (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oidc_client_role_has_permission (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    oidc_client_role_id VARCHAR(36) NOT NULL,
    oidc_client_permission_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_role_permission (
        oidc_client_id,
        oidc_client_role_id,
        oidc_client_permission_id
    ),
    KEY idx_oidc_client_role_permission_role_active (oidc_client_role_id, deleted_at),
    KEY idx_oidc_client_role_permission_permission_active (oidc_client_permission_id, deleted_at),
    CONSTRAINT fk_oidc_client_role_permission_role
        FOREIGN KEY (oidc_client_id, oidc_client_role_id)
        REFERENCES oidc_client_role (oidc_client_id, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT fk_oidc_client_role_permission_permission
        FOREIGN KEY (oidc_client_id, oidc_client_permission_id)
        REFERENCES oidc_client_permission (oidc_client_id, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE user_has_oidc_client_role (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    oidc_client_role_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_user_oidc_client_role (oidc_client_id, user_id, oidc_client_role_id),
    KEY idx_user_oidc_client_role_user_active (user_id, oidc_client_id, deleted_at),
    KEY idx_user_oidc_client_role_role_active (oidc_client_role_id, deleted_at),
    CONSTRAINT fk_user_oidc_client_role_user
        FOREIGN KEY (user_id) REFERENCES user (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT fk_user_oidc_client_role_role
        FOREIGN KEY (oidc_client_id, oidc_client_role_id)
        REFERENCES oidc_client_role (oidc_client_id, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
