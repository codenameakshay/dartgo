#!/bin/sh
# Time `dartgo project <dir>` of two binaries, alternating runs.
# usage: tool/bench-project.sh <old-binary> <new-binary> <package dir> [runs] [GOMAXPROCS...]
# Prints wall, user+sys CPU and peak RSS per run and the load average. Run it under
# ~/.cache/dartgo/heavy.sh on a shared machine.
set -eu
old=$1 new=$2 dir=$3 runs=${4:-5}
shift 3
[ $# -gt 0 ] && shift
procs=${*:-}
: "${DARTGO_SDK:?set DARTGO_SDK}"
t=$(mktemp)
one() {
  label=$1 bin=$2 p=$3
  if [ -n "$p" ]; then
    GOMAXPROCS=$p /usr/bin/time -l "$bin" project "$dir" >/dev/null 2>"$t"
  else
    /usr/bin/time -l "$bin" project "$dir" >/dev/null 2>"$t"
  fi
  awk -v l="$label" -v p="${p:-all}" -v load="$(uptime | sed 's/.*load averages*: //')" '
    /real/ {w=$1; u=$3; s=$5}
    /maximum resident/ {r=$1/1048576}
    END {printf "%-4s procs=%-3s wall=%.2fs cpu=%.2fs rss=%.0fMB load=%s\n", l, p, w, u+s, r, load}' "$t"
}
for p in ${procs:-""}; do
  i=0
  while [ $i -lt "$runs" ]; do
    one old "$old" "$p"
    one new "$new" "$p"
    i=$((i + 1))
  done
done
rm -f "$t"
