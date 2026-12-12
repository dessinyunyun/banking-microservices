ALTER TABLE oidc_client_permission
    DROP INDEX idx_oidc_client_permission_active,
    CHANGE COLUMN is_active enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_permission_enabled (oidc_client_id, enabled, deleted_at);

ALTER TABLE oidc_client_role
    DROP INDEX idx_oidc_client_role_active,
    CHANGE COLUMN is_active enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_role_enabled (oidc_client_id, enabled, deleted_at);

ALTER TABLE oidc_client
    DROP INDEX idx_oidc_client_active,
    CHANGE COLUMN is_active enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD KEY idx_oidc_client_enabled (enabled);
