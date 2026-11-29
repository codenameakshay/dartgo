#!/bin/sh
# Compare diagnostics, analyze stdout/stderr, and exit codes on repeated runs.
# Usage: tool/analyze-determinism.sh <dartgo> <evidence-dir> <package>...
# The first binary establishes the reference. A later binary checks against it.
set -eu
bin=$(cd "$(dirname "$1")" && pwd -P)/$(basename "$1")
mkdir -p "$2"
out=$(cd "$2" && pwd -P)
shift 2
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
[ -x "$heavy" ] || heavy=command
status=0
for package do
  package=$(cd "$package" && pwd -P)
  label=$(basename "$package")
  ref=$out/$label.ref
  mkdir -p "$out/$label"
  for cores in 1 4 18; do
    for run in 1 2 3 4 5; do
      got=$out/$label/$(basename "$bin").$cores.$run
      mkdir -p "$got"
      hash_rc=0
      analyze_rc=0
      "$heavy" env GOMAXPROCS="$cores" "$bin" diags hash "$package" > "$got/hash" 2> "$got/hash.err" || hash_rc=$?
      (cd "$package" && "$heavy" env GOMAXPROCS="$cores" "$bin" analyze --no-pub) > "$got/analyze.out.raw" 2> "$got/analyze.err.raw" || analyze_rc=$?
      printf '%s\n' "$hash_rc" "$analyze_rc" > "$got/exit"
      for stream in out err; do
        sed -E '/^(No issues found!|[0-9]+ issues? found\.) \(ran in [0-9.]+s\)$/s/\(ran in [0-9.]+s\)/(ran in Xs)/' \
          "$got/analyze.$stream.raw" > "$got/analyze.$stream"
      done
      if [ ! -d "$ref" ] && [ "$hash_rc" -eq 0 ] && [ "$analyze_rc" -le 1 ]; then
        mkdir "$ref"
        for file in hash hash.err analyze.out analyze.err exit; do cp "$got/$file" "$ref/$file"; done
      fi
      for file in hash hash.err analyze.out analyze.err exit; do
        if ! cmp -s "$ref/$file" "$got/$file"; then
          printf '%s: %s differs\n' "$got" "$file" >&2
          status=1
        fi
      done
      if [ "$hash_rc" -ne 0 ] || [ "$analyze_rc" -gt 1 ]; then
        status=1
      fi
      printf '%s GOMAXPROCS=%s run=%s hash=%s analyze=%s\n' "$label" "$cores" "$run" "$hash_rc" "$analyze_rc"
    done
  done
done
exit "$status"
