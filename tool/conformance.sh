#!/bin/sh
# Compare the Go port with the official Dart code on every .dart file under each root.
# usage: tool/conformance.sh [tokens|parse] <root>...
# tokens (the default) compares scanner output, parse compares parser events.
# Exit 0 only when every file's output is byte-identical.
set -eu
cd "$(dirname "$0")/.."
mode=tokens
case "${1:-}" in
  tokens|parse) mode=$1; shift ;;
esac
mkdir -p out
if [ "$mode" = parse ]; then
  oracle=out/oracle-parse
  [ "$oracle" -nt oracle/bin/parse.dart ] && [ "$oracle" -nt oracle/lib/parser_test_listener.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/parse.dart -o "../$oracle" >/dev/null)
else
  oracle=out/oracle
  [ "$oracle" -nt oracle/bin/tokens.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/tokens.dart -o "../$oracle" >/dev/null)
fi
go build -o out/dartgo ./cmd/dartgo
rc=0
for root in "$@"; do
  "$oracle" hash "$root" > out/want.txt
  out/dartgo "$mode" hash "$root" > out/got.txt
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
