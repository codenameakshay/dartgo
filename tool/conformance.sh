#!/bin/sh
# Compare the Go port with the official Dart code on every .dart file under each root.
# usage: tool/conformance.sh [tokens|parse|ast|astprops|format|format120|project|elements|resolved|consts|diags] <root>...
# format and format120 compare dart_style output at page width 80 and 120 with
# `dartgo fmtref`.
# tokens (the default) compares scanner output, parse compares parser events,
# ast compares the syntax tree, its comments and the diagnostics, astprops also the
# bool and literal properties of every node.
# project compares the whole text `dartgo project` prints for a package directory with
# oracle/bin/project.dart's: context roots, analysis options, files, directives and
# library cycles. A root with no pubspec.yaml and no .dart_tool that has a FIXTURES
# file lists package directories (one per line, relative to it) to compare instead.
# A fixture may have a .dartgo-defines file with name=value lines for conditional imports.
# An argument that is not a directory is split on whitespace into roots, so an
# unquoted $ROOTS works in shells that do not split it themselves.
# elements, resolved, consts and diags compare `dartgo <mode> hash <root>` with the matching
# oracle/bin/<mode>.dart (analyzer test printers, see tool/oracle-vendor.sh): one line per
# analyzed file with its dump's line count and sha256. <root> is a package or fixture
# directory; the SDK comes from DARTGO_SDK as for project. Until the Go command exists the
# gate prints "dartgo <mode>: not implemented" and fails.
# Exit 0 only when every file's output is byte-identical.
set -eu
cd "$(dirname "$0")/.."
mode=tokens
case "${1:-}" in
  tokens|parse|ast|astprops|format|format120|project|elements|resolved|consts|diags) mode=$1; shift ;;
esac
mkdir -p out
width=
if [ "$mode" = format ] || [ "$mode" = format120 ]; then
  width=80
  [ "$mode" = format120 ] && width=120
  oracle=out/oracle-format
  [ "$oracle" -nt oracle/bin/format.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/format.dart -o "../$oracle" >/dev/null)
elif [ "$mode" = ast ] || [ "$mode" = astprops ]; then
  oracle=out/oracle-$mode
  [ "$oracle" -nt oracle/bin/$mode.dart ] && [ "$oracle" -nt oracle/lib/ast_dump.dart ] && [ "$oracle" -nt oracle/lib/props_g.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe "bin/$mode.dart" -o "../$oracle" >/dev/null)
elif [ "$mode" = elements ] || [ "$mode" = resolved ] || [ "$mode" = consts ] || [ "$mode" = diags ]; then
  oracle=out/oracle-$mode
  newest=$(find oracle/bin/$mode.dart oracle/lib/analysis_common.dart oracle/lib/${mode}_dump.dart oracle/lib/vendor -name '*.dart' -newer "$oracle" 2>/dev/null | head -1)
  [ -f "$oracle" ] && [ -z "$newest" ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe "bin/$mode.dart" -o "../$oracle" >/dev/null)
  if [ -z "${DARTGO_SDK:-}" ]; then
    dart_bin=$(command -v dart)
    dart_dir=$(cd "$(dirname "$(readlink "$dart_bin" || echo "$dart_bin")")" && pwd -P)
    if [ -f "$dart_dir/cache/dart-sdk/version" ]; then DARTGO_SDK=$dart_dir/cache/dart-sdk; else DARTGO_SDK=$(dirname "$dart_dir"); fi
    export DARTGO_SDK
  fi
elif [ "$mode" = project ]; then
  oracle=out/oracle-project
  [ "$oracle" -nt oracle/bin/project.dart ] && [ "$oracle" -nt oracle/lib/project_dump.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/project.dart -o "../$oracle" >/dev/null)
  if [ -z "${DARTGO_SDK:-}" ]; then
    dart_bin=$(command -v dart)
    dart_dir=$(cd "$(dirname "$(readlink "$dart_bin" || echo "$dart_bin")")" && pwd -P)
    if [ -f "$dart_dir/cache/dart-sdk/version" ]; then DARTGO_SDK=$dart_dir/cache/dart-sdk; else DARTGO_SDK=$(dirname "$dart_dir"); fi
    export DARTGO_SDK
  fi
elif [ "$mode" = parse ]; then
  oracle=out/oracle-parse
  [ "$oracle" -nt oracle/bin/parse.dart ] && [ "$oracle" -nt oracle/lib/parser_test_listener.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/parse.dart -o "../$oracle" >/dev/null)
