#!/usr/bin/env bash
# One-time bootstrap on WSL, as the owner of the protected server checkout.
set -euo pipefail
cd /opt/banking/source
state=/opt/banking/state
if [[ -e "$state/initialized" ]]; then
  echo "Server already initialized. Use the deployment workflow."
  exit 0
fi
install -d -m 700 "$state" /opt/banking/proxy
umask 022
python3 scripts/setup.py
revision=$(git rev-parse HEAD)
test "$(git branch --show-current)" = main
test -z "$(git status --porcelain --untracked-files=no)"
umask 077
: > "$state/bootstrap.env"
for name in $(python3 -c 'import json; print(*json.load(open("infrastructure/server/services.json")))'); do
  bash infrastructure/server/build.sh "$name" "$revision"
  key=${name^^}
  printf 'IMAGE_%s=%s\n' "${key//-/_}" "$revision" >> "$state/bootstrap.env"
done
umask 022
cp "$state/bootstrap.env" "$state/images.env"
bash infrastructure/server/manage.sh bootstrap
python3 infrastructure/server/deploy.py --initial-main
