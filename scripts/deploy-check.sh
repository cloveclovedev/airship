#!/bin/sh
# Check the production Compose file deploy/compose.yaml locally, with made-up values.
# Usage:
#   scripts/deploy-check.sh   build the image, start deploy/compose.yaml, wait for /readyz, then remove everything
# The environment variable APP_LOOPBACK_PORT overrides the made-up host port 18080.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
# The time that /readyz has to succeed in, after the project starts.
ready_timeout=60

usage() {
  sed -n '2,5p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -eq 0 ] || usage

# Made-up values. The image does not know the UID and the GID. The names hold
# the process ID, so that two runs do not share a project or an image. The
# project name starts with "airship_", and the names of scripts/local.sh start
# with "airship-", so the two scripts never share a project. Two runs share the
# host port: run one check at a time, or set APP_LOOPBACK_PORT to another port
# for each run.
project="airship_deploy_check_$$"
image="airship-deploy-check:$$"
port="${APP_LOOPBACK_PORT:-18080}"
uid=54321
gid=54321

# The temporary directory is under the repository, because some Docker
# runtimes on macOS share only the home directory, not $TMPDIR.
tmp="$(mktemp -d "$root/.deploy-check.XXXXXX")"

compose() {
  compose_with "AIRSHIP_IMAGE=$image" "$@"
}

# compose_with runs docker compose like compose, with the variable that its
# first argument (NAME=value) sets. The variable replaces the made-up value.
compose_with() {
  setting="$1"
  shift
  AIRSHIP_IMAGE="$image" APP_LOOPBACK_PORT="$port" APP_UID="$uid" APP_GID="$gid" APP_SECRETS_DIR="$tmp" \
    env "$setting" docker compose --file "$root/deploy/compose.yaml" --project-name "$project" "$@"
}

# cleanup removes the Compose project, the image, and the temporary files,
# whatever the result.
cleanup() {
  compose down --volumes --remove-orphans >/dev/null 2>&1 || true
  docker image rm --force "$image" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# fail prints the error and the last logs of the backend, then ends the script
# with status 1. The EXIT trap removes everything.
fail() {
  echo "error: $1" >&2
  compose logs --tail 20 backend >&2 || true
  exit 1
}

# A made-up ping key. The script opens no WebSocket, so no screen reports
# alive, and the backend sends no ping.
printf '%s\n' "made-up-ping-key" >"$tmp/healthchecks_ping_key"
# The backend runs as a UID that does not own the file, so everyone may read it.
chmod 0644 "$tmp/healthchecks_ping_key"

# Check that the file fails when a required variable is empty, so that no
# guard of deploy/compose.yaml is lost. An empty APP_UID or APP_GID would make
# the backend run as root.
for name in APP_LOOPBACK_PORT APP_UID APP_GID; do
  if output="$(compose_with "$name=" config --quiet 2>&1)"; then
    fail "deploy/compose.yaml accepts an empty $name"
  fi
  case "$output" in
  *"$name"*) ;;
  *) fail "the error for an empty $name does not name the variable: $output" ;;
  esac
done

docker build --tag "$image" "$root" || fail "the build of the image failed"
compose up --detach || fail "the project $project did not start"

address="http://127.0.0.1:$port"
deadline=$(($(date +%s) + ready_timeout))
until curl -fsS --max-time 2 -o /dev/null "$address/readyz" 2>/dev/null; do
  if [ "$(date +%s)" -ge "$deadline" ]; then
    fail "$address/readyz did not succeed within $ready_timeout seconds"
  fi
  sleep 1
done
# The script is the check that the backend runs as a UID and GID that the
# image does not know, so check the user of the container too.
container="$(compose ps --quiet backend)"
user="$(docker inspect --format '{{.Config.User}}' "$container")"
[ "$user" = "$uid:$gid" ] || fail "the backend runs as user \"$user\", want \"$uid:$gid\""
echo "ok: $address/readyz succeeded as UID $uid and GID $gid" >&2
