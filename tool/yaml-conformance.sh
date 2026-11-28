#!/bin/sh
# Compare internal/project's YAML reader with package:yaml on testdata/yaml.
# usage: tool/yaml-conformance.sh [--update | --extra absolute-path... | --diagnostics]
# Dumps every testdata/yaml/*.yaml with oracle/bin/yaml.dart (package:yaml's
# loadYamlNode) and checks the dumps equal the committed .want files and the Go
# reader's dumps (tool/yamldump). --update rewrites the .want files from the oracle.
# Exit 0 only when everything matches.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd oracle && dart pub get --offline >/dev/null)
case ${1:-} in
  --extra)
    shift
    (cd oracle && dart run bin/yaml.dart "$@") >"$tmp/oracle.txt"
    go run ./tool/yamldump "$@" >"$tmp/go.txt"
    diff -u "$tmp/oracle.txt" "$tmp/go.txt"
    echo "yaml conformance: $# extra files match"
    exit 0
    ;;
  --diagnostics)
    printf 'analyzer:\n  exclude: [one, two\n' >"$tmp/flow.yaml"
    printf 'linter:\n  rules:\n    avoid_print: true\n    avoid_print: false\n' >"$tmp/duplicate.yaml"
    printf 'formatter: *missing\n' >"$tmp/alias.yaml"
    printf 'formatter: {page_width: !!int no}\n' >"$tmp/tag.yaml"
    printf 'formatter: !unknown no\n' >"$tmp/unknown-tag.yaml"
    printf 'analyzer:\n\texclude: []\n' >"$tmp/indent.yaml"
    dart --packages=oracle/.dart_tool/package_config.json tool/yaml-diagnostics.dart "$tmp"/*.yaml >"$tmp/oracle.txt"
    go run ./tool/yamldump --diagnostics "$tmp"/*.yaml >"$tmp/go.txt"
    diff -u "$tmp/oracle.txt" "$tmp/go.txt"
    echo 'yaml conformance: diagnostics match'
    exit 0
    ;;
esac
(cd oracle && dart run bin/yaml.dart "$root"/testdata/yaml/*.yaml) >"$tmp/oracle.txt"
if [ "${1:-}" = --update ]; then
  awk -v dir=testdata/yaml '/^=== / { f = dir "/" substr($2, 1, length($2) - 5) ".want"; printf "" > f; next } { print >> f }' "$tmp/oracle.txt"
fi
for f in testdata/yaml/*.yaml; do
  echo "=== $(basename "$f")"
  cat "${f%.yaml}.want"
done >"$tmp/want.txt"
go run ./tool/yamldump testdata/yaml/*.yaml >"$tmp/go.txt"
rc=0
diff -u "$tmp/want.txt" "$tmp/oracle.txt" >"$tmp/d1" || { echo "committed .want files differ from package:yaml:"; cat "$tmp/d1"; rc=1; }
diff -u "$tmp/oracle.txt" "$tmp/go.txt" >"$tmp/d2" || { echo "Go reader differs from package:yaml:"; cat "$tmp/d2"; rc=1; }
n=$(ls testdata/yaml/*.yaml | wc -l | tr -d ' ')
[ "$rc" = 0 ] && echo "yaml conformance: $n files match"
exit "$rc"
