#!/usr/bin/env bash
# Check that dartgo is a drop-in for flutter analyze, dart format and flutter test on a
# package: same stdout, stderr and exit code (timings aside), and no hand-off to the stock
# tool. With no argument it creates a Flutter app and also checks it with an issue and an
# unformatted file in it.
# usage: tool/ci-dropin.sh [package dir]      needs dartgo and flutter on PATH
set -uo pipefail
work=$(mktemp -d)
if [ $# -gt 0 ]; then
  pkg=$(cd "$1" && pwd) || exit 1
else
  pkg=$work/dropin_app
  flutter create --no-pub -t app "$pkg" >"$work/create.log" 2>&1 ||
    { cat "$work/create.log" >&2; exit 1; }
fi
cd "$pkg" || exit 1
flutter pub get >"$work/pub-get.log" 2>&1 ||
  { cat "$work/pub-get.log" >&2; exit 1; }
fail=0

norm() { sed -E 's/\(ran in [0-9.]+s\)/(ran in Xs)/; s/ in [0-9.]+ seconds/ in X seconds/; s/[0-9]{2}:[0-9]{2} \+/XX:XX +/g' "$1"; }

# same <name> <stock command...> -- <dartgo command...>
same() {
  local name=$1; shift
  local stock=() dg=()
  while [ "$1" != -- ]; do stock+=("$1"); shift; done
  shift; dg=("$@")
  "${stock[@]}" >"$work/$name.stock.out" 2>"$work/$name.stock.err"; local sc=$?
  "${dg[@]}" >"$work/$name.dg.out" 2>"$work/$name.dg.err"; local dc=$?
  if grep -q 'dartgo.*handing' "$work/$name.dg.err"; then
    echo "FAIL $name: dartgo handed off: $(grep -m1 handing "$work/$name.dg.err")"; fail=1; return
  fi
  local ok=1
  [ "$sc" = "$dc" ] || { echo "FAIL $name: exit $dc, stock $sc"; ok=0; }
  for s in out err; do
    diff <(norm "$work/$name.stock.$s") <(norm "$work/$name.dg.$s") >"$work/$name.$s.diff" ||
      { echo "FAIL $name: std$s differs"; cat "$work/$name.$s.diff"; ok=0; }
  done
  [ $ok = 1 ] && echo "ok   $name (exit $dc)" || fail=1
}

check() {
  same "$1-analyze" flutter analyze --no-pub -- dartgo analyze --no-pub
  same "$1-format" dart format --output=none --set-exit-if-changed . -- dartgo format --output=none --set-exit-if-changed .
  # Unchanged repeats are answered from dartgo's caches: first the whole-run cache, then the
  # record of the run.
  for i in 2 3; do
    same "$1-analyze-repeat$i" flutter analyze --no-pub -- dartgo analyze --no-pub
    same "$1-format-repeat$i" dart format --output=none --set-exit-if-changed . -- dartgo format --output=none --set-exit-if-changed .
  done
  if [ -d test ]; then
    # The reporters print timings and ordering that differ run to run; compare results.
    flutter test --no-pub -j 2 -r expanded --file-reporter "json:$work/stock.json" >/dev/null 2>&1; local sc=$?
    dartgo test --no-pub -j 2 -r expanded --file-reporter "json:$work/dg.json" >"$work/test.out" 2>"$work/test.err"; local dc=$?
    if grep -q 'dartgo.*handing' "$work/test.err"; then
      echo "FAIL $1-test: dartgo handed off: $(grep -m1 handing "$work/test.err")"; fail=1
    elif ! dartgo test-normalize "$work/stock.json" >"$work/stock.results" ||
         ! dartgo test-normalize "$work/dg.json" >"$work/dg.results"; then
      echo "FAIL $1-test: could not normalize test results"; fail=1
    elif [ "$sc" != "$dc" ] || ! diff "$work/stock.results" "$work/dg.results"; then
      echo "FAIL $1-test: exit $dc, stock $sc, or results differ"; fail=1
    else
      echo "ok   $1-test (exit $dc, $(wc -l <"$work/dg.results" | tr -d ' ') results)"
    fi
    # The reporter package:test picks on GitHub Actions has no timings, so compare it
    # exactly, on one test file so cross-file completion order cannot differ.
    local github_paths=()
    if [ -n "${2:-}" ]; then
      github_paths=("$2")
    else
      while IFS= read -r path; do
        github_paths=("$path")
        break
      done < <(find test -type f -name '*_test.dart' | LC_ALL=C sort)
    fi
    same "$1-test-github" flutter test --no-pub -r github "${github_paths[@]}" -- dartgo test --no-pub -r github "${github_paths[@]}"
  fi
}

# The opt-in result cache: run the tests, answer from the cache, then from the record of the
# run. An edited test must run again and fail, and pass again when the edit is undone.
check_result_cache() {
  local i code
  cached_test() {
    dartgo test --no-pub --dartgo-result-cache -r json >"$work/cached.json" 2>"$work/cached.err"; code=$?
    dartgo test-normalize "$work/cached.json" >"$work/cached.results"
  }
  for i in 1 2 3 4; do
    sleep 0.1 # a file changed just before a run is not trusted yet
    cached_test
    if [ $code != 0 ] || ! diff "$work/stock.results" "$work/cached.results"; then
      echo "FAIL result-cache run $i: exit $code, or results differ from stock"; fail=1; return
    fi
  done
  cp test/widget_test.dart "$work/widget_test.dart"
  sed -i.bak "s/find.text('1'), findsNothing/find.text('1'), findsOneWidget/" test/widget_test.dart && rm test/widget_test.dart.bak
  cached_test
  if [ $code != 1 ]; then echo "FAIL result-cache: an edited test did not run again (exit $code)"; fail=1; return; fi
  cp "$work/widget_test.dart" test/widget_test.dart
  cached_test
  if [ $code != 0 ]; then echo "FAIL result-cache: exit $code after undoing the edit"; fail=1; return; fi
  echo "ok   result-cache"
}

check clean
if [ $# -eq 0 ]; then
  check_result_cache
  # CI often checks formatting after the tests: dartgo test must leave nothing behind
  # that dart format or flutter analyze would see.
  if dart format --output=none --set-exit-if-changed . >"$work/after-test.out" 2>&1; then
    echo "ok   test leaves the package format-clean"
  else
    echo "FAIL test left files dart format sees:"; cat "$work/after-test.out"; fail=1
  fi
  # An unused import (a warning), a print call (a flutter_lints info) and a badly
  # formatted line, so the non-zero exit paths are compared too.
  printf "import 'dart:async';\nvoid  f( ){print( 'x' );}\n" >lib/extra.dart
  # A test file that prints, skips and fails, for the test reporters' other paths.
  cat >test/extra_test.dart <<'DART'
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('extra', () {
    test('prints', () => print('hello'));
    test('skips', () {}, skip: 'not yet');
    test('fails', () => expect(1, 2));
  });
}
DART
  check issues test/extra_test.dart
fi
exit $fail
