#!/usr/bin/env bash
# Small real-flutter_tester regressions for `dartgo test`.
#
#   tool/testrunner-regressions.sh <prepared package>
#
# The package must already have .dart_tool/package_config.json,
# .dart_tool/package_graph.json and build/unit_test_assets. This script does
# not run pub get or install anything.
# It copies only that metadata and assets into a temporary fixture. JOBS is 2
# by default and may be set to 4. KEEP=1 preserves logs and the fixture.
# The font probe also uses a font from the Flutter SDK cache.
set -uo pipefail

pkg=${1:?usage: testrunner-regressions.sh <prepared package>}
pkg=$(cd "$pkg" && pwd)
repo=$(cd "$(dirname "$0")/.." && pwd)
JOBS=${JOBS:-2}
if [[ "$JOBS" != 2 && "$JOBS" != 4 ]]; then
  echo "REGRESSION FAIL: JOBS must be 2 or 4"
  exit 2
fi

if [[ ! -f "$pkg/.dart_tool/package_config.json" || ! -f "$pkg/.dart_tool/package_graph.json" || ! -d "$pkg/build/unit_test_assets" ]]; then
  echo "REGRESSION FAIL: package needs pub configuration, package graph and build/unit_test_assets (prepare it with stock flutter test first)"
  exit 2
fi

work=$(mktemp -d /tmp/testrunner-regressions.XXXXXX)
cleanup() {
  status=$?
  if [[ -n "${KEEP:-}" || $status -ne 0 ]]; then
    echo "Regression fixture/logs kept at $work"
    if [[ $status -ne 0 ]]; then
      find "$work" -maxdepth 1 -type f \( -name '*.out' -o -name '*.err' \) -print -exec tail -n 25 {} \;
    fi
  else
    rm -rf "$work"
  fi
}
trap cleanup EXIT
fixture="$work/package"
mkdir -p "$fixture/test/child" "$fixture/test/nearest" "$fixture/test/special"
cp "$pkg/pubspec.yaml" "$fixture/pubspec.yaml"
[[ ! -f "$pkg/pubspec.lock" ]] || cp "$pkg/pubspec.lock" "$fixture/pubspec.lock"
cp -R "$pkg/.dart_tool" "$fixture/.dart_tool"
mkdir -p "$fixture/build"
cp -R "$pkg/build/unit_test_assets" "$fixture/build/unit_test_assets"

fail=0
bad() { echo "REGRESSION FAIL: $*"; fail=1; }
oom_guard() {
  local code=$1 label=$2
  if [[ $code -eq 137 || $code -eq 143 ]]; then
    echo "REGRESSION ABORT: $label exited $code (killed/OOM suspected)"
    find "$work" -maxdepth 1 -type f -name '*.out' -print -exec tail -n 30 {} \;
    exit "$code"
  fi
}

echo "== build"
(cd "$repo" && go build -o "$work/dartgo" ./cmd/dartgo) || exit 1
dg="$work/dartgo"

if [[ "${CASE:-}" == "compact" ]]; then
  cat > "$fixture/test/report_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('passes and prints', () => print('reporter print'));
  test('skips', () {}, skip: 'skip reason');
  test('fails', () => fail('assertion failure'));
  group('setup', () {
    setUpAll(() => throw StateError('setup failure'));
    test('blocked', () {});
  });
}
DART
  cat > "$fixture/test/report_load_test.dart" <<'DART'
void main() => throw StateError('load failure');
DART
  cd "$fixture" || exit 1
  # After timestamps are removed, adjacent identical CR updates differ only
  # because stock spends longer loading the suite.
  strip_clock() { perl -0777 -pe 's/(^|[\r\n])\d\d:\d\d /$1MM:SS /g; s/(\rMM:SS [^\r\n]*)\1+/$1/g' "$1"; }
  for label in many single expanded default seed force; do
    paths=(test/report_test.dart)
    [[ "$label" == single ]] || paths+=(test/report_load_test.dart)
    reporter=(-r compact)
    if [[ "$label" == expanded ]]; then reporter=(-r expanded); fi
    if [[ "$label" == default ]]; then reporter=(); fi
    if [[ "$label" == seed ]]; then reporter=(-r expanded --test-randomize-ordering-seed 4242); fi
    if [[ "$label" == force ]]; then reporter=(); fi
    stock_code=0
    runner_code=0
    run_reporter() {
      if [[ "$label" == force ]]; then
        unset NO_COLOR
        export FORCE_COLOR=1 CLICOLOR=1 TERM=xterm GITHUB_ACTIONS=false _DART_TEST_TESTING=false
      fi
      "$@" test --no-pub --no-test-assets ${reporter[@]+"${reporter[@]}"} -j 1 "${paths[@]}"
    }
    (run_reporter flutter) >"$work/$label.stock.out" 2>"$work/$label.stock.err" || stock_code=$?
    (run_reporter "$dg") >"$work/$label.runner.out" 2>"$work/$label.runner.err" || runner_code=$?
    if [[ $stock_code -ne 1 || $runner_code -ne $stock_code ]]; then bad "$label compact exits: stock=$stock_code runner=$runner_code"; fi
    strip_clock "$work/$label.stock.out" >"$work/$label.stock.norm"
    strip_clock "$work/$label.runner.out" >"$work/$label.runner.norm"
    cmp -s "$work/$label.stock.norm" "$work/$label.runner.norm" || bad "$label reporter stdout differs"
    cmp -s "$work/$label.stock.err" "$work/$label.runner.err" || bad "$label reporter stderr differs"
  done
  exit "$fail"
