#!/usr/bin/env bash
# Manual operation only. A docker group member controls the WSL Docker daemon.
set -euo pipefail
[[ ${1:-} == --approve-docker-access && $EUID == 0 ]] || exit 2
base=/opt/banking
runner=banking-runner
home=/home/$runner/actions-runner
if [[ ${2:-} != --manual-only ]]; then
  test ! -e "$home/.runner" || { echo "Runner already registered."; exit 0; }
  echo "f0838d46be1acab720e7d01fdb60ff7b3b5b6c763c3de9d045aadfcbbb4a1599  $base/state/runner.tar.gz" | sha256sum -c -
fi
if ! id "$runner" >/dev/null 2>&1; then
  useradd --create-home --user-group --shell /bin/bash "$runner"
fi
test "$(getent passwd "$runner" | cut -d: -f6)" = /home/$runner
test "$(id -u "$runner")" -ne 0
usermod -aG docker "$runner"
mkdir -p "$base/releases"
chgrp "$runner" "$base" "$base/source" "$base/source/.env" "$base/source/.secrets" "$base/state" "$base/releases"
chmod g+x "$base" "$base/source" "$base/source/.secrets"
chmod g+r "$base/source/.env"
chmod 2770 "$base/state" "$base/releases"
chgrp -R "$runner" "$base/proxy"
chmod -R g+rX "$base/proxy"
chmod -R go-w "$base/proxy"
find "$base/proxy" -type d -exec chmod g+s {} +
touch "$base/state/deploy.lock"
chgrp "$runner" "$base/state/deploy.lock"
chmod g+rw "$base/state/deploy.lock"
for file in images.env release-path revision previous.env previous-path previous-revision; do
  if test -f "$base/state/$file"; then
    chgrp "$runner" "$base/state/$file"
    chmod g+r "$base/state/$file"
  fi
done
if [[ ${2:-} == --manual-only ]]; then
  touch "$base/state/actions-paused"
  exit 0
fi
install -d -m 700 -o "$runner" -g "$runner" "$home"
if ! test -x "$home/config.sh"; then
  runuser -u "$runner" -- tar xzf - -C "$home" < "$base/state/runner.tar.gz"
fi
if [[ ${2:-} == --prepare ]]; then
  runuser -u "$runner" -- bash -eu -c '
    cd ~/actions-runner
    docker compose version
    docker version --format "{{.Server.Version}}"
    ./bin/Runner.Listener --version
    test -r /opt/banking/source/.env
    test -w /opt/banking/state/deploy.lock
  '
  exit 0
fi
# Consume one short-lived repository registration token on stdin, never in argv.
runuser -u "$runner" -- bash -eu -c '
  umask 077
  cd ~/actions-runner
  docker compose version
  docker info >/dev/null
  IFS= read -r ACTIONS_RUNNER_INPUT_TOKEN
  test -n "$ACTIONS_RUNNER_INPUT_TOKEN"
  export ACTIONS_RUNNER_INPUT_TOKEN
  ./config.sh --unattended --url https://github.com/dessinyunyun/banking-microservices \
    --name banking-server --labels banking-server --work _work
'
bash "$base/source/infrastructure/server/start-runner.sh"
