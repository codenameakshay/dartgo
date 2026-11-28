#!/bin/sh
# Compile the translator's output for a unit in a scratch module and count the errors by category.
#   tool/portgen/check.sh <unit>   reads out/portgen/<unit>/*.go.txt (or the installed package)
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
unit=$1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp "$repo/go.mod" "$tmp/go.mod"
cp -R "$repo/internal" "$tmp/internal"
mkdir -p "$tmp/internal/chk"
for f in "$repo/out/portgen/$unit"/*.go.txt; do
  cp "$f" "$tmp/internal/chk/$(basename "${f%.txt}")"
done
cd "$tmp"
gofmt -l internal/chk >/dev/null 2>"$tmp/gofmt.err" || true
go build -gcflags=-e ./internal/chk >"$tmp/build.out" 2>&1 || true
total=$(grep -c '^internal/chk/' "$tmp/build.out" || true)
echo "$unit: $total compile errors"
grep '^internal/chk/' "$tmp/build.out" | sed -E 's/^[^ ]+ //' | awk '
function cat(m) {
  if (m ~ /^undefined: /) return "undefined name: a translated dependency or hand stub is missing"
  if (m ~ /has no field or method/) return "member missing on a type that is not translated yet"
  if (m ~ /does not (implement|satisfy)/ || m ~ /^cannot use/) return "assignability: covariance, nullable value or interface mismatch"
  if (m ~ /declared and not used/) return "declared and not used"
  if (m ~ /imported and not used/) return "imported and not used"
  if (m ~ /redeclared/) return "redeclared name"
  if (m ~ /missing return/) return "missing return"
  if (m ~ /too many return values|not enough return values|too many arguments|not enough arguments/) return "call or return arity"
  if (m ~ /invalid operation|cannot convert|mismatched types/) return "invalid operation or conversion"
  if (m ~ /syntax error|expected/) return "syntax error"
  return "other"
}
{ c[cat($0)]++ }
END { for (k in c) printf "  %6d  %s\n", c[k], k }' | sort -rn
if grep -q 'syntax error' "$tmp/build.out"; then echo "  (syntax errors hide type errors; fix those first)"; fi
cp "$tmp/build.out" "$repo/out/portgen/$unit/compile-errors.txt"