fi

if [[ "${CASE:-}" == "cache" ]]; then
  cd "$fixture" || exit 1
  mkdir -p lib
  printf 'const answer = 1;\n' > lib/value.dart
  cat > test/a_test.dart <<'DART'
import 'package:flutter_test/flutter_test.dart';
import '../lib/value.dart';
void main() { test('original suite name', () => expect(answer, const int.fromEnvironment('ANSWER'))); }
DART
  printf "import 'package:flutter_test/flutter_test.dart';\nvoid main() { test('other chunk', () {}); }\n" > test/b_test.dart
  cache_run() {
    local value=$1
    "$dg" test --no-pub --no-test-assets -j 1 --dartgo-verbose --dartgo-chunk 1 "-DANSWER=$value" test/a_test.dart test/b_test.dart
  }
  cache_run 1 >"$work/cold.out" 2>"$work/cold.err" || bad "cold cache fixture failed"
  sed 's/original suite name/edited suite name/' test/a_test.dart > test/a.new
  mv test/a.new test/a_test.dart
  cache_run 1 >"$work/test-edit.out" 2>"$work/test-edit.err" || bad "edited test failed"
  grep -q 'edited suite name' "$work/test-edit.out" || bad "warm cache retained the old test source"
  printf 'const answer = 2;\n' > lib/value.dart
  cache_run 1 >"$work/lib-edit.out" 2>"$work/lib-edit.err"
  [[ $? -eq 1 ]] && grep -q 'Actual: <2>' "$work/lib-edit.out" || bad "warm cache retained the old library source"
  cache_run 2 >"$work/define-edit.out" 2>"$work/define-edit.err" || bad "warm cache retained the old define"
  printf '\n# changed resolution input\n' >> pubspec.lock
  cache_run 2 >"$work/lock-edit.out" 2>"$work/lock-edit.err" || bad "lockfile edit failed"
  cp test/b_test.dart test/b.good
  printf 'void main() { invalid syntax; }\n' > test/b_test.dart
  cache_run 2 >"$work/bad-chunk.out" 2>"$work/bad-chunk.err"
  if [[ $? -ne 1 ]] || grep -q 'handing the run to flutter test' "$work/bad-chunk.err" ||
    ! grep -q 'Failed to load' "$work/bad-chunk.out" ||
    ! grep -q 'Error:' "$work/bad-chunk.out" ||
    ! grep -q 'edited suite name' "$work/bad-chunk.out"; then
    bad "bad second chunk did not isolate compile error natively while running the good chunk"
  fi
  mv test/b.good test/b_test.dart
  cache_run 2 >"$work/repaired-chunk.out" 2>"$work/repaired-chunk.err" || bad "repair still used the bad chunk"
  exit "$fail"
fi

if [[ "${CASE:-}" == "exits" ]]; then
  cd "$fixture" || exit 1
  cat > test/normal_test.dart <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('passes', () {});
  test('fails', () => fail('deliberate failure'));
  test('later', () {});
}
DART
  cat > test/timeout_test.dart <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() { test('times out', () async => Future<void>.delayed(const Duration(seconds: 3))); }
DART
  cat > test/crash_test.dart <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() { test('tester exits', () => exit(7)); }