else
  oracle=out/oracle
  [ "$oracle" -nt oracle/bin/tokens.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/tokens.dart -o "../$oracle" >/dev/null)
fi
# DARTGO_PREBUILT=1 keeps the out/dartgo the caller built (tool/elements-gate.sh builds it once with -tags wip).
[ -n "${DARTGO_PREBUILT:-}" ] && [ -x out/dartgo ] || go build -o out/dartgo ./cmd/dartgo
rc=0
wait_for_memory() {
  tries=0
  while :; do
    swap=$(sysctl -n vm.swapusage 2>/dev/null | awk '{ gsub("M", "", $3); gsub("M", "", $6); if ($3 > 0) printf "%d", $6 * 100 / $3; else print 0 }')
    free=$(memory_pressure 2>/dev/null | tail -1 | sed 's/[^0-9]*\([0-9]*\)%.*/\1/')
    if [ "${swap:-0}" -le 90 ] && [ "${free:-100}" -ge 40 ]; then return 0; fi
    tries=$((tries + 1))
    if [ "$tries" -gt 40 ]; then echo "memory stayed tight (swap ${swap}% used, ${free}% free): not running" >&2; return 1; fi
    sleep 30
  done
}
check_project() {
  pdir=$1
  defines=
  if [ -f "$pdir/.dartgo-defines" ]; then
    while IFS= read -r line; do [ -n "$line" ] && defines="$defines --define=$line"; done < "$pdir/.dartgo-defines"
  fi
  wait_for_memory || { rc=1; return; }
  # shellcheck disable=SC2086
  "$oracle" dump "$pdir" $defines > out/want.txt
  # shellcheck disable=SC2086
  out/dartgo project "$pdir" $defines > out/got.txt
  lines=$(wc -l < out/want.txt | tr -d ' ')
  if cmp -s out/want.txt out/got.txt; then
    echo "$pdir: $lines lines, 0 differ"
  else
    rc=1
    echo "$pdir: $lines lines, $(diff out/want.txt out/got.txt | grep -c '^[<>]') differing lines"
    diff out/want.txt out/got.txt | grep '^[<>]' | head -5 | cut -c1-200
  fi
}
check_project_root() {
  proot=$1
  if [ ! -f "$proot/pubspec.yaml" ] && [ ! -d "$proot/.dart_tool" ] && [ -f "$proot/FIXTURES" ]; then
    fixtures=$(cat "$proot/FIXTURES")
    for fixture in $fixtures; do check_project "$proot/$fixture"; done
  else
    check_project "$proot"
  fi
}
check_analysis() {
  root=$1
  wait_for_memory || { rc=1; return; }
  if ! out/dartgo "$mode" hash "$root" > out/got.txt 2> out/got.err; then
    rc=1
    if [ ! -s out/got.err ] || grep -q 'usage:\|unknown\|not implemented' out/got.err; then
      echo "dartgo $mode: not implemented"
    else
      echo "dartgo $mode: failed: $(head -1 out/got.err | cut -c1-200)"
    fi
    return
  fi
  "$oracle" hash "$root" --sdk="$DARTGO_SDK" > out/want.txt
  files=$(wc -l < out/want.txt | tr -d ' ')
  if cmp -s out/want.txt out/got.txt; then
    echo "$root: $files files, 0 differ"
  else
    rc=1
    echo "$root: $files files, $(diff out/want.txt out/got.txt | grep -c '^[<>]') differing lines"
    diff out/want.txt out/got.txt | grep '^[<>]' | head -5 | cut -f1
  fi
}
check() {
  root=$1
  if [ -n "$width" ]; then
    "$oracle" hash "$root" "$width" > out/want.txt
    out/dartgo fmtref hash "$root" "$width" > out/got.txt
  else
    "$oracle" hash "$root" > out/want.txt
    out/dartgo "$mode" hash "$root" > out/got.txt
  fi
  files=$(wc -l < out/want.txt | tr -d ' ')
  if cmp -s out/want.txt out/got.txt; then
    echo "$root: $files files, 0 differ"
  else
    rc=1
    echo "$root: $files files, $(diff out/want.txt out/got.txt | grep -c '^[<>]') differing lines"
    diff out/want.txt out/got.txt | grep '^[<>]' | head -5 | cut -f1
  fi
}
if [ "$mode" = project ]; then check() { check_project_root "$1"; }; fi
case "$mode" in elements|resolved|consts|diags) check() { check_analysis "$1"; } ;; esac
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
