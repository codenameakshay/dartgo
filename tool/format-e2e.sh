#!/bin/sh
# End-to-end check of `dartgo format` against the real `dart format`.
# usage: tool/format-e2e.sh <package dir>...
#
# For each package dir:
#   1. copy it twice under /tmp/format-e2e (build/ and .git excluded; .dart_tool and
#      analysis_options.yaml kept) and apply the same deterministic whitespace damage
#      (tool/damage: every 7th .dart file, tokens unchanged) to both copies;
#   2. on the damaged copies run `format --output=none --set-exit-if-changed .` with
#      dart and dartgo: exit codes and stdout (time removed) must match;
#   3. run `dart format .` in one copy and `out/dartgo format .` in the other: exit
#      code, stdout (time removed), the `Formatted N files (M changed)` summary and
#      `diff -r` of the two trees must match;
#   4. run `out/dartgo format .` again on its own output: it must change 0 files.
# Stderr differences are printed as a warning only (paths differ in wording).
# Needs `dart` (or $DARTGO_DART) in PATH. Exit 0 only when every package passes.
set -u
cd "$(dirname "$0")/.."
repo=$(pwd)
dart=${DARTGO_DART:-dart}
work=${FORMAT_E2E_DIR:-/tmp/format-e2e}
[ $# -gt 0 ] || { echo "usage: tool/format-e2e.sh <package dir>..." >&2; exit 64; }
mkdir -p out "$work"
go build -o out/dartgo ./cmd/dartgo || exit 1
go build -o out/damage ./tool/damage || exit 1
fail=0
bad() { echo "FAIL [$name] $*" >&2; fail=1; }
notime() { sed -E 's/ in [0-9]+\.[0-9]+ seconds\.$/ in T seconds./'; }

for pkg in "$@"; do
  [ -d "$pkg" ] || { echo "not a directory: $pkg" >&2; fail=1; continue; }
  name=$(basename "$(cd "$pkg" && pwd)")
  src=$(cd "$pkg" && pwd)
  a=$work/$name/dart
  b=$work/$name/go
  rm -rf "$work/$name"
  mkdir -p "$a" "$b"
  for d in "$a" "$b"; do
    rsync -a --exclude build/ --exclude .git/ "$src/" "$d/" || { bad "copy"; continue 2; }
    dmg=$(out/damage "$d" 7 3) || { bad "damage"; continue 2; }
  done
  echo "[$name] $dmg"

  # 2. exit code with --output=none --set-exit-if-changed
  (cd "$a" && "$dart" format --output=none --set-exit-if-changed . >"$work/$name/n.dart.out" 2>"$work/$name/n.dart.err"; echo $? >"$work/$name/n.dart.rc")
  (cd "$b" && "$repo/out/dartgo" format --output=none --set-exit-if-changed . >"$work/$name/n.go.out" 2>"$work/$name/n.go.err"; echo $? >"$work/$name/n.go.rc")
  cmp -s "$work/$name/n.dart.rc" "$work/$name/n.go.rc" || bad "--set-exit-if-changed exit code: dart $(cat "$work/$name/n.dart.rc"), dartgo $(cat "$work/$name/n.go.rc")"
  [ "$(cat "$work/$name/n.dart.rc")" = 1 ] || bad "expected exit code 1 on damaged copy, dart gave $(cat "$work/$name/n.dart.rc") (damage did nothing?)"
  notime <"$work/$name/n.dart.out" >"$work/$name/n.dart.cmp"
  notime <"$work/$name/n.go.out" >"$work/$name/n.go.cmp"
  cmp -s "$work/$name/n.dart.cmp" "$work/$name/n.go.cmp" || { bad "--output=none output differs"; diff "$work/$name/n.dart.cmp" "$work/$name/n.go.cmp" | head -10 >&2; }

  # 3. format for real
  (cd "$a" && "$dart" format . >"$work/$name/w.dart.out" 2>"$work/$name/w.dart.err"; echo $? >"$work/$name/w.dart.rc")
  (cd "$b" && "$repo/out/dartgo" format . >"$work/$name/w.go.out" 2>"$work/$name/w.go.err"; echo $? >"$work/$name/w.go.rc")
  cmp -s "$work/$name/w.dart.rc" "$work/$name/w.go.rc" || bad "exit code: dart $(cat "$work/$name/w.dart.rc"), dartgo $(cat "$work/$name/w.go.rc")"
  notime <"$work/$name/w.dart.out" >"$work/$name/w.dart.cmp"
  notime <"$work/$name/w.go.out" >"$work/$name/w.go.cmp"
  want=$(grep -E '^Formatted (no files|[0-9]+ files?) ' "$work/$name/w.dart.cmp" | sed -E 's/ in T seconds\.$//')
  got=$(grep -E '^Formatted (no files|[0-9]+ files?) ' "$work/$name/w.go.cmp" | sed -E 's/ in T seconds\.$//')
  [ "$want" = "$got" ] && [ -n "$want" ] || bad "summary: dart '$want', dartgo '$got'"
  cmp -s "$work/$name/w.dart.cmp" "$work/$name/w.go.cmp" || { bad "stdout differs"; diff "$work/$name/w.dart.cmp" "$work/$name/w.go.cmp" | head -10 >&2; }
  if ! diff -rq "$a" "$b" >"$work/$name/tree.diff" 2>&1; then
    bad "diff -r: $(wc -l <"$work/$name/tree.diff" | tr -d ' ') differing files, first:"
    head -5 "$work/$name/tree.diff" >&2
  fi
  cmp -s "$work/$name/w.dart.err" "$work/$name/w.go.err" || { echo "warning [$name]: stderr differs ($work/$name/w.*.err)" >&2; }

  # 4. idempotence
  (cd "$b" && "$repo/out/dartgo" format . >"$work/$name/i.go.out" 2>&1; echo $? >"$work/$name/i.go.rc")
  grep -Eq '^Formatted [0-9]+ files? \(0 changed\)' "$work/$name/i.go.out" || bad "second dartgo run changed files: $(tail -1 "$work/$name/i.go.out")"
  echo "[$name] dart: $want; dartgo: $got"
done
[ $fail = 0 ] && echo "format-e2e: all packages match" || echo "format-e2e: MISMATCH (see FAIL lines above)" >&2
exit $fail
