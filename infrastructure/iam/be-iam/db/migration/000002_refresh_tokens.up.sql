CREATE TABLE refresh_token (
    id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    token_hash CHAR(64) NOT NULL,
    expired_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,
    user_agent TEXT NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_refresh_token_token_hash (token_hash),
    KEY idx_refresh_token_user_revoked (user_id, is_revoked),
    KEY idx_refresh_token_expired_at (expired_at),
    KEY idx_refresh_token_deleted_at (deleted_at),
    CONSTRAINT fk_refresh_token_user
        FOREIGN KEY (user_id) REFERENCES user (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
