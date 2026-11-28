#!/bin/sh
# Regression test for the semantic translator: each tool/portgen/test/cases/<feature>.dart is translated and
# compared with tool/portgen/test/expected/<feature>.go.txt. UPDATE=1 rewrites the expected files.
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo/tool/portgen"
dart pub get --offline >/dev/null
fail=0
n=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for f in test/cases/*.dart; do
  name=$(basename "$f" .dart)
  n=$((n + 1))
  dart run bin/trsem.dart "$repo" --file "$f" "$tmp/$name.go.txt" 2>"$tmp/$name.err" || { echo "FAIL $name: translator crashed"; cat "$tmp/$name.err"; fail=1; continue; }
  if [ -n "${UPDATE:-}" ]; then
    cp "$tmp/$name.go.txt" "test/expected/$name.go.txt"
  elif ! diff -u "test/expected/$name.go.txt" "$tmp/$name.go.txt" >"$tmp/$name.diff"; then
    echo "FAIL $name"
    head -40 "$tmp/$name.diff"
    fail=1
  fi
done
if [ "$fail" = 0 ]; then echo "portgen: $n cases passed"; fi
exit $fail