DART
  printf "import 'missing.dart';\nvoid main() {}\n" > test/compile_test.dart
  printf "void main() => throw StateError('deliberate load error');\n" > test/load_test.dart
  printf 'void main() {}\n' > test/empty_test.dart
  exit_case() {
    local label=$1 want=$2; shift 2
    local stock_code=0 runner_code=0
    flutter test --no-pub --no-test-assets -j 1 "$@" >"$work/$label.stock.out" 2>"$work/$label.stock.err" || stock_code=$?
    "$dg" test --no-pub --no-test-assets -j 1 "$@" >"$work/$label.runner.out" 2>"$work/$label.runner.err" || runner_code=$?
    if [[ $stock_code -ne $want || $runner_code -ne $stock_code ]]; then bad "$label: stock=$stock_code runner=$runner_code expected=$want"; fi
    echo "$label: stock=$stock_code runner=$runner_code"
  }
  exit_case pass 0 --name '^passes$' test/normal_test.dart
  exit_case failure 1 test/normal_test.dart
  exit_case empty 79 test/empty_test.dart
  exit_case filtered 79 --name never_matches test/normal_test.dart
  exit_case compile 1 test/compile_test.dart
  exit_case load 1 test/load_test.dart
  exit_case crash 79 test/crash_test.dart
  exit_case timeout 1 --timeout 1s test/timeout_test.dart
  exit_case fail-fast 1 --fail-fast test/normal_test.dart
  grep -q '+1 -1: Some tests failed\.' "$work/fail-fast.runner.out" ||
    bad "fail-fast discarded a completed pass before the first failure"
  exit_case bad-filter 64 --name '[' test/normal_test.dart
  cat > test/interrupt_test.dart <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('waits for SIGINT', () async {
    File('ready-for-interrupt').writeAsStringSync('ready');
    await Future<void>.delayed(const Duration(seconds: 8));
  });
}
DART
  interrupt_case() {
    perl - "$work/$1" "${@:2}" <<'PERL'
use strict;
use warnings;
use POSIX qw(setpgid WIFEXITED WEXITSTATUS WTERMSIG);
use Time::HiRes qw(clock_gettime CLOCK_MONOTONIC sleep);
my $prefix = shift;
my $marker = 'ready-for-interrupt';
unlink $marker;
my $pid = fork();
die "fork: $!" unless defined $pid;
if ($pid == 0) {
  setpgid(0, 0) // die "setpgid: $!";
  open STDOUT, '>', "$prefix.out" or die "stdout: $!";
  open STDERR, '>', "$prefix.err" or die "stderr: $!";
  exec @ARGV or die "exec: $!";
}
my $deadline = clock_gettime(CLOCK_MONOTONIC) + 20;
sleep 0.05 until -e $marker || clock_gettime(CLOCK_MONOTONIC) > $deadline;
my $ready = -e $marker;
kill 'INT', -$pid if $ready;
waitpid($pid, 0);
die "test never reached the interrupt marker\n" unless $ready;
my $code = WIFEXITED($?) ? WEXITSTATUS($?) : 128 + WTERMSIG($?);
print "$code\n";
PERL
  }
  flags=(test --no-pub --no-test-assets -j 1 test/interrupt_test.dart)
  stock_code=$(interrupt_case interrupt.stock flutter "${flags[@]}") || bad "stock interrupt probe did not start"
  runner_code=$(interrupt_case interrupt.runner "$dg" "${flags[@]}") || bad "runner interrupt probe did not start"
  if [[ "$stock_code" != "$runner_code" ]]; then bad "Ctrl-C: stock=$stock_code runner=$runner_code"; fi
  if pgrep -f "(flutter_tester|frontend_server).*$fixture" >/dev/null; then bad "an exit probe left a tester or frontend server running"; fi
  echo "Ctrl-C: stock=$stock_code runner=$runner_code"
  exit "$fail"
fi

cat > "$fixture/test/alpha_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('alpha selected', () {});
  test('alpha other', () {});
}
DART
cat > "$fixture/test/beta_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() { test('beta only', () {}); }
DART
cat > "$fixture/test/empty_probe_test.dart" <<'DART'
void main() {}
DART
cat > "$fixture/test/child/linked_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() { test('canonical child path', () {}); }
DART
ln -s child "$fixture/test/child-link"
cat > "$fixture/test/nearest/flutter_test_config.dart" <<'DART'
import 'dart:async';
import 'config_state.dart';
Future<void> testExecutable(FutureOr<void> Function() main) async {
  configured = true;
  await main();
}
DART
cat > "$fixture/test/nearest/config_state.dart" <<'DART'
bool configured = false;
DART
cat > "$fixture/test/nearest/config_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
import 'config_state.dart';
void main() { test('nearest config applied', () => expect(configured, isTrue)); }
DART
cat > "$fixture/test/special/é 😀 #50%_test.dart" <<'DART'
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
void main() {
  testWidgets('golden [literal] path', (tester) async {
    await tester.pumpWidget(const RepaintBoundary(
      child: ColoredBox(color: Color(0xFFFFFFFF)),
    ));
    await expectLater(find.byType(ColoredBox), matchesGoldenFile('goldens/special.png'));
  });
}
DART

cd "$fixture" || exit 1

compare_case() {
  local label=$1; shift
  local stock_exit=0 runner_exit=0
  flutter test --no-pub -j "$JOBS" --file-reporter "json:$work/$label.stock.jsonl" "$@" >"$work/$label.stock.out" 2>&1 || stock_exit=$?
  oom_guard "$stock_exit" "$label stock"
  "$dg" test --no-pub -j "$JOBS" --dartgo-results "$work/$label.runner.tsv" "$@" >"$work/$label.runner.out" 2>"$work/$label.runner.err" || runner_exit=$?
  oom_guard "$runner_exit" "$label runner"
  if [[ ! -f "$work/$label.runner.tsv" ]]; then bad "$label did not write runner results"; return; fi
  "$dg" test-normalize "$work/$label.stock.jsonl" | sort >"$work/$label.stock.norm" || { bad "$label could not normalize stock"; return; }
  sort "$work/$label.runner.tsv" >"$work/$label.runner.norm"
  if ! diff -u "$work/$label.stock.norm" "$work/$label.runner.norm" >"$work/$label.diff"; then
    bad "$label results differ from stock"; sed -n '1,30p' "$work/$label.diff"
  fi
  if [[ $stock_exit -ne $runner_exit ]]; then bad "$label exit mismatch: stock=$stock_exit runner=$runner_exit"; fi
  echo "$label: stock/runner exit $stock_exit, $(grep -cve '^$' "$work/$label.runner.norm") normalized results"
}

echo "== filters and disjoint shards"
compare_case filtered --name 'alpha selected' test/alpha_test.dart test/beta_test.dart
if ! grep -q $'alpha selected\tsuccess\tfalse' "$work/filtered.runner.tsv"; then
  bad "--name omitted its matching test"
fi
compare_case fully-filtered --name 'matches nothing' test/alpha_test.dart test/beta_test.dart
if grep -q 'beta only' "$work/filtered.runner.tsv" || grep -q 'alpha other' "$work/filtered.runner.tsv"; then
  bad "--name ran non-matching tests"
