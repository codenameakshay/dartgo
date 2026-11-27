#!/bin/sh
# Alternate the Dart oracle and out/dartgo on one root, N runs each; print wall and CPU seconds and the load average.
# usage: tool/bench.sh [tokens|parse] <root> [runs]
set -eu
cd "$(dirname "$0")/.."
mode=tokens
case "${1:-}" in
  tokens|parse) mode=$1; shift ;;
esac
if [ "$mode" = parse ]; then oracle=out/oracle-parse; else oracle=out/oracle; fi
root=$1
runs=${2:-5}
i=1
while [ "$i" -le "$runs" ]; do
  for who in oracle dartgo; do
    if [ "$who" = oracle ]; then set -- "$oracle" hash "$root"; else set -- out/dartgo "$mode" hash "$root"; fi
    /usr/bin/time -p "$@" 2>out/time.txt >/dev/null
    echo "$who run=$i wall=$(awk '/^real/{print $2}' out/time.txt) cpu=$(awk '/^user|^sys/{s+=$2} END{print s}' out/time.txt) load=$(uptime | sed 's/.*load averages*: //')"
  done
  i=$((i + 1))
done
