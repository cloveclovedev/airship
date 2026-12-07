#!/bin/sh
# Measure the CPU and the memory of the processes whose command line matches a pattern.
# Usage:
#   scripts/measure-idle.sh <pattern> [seconds]
#   Every 10 seconds, sum the CPU percent and the resident memory of the processes
#   that "pgrep -f <pattern>" finds. At the end, print the count of samples, and the
#   mean and the maximum of both values. The default is 600 seconds.
set -eu

# The time between two samples, in seconds.
interval=10

usage() {
  sed -n '2,7p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -ge 1 ] && [ $# -le 2 ] || usage
pattern="$1"
seconds="${2:-600}"
[ -n "$pattern" ] || usage
case "$seconds" in
'' | *[!0-9]*) usage ;;
esac
[ "$seconds" -ge "$interval" ] || usage
count=$((seconds / interval))

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
trap 'exit 130' INT TERM

# snapshot writes "<pid> <CPU seconds> <resident KiB>" for each matching process to
# the file $1, and ends the script with status 1 when no process matches. The script
# and its parent, for example "sh -c", match the pattern too, so it leaves them out.
snapshot() {
  pids="$(pgrep -f -- "$pattern" | grep -v -x -e "$$" -e "$PPID" | paste -s -d , -)" || pids=""
  # ps ends with status 1 when every process ended after pgrep.
  if [ -n "$pids" ] && ps -o pid= -o time= -o rss= -p "$pids" >"$work/ps"; then
    # The field time is [[dd-]hh:]mm:ss[.ss] on Linux and macOS.
    awk '{
      t = $2; days = 0; s = 0
      if (index(t, "-") > 0) { split(t, d, "-"); days = d[1]; t = d[2] }
      n = split(t, f, ":")
      for (i = 1; i <= n; i++) s = s * 60 + f[i]
      print $1, days * 86400 + s, $3
    }' "$work/ps" >"$1"
  else
    echo "error: no process matches the pattern: $pattern" >&2
    exit 1
  fi
}

# The CPU percent of a sample is the CPU time that the processes used since the
# previous sample, divided by the interval. A process that started after the previous
# sample counts with all of its CPU time. The field %cpu of ps is not used: on Linux,
# it is the mean over the whole life of the process.
snapshot "$work/previous"
i=0
while [ "$i" -lt "$count" ]; do
  sleep "$interval"
  snapshot "$work/current"
  awk -v interval="$interval" '
    NR == FNR { before[$1] = $2; next }
    { cpu += $2 - (($1 in before) ? before[$1] : 0); kib += $3 }
    END { printf "%.2f %.1f\n", cpu / interval * 100, kib / 1024 }
  ' "$work/previous" "$work/current" >>"$work/samples"
  mv "$work/current" "$work/previous"
  i=$((i + 1))
done

awk '
  {
    cpu += $1; mib += $2
    if (NR == 1 || $1 > cpu_max) cpu_max = $1
    if (NR == 1 || $2 > mib_max) mib_max = $2
  }
  END {
    printf "samples: %d\n", NR
    printf "cpu percent: mean %.2f, max %.2f\n", cpu / NR, cpu_max
    printf "memory MiB: mean %.1f, max %.1f\n", mib / NR, mib_max
  }
' "$work/samples"
