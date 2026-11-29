#!/bin/sh
# The U5d resolved gate: `dartgo resolved dump` against oracle/bin/resolved.dart (the
# analyzer's ResolvedAstPrinter) on every fixture under testdata/fixtures/resolution/.
# usage: tool/resolved-gate.sh [full|syntax] [name-filter]
#   full    (default) the dumps must be byte-identical, as `tool/conformance.sh resolved` requires
#   syntax  both dumps without their resolution lines (tool/resolved-strip.awk): checks the
#           printer and the parse on what needs no resolver
# A name-filter (grep pattern) narrows the list. out/dartgo is built once at the start.
# DARTGO_TAGS passes build tags to that build (resolvewip while the resolver is behind it).
# The oracle's dumps are cached in out/resolved-oracle/ until out/oracle-resolved is rebuilt.
# The log out/resolved-gate-<mode>.log has one `name pass` or `name fail <category>` line per
# fixture; failures are grouped by the property of the first differing oracle line, or as
# node:<Kind> when that line is a node (one the resolver rewrites, or a parse difference).
# A dartgo run that fails is error:<start of its message>.
set -eu
# Checks one fixture at a time. If DARTGO_HEAVY (default ~/.cache/dartgo/heavy.sh) names an
# executable lock script, the whole run holds it, so a shared machine runs one heavy job at once.
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ -z "${DARTGO_IN_HEAVY:-}" ] && [ -x "$heavy" ]; then
  DARTGO_IN_HEAVY=1 exec "$heavy" "$0" "$@"
fi
cd "$(dirname "$0")/.."
mode=${1:-full}
filter=${2:-}
case "$mode" in full|syntax) ;; *) echo "usage: tool/resolved-gate.sh [full|syntax] [name-filter]" >&2; exit 64 ;; esac
export PATH="/opt/homebrew/bin:$PATH"
: "${DARTGO_SDK:=$HOME/fvm/versions/stable/bin/cache/dart-sdk}"
export DARTGO_SDK
fixtures=testdata/fixtures/resolution
mkdir -p out
oracle=out/oracle-resolved
newest=$(find oracle/bin/resolved.dart oracle/lib/analysis_common.dart oracle/lib/resolved_dump.dart oracle/lib/vendor -name '*.dart' -newer "$oracle" 2>/dev/null | head -1)
[ -f "$oracle" ] && [ -z "$newest" ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/resolved.dart -o "../$oracle" >/dev/null)
cache=out/resolved-oracle
[ -d "$cache" ] && [ "$cache" -nt "$oracle" ] || { rm -rf "$cache"; mkdir -p "$cache"; }
# One build for the whole run, so edits made meanwhile do not split it.
go build -tags "${DARTGO_TAGS:-}" -o out/dartgo ./cmd/dartgo
log=out/resolved-gate-$mode.log
: > "$log"
want=out/resolved-want.txt
got=out/resolved-got.txt
for d in "$fixtures"/*/; do
  name=$(basename "$d")
  if [ -n "$filter" ] && ! echo "$name" | grep -q -e "$filter"; then continue; fi
  [ -f "$cache/$name.txt" ] || "$oracle" dump "$d" --sdk="$DARTGO_SDK" > "$cache/$name.txt" 2>&1 || true
  failed=
  out/dartgo resolved dump "$d" > "$got" 2>&1 || failed=1
  if [ "$mode" = syntax ]; then
    awk -f tool/resolved-strip.awk "$cache/$name.txt" > "$want"
    awk -f tool/resolved-strip.awk "$got" > "$got.tmp" && mv "$got.tmp" "$got"
  else
    cp "$cache/$name.txt" "$want"
  fi
  if [ -n "$failed" ]; then
    err=$(grep -m1 '^dartgo resolved: ' "$got" | sed 's/^dartgo resolved: [^ ]*: //')
    category=error:$(echo "$err" | sed 's/^resolve: //; s/^\([^:]*:[^:]*\).*/\1/; s/ /_/g' | cut -c1-60)
    echo "$name fail $category $(echo "$err" | cut -c1-160)" >> "$log"
  elif cmp -s "$want" "$got"; then
    echo "$name pass" >> "$log"
  else
    first=$(diff "$want" "$got" | grep -m1 '^[<>]' | cut -c3- | sed 's/^ *//')
    if echo "$first" | grep -qE '^([a-zA-Z]+: )?[A-Z][A-Za-z]*$' && ! echo "$first" | grep -qE 'Impl$'; then
      category=node:$(echo "$first" | sed 's/^[a-zA-Z]*: //')
    else
      category=$(echo "$first" | sed 's/:.*//; s/ .*//')
    fi
    echo "$name fail ${category:-<empty>} $(echo "$first" | cut -c1-120)" >> "$log"
  fi
done
total=$(wc -l < "$log" | tr -d ' ')
pass=$(grep -c ' pass$' "$log" || true)
fail=$((total - pass))
echo "resolved gate ($mode): $total fixtures, $pass pass, $fail fail"
if [ "$fail" -ne 0 ]; then
  grep ' fail ' "$log" | awk '{ print $3 }' | sort | uniq -c | sort -rn | head -15
  exit 1
fi
exit 0
