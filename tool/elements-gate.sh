#!/bin/sh
# The U4a element gate: `dartgo elements hash` (built with) against
# oracle/bin/elements.dart on the summary-elements fixtures, via tool/conformance.sh.
# out/dartgo is built once with at the start.
# usage: tool/elements-gate.sh [selected|excluded] [name-filter]
#   selected  (default) the fixtures TestElementsSelection selects, minus the names in
#             tool/elements-excluded.txt (`name  # reason` lines); exits 1 on any failure
#   excluded  every other fixture; only reports how many pass
# A name-filter (grep pattern) narrows the list. The full log is out/elements-gate-<mode>.log.
set -eu
# Checks one fixture at a time. If DARTGO_HEAVY (default ~/.cache/dartgo/heavy.sh) names an
# executable lock script, the whole run holds it, so a shared machine runs one heavy job at once.
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ -z "${DARTGO_IN_HEAVY:-}" ] && [ -x "$heavy" ]; then
  DARTGO_IN_HEAVY=1 exec "$heavy" "$0" "$@"
fi
cd "$(dirname "$0")/.."
repo=$PWD
mode=${1:-selected}
filter=${2:-}
export PATH="/opt/homebrew/bin:$PATH"
: "${DARTGO_SDK:=$HOME/fvm/versions/stable/bin/cache/dart-sdk}"
export DARTGO_SDK
fixtures=testdata/fixtures/summary-elements
mkdir -p out
DARTGO_SELECT_OUT=$repo/out/elements-selected.txt go test ./internal/cli -run TestElementsSelection -count=1 -v | grep "selected [0-9]* of" | sed "s/.*selected/selection rule: selected/; s/$/ (U4a baseline 950)/"
sed 's/#.*//; s/[[:space:]]*$//' tool/elements-excluded.txt | grep -v '^$' > out/elements-dropped.txt || true
list=out/elements-gate-$mode.txt
case "$mode" in
  selected) grep -vxF -f out/elements-dropped.txt out/elements-selected.txt > "$list" || true ;;
  excluded) for d in "$fixtures"/*/; do basename "$d"; done | grep -vxF -f out/elements-selected.txt > "$list" || true
            cat out/elements-dropped.txt >> "$list" ;;
  *) echo "usage: tool/elements-gate.sh [selected|excluded] [name-filter]" >&2; exit 64 ;;
esac
if [ -n "$filter" ]; then grep -e "$filter" "$list" > "$list.tmp" || true; mv "$list.tmp" "$list"; fi
total=$(wc -l < "$list" | tr -d ' ')
# One build for the whole run, so link edits made meanwhile do not split it.
go build -o out/dartgo ./cmd/dartgo
log=out/elements-gate-$mode.log
: > "$log"
run_batch() {
  [ -n "$1" ] || return 0
  # shellcheck disable=SC2086
  DARTGO_PREBUILT=1 tool/conformance.sh elements $1 >> "$log" 2>&1 || true
}
batch=
n=0
while IFS= read -r name; do
  batch="$batch $fixtures/$name"
  n=$((n + 1))
  if [ $((n % 50)) -eq 0 ]; then run_batch "$batch"; batch=; fi
done < "$list"
run_batch "$batch"
pass=$(grep -c ': [0-9]* files, 0 differ$' "$log" || true)
fail=$((total - pass))
echo "elements gate ($mode): $total fixtures, $pass pass, $fail fail"
if [ "$mode" = selected ] && [ "$fail" -ne 0 ]; then
  grep -v ': [0-9]* files, 0 differ$' "$log" | grep -v '^[<>]' | sort | uniq -c | sort -rn | head -10
  exit 1
fi
exit 0
