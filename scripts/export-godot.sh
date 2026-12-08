#!/bin/sh
# Export screen candidate B (native Godot app) as one Linux x86_64 executable file.
# Usage:
#   scripts/export-godot.sh <output path>   download Godot 4.7.2 and its export templates, then export godot/ to <output path>
# The environment variable AIRSHIP_GODOT_DIR names the directory for the downloads,
# the editor ($AIRSHIP_GODOT_DIR/godot), and the data directory of Godot. The script
# uses a download there again when its SHA-256 matches. Without the variable, the
# script uses a temporary directory and removes it at the end. One directory serves
# only one run at a time, because the runs share the editor and the stage directory.
# The script runs only on Linux x86_64. It needs curl, unzip, and sha256sum.
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"

# Godot 4.7.2 from the official release. The SHA-256 of each file is the hash of
# the file whose SHA-512 matches SHA512-SUMS.txt of the same release.
release_url="https://github.com/godotengine/godot/releases/download/4.7.2-stable"
editor_zip="Godot_v4.7.2-stable_linux.x86_64.zip"
editor_zip_sha256="cadd3204e728a35d3f13adb7fd0d7902636b79f6b95c40c265eb73b6c35329e4"
templates_tpz="Godot_v4.7.2-stable_export_templates.tpz"
templates_tpz_sha256="f298490b8d44d934be425a5a65a51bf15f422428b229a06a6e11d9ffea248011"
# The directory name of the export templates that Godot 4.7.2 looks for.
templates_version="4.7.2.stable"
# The name of the preset in godot/export_presets.cfg.
preset="Linux"

usage() {
  sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

fail() {
  echo "error: $1" >&2
  exit 1
}

[ $# -eq 1 ] && [ -n "$1" ] || usage

os="$(uname -s)"
cpu="$(uname -m)"
[ "$os" = Linux ] && [ "$cpu" = x86_64 ] ||
  fail "the script runs only on Linux x86_64, and this machine is $os $cpu"

for tool in curl unzip sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || fail "the command $tool is absent"
done

# Godot reads a relative output path from the project directory, so make it absolute.
output_dir="$(dirname "$1")"
mkdir -p "$output_dir"
output="$(cd "$output_dir" && pwd)/$(basename "$1")"
[ ! -d "$output" ] || fail "the output path $output is a directory"

# Set the traps before the temporary directory exists, so that a signal at any
# point removes it. cleanup skips a directory that is not set yet.
dir=""
stage=""
remove_dir=false
cleanup() {
  if [ "$remove_dir" = true ] && [ -n "$dir" ]; then
    rm -rf "$dir"
  elif [ -n "$stage" ]; then
    rm -rf "$stage"
  fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

if [ -n "${AIRSHIP_GODOT_DIR:-}" ]; then
  mkdir -p "$AIRSHIP_GODOT_DIR"
  dir="$(cd "$AIRSHIP_GODOT_DIR" && pwd)"
else
  remove_dir=true
  dir="$(mktemp -d "${TMPDIR:-/tmp}/airship-godot.XXXXXX")"
fi
stage="$dir/export"

# matches <file> <sha256> succeeds when the file exists and has the SHA-256.
matches() {
  [ -f "$1" ] && [ "$(sha256sum "$1" | cut -d ' ' -f 1)" = "$2" ]
}

# fetch <name> <sha256> leaves the release file <name> in $dir with the SHA-256.
# It downloads the file only when $dir holds no file with that SHA-256.
fetch() {
  if matches "$dir/$1" "$2"; then
    echo "using $dir/$1" >&2
    return
  fi
  echo "downloading $release_url/$1" >&2
  rm -f "$dir/$1" "$dir/$1.part"
  curl -fL --retry 3 --silent --show-error -o "$dir/$1.part" "$release_url/$1" ||
    fail "the download of $1 failed"
  if ! matches "$dir/$1.part" "$2"; then
    rm -f "$dir/$1.part"
    fail "$1 does not have the pinned SHA-256 $2"
  fi
  mv "$dir/$1.part" "$dir/$1"
}

fetch "$editor_zip" "$editor_zip_sha256"
fetch "$templates_tpz" "$templates_tpz_sha256"

# The file _sc_ beside the editor turns on the self-contained mode: Godot keeps its
# data, configuration, and cache in $dir/editor_data, with the export templates.
godot="$dir/godot"
unzip -p "$dir/$editor_zip" Godot_v4.7.2-stable_linux.x86_64 >"$godot"
chmod +x "$godot"
: >"$dir/_sc_"
templates="$dir/editor_data/export_templates/$templates_version"
mkdir -p "$templates"
unzip -p "$dir/$templates_tpz" templates/linux_release.x86_64 >"$templates/linux_release.x86_64"
unzip -p "$dir/$templates_tpz" templates/version.txt >"$templates/version.txt"

"$godot" --headless --path "$root/godot" --import || fail "the import of the project ended with status $?"

# Export to an empty directory first, so that the output path gets the file only
# when the export wrote exactly one executable file.
rm -rf "$stage"
mkdir -p "$stage"
"$godot" --headless --path "$root/godot" --export-release "$preset" "$stage/airship-screen" ||
  fail "the export ended with status $?"
files="$(ls -A "$stage")"
[ "$files" = airship-screen ] || fail "the export wrote other files than one executable: $(echo "$files" | tr '\n' ' ')"
[ -x "$stage/airship-screen" ] || fail "the exported file is not executable"
mv "$stage/airship-screen" "$output"
echo "wrote $output" >&2
