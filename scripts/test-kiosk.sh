#!/bin/sh
# Run the JavaScript tests of screen candidate A (kiosk browser) with the Node.js test runner.
# Usage:
#   scripts/test-kiosk.sh   run every internal/kiosk/test/*.test.mjs and screen-trial/browser/test/*.test.mjs file, from any directory
# The script ends with status 1 when a test fails, when a test file cannot be loaded,
# when it finds no test, or when the command node is absent.
# It needs Node.js 18.15 or later for --test-reporter-destination. It was tested with Node.js 26.14.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"

usage() {
  sed -n '2,7p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -eq 0 ] || usage

fail() {
  echo "error: $1" >&2
  exit 1
}

command -v node >/dev/null 2>&1 || fail "the command node is absent; install Node.js"

set --
for pattern in internal/kiosk/test/*.test.mjs screen-trial/browser/test/*.test.mjs; do
  found=0
  for file in "$root"/$pattern; do
    # A pattern that matches no file stays as it is.
    [ -e "$file" ] || break
    set -- "$@" "$file"
    found=1
  done
  [ "$found" -eq 1 ] || fail "no test file matches $root/$pattern"
done

# The spec reporter writes for people on stdout. The TAP reporter writes to a
# file, so that the script reads the number of tests from its summary line.
tap="$(mktemp "${TMPDIR:-/tmp}/airship-test-kiosk.XXXXXX")"
trap 'rm -f "$tap"' EXIT
node --test \
  --test-reporter=spec --test-reporter-destination=stdout \
  --test-reporter=tap --test-reporter-destination="$tap" \
  "$@" || fail "node --test ended with status $?"

tests="$(sed -n 's/^# tests \([0-9][0-9]*\)$/\1/p' "$tap")"
[ "${tests:-0}" -gt 0 ] || fail "node --test ran no test"
# node --test reports a file with no test as one passing test with the name of
# the file, so a top-level result with the name of a file means no test.
# TAP writes "\\" for "\" and "\#" for "#" in a name, so the path is escaped the same way.
results="$(sed -n 's/^ok [0-9][0-9]* - //p' "$tap")"
for file; do
  name="$(printf '%s\n' "$file" | sed 's/\\/\\\\/g; s/#/\\#/g')"
  if printf '%s\n' "$results" | grep -qxF "$name"; then
    fail "$file has no test"
  fi
done
