#!/bin/sh
# Alternate `dart format` and `dartgo format` on App A and Package B, N runs each, and print
# wall, user and sys seconds, peak RSS (MB) and the load average per run, then the median
# per tool. App A is also measured as its single slowest file and as the rest without it.
# usage: tool/format-bench.sh [-n runs] <app dir> <package dir> [slow file under the app dir]
#   -n runs     runs per tool (default 5)
# Env: DARTGO_DART (default dart in PATH), DARTGO_BIN (default out/dartgo, built here),
#      BENCH_SLOW (slow file, default lib/features/agent/agent_surface.dart).
# Each run is `format --output=none lib test` from the package directory.
set -eu
cd "$(dirname "$0")/.."
repo=$(pwd)
runs=5
if [ "${1:-}" = -n ]; then runs=$2; shift 2; fi
[ $# -ge 2 ] || { echo "usage: tool/format-bench.sh [-n runs] <app dir> <package dir> [slow file]" >&2; exit 64; }
app=$(cd "$1" && pwd)
pkg=$(cd "$2" && pwd)
slow=${3:-${BENCH_SLOW:-lib/features/agent/agent_surface.dart}}
dart=${DARTGO_DART:-dart}
if [ -z "${DARTGO_BIN:-}" ]; then
  mkdir -p out
  go build -o out/dartgo ./cmd/dartgo
  DARTGO_BIN=$repo/out/dartgo
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# measure <label> <dir> <tool> -- args...: one run, appends "wall user sys rss_mb" to $tmp/<label>.<tool>
measure() {
  label=$1 dir=$2 tool=$3
  shift 4
  if [ "$tool" = dart ]; then set -- "$dart" format "$@"; else set -- "$DARTGO_BIN" format "$@"; fi
  (cd "$dir" && /usr/bin/time -l -p "$@" >/dev/null 2>"$tmp/time.txt") || true
  awk -v out="$tmp/$label.$tool" '
    /^real/ {w=$2} /^user/ {u=$2} /^sys/ {s=$2}
    /maximum resident set size/ {r=$1/1048576}
    END {printf "%s %s %s %.0f\n", w, u, s, r >> out}' "$tmp/time.txt"
  tail -n 1 "$tmp/$label.$tool" | awk -v l="$label" -v t="$tool" -v load="$(uptime | sed 's/.*load averages*: //')" \
    '{printf "%-18s %-6s wall=%6.2fs user=%6.2fs sys=%5.2fs cpu=%6.2fs rss=%4dMB load=%s\n", l, t, $1, $2, $3, $2+$3, $4, load}'
}

# group <label> <dir> <paths...>: N alternating runs of both tools
group() {
  label=$1 dir=$2
  shift 2
  i=1
  while [ "$i" -le "$runs" ]; do
    measure "$label" "$dir" dart -- --output=none "$@"
    measure "$label" "$dir" dartgo -- --output=none "$@"
    i=$((i + 1))
  done
}

median() { # median <label> <tool>: prints the per-column medians
  for col in 1 2 3 4; do
    awk -v c=$col '{print $c}' "$tmp/$1.$2" | sort -n | awk '{a[NR]=$1} END{print a[int((NR+1)/2)]}'
  done | paste -sd' ' - | awk -v l="$1" -v t="$2" \
    '{printf "%-18s %-6s wall=%6.2fs user=%6.2fs sys=%5.2fs cpu=%6.2fs rss=%4dMB\n", l, t, $1, $2, $3, $2+$3, $4}'
}

restfiles=$tmp/rest.txt
(cd "$app" && find lib test -name '*.dart' | sort | grep -vxF "$slow" >"$restfiles")

group "app A" "$app" lib test
group "slow file" "$app" "$slow"
# the rest: every other file of lib and test, passed as arguments
set -- $(cat "$restfiles")
group "app A minus slow" "$app" "$@"
group "package B" "$pkg" lib test

echo
echo "medians over $runs runs"
for label in "app A" "slow file" "app A minus slow" "package B"; do
  for tool in dart dartgo; do median "$label" "$tool"; done
done
