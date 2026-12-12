#!/usr/bin/env bash
# Invoked via the existing authenticated Windows SSH alias. No GitHub keys in WSL.
set -euo pipefail
state=/opt/banking/state
repo=/home/banking-runner/banking-main
test "$(id -un)" = banking-runner
previous=$(cat "$state/revision")
if [[ $1 == status ]]; then
  mode=full
  if git -C "$repo" cat-file -e "$previous^{commit}" 2>/dev/null; then mode=delta; fi
  echo "$previous $mode"
  exit 0
fi
[[ $1 == deploy && $2 == "$previous" && $3 =~ ^[0-9a-f]{40}$ ]] || exit 2
exec 8>>"$state/receive.lock"
flock -n 8 || { echo "Another manual deployment is running." >&2; exit 1; }
if [[ ! -d "$repo/.git" ]]; then git init -q -b main "$repo"; fi
cd "$repo"
test "$(git branch --show-current)" = main
test -z "$(git status --porcelain)"
bundle=$(mktemp "$HOME/main.XXXXXXXX")
trap 'rm -f -- "$bundle"' EXIT
cat > "$bundle"
ref=refs/remotes/origin/main
test "$(git bundle list-heads "$bundle" "$ref" | cut -d' ' -f1)" = "$3"
git fetch -q --no-tags "$bundle" "$ref:$ref"
test "$(git rev-parse "$ref")" = "$3"
git merge-base --is-ancestor "$previous" "$3"
git merge --ff-only --quiet "$ref"
test "$(git rev-parse HEAD)" = "$3"
python3 infrastructure/server/deploy.py --manual "$previous" "$3"
