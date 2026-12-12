CREATE TABLE user_has_role (
    id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    role_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMP NULL DEFAULT NULL,
    updated_by VARCHAR(36) NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    deleted_by VARCHAR(36) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    KEY idx_user_has_role_user_active (user_id, deleted_at),
    KEY idx_user_has_role_role_active (role_id, deleted_at),
    CONSTRAINT fk_user_has_role_user
        FOREIGN KEY (user_id) REFERENCES user (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT fk_user_has_role_role
        FOREIGN KEY (role_id) REFERENCES role (id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
