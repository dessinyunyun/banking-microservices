ALTER TABLE oidc_client
    ADD COLUMN access_token_audience VARCHAR(200) COLLATE utf8mb4_bin NOT NULL DEFAULT '' AFTER client_id;

ALTER TABLE oidc_client
    ALTER COLUMN access_token_audience DROP DEFAULT;
