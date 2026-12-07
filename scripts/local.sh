#!/bin/sh
# Run the airship backend locally in Docker Compose, one project for each worktree.
# Usage:
#   scripts/local.sh [up]   build and start the project airship-<branch>, wait for /readyz, and print the address
#   scripts/local.sh down   stop and remove the project airship-<branch> and its image
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
# The time that /readyz has to succeed in, after the project starts.
ready_timeout=60

usage() {
  sed -n '2,5p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -le 1 ] || usage
command="${1:-up}"

# The project name is airship-<branch>: the branch in lower case, with "-" for
# each character outside a-z0-9_-. With a detached HEAD, the short commit hash
# replaces the branch.
if ! ref="$(git -C "$root" symbolic-ref --short -q HEAD)"; then
  ref="$(git -C "$root" rev-parse --short HEAD)"
fi
project="airship-$(printf '%s' "$ref" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9_-' '-')"

compose() {
  docker compose --project-directory "$root" --file "$root/compose.yaml" --project-name "$project" "$@"
}

# fail prints the error, the last logs of the backend, and how to stop the
# project, then ends the script with status 1.
fail() {
  echo "error: $1" >&2
  compose logs --tail 20 backend >&2 || true
  echo "stop the project with: scripts/local.sh down" >&2
  exit 1
}

case "$command" in
up)
  # The address is the only output on stdout; Compose writes to stderr.
  compose up --build --detach >&2
  # A backend that ended at start publishes no port.
  port="$(compose port backend 8080)" || port=""
  [ -n "$port" ] || fail "the project $project publishes no port for 8080"
  address="http://$port"
  deadline=$(($(date +%s) + ready_timeout))
  until curl -fsS --max-time 2 -o /dev/null "$address/readyz" 2>/dev/null; do
    if [ "$(date +%s)" -ge "$deadline" ]; then
      fail "$address/readyz did not succeed within $ready_timeout seconds"
    fi
    sleep 1
  done
  echo "project $project is ready" >&2
  echo "$address"
  ;;
down)
  # Remove the image that up built too, so that images of old branches do not pile up.
  compose down --rmi local >&2
  ;;
*)
  usage
  ;;
esac
