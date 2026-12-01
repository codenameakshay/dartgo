#!/bin/sh
# Compare the selected rule's diagnostics, one fixture at a time.
# Usage: tool/lint-sweep.sh <rule-list-file>   (tool/lint-rules.txt lists every ported rule)
set -eu
if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then
  echo "usage: tool/lint-sweep.sh <rule-list-file>" >&2
  exit 2
fi
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ -z "${DARTGO_IN_HEAVY:-}" ] && [ -x "$heavy" ]; then
  DARTGO_IN_HEAVY=1 exec "$heavy" "$0" "$@"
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
  if [ ! -f oracle/.dart_tool/package_config.json ]; then
    (cd oracle && dart pub get --offline >/dev/null)
  fi
  (cd oracle && dart compile exe bin/diags.dart -o "../$oracle" >/dev/null)
  find out/lint-sweep/oracle -type f -name '*.txt' -delete
fi
go build -o out/lint-sweep/dartgo ./cmd/dartgo
scratch=$(mktemp -d out/lint-sweep/run.XXXXXX)
failures=$scratch/failures.txt
: > "$failures"
# The SDK test filename and its configured rule can differ. Keep fixtures
# under both names when the filename also names a rule (disabled-rule tests).
index=$scratch/fixtures.tsv
find testdata/fixtures/linter-rules -name fixture.json -exec grep -H '"scope": "rule:' {} + |
  awk -F ': *"scope": "rule:' 'NF == 2 {
    sub(/\/fixture.json$/, "", $1)
    sub(/".*$/, "", $2)
    n = split($1, path, "/")
    split(path[n], name, "__")
    print $2 "\t" $1
    if (name[1] != $2) print name[1] "\t" $1
  }' | LC_ALL=C sort -u > "$index"
fixture_dirs() {
  awk -F '\t' -v rule="$1" '$1 == rule { print $2 }' "$index"
}
while read -r rule || [ -n "$rule" ]; do
  case "$rule" in
    ''|'#'*) continue ;;
    *[!a-z_0-9]*) echo "invalid rule: $rule" >&2; exit 2 ;;
  esac
  for dir in $(fixture_dirs "$rule"); do
    want=out/lint-sweep/oracle/${dir##*/}.$rule.txt
    if lint_oracle_stale "$dir" "$want"; then
      printf '%s\t%s\t%s\n' "$dir" "$rule" "$want"
    fi
  done
done < "$rule_list" > "$scratch/oracle-jobs.tsv"
"$oracle" cache-lint-fixtures < "$scratch/oracle-jobs.tsv" 2>"$scratch/oracle-batch.err"
echo "rule pass total"
while read -r rule || [ -n "$rule" ]; do
  case "$rule" in
    ''|'#'*) continue ;;
    *[!a-z_0-9]*) echo "invalid rule: $rule" >&2; exit 2 ;;
  esac
  pass=0
  total=0
  for dir in $(fixture_dirs "$rule"); do
    total=$((total + 1))
    name=${dir##*/}
    key=$name.$rule
    want=out/lint-sweep/oracle/$key.txt
    if lint_oracle_stale "$dir" "$want"; then
      if ! "$oracle" dump "$dir" --sdk="$DARTGO_SDK" --only="$rule" > "$scratch/oracle.txt" 2>"$scratch/$key.oracle.err"; then
        echo "$name oracle failed: $scratch/$key.oracle.err" >> "$failures"
        continue
      fi
      mv "$scratch/oracle.txt" "$want"
      rm -f "$scratch/$key.oracle.err"
    fi
    if ! out/lint-sweep/dartgo diags dump "$dir" --only="$rule" > "$scratch/got.txt" 2>"$scratch/$key.err"; then
      echo "$name dartgo failed: $scratch/$key.err" >> "$failures"
      continue
    fi
    rm -f "$scratch/$key.err"
    if cmp -s "$want" "$scratch/got.txt"; then
      pass=$((pass + 1))
    else
      diff -u "$want" "$scratch/got.txt" > "$scratch/$key.diff" || [ "$?" -eq 1 ]
      echo "$name diagnostic mismatch: $scratch/$key.diff" >> "$failures"
    fi
  done
  echo "$rule $pass $total"
done < "$rule_list"
echo "failure log: $failures"
test ! -s "$failures"
