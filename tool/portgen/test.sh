#!/bin/sh
# Regression test for the semantic translator: each tool/portgen/test/cases/<feature>.dart is translated and
# compared with tool/portgen/test/expected/<feature>.go.txt. Pass case names to
# limit the translation checks. UPDATE=1 rewrites the expected files.
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo/tool/portgen"
dart pub get --offline >/dev/null
fail=0
n=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
rt="$tmp/rt"
mkdir -p "$rt"
if [ "$#" -eq 0 ]; then set -- test/cases/*.dart; fi
for f do
  case "$f" in test/cases/*.dart) ;; *) f="test/cases/$f.dart" ;; esac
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
  if [ -f "test/runtime/${name}_test.go.txt" ]; then
    sed 's/^package fixture$/package rt/' "$tmp/$name.go.txt" >"$rt/$name.go"
    cp "test/runtime/${name}_test.go.txt" "$rt/${name}_test.go"
  fi
done
# The runtime's ordered tables are Go code: build portrt.go.txt with the runtime tests in a scratch module.
{
  echo "package rt"
  echo "import ("
  for std in cmp fmt math reflect sort strconv strings sync hash/maphash sync/atomic regexp unicode/utf8; do
    if grep -q "\b${std##*/}\." test/runtime/ordered_test.go.txt "runtime/portrt.go.txt"; then echo "	\"$std\""; fi
  done
  echo ")"
  grep -v '^package ' runtime/portrt.go.txt
} >"$rt/portrt.go"
cp test/runtime/ordered_test.go.txt "$rt/ordered_test.go"
cp test/runtime/convelide_fixture.go.txt "$rt/convelide_fixture.go"
cp test/runtime/convelide_test.go.txt "$rt/convelide_test.go"
cp test/runtime/rtstr_test.go.txt "$rt/rtstr_test.go"
cp test/runtime/try_parse_int_test.go.txt "$rt/try_parse_int_test.go"
(cd "$repo" && go run ./tool/portgen/convelide "$rt")
printf 'module rt\n\ngo 1.24\n' >"$rt/go.mod"
if ! (cd "$rt" && go test -race ./... >"$tmp/rt.out" 2>&1); then echo "FAIL runtime tests"; head -40 "$tmp/rt.out"; fail=1; fi
hashmap_body() {
  awk '/^type rtHashEntry\[/{body=1} body{print} /^func .*rtHashMap.* Clear\(/ {end=1} end && /^}/ {exit}' "$1"
}
hashmap_body runtime/portrt.go.txt >"$tmp/hashmap.want"
for file in model/portrt link/portrt resolve/portrt_gen flow/portrt_gen typeinfer/portrt_gen oracleprint/portrt_gen; do
  hashmap_body "$repo/internal/$file.go" >"$tmp/hashmap.got"
  if ! diff -u "$tmp/hashmap.want" "$tmp/hashmap.got"; then
    echo "FAIL $file: rtHashMap differs from the runtime template"
    fail=1
  fi
done
if [ "$fail" = 0 ]; then echo "portgen: $n cases and the runtime tests passed"; fi
exit $fail
