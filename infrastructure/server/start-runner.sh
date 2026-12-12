#!/usr/bin/env bash
set -eu
test ! -e /opt/banking/state/actions-paused || exit 0
runner=/home/banking-runner/actions-runner
test -f "$runner/.runner" || exit 0
# WSL init has no systemd. A detached process and flock allow safe re-entry.
runuser -u banking-runner -- bash -c '
  cd ~/actions-runner
  umask 077
  export PATH=/usr/local/bin:/usr/bin:/bin
  nohup setsid flock -n "$HOME/runner.lock" ./run.sh >>"$HOME/runner.log" 2>&1 </dev/null &
'