fi

echo "== explicit empty file (stock exits 79 without crash)"
compare_case empty test/empty_probe_test.dart
if grep -q '[^[:space:]]' "$work/empty.runner.tsv"; then bad "empty file produced test results"; fi
if grep -q 'crashed or hung' "$work/empty.runner.out" "$work/empty.runner.err"; then bad "empty-file exit 79 was reported as a tester crash"; fi

echo "== empty default test directory"
empty_pkg="$work/no-tests"
mkdir -p "$empty_pkg/test"
cp "$pkg/pubspec.yaml" "$empty_pkg/pubspec.yaml"
(cd "$empty_pkg" && flutter test --no-pub -j "$JOBS") >"$work/no-tests.stock.out" 2>&1
stock_code=$?
(cd "$empty_pkg" && "$dg" test --no-pub -j "$JOBS") >"$work/no-tests.runner.out" 2>"$work/no-tests.runner.err"
runner_code=$?
oom_guard "$stock_code" "empty default stock"
oom_guard "$runner_code" "empty default runner"
if [[ $stock_code -ne 1 ]]; then bad "empty default test directory stock exit $stock_code, expected 1"; fi
if [[ $runner_code -ne 1 ]] || ! grep -q 'handing the run to flutter test' "$work/no-tests.runner.err" ||
    ! grep -q 'does not appear to contain any test files' "$work/no-tests.runner.err"; then
  bad "empty default test directory was not handed to flutter test (exit $runner_code)"
fi

echo "== symlink working directory with relative child path"
ln -s "$fixture" "$work/package-link"
cd "$work/package-link" || exit 1
compare_case cwd-symlink test/child/linked_test.dart
cd "$fixture" || exit 1

echo "== explicit child symlink path alias parity"
compare_case symlink test/child-link/linked_test.dart

echo "== nearest config for external bare file and directory"
mkdir -p "$fixture/external/configured"
cat > "$fixture/external/configured/flutter_test_config.dart" <<'DART'
import 'dart:async';
import 'config_state.dart';
Future<void> testExecutable(FutureOr<void> Function() main) async {
  configured = true;
  await main();
}
DART
cat > "$fixture/external/configured/config_state.dart" <<'DART'
bool configured = false;
DART
cat > "$fixture/external/configured/probe.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
import 'config_state.dart';
void main() { test('external config applied', () => expect(configured, isTrue)); }
DART
cat > "$fixture/external/configured/directory_probe_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
import 'config_state.dart';
void main() { test('external directory config applied', () => expect(configured, isTrue)); }
DART
compare_case external-config-file external/configured/probe.dart
compare_case external-config-dir external/configured

echo "== nearest config for nested test file and directory"
compare_case nested-config-dir test/nearest
compare_case nested-config-file test/nearest/config_test.dart

echo "== encoded filename, plain-name and golden update/recheck"
special='test/special/é 😀 #50%_test.dart'
special_name='golden [literal] path'
"$dg" test --no-pub -j "$JOBS" --plain-name '[literal]' --update-goldens --dartgo-results "$work/golden-update.tsv" "$special" >"$work/golden-update.out" 2>"$work/golden-update.err"
code=$?
oom_guard "$code" "golden update"
if [[ $code -ne 0 ]]; then bad "golden update exited $code"; fi
if [[ ! -s "$fixture/test/special/goldens/special.png" ]]; then bad "runtime golden comparator did not create the relative golden"; fi
if [[ ! -f "$work/golden-update.tsv" ]] || ! grep -Fq "$special_name" "$work/golden-update.tsv"; then bad "special filename/name was not present in normalized results"; fi
compare_case golden-no-update "$special"

echo "== setup, teardown, load failure and skipped result parity"
cat > "$fixture/test/failures_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('skipped failure', () => fail('must stay skipped'), skip: true);
  group('setup', () {
    setUpAll(() => throw StateError('setup regression'));
    test('after setup failure', () {});
    test('also blocked by setup', () {});
    test('third test blocked by setup', () {});
  });
  group('teardown', () {
    test('before teardown failure', () {});
    tearDownAll(() => throw StateError('teardown regression'));
  });
}
DART
cat > "$fixture/test/load_failure_test.dart" <<'DART'
void main() => throw StateError('load regression');
DART
compare_case failures test/failures_test.dart test/load_failure_test.dart
if grep -q 'tester(s) crashed or hung' "$work/failures.runner.out" "$work/failures.runner.err"; then bad "framework failures were misreported as tester crashes"; fi
if ! grep -q $'skipped failure\tsuccess\ttrue' "$work/failures.runner.tsv"; then bad "skipped test was not preserved"; fi
compare_case skipped-only --name 'skipped failure' test/failures_test.dart
for missing in test/missing_test.dart external/not_present; do
  stock_code=0
  runner_code=0
  flutter test --no-pub --no-test-assets -j "$JOBS" test/alpha_test.dart "$missing" >"$work/missing.stock.out" 2>"$work/missing.stock.err" || stock_code=$?
  "$dg" test --no-pub --no-test-assets -j "$JOBS" test/alpha_test.dart "$missing" >"$work/missing.runner.out" 2>"$work/missing.runner.err" || runner_code=$?
  if [[ $stock_code -ne 1 || $runner_code -ne $stock_code ]] ||
    ! grep -q 'handing the run to flutter test: test path does not exist' "$work/missing.runner.err"; then
    bad "missing path $missing: stock=$stock_code runner=$runner_code"
  fi
