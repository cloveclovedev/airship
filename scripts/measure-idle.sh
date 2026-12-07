#!/bin/sh
# Measure the CPU and the memory of the processes whose command line matches a pattern.
# Usage:
#   scripts/measure-idle.sh <pattern> [seconds]
#   Every 10 seconds, sum the CPU percent and the resident memory of the processes
#   that "pgrep -f <pattern>" finds. At the end, print the count of samples, and the
#   mean and the maximum of both values. The seconds are a multiple of 10, and the
#   default is 600. When no process matches any more, print the samples so far.
set -eu

# The time between two samples, in seconds.
interval=10

usage() {
  sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//' >&2
  exit 2
}

[ $# -ge 1 ] && [ $# -le 2 ] || usage
pattern="$1"
seconds="${2:-600}"
[ -n "$pattern" ] || usage
# A leading zero is rejected, because shell arithmetic reads it as octal.
case "$seconds" in
'' | *[!0-9]* | 0*) usage ;;
esac
[ $((seconds % interval)) -eq 0 ] || usage
count=$((seconds / interval))

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# The script and its ancestors, for example "sh -c" or "sudo", hold the pattern in
# their command line too, so the script leaves them out. The walk stops after the
# process 1, whose parent is 0. In a container, the process 1 can be a shell.
: >"$work/ancestors"
pid=$$
while [ "$pid" -gt 0 ] 2>/dev/null; do
  echo "$pid" >>"$work/ancestors"
  pid="$(ps -o ppid= -p "$pid" | tr -d ' ')" || break
done

# On Linux, ps prints the field time in whole seconds only. There, the script reads
# the CPU time in clock ticks from /proc/<pid>/stat instead.
hz=0
if [ -r /proc/self/stat ]; then
  hz="$(getconf CLK_TCK)"
fi

# snapshot writes "<pid> <CPU seconds> <resident KiB>" for each matching process to
# the file $1. It returns 1 when no process matches.
snapshot() {
  pids="$(pgrep -f -- "$pattern" | grep -v -x -F -f "$work/ancestors" | paste -s -d , -)" || pids=""
  # ps ends with status 1 when every process ended after pgrep.
  [ -n "$pids" ] && ps -o pid= -o time= -o rss= -p "$pids" >"$work/ps" || return 1
  # The field time is [dd-][hh:]mm:ss on Linux, and mm:ss.ss on macOS.
  # In /proc/<pid>/stat, the fields 14 and 15 after the pid are utime and stime.
  # The command name in parentheses can hold spaces, so the fields count from the
  # last ")".
  awk -v hz="$hz" '{
    t = $2; days = 0; s = 0
    if (index(t, "-") > 0) { split(t, d, "-"); days = d[1]; t = d[2] }
    n = split(t, f, ":")
    for (i = 1; i <= n; i++) s = s * 60 + f[i]
    s += days * 86400
    file = "/proc/" $1 "/stat"
    if (hz > 0 && (getline line < file) > 0) {
      close(file)
      sub(/.*\) /, "", line)
      split(line, a, " ")
      s = (a[12] + a[13]) / hz
    }
    print $1, s, $3
  }' "$work/ps" >"$1"
}

# The CPU percent of a sample is the CPU time that the processes used since the
# previous sample, divided by the interval. A process that started after the previous
# sample counts with all of its CPU time. A process that ended after the previous
# sample does not count, so the value can read low for many short processes. The
# field %cpu of ps is not used: on Linux, it is the mean over the whole life of the
# process.
if ! snapshot "$work/previous"; then
  echo "error: no process matches the pattern: $pattern" >&2
  exit 1
fi
status=0
i=0
while [ "$i" -lt "$count" ]; do
  sleep "$interval"
  if ! snapshot "$work/current"; then
    echo "error: no process matches the pattern after $i samples: $pattern" >&2
    status=1
    break
  fi
  awk -v interval="$interval" '
    NR == FNR { before[$1] = $2; next }
    { cpu += $2 - (($1 in before) ? before[$1] : 0); kib += $3 }
    END { printf "%.2f %.1f\n", cpu / interval * 100, kib / 1024 }
  ' "$work/previous" "$work/current" >>"$work/samples"
  mv "$work/current" "$work/previous"
  i=$((i + 1))
done

if [ -s "$work/samples" ]; then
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
fi
exit "$status"
