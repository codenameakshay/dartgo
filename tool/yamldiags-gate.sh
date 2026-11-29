#!/bin/sh
# Compare the analysis server's YAML diagnostics, one package at a time.
set -eu
script_dir=$(cd "$(dirname "$0")" && pwd)
cd "$script_dir/.."
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ "${1:-}" != --heavy ] && [ -x "$heavy" ]; then
  exec "$heavy" "$script_dir/yamldiags-gate.sh" --heavy "$@"
fi
[ "${1:-}" != --heavy ] || shift
export PATH="/opt/homebrew/bin:$PATH"
dart="${DART:-$HOME/fvm/default/bin/dart}"
sdk="${DARTGO_SDK:-$HOME/fvm/default/bin/cache/dart-sdk}"
if [ ! -d oracle/.dart_tool ]; then
  (cd oracle && "$dart" pub get --offline)
fi
mkdir -p out
scratch=$(mktemp -d "$PWD/out/yamldiags.XXXXXX")
trap 'rm -r "$scratch"' EXIT
go build -o "$scratch/dartgo" ./cmd/dartgo
"$dart" compile kernel oracle/bin/yamldiags.dart -o "$scratch/oracle.dill" >/dev/null

passed=0
total=0
: >"$scratch/codes"
for fixture in testdata/fixtures/yamldiags/*/; do
  case "${fixture%/}" in *"${1:-}"*) ;; *) continue;; esac
  total=$((total + 1))
  "$dart" "$scratch/oracle.dill" "$fixture" --sdk="$sdk" >"$scratch/reference"
  "$scratch/dartgo" diags final "$fixture" --sdk="$sdk" >"$scratch/got"
  for side in reference got; do
    awk -F ' • ' 'NF >= 4 && $(NF-1) ~ /(^|\/)(analysis_options|pubspec)\.yaml:[0-9]+:[0-9]+$/ { print }' \
      "$scratch/$side" >"$scratch/$side.yaml"
  done
  awk -F ' • ' '{print $NF}' "$scratch/reference.yaml" >>"$scratch/codes"
  if diff -u "$scratch/reference.yaml" "$scratch/got.yaml"; then
    passed=$((passed + 1))
  else
    printf 'FAIL %s\n' "$fixture"
  fi
done
codes=$(sort -u "$scratch/codes" | wc -l | tr -d ' ')
printf '%s/%s fixtures passed (%s oracle diagnostic codes)\n' "$passed" "$total" "$codes"
test "$total" -gt 0 && test "$passed" -eq "$total"
