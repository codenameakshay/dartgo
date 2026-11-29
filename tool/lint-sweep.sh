#!/bin/sh
# Compare the selected rule's diagnostics, one fixture at a time.
# Usage: tool/lint-sweep.sh <rule-list-file>
set -eu
if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then
  echo "usage: tool/lint-sweep.sh <rule-list-file>" >&2
  exit 2
fi
if [ -z "${DARTGO_IN_HEAVY:-}" ]; then
  DARTGO_IN_HEAVY=1 exec "${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}" "$0" "$@"
fi
rule_list=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
cd "$(dirname "$0")/.."
. ./tool/lint-fixtures.sh
export PATH="$HOME/fvm/default/bin:/opt/homebrew/bin:$PATH"
: "${DARTGO_SDK:=$HOME/fvm/versions/stable/bin/cache/dart-sdk}"
export DARTGO_SDK
mkdir -p out/lint-sweep/oracle
oracle=out/lint-sweep/oracle-diags
if [ ! -x "$oracle" ] || [ -n "$(find oracle/bin oracle/lib -name '*.dart' -newer "$oracle" | head -1)" ]; then
  (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/diags.dart -o "../$oracle" >/dev/null)
  find out/lint-sweep/oracle -type f -name '*.txt' -delete
fi
go build -o out/lint-sweep/dartgo ./cmd/dartgo
scratch=$(mktemp -d out/lint-sweep/run.XXXXXX)
failures=$scratch/failures.txt
: > "$failures"
echo "rule pass total"
while read -r rule || [ -n "$rule" ]; do
  case "$rule" in
    ''|'#'*) continue ;;
    *[!a-z_0-9]*) echo "invalid rule: $rule" >&2; exit 2 ;;
  esac
  pass=0
  total=0
  lint_fixtures "$rule" > "$scratch/fixtures"
  while IFS= read -r dir; do
    total=$((total + 1))
    name=${dir##*/}
    want=out/lint-sweep/oracle/$name.txt
    if [ ! -f "$want" ] || [ "$dir/fixture.json" -nt "$want" ]; then
      if ! "$oracle" dump "$dir" --sdk="$DARTGO_SDK" --only="$rule" > "$scratch/oracle.txt" 2>"$scratch/$name.oracle.err"; then
        echo "$name oracle failed: $scratch/$name.oracle.err" >> "$failures"
        continue
      fi
      mv "$scratch/oracle.txt" "$want"
      rm -f "$scratch/$name.oracle.err"
    fi
    if ! out/lint-sweep/dartgo diags dump "$dir" --only="$rule" > "$scratch/got.txt" 2>"$scratch/$name.err"; then
      echo "$name dartgo failed: $scratch/$name.err" >> "$failures"
      continue
    fi
    rm -f "$scratch/$name.err"
    if cmp -s "$want" "$scratch/got.txt"; then
      pass=$((pass + 1))
    else
      diff -u "$want" "$scratch/got.txt" > "$scratch/$name.diff" || [ "$?" -eq 1 ]
      echo "$name diagnostic mismatch: $scratch/$name.diff" >> "$failures"
    fi
  done < "$scratch/fixtures"
  echo "$rule $pass $total"
done < "$rule_list"
echo "failure log: $failures"
test ! -s "$failures"
