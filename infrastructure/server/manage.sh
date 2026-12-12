#!/usr/bin/env bash
set -euo pipefail
cd /opt/banking/source
state=/opt/banking/state
release=/opt/banking/source
if [[ -s "$state/release-path" ]]; then release=$(cat "$state/release-path"); fi
args=(-p banking-server -f "$release/compose.yaml" -f "$release/compose.server.yaml" --env-file /opt/banking/source/.env)
if [[ -s "$state/images.env" ]]; then args+=(--env-file "$state/images.env"); fi
dc() { docker compose "${args[@]}" "$@"; }
case "${1:-status}" in
  status)
    dc --profile kafka --profile dev-iam ps -a
    if [[ -f $state/revision ]]; then cat "$state/revision"; fi
    free -m
    df -h /
    docker stats --no-stream --format '{{.Name}} {{.CPUPerc}} {{.MemUsage}}'
    ;;
  logs) dc --profile kafka --profile dev-iam logs --tail=80 "${2:?service}" ;;
  restart) dc --profile kafka --profile dev-iam restart --no-deps "${2:?service}" ;;
  dev-redis) dc up -d --wait redis-dev ;;
  kafka-on)
    # The image runs as 1000. Only initialize an empty, root-owned volume.
    dc run --rm --no-deps --user 0:0 --entrypoint /bin/sh kafka -c '
      dir=/tmp/kraft-combined-logs
      if [ "$(stat -c %u "$dir")" = 0 ] && [ -z "$(ls -A "$dir")" ]; then
        chown 1000:1000 "$dir"
      fi'
    dc --profile kafka up -d --wait --wait-timeout 240 kafka ;;
  kafka-off) dc --profile kafka stop kafka ;;
  bootstrap)
    exec 9>"$state/deploy.lock"
    flock -n 9 || exit 1
    test ! -e "$state/initialized" || { echo "Already initialized. No seed or migration repeated."; exit 0; }
    dc config -q
    dc up -d --wait mysql iam-mysql redis
    dc run --rm --no-deps --entrypoint /app/bin/admin iam migrate /run/secrets/iam_config up
    dc run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/banking-client.sql
    if ! test -e "$state/admin-seeded"; then
      dc run --rm --no-deps iam-seed
      touch "$state/admin-seeded"
    fi
    for name in example-service-a example-service-b; do
      dc run --rm --no-deps --entrypoint /app/bin/admin "$name" migrate /app/config/example.yaml up
    done
    python3 infrastructure/server/developer.py
    dc up -d --no-build --wait --wait-timeout 180
    touch "$state/initialized"
    ;;
  *) echo 'Unknown operation' >&2; exit 2 ;;
esac
