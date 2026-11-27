#!/bin/sh
# Compare the Go port with the official Dart code on every .dart file under each root.
# usage: tool/conformance.sh [tokens|parse|ast] <root>...
# tokens (the default) compares scanner output, parse compares parser events,
# ast compares the syntax tree, its comments and the diagnostics.
# An argument that is not a directory is split on whitespace into roots, so an
# unquoted $ROOTS works in shells that do not split it themselves.
# Exit 0 only when every file's output is byte-identical.
set -eu
cd "$(dirname "$0")/.."
mode=tokens
case "${1:-}" in
  tokens|parse|ast) mode=$1; shift ;;
esac
mkdir -p out
if [ "$mode" = ast ]; then
  oracle=out/oracle-ast
  [ "$oracle" -nt oracle/bin/ast.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/ast.dart -o "../$oracle" >/dev/null)
elif [ "$mode" = parse ]; then
  oracle=out/oracle-parse
  [ "$oracle" -nt oracle/bin/parse.dart ] && [ "$oracle" -nt oracle/lib/parser_test_listener.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/parse.dart -o "../$oracle" >/dev/null)
else
  oracle=out/oracle
  [ "$oracle" -nt oracle/bin/tokens.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/tokens.dart -o "../$oracle" >/dev/null)
fi
go build -o out/dartgo ./cmd/dartgo
rc=0
check() {
  root=$1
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
}
for arg in "$@"; do
  if [ -d "$arg" ]; then
    check "$arg"
  else
    set -f
    for root in $arg; do check "$root"; done
    set +f
  fi
done
exit $rc