done
cat > "$fixture/test/loading_name_test.dart" <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() {
  final path = File('test/loading_name_test.dart').absolute.path;
  test('loading $path', () {});
}
DART
compare_case loading-name test/loading_name_test.dart

echo "== late error after testDone"
cat > "$fixture/test/late_error_test.dart" <<'DART'
import 'dart:async';
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('late error', () {
    Timer(const Duration(milliseconds: 50), () => throw StateError('late regression'));
  });
  test('wait for late error', () => Future<void>.delayed(const Duration(milliseconds: 300)));
}
DART
compare_case late-error test/late_error_test.dart
if [[ $(grep -c $'\tlate error\terror\tfalse' "$work/late-error.runner.tsv") -ne 1 ]] ||
    grep -q 'crashed or hung' "$work/late-error.runner.out" "$work/late-error.runner.err"; then
  bad "late test error was not counted as a test failure"
fi

echo "== retain failing result across crashed-shard retry"
mkdir -p "$fixture/audit"
rm -f "$fixture/audit/crash-marker"
cat > "$fixture/test/crash_probe_test.dart" <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() {
  final retry = File('audit/crash-marker');
  test('first attempt failure', () {
    if (!retry.existsSync()) fail('must survive the retry');
  });
  test('failure on both attempts', () {
    fail(retry.existsSync() ? 'retry diagnostic' : 'initial diagnostic');
  });
  test('first attempt exits after reporting failure', () async {
    if (retry.existsSync()) return;
    retry.writeAsStringSync('retry');
    await Future<void>.delayed(const Duration(milliseconds: 400));
    exit(7);
  });
}
DART
"$dg" test --no-pub -j "$JOBS" --dartgo-results "$work/retry.tsv" test/crash_probe_test.dart >"$work/retry.out" 2>"$work/retry.err"
retry_code=$?
oom_guard "$retry_code" "crash retry"
if [[ $retry_code -ne 1 ]]; then bad "crash retry exit $retry_code, expected retained test failure exit 1"; fi
if [[ $(grep -c $'first attempt failure\tfailure\tfalse' "$work/retry.tsv") -ne 1 ]]; then
  bad "crash retry did not retain exactly one first-attempt failure"
fi
if [[ $(grep -c $'first attempt exits after reporting failure\tsuccess\tfalse' "$work/retry.tsv") -ne 1 ]]; then
  bad "crash retry did not retain exactly one passing exit-probe result"
fi
if ! grep -q 'initial diagnostic' "$work/retry.out" || ! grep -q 'retry diagnostic' "$work/retry.out"; then
  bad "crash retry did not retain both failure diagnostics"
fi

cat > "$fixture/test/duplicate_retry_test.dart" <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() {
  final retry = File('audit/duplicate-marker');
  test('same name', () { if (retry.existsSync()) fail('retry failure'); });
  test('same name', () { if (!retry.existsSync()) fail('first failure'); });
  test('exits on first attempt', () {
    if (retry.existsSync()) return;
    retry.writeAsStringSync('retry');
    exit(7);
  });
}
DART
"$dg" test --no-pub -j "$JOBS" --dartgo-results "$work/duplicate-retry.tsv" test/duplicate_retry_test.dart >"$work/duplicate-retry.out" 2>"$work/duplicate-retry.err"
code=$?
if [[ $code -ne 1 || $(grep -c $'\tsame name\tfailure\tfalse' "$work/duplicate-retry.tsv") -ne 2 ]]; then
  bad "retry did not retain failures from both same-name tests"
fi

echo "== exit 0 without done during teardown"
cat > "$fixture/test/teardown_exit_test.dart" <<'DART'
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('completed before teardown', () {});
  tearDownAll(() async {
    final retry = File('audit/teardown-marker');
    if (retry.existsSync()) return;
    retry.writeAsStringSync('retry');
    await Future<void>.delayed(const Duration(milliseconds: 250));
    exit(0);
  });
}
DART
"$dg" test --no-pub -j 1 --dartgo-results "$work/teardown-exit.tsv" test/teardown_exit_test.dart >"$work/teardown-exit.out" 2>"$work/teardown-exit.err"
code=$?
if [[ $code -ne 1 ]] || ! grep -q 'reran 1 file' "$work/teardown-exit.err" ||
    [[ $(grep -c $'\tcompleted before teardown\tsuccess\tfalse' "$work/teardown-exit.tsv") -ne 1 ]]; then
  bad "incomplete teardown was not rerun after a tester exited 0 without done"
fi

