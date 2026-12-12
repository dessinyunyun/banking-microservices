CREATE TABLE oidc_client (
    id VARCHAR(36) NOT NULL,
    client_id VARCHAR(100) COLLATE utf8mb4_bin NOT NULL,
    name VARCHAR(150) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_client_id (client_id),
    KEY idx_oidc_client_enabled (enabled),
    KEY idx_oidc_client_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oidc_client_redirect_uri (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    uri VARCHAR(2048) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_redirect_uri (oidc_client_id, uri),
    KEY idx_oidc_client_redirect_uri_deleted_at (deleted_at),
    CONSTRAINT fk_oidc_client_redirect_uri_client
        FOREIGN KEY (oidc_client_id) REFERENCES oidc_client (id)
        ON UPDATE RESTRICT ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oidc_client_post_logout_redirect_uri (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    uri VARCHAR(2048) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_post_logout_uri (oidc_client_id, uri),
    KEY idx_oidc_client_post_logout_uris_deleted_at (deleted_at),
    CONSTRAINT fk_oidc_client_post_logout_uris_client
        FOREIGN KEY (oidc_client_id) REFERENCES oidc_client (id)
        ON UPDATE RESTRICT ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oidc_client_scope (
    id VARCHAR(36) NOT NULL,
    oidc_client_id VARCHAR(36) NOT NULL,
    scope VARCHAR(100) COLLATE utf8mb4_bin NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_oidc_client_scope (oidc_client_id, scope),
    KEY idx_oidc_client_scope_deleted_at (deleted_at),
    CONSTRAINT fk_oidc_client_scope_client
        FOREIGN KEY (oidc_client_id) REFERENCES oidc_client (id)
        ON UPDATE RESTRICT ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
