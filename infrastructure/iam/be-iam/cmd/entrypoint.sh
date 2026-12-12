#!/bin/sh
set -eu

APP_ENV="${APP_ENV:-docker}"
CONFIG_FILE="/app/config/${APP_ENV}.yaml"

if [ "$#" -gt 0 ]; then
  exec "$@"
fi

echo "Starting backend server"
exec ./bin/server -config "${CONFIG_FILE}"
