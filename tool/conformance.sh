#!/bin/sh
# Compare the Go scanner with the official Dart scanner on every .dart file under each root.
# usage: tool/conformance.sh <root>...
# Exit 0 only when every file's token output is byte-identical.
set -eu
cd "$(dirname "$0")/.."
mkdir -p out
[ out/oracle -nt oracle/bin/tokens.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/tokens.dart -o ../out/oracle >/dev/null)
go build -o out/dartgo ./cmd/dartgo
rc=0
for root in "$@"; do
  out/oracle hash "$root" > out/want.txt
  out/dartgo tokens hash "$root" > out/got.txt
  files=$(wc -l < out/want.txt | tr -d ' ')
  if cmp -s out/want.txt out/got.txt; then
    echo "$root: $files files, 0 differ"
  else
    rc=1
    echo "$root: $files files, $(diff out/want.txt out/got.txt | grep -c '^[<>]') differing lines"
    diff out/want.txt out/got.txt | grep '^[<>]' | head -5 | cut -f1
  fi
done
exit $rc