echo "== hung tester is killed on SIGINT, SIGTERM and idle timeout"
cat > "$fixture/test/hang_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('hangs', () async {
    await Future<void>.delayed(const Duration(hours: 1));
  }, timeout: Timeout.none);
}
DART
tester_alive() { pgrep -f "flutter_tester.*$fixture" >/dev/null; }
"$dg" test --no-pub -j 1 test/hang_test.dart >"$work/sigint.out" 2>"$work/sigint.err" &
dgt_pid=$!
for _ in $(seq 100); do tester_alive && break; sleep 0.2; done
if ! tester_alive; then bad "hang tester never started"; fi
kill -INT "$dgt_pid"
wait "$dgt_pid"; code=$?
sleep 0.5
if tester_alive; then bad "tester survived SIGINT"; pkill -9 -f "flutter_tester.*$fixture"; fi
if [[ $code -ne 0 ]]; then bad "SIGINT exit $code, expected stock's 0"; fi
"$dg" test --no-pub -j 1 test/hang_test.dart >"$work/sigterm.out" 2>"$work/sigterm.err" &
dgt_pid=$!
for _ in $(seq 100); do tester_alive && break; sleep 0.2; done
if ! tester_alive; then bad "hang tester never started for SIGTERM"; fi
kill -TERM "$dgt_pid"
wait "$dgt_pid"; code=$?
if tester_alive; then bad "tester survived SIGTERM"; pkill -9 -f "flutter_tester.*$fixture"; fi
if [[ $code -ne 143 ]]; then bad "SIGTERM exit $code, expected 143"; fi
"$dg" test --no-pub -j 1 --dartgo-idle-timeout 4s test/hang_test.dart >"$work/idle.out" 2>"$work/idle.err"
code=$?
sleep 0.5
if tester_alive; then bad "tester survived idle timeout"; pkill -9 -f "flutter_tester.*$fixture"; fi
if [[ $code -ne 1 ]]; then bad "idle timeout exit $code, expected 1"; fi

echo "== workspace member with package_config.json at the workspace root"
ws="$work/workspace #50%"
mkdir -p "$ws/member/test" "$ws/member/lib" "$ws/member/build" "$ws/.dart_tool"
cp "$pkg/pubspec.yaml" "$ws/member/pubspec.yaml"
printf '\nresolution: workspace\n' >> "$ws/member/pubspec.yaml"
printf 'name: regression_workspace\nenvironment:\n  sdk: ^3.8.0\nworkspace:\n  - member\n' > "$ws/pubspec.yaml"
cp -R "$pkg/build/unit_test_assets" "$ws/member/build/unit_test_assets"
member_name=$(jq -er 'first(.packages[] | select(.rootUri == "../") | .name)' "$pkg/.dart_tool/package_config.json") || exit 1
jq '(.packages[] | select(.rootUri == "../")) |= (.rootUri = "../member/")' "$pkg/.dart_tool/package_config.json" >"$ws/.dart_tool/package_config.json"
cp "$pkg/.dart_tool/package_graph.json" "$ws/.dart_tool/package_graph.json"
printf 'const marker = 42;\n' > "$ws/member/lib/regression_marker.dart"
cat > "$ws/member/test/ws_test.dart" <<DART
import 'package:flutter_test/flutter_test.dart';
import 'package:$member_name/regression_marker.dart';
void main() { test('workspace member', () => expect(marker, 42)); }
DART
(cd "$ws/member" && "$dg" test --no-pub -j "$JOBS" --dartgo-results "$work/ws.tsv") >"$work/ws.out" 2>"$work/ws.err"
code=$?
oom_guard "$code" "workspace member"
if [[ $code -ne 0 ]] || ! grep -q $'workspace member\tsuccess' "$work/ws.tsv"; then bad "workspace member run failed (exit $code)"; fi

echo "== font isolation through an encoded import and a cycle"
mkdir -p "$fixture/test/fonts"
flutter_sdk=${FLUTTER_ROOT:-$(cd "$(dirname "$(command -v flutter)")/.." && pwd -P)}
cp "$flutter_sdk/bin/cache/artifacts/material_fonts/Roboto-Regular.ttf" "$fixture/test/fonts/probe.ttf" || exit 1
cat > "$fixture/test/fonts/consumer_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
import 'cycle.dart';
void main() { test('registers a font', registerFont); }
DART
cat > "$fixture/test/fonts/cycle.dart" <<'DART'
export 'font%20helper.dart';
import 'cycle_back.dart';
DART
printf "export 'cycle.dart';\n" > "$fixture/test/fonts/cycle_back.dart"
cat > "$fixture/test/fonts/font helper.dart" <<'DART'
import 'dart:io';
import 'package:flutter/services.dart';
part 'registration.dart';
DART
cat > "$fixture/test/fonts/registration.dart" <<'DART'
part of 'font helper.dart';
Future<void> registerFont() async {
  final loader = FontLoader /* force a token gap */ ('IsolationProbe');
  loader.addFont(File('test/fonts/probe.ttf').readAsBytes().then(ByteData.sublistView));
  await loader.load();
}
DART
"$dg" test --no-pub --dartgo-verbose -j 1 --dartgo-results "$work/fonts.tsv" test/alpha_test.dart test/fonts/consumer_test.dart >"$work/fonts.out" 2>"$work/fonts.err"
code=$?
if [[ $code -ne 0 ]] || ! grep -q '2 tester processes started' "$work/fonts.err"; then
  bad "font registration reached through an encoded URI did not get a separate tester"
fi

