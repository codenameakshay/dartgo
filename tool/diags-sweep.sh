#!/bin/sh
# Compare `dartgo diags dump` with oracle/bin/diags.dart fixture by fixture over
# testdata/fixtures/diagnostics and print pass counts and failure categories.
# usage: tool/diags-sweep.sh [name-filter] [max-fixtures]
# DIAGS_STRIDE=n checks every nth fixture only (a sample of the corpus).
# Fixtures whose oracle dump has a lint are counted apart (no-lint pass rate is
# the gate). Use tool/lint-sweep.sh for the ported-rule gate. Dumps are cached in
# out/diags-oracle/ until out/oracle-diags is rebuilt. out/diags-sweep.log has one
# `name pass`, `name lint` or `name fail <missing|extra>:<unique name>...` line per
# fixture; the summary counts each unique name once per fixture it differs in.
set -eu
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ -z "${DARTGO_IN_HEAVY:-}" ] && [ -x "$heavy" ]; then
  DARTGO_IN_HEAVY=1 exec "$heavy" "$0" "$@"
fi
cd "$(dirname "$0")/.."
filter=${1:-}
max=${2:-0}
export PATH="/opt/homebrew/bin:$PATH"
: "${DARTGO_SDK:=$HOME/fvm/versions/stable/bin/cache/dart-sdk}"
export DARTGO_SDK
mkdir -p out/diags-oracle
oracle=out/oracle-diags
newest=$(find oracle/bin/diags.dart oracle/lib/analysis_common.dart oracle/lib/diags_dump.dart oracle/lib/vendor -name '*.dart' -newer "$oracle" 2>/dev/null | head -1)
if [ ! -f "$oracle" ] || [ -n "$newest" ]; then
  (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/diags.dart -o "../$oracle" >/dev/null)
  rm -f out/diags-oracle/*.txt
fi
sdk_key=$(printf '%s\n%s\n' "$(cd "$DARTGO_SDK" 2>/dev/null && pwd -P || printf '%s' "$DARTGO_SDK")" "$(cat "$DARTGO_SDK/version" 2>/dev/null || true)")
if [ "$(cat out/diags-oracle/.sdk-key 2>/dev/null || true)" != "$sdk_key" ]; then
  rm -f out/diags-oracle/*.txt
  printf '%s\n' "$sdk_key" > out/diags-oracle/.sdk-key
fi
[ -n "${DARTGO_PREBUILT:-}" ] && [ -x out/dartgo-diags ] || "${GO:-go}" build -o out/dartgo-diags ./cmd/dartgo
lints=out/diags-lint-names.txt
awk -F'\t' '$1 == "lint" { print $3 }' testdata/fixtures/diagnostic_codes.txt | sort -u > "$lints"
log=out/diags-sweep.log
: > "$log"
n=0
for dir in testdata/fixtures/diagnostics/*/; do
  name=$(basename "$dir")
  if [ -n "$filter" ] && ! echo "$name" | grep -q -- "$filter"; then continue; fi
  i=$((${i:-0} + 1))
  [ $(( (i - 1) % ${DIAGS_STRIDE:-1} )) -eq 0 ] || continue
  n=$((n + 1))
  if [ "$max" -gt 0 ] && [ "$n" -gt "$max" ]; then break; fi
  want=out/diags-oracle/$name.txt
  if [ ! -f "$want" ] || [ "$oracle" -nt "$want" ] ||
     [ -n "$(find "$dir" testdata/fixtures/_packages -newer "$want" -print -quit 2>/dev/null)" ]; then
    tmp=$(mktemp "$want.XXXXXX")
    if ! "$oracle" dump "${dir%/}" --sdk="$DARTGO_SDK" > "$tmp"; then
      rm -f "$tmp"
      echo "$name: oracle dump failed; cache not updated" >&2
      exit 1
    fi
    mv "$tmp" "$want"
  fi
  if cut -f4 "$want" | grep -qxFf "$lints"; then
    echo "$name lint" >> "$log"
    continue
  fi
  if ! out/dartgo-diags diags dump "${dir%/}" > out/diags-got.txt 2> out/diags-got.err; then
    echo "$name fail error:$(head -1 out/diags-got.err | cut -c1-60 | tr ' \t' '__')" >> "$log"
    continue
  fi
  if cmp -s "$want" out/diags-got.txt; then
    echo "$name pass" >> "$log"
    continue
  fi
  cats=$( (diff "$want" out/diags-got.txt || true) | awk -F'\t' '
    /^< \/\/ file:/ || /^> \/\/ file:/ { print "files"; next }
    /^< / && NF >= 4 { print "missing:" $4 }
    /^> / && NF >= 4 { print "extra:" $4 }' | sort -u | tr '\n' ' ')
  echo "$name fail ${cats:-other}" >> "$log"
done
total=$(wc -l < "$log" | tr -d ' ')
pass=$(grep -c ' pass$' "$log" || true)
lint=$(grep -c ' lint$' "$log" || true)
echo "diags sweep: $total fixtures, $lint with lints; no-lint: $pass / $((total - lint)) pass"
echo "failure categories (fixtures per unique name):"
grep ' fail ' "$log" | cut -d' ' -f3- | tr ' ' '\n' | grep -v '^$' | sort | uniq -c | sort -rn | head -40
