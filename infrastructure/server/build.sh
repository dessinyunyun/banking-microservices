#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
service=${1:?service}
revision=${2:?revision}
case "$service" in
  iam) app=infrastructure/iam/be-iam ;;
  api-gateway|frontend) app="$service" ;;
  iam-frontend) app=infrastructure/iam/fe-iam ;;
  *) app="services/$service"; test -f "$app/go.mod" ;;
esac
image="banking-$service:$revision"
if docker image inspect "$image" >/dev/null 2>&1; then
  echo "Reusing $image"
  exit 0
fi
args=(--label "org.opencontainers.image.revision=$revision" --build-arg "APP=$app" -t "$image")
if test -f "$app/package.json"; then
  file=ui
else
  file=go
  version=$(awk '$1=="github.com/dessinyunyun/go-common"{print $2}' "$app/go.mod" | tr -d '\r')
  for ext in zip info mod; do
    test -s "/opt/banking/proxy/github.com/dessinyunyun/go-common/@v/$version.$ext" || {
      echo "Missing go-common $version. Run scripts/sync-go-cache.py from an authorized checkout." >&2
      exit 1
    }
  done
  args+=(--build-context private_proxy=/opt/banking/proxy)
fi
docker build -f "infrastructure/server/$file.Dockerfile" "${args[@]}" .