echo "== flags: tags, run-skipped, timeout, seed, dart defines, reporters, hand-off, empty directory"
mkdir -p "$fixture/test/flags"
printf 'tags:\n  slow:\n  fast:\n' > "$fixture/dart_test.yaml"
cat > "$fixture/test/flags/slow_test.dart" <<'DART'
@Tags(<String>['slow'])
library;
import 'package:flutter_test/flutter_test.dart';
void main() { test('slow one', () {}); test('slow two', () {}); }
DART
cat > "$fixture/test/flags/fast_test.dart" <<'DART'
@Tags(<String>['fast'])
library;
import 'package:flutter_test/flutter_test.dart';
void main() { test('fast one', () {}); }
DART
cat > "$fixture/test/flags/plain_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('plain one', () {});
  test('tagged inside', () {}, tags: 'slow');
  test('skipped but passing', () {}, skip: 'not yet');
}
DART
cat > "$fixture/test/flags/define_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('define is visible', () {
    expect(const String.fromEnvironment('DG_X', defaultValue: 'unset'), 'hello');
  });
  test('file define is visible', () {
    expect(const bool.fromEnvironment('DG_FLAG'), isTrue);
    expect(const int.fromEnvironment('DG_N'), 3);
  });
}
DART
cat > "$fixture/test/flags/slow_timeout_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('takes three seconds', () async { await Future<void>.delayed(const Duration(seconds: 3)); });
  test('instant', () {});
}
DART
cat > "$fixture/test/flags/order_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() { for (var i = 0; i < 12; i++) { test('order $i', () {}); } }
DART
flagdir=test/flags
compare_case tag-include --tags slow $flagdir
compare_case tag-exclude --exclude-tags slow $flagdir
compare_case tag-selector -t 'slow || fast' $flagdir
compare_case tag-selector-not -x 'slow && !fast' $flagdir
compare_case run-skipped --run-skipped test/flags/plain_test.dart
compare_case timeout --timeout 1s test/flags/slow_timeout_test.dart
compare_case no-test-assets --no-test-assets test/alpha_test.dart
printf '{"DG_FLAG": true, "DG_N": 3}\n' > "$work/defines.json"
compare_case dart-define-short -D DG_X=hello -D DG_FLAG=true -D DG_N=3 test/flags/define_test.dart
compare_case concurrency-long --concurrency=2 test/alpha_test.dart test/beta_test.dart
compare_case dart-define-file --dart-define=DG_X=hello --dart-define-from-file="$work/defines.json" test/flags/define_test.dart

order_of() { jq -r 'select(.type=="testStart" and (.test.name|startswith("order "))) | .test.name' "$1" | paste -sd, -; }
flutter test --no-pub -j "$JOBS" --test-randomize-ordering-seed 4242 --file-reporter "json:$work/seed.stock.jsonl" test/flags/order_test.dart >/dev/null 2>&1
"$dg" test --no-pub -j "$JOBS" --test-randomize-ordering-seed 4242 --file-reporter "json:$work/seed.runner.jsonl" test/flags/order_test.dart >"$work/seed.runner.out" 2>"$work/seed.runner.err"
if [[ -z "$(order_of "$work/seed.stock.jsonl")" || "$(order_of "$work/seed.stock.jsonl")" != "$(order_of "$work/seed.runner.jsonl")" ]]; then
  bad "seeded test order differs from stock"
fi
"$dg" test --no-pub -j "$JOBS" --test-randomize-ordering-seed random test/flags/order_test.dart >"$work/seed-random.out" 2>"$work/seed-random.err"
if [[ $? -ne 0 ]] || [[ $(grep -c 'Shuffling test order with --test-randomize-ordering-seed=[0-9]' "$work/seed-random.out") -ne 1 ]]; then
  bad "--test-randomize-ordering-seed random did not pick and print one seed"
fi

echo "== file reporter and json reporter write one merged stream"
flutter test --no-pub -j "$JOBS" --file-reporter "json:$work/rep.stock.jsonl" test/alpha_test.dart test/beta_test.dart test/failures_test.dart >/dev/null 2>&1
"$dg" test --no-pub -j "$JOBS" --file-reporter "json:$work/out dir/rep.runner.jsonl" --reporter json test/alpha_test.dart test/beta_test.dart test/failures_test.dart >"$work/rep.stdout.jsonl" 2>"$work/rep.runner.err"
"$dg" test-normalize "$work/rep.stock.jsonl" | sort >"$work/rep.stock.norm"
"$dg" test-normalize "$work/out dir/rep.runner.jsonl" | sort >"$work/rep.file.norm"
"$dg" test-normalize "$work/rep.stdout.jsonl" | sort >"$work/rep.stdout.norm"
if ! diff -u "$work/rep.stock.norm" "$work/rep.file.norm" >"$work/rep.diff"; then bad "file reporter results differ from stock"; sed -n '1,20p' "$work/rep.diff"; fi
if ! diff -u "$work/rep.stock.norm" "$work/rep.stdout.norm" >"$work/rep.diff"; then bad "json reporter results differ from stock"; sed -n '1,20p' "$work/rep.diff"; fi
if [[ $(jq -s '[.[] | select(.type=="start")] | length' "$work/rep.stdout.jsonl") -ne 1 ||
      $(jq -s '[.[] | select(.type=="done")] | length' "$work/rep.stdout.jsonl") -ne 1 ||
      $(jq -s '[.[] | select(.type=="suite")] | length' "$work/rep.stdout.jsonl") -ne 3 ]]; then
  bad "merged json stream does not have one start, one done and three suites"
fi
if [[ $(jq -s '[.[] | select(.type=="suite") | .suite.id] | unique | length' "$work/rep.stdout.jsonl") -ne 3 ]]; then
  bad "merged json stream reuses suite ids"
