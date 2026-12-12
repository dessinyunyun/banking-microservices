#!/bin/bash
# MySQL sources non-executable init files. Do not change entrypoint shell options.
(
set -euo pipefail
# Only fresh volumes execute this script. Passwords are restricted before SQL interpolation.
for value in "$REST_DB_PASSWORD" "$GRPC_DB_PASSWORD"; do
  [[ "$value" =~ ^[A-Za-z0-9_-]{16,128}$ ]] || { echo "Business database passwords must contain 16..128 alphanumeric, underscore or hyphen characters" >&2; exit 1; }
done
MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --protocol=socket -uroot <<SQL
CREATE DATABASE example_rest_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE example_grpc_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'rest_user'@'%' IDENTIFIED BY '${REST_DB_PASSWORD}';
CREATE USER 'grpc_user'@'%' IDENTIFIED BY '${GRPC_DB_PASSWORD}';
GRANT ALL PRIVILEGES ON example_rest_db.* TO 'rest_user'@'%';
GRANT ALL PRIVILEGES ON example_grpc_db.* TO 'grpc_user'@'%';
SQL
)
