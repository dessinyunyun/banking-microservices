ALTER TABLE oidc_client
    DROP INDEX idx_oidc_client_enabled,
    CHANGE COLUMN enabled is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_active (is_active);

ALTER TABLE oidc_client_role
    DROP INDEX idx_oidc_client_role_enabled,
    CHANGE COLUMN enabled is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_role_active (oidc_client_id, is_active, deleted_at);

ALTER TABLE oidc_client_permission
    DROP INDEX idx_oidc_client_permission_enabled,
    CHANGE COLUMN enabled is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_permission_active (oidc_client_id, is_active, deleted_at);
