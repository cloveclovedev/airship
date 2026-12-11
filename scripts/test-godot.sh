#!/bin/sh
# Run the Godot tests of the screen (native Godot app) and of the room scene of the screen trial.
# Usage:
#   scripts/test-godot.sh   for each project, godot/ then screen-trial/godot/, import it, then run res://tests/run_tests.gd, from any directory
# The environment variable GODOT names the Godot 4.7 binary. The default is godot.
# The script ends with status 1 when a test of a project fails, when a script cannot be loaded,
# when it finds no test in a project, or when the Godot binary is absent.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
godot="${GODOT:-godot}"

usage() {
  sed -n '2,7p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -eq 0 ] || usage

fail() {
  echo "error: $1" >&2
  exit 1
}

command -v "$godot" >/dev/null 2>&1 || fail "GODOT names \"$godot\", which is not a command; set GODOT to the Godot 4.7 binary"

log="$(mktemp "${TMPDIR:-/tmp}/airship-test-godot.XXXXXX")"
status_file="$(mktemp "${TMPDIR:-/tmp}/airship-test-godot-status.XXXXXX")"
trap 'rm -f "$log" "$status_file"' EXIT

# Imports the project in the directory $1 under the root, then runs its tests.
test_project() {
  project="$1"
  "$godot" --headless --path "$root/$project" --import || fail "the import of $project ended with status $?"

  # Godot ends with status 0 even when the test script cannot be loaded. So the
  # script also reads the output: it needs the summary line of run_tests.gd and
  # no SCRIPT ERROR, the mark of a parse error or a runtime error of a script.
  # tee shows the output while Godot runs. A POSIX pipeline keeps only the status
  # of tee, so the status of Godot goes through a file.
  {
    "$godot" --headless --path "$root/$project" --script res://tests/run_tests.gd 2>&1 && code=0 || code=$?
    echo "$code" >"$status_file"
  } | tee "$log"
  status="$(cat "$status_file")"

  [ "$status" -eq 0 ] || fail "the tests of $project ended with status $status"
  if grep -q '^SCRIPT ERROR:' "$log"; then
    fail "a script of $project has an error; see SCRIPT ERROR above"
  fi
  checks="$(sed -n 's/^\([0-9][0-9]*\) checks, 0 failures$/\1/p' "$log")"
  [ -n "$checks" ] || fail "the tests of $project printed no summary line \"<n> checks, 0 failures\""
  [ "$checks" -gt 0 ] || fail "the tests of $project ran no check"
}

test_project godot
test_project screen-trial/godot
