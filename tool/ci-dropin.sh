#!/usr/bin/env bash
# Check that dartgo is a drop-in for flutter analyze, dart format and flutter test on a
# package: same stdout, stderr and exit code (timings aside), and no hand-off to the stock
# tool. With no argument it creates a Flutter app and also checks it with an issue and an
# unformatted file in it.
# usage: tool/ci-dropin.sh [package dir]      needs dartgo and flutter on PATH
set -uo pipefail
work=$(mktemp -d)
# Git Bash on Windows: a path that programs outside it can read too.
if command -v cygpath >/dev/null; then windows=1; work=$(cygpath -m "$work"); else windows=; fi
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
  cp "$work/widget_test.dart" test/widget_test.dart
  if [ $code != 1 ]; then echo "FAIL result-cache: an edited test did not run again (exit $code)"; fail=1; return; fi
  cached_test
  if [ $code != 0 ]; then echo "FAIL result-cache: exit $code after undoing the edit"; fail=1; return; fi
  echo "ok   result-cache"
}

# With the result cache on, a test file runs again when something it read, and that is not an
# input of the package, changes. One that used a socket, a process or another isolate always
# runs.
check_result_cache_files() {
  local dir=$work/observed name body
  mkdir -p "$dir/app/test" "$dir/app/.data" "$dir/app/data"
  printf 'name: observed\nenvironment: {sdk: ^3.10.0}\ndependencies: {flutter: {sdk: flutter}}\ndev_dependencies: {flutter_test: {sdk: flutter}}\n' >"$dir/app/pubspec.yaml"
  echo 1 >"$dir/outside.txt"; echo 1 >"$dir/app/.data/hidden.txt"; echo 1 >"$dir/app/.data/existing.txt"; echo 1 >"$dir/app/data/a.dart"
  while IFS='|' read -r name body; do
    { echo "import 'dart:io'; import 'dart:isolate'; import 'dart:ui'; import 'package:flutter/foundation.dart'; import 'package:flutter_test/flutter_test.dart';"
      echo "void main() { $body }"; } >"$dir/app/test/${name}_test.dart"
  done <<'DART'
outside|test('a', () { expect(File('../outside.txt').readAsStringSync(), '1\n'); });
hidden|test('a', () { expect(File('.data/hidden.txt').existsSync(), true); });
absent|test('a', () { expect(File('.data/none').existsSync(), false); });
listed|testWidgets('a', (t) async { expect(Directory('data').listSync().single, isA<File>()); });
emptypath|test('a', () { expect(Directory('').listSync().where((e) => e.path.endsWith('later.dart')), isEmpty); });
env|test('a', () { expect(Platform.environment['OBSERVED_X'], null); });
flutterroot|test('a', () { expect(File('${Platform.environment['FLUTTER_ROOT']}/bin/flutter').existsSync(), true); });
temp|test('a', () async { final d = await Directory.systemTemp.createTemp('q'); final f = File('${d.path}/a'); await f.writeAsString('1'); expect(await f.readAsString(), '1'); expect(identical(await f.delete(), f), true); });
isolate|test('a', () async { File('data/a.dart').existsSync(); expect(await Isolate.run(() => 1), 1); });
compute|testWidgets('a', (t) async { File('data/a.dart').existsSync(); await t.runAsync(() async { expect(await compute((int x) => x, 1), 1); }); });
server|test('a', () async { await (await ServerSocket.bind('127.0.0.1', 0)).close(); });
https|test('a', () async { try { await HttpClient().getUrl(Uri.parse('https://127.0.0.1:1/')); } catch (_) {} });
https_proxy|test('a', () async { final c = HttpClient()..findProxy = (_) => 'DIRECT'; try { await c.getUrl(Uri.parse('https://127.0.0.1:1/')); } catch (_) {} c.close(force: true); });
wss|test('a', () async { try { await WebSocket.connect('wss://127.0.0.1:1/'); } catch (_) {} });
process|test('a', () { Process.runSync('true', []); });
netif|test('a', () async { expect(await NetworkInterface.list(), isNotEmpty); });
leftover|test('a', () { File('.data/out').writeAsStringSync('1'); });
overwrite|test('a', () { File('.data/existing.txt').writeAsStringSync('2'); });
DART
  printf "import 'dart:ui'; import 'package:flutter_test/flutter_test.dart';\nvoid main() { test('a', () async { final b = await ImmutableBuffer.fromFilePath('../outside.txt'); expect(b.length, 2); b.dispose(); }); }\n" >"$dir/app/test/immbuf_test.dart"
  (
    cd "$dir/app" && flutter pub get >"$work/observed-pub-get.log" 2>&1 || { cat "$work/observed-pub-get.log"; exit 1; }
    answers() { # <name>: prints cached, ran or failed
      sleep 0.1 # a file changed just before a run is not trusted yet
      local out; out=$(dartgo test --no-pub --dartgo-result-cache --dartgo-verbose "test/$1_test.dart" 2>&1) || { echo failed; return; }
      case $out in *", 0 tester processes started"*) echo cached ;; *) echo ran ;; esac
    }
    expect() { # <name> <want> <when>
      local got; got=$(answers "$1")
      [ "$got" = "$2" ] || { echo "FAIL result-cache $1, $3: $got, want $2"; exit 1; }
    }
    sleep 0.1
    dartgo test --no-pub --dartgo-result-cache >"$work/observed.out" 2>&1 || { echo "FAIL result-cache files"; tail -20 "$work/observed.out"; exit 1; }
    for name in outside hidden absent listed emptypath env flutterroot temp; do expect $name cached "second run"; done
    for name in isolate compute server https https_proxy wss process netif leftover overwrite immbuf; do expect $name ran "second run"; done
    expect leftover ran "third run (after file already exists)"
    echo 2 >../outside.txt; expect outside failed "file changed"
    echo 1 >../outside.txt; expect outside cached "change undone"
    rm .data/hidden.txt; expect hidden failed "file removed"
    touch .data/none; expect absent failed "file appeared"
    touch data/b.txt; expect listed failed "new file in the folder"
    touch later.dart; expect emptypath failed "new file in the current folder"
    export OBSERVED_X=1; expect env failed "variable set"
  ) || { fail=1; return; }
  echo "ok   result-cache files"
}

check clean
if [ $# -eq 0 ]; then
  if [ -z "$windows" ]; then # dartgo has no result cache on Windows
    check_result_cache
    check_result_cache_files
  fi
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