fi
"$dg" test --no-pub -j "$JOBS" --reporter silent test/alpha_test.dart >"$work/silent.out" 2>"$work/silent.err"
if [[ $? -ne 0 || -s "$work/silent.out" ]]; then bad "--reporter silent printed on stdout or failed"; fi
"$dg" test --no-pub -j "$JOBS" --reporter expanded test/alpha_test.dart >"$work/expanded.out" 2>/dev/null
if [[ $? -ne 0 ]] || ! grep -q 'All tests passed!' "$work/expanded.out"; then bad "--reporter expanded failed"; fi

echo "== fail-fast stops the run on the first failure"
mkdir -p "$fixture/test/ff"
for n in 1 2 3 4; do
  cat > "$fixture/test/ff/ff${n}_test.dart" <<DART
import 'package:flutter_test/flutter_test.dart';
void main() {
  test('ff${n} fails', () => fail('ff${n}'));
  test('ff${n} later', () async { await Future<void>.delayed(const Duration(seconds: 2)); });
}
DART
done
"$dg" test --no-pub -j 2 --fail-fast --dartgo-results "$work/ff.tsv" test/ff >"$work/ff.out" 2>"$work/ff.err"
code=$?
oom_guard "$code" "fail-fast"
if [[ $code -ne 1 ]] || ! grep -q 'failure' "$work/ff.tsv" || grep -q 'crashed or hung' "$work/ff.out" "$work/ff.err"; then
  bad "fail-fast exit $code, expected 1 with a failure and no crash note"
fi
if [[ $(grep -c 'later' "$work/ff.tsv") -gt 2 ]]; then bad "fail-fast ran later tests after the first failure"; fi
if tester_alive; then bad "fail-fast left a tester running"; pkill -9 -f "flutter_tester.*$fixture"; fi

echo "== hand-off to the real flutter test"
rm -rf "$fixture/coverage"
"$dg" test --no-pub -j "$JOBS" --coverage test/alpha_test.dart >"$work/handoff.out" 2>"$work/handoff.err"
code=$?
if [[ $code -ne 0 ]] || ! grep -q 'handing the run to flutter test' "$work/handoff.err" || [[ $(grep -c 'handing the run' "$work/handoff.err") -ne 1 ]] ||
    [[ ! -f "$fixture/coverage/lcov.info" ]]; then
  bad "--coverage was not handed to flutter test (exit $code)"
fi
"$dg" test --no-pub -j "$JOBS" --bogus-flag test/alpha_test.dart >"$work/handoff-bad.out" 2>"$work/handoff-bad.err"
code=$?
if [[ $code -ne 64 ]] || ! grep -q 'handing the run to flutter test' "$work/handoff-bad.err"; then
  bad "an unknown flag did not get flutter's own usage error (exit $code, expected 64)"
fi

echo "== explicitly named empty directory runs the default suite as stock does"
named_pkg="$work/named-empty"
mkdir -p "$named_pkg/test/emptydir" "$named_pkg/build"
cp "$pkg/pubspec.yaml" "$named_pkg/pubspec.yaml"
cp -R "$pkg/.dart_tool" "$named_pkg/.dart_tool"
cp -R "$pkg/build/unit_test_assets" "$named_pkg/build/unit_test_assets"
cat > "$named_pkg/test/only_test.dart" <<'DART'
import 'package:flutter_test/flutter_test.dart';
void main() { test('default suite ran', () {}); }
DART
(cd "$named_pkg" && flutter test --no-pub -j "$JOBS" test/emptydir >"$work/emptydir.stock.out" 2>&1)
stock_code=$?
oom_guard "$stock_code" "empty named directory stock"
(cd "$named_pkg" && "$dg" test --no-pub -j "$JOBS" test/emptydir >"$work/emptydir.out" 2>"$work/emptydir.err")
code=$?
oom_guard "$code" "empty named directory runner"
if [[ $code -ne $stock_code ]] || ! grep -q 'handing the run to flutter test' "$work/emptydir.err" ||
    grep -q 'running [0-9]* test files' "$work/emptydir.err" || ! grep -q 'default suite ran' "$work/emptydir.out"; then
  bad "empty named directory: runner exit $code, stock exit $stock_code; expected a hand-off that runs the default suite"
fi

echo "== compile error for a missing import"
printf "import 'nonexistent.dart';\nvoid main() {}\n" > "$fixture/test/compile_error_test.dart"
flutter test --no-pub -j "$JOBS" test/compile_error_test.dart >"$work/compile.stock.out" 2>&1
stock_code=$?
"$dg" test --no-pub -j "$JOBS" test/compile_error_test.dart >"$work/compile.runner.out" 2>"$work/compile.runner.err"
runner_code=$?
if [[ $stock_code -ne 1 || $runner_code -ne $stock_code ]] ||
    grep -q 'handing the run to flutter test' "$work/compile.runner.err" ||
    ! grep -q 'Failed to load' "$work/compile.runner.out" ||
    ! grep -q 'Error:.*nonexistent.dart' "$work/compile.runner.out" ||
    grep -q 'running [0-9]* test files' "$work/compile.runner.err" || tester_alive; then
  bad "compile error: stock=$stock_code runner=$runner_code, expected native exit 1 with Failed to load and error before testers start"
fi

if [[ $fail -eq 0 ]]; then echo "REGRESSION PASS"; else echo "REGRESSION FAILED"; fi
exit "$fail"
