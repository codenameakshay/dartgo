package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Stock's error after each failed compile, verbatim from a flutter 3.50.1 run.
const stockCompilerExitStack = "package:flutter_tools/src/base/common.dart 36:3  throwToolExit\npackage:flutter_tools/src/compile.dart 1029:11   DefaultResidentCompiler._compile.<fn>\ndart:async/future_impl.dart 961:45               Future._propagateToListeners.handleValueCallback\ndart:async/future_impl.dart 990:13               Future._propagateToListeners\ndart:async/future_impl.dart 874:9                Future._propagateToListeners\ndart:async/future_impl.dart 732:5                Future._completeWithValue\ndart:async/future_impl.dart 816:7                Future._asyncCompleteWithValue.<fn>\ndart:async/zone.dart 474:14                      Zone.runGuarded\ndart:async/zone.dart 604:18                      Zone.bindCallbackGuarded.<fn>\ndart:async/schedule_microtask.dart 40:35         _microtaskLoop\ndart:async/schedule_microtask.dart 49:5          _startMicrotaskLoop\ndart:isolate-patch/isolate_patch.dart 127:13     _runPendingImmediateCallback\ndart:isolate-patch/isolate_patch.dart 193:5      _RawReceivePort._handleMessage\n"

type compileExitRun struct {
	r                     *runner
	stdout, stderr, jsonW bytes.Buffer
	files                 map[string]string
}

// newCompileExitRun makes a runner whose explicit paths, in this order, are
// the given test files, and feeds the broken ones (a subset of names) through
// emitCompileFailure in sorted order, as dartgo compiles them.
func newCompileExitRun(t *testing.T, reporter string, paths []string, broken ...string) *compileExitRun {
	t.Helper()
	root := t.TempDir()
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	c := &compileExitRun{files: map[string]string{}}
	for _, name := range paths {
		p := filepath.Join(root, "test", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("void main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		c.files[name] = p
	}
	args := make([]string, len(paths))
	for i, name := range paths {
		args[i] = "test/" + name
	}
	c.r = &runner{
		opts:      Options{Root: root, Paths: args, Out: &c.stdout, Err: &c.stderr, Reporter: reporter},
		startedAt: time.Now(),
		merger:    NewJSONMerger(&c.jsonW),
		live:      newLiveReporter(&c.stdout, reporter, true, "", new(bool)),
		timing:    map[string]float64{},
	}
	for _, name := range broken {
		c.r.emitCompileFailure(cachedCompileFailure{
			Path:        c.files[name],
			Diagnostics: "test/" + name + ":2:8: Error: broken " + name + "\nimport 'x';\n       ^",
		})
	}
	c.r.writeCompileDiagnostics()
	if err := c.r.merger.Finish(c.r.report.OK(), 10); err != nil {
		t.Fatal(err)
	}
	c.r.live.Finish(&c.r.report)
	return c
}

type jsonError struct{ test, err, stack string }

func (c *compileExitRun) jsonErrors(t *testing.T) []jsonError {
	t.Helper()
	names := map[int]string{}
	var out []jsonError
	for _, line := range strings.Split(strings.TrimSpace(c.jsonW.String()), "\n") {
		var e struct {
			Type string `json:"type"`
			Test *struct {
				ID   int
				Name string
			}
			TestID     int    `json:"testID"`
			Error      string `json:"error"`
			StackTrace string `json:"stackTrace"`
			IsFailure  bool   `json:"isFailure"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		switch e.Type {
		case "testStart":
			names[e.Test.ID] = e.Test.Name
		case "error":
			if e.IsFailure {
				t.Fatalf("error event has isFailure true: %s", line)
			}
			out = append(out, jsonError{names[e.TestID], e.Error, e.StackTrace})
		}
	}
	st := NewShardState()
	if err := st.ReadEventsStrict(bytes.NewReader(c.jsonW.Bytes())); err != nil {
		t.Fatalf("merged JSON invalid: %v\n%s", err, c.jsonW.String())
	}
	return out
}

func (c *compileExitRun) exitErrors(t *testing.T) []string {
	var tests []string
	for _, e := range c.jsonErrors(t) {
		if e.err == compilerExitError {
			if e.stack != stockCompilerExitStack {
				t.Fatalf("stackTrace = %q, want stock's", e.stack)
			}
			tests = append(tests, e.test)
		}
	}
	return tests
}

func TestCompileFailureDiagnosticsGoToStderrInStockOrder(t *testing.T) {
	c := newCompileExitRun(t, "expanded", []string{"c_test.dart", "a_test.dart", "b_test.dart"}, "a_test.dart", "c_test.dart")
	want := "test/c_test.dart:2:8: Error: broken c_test.dart\nimport 'x';\n       ^\n" +
		"test/a_test.dart:2:8: Error: broken a_test.dart\nimport 'x';\n       ^\n"
	if got := c.stderr.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestCompilerExitErrorsWhenFirstStockFileIsBroken(t *testing.T) {
	// Stock compiles c first; dartgo reports b before it, so b's error waits.
	c := newCompileExitRun(t, "expanded", []string{"c_test.dart", "a_test.dart", "b_test.dart"}, "b_test.dart", "c_test.dart")
	first := "loading " + c.files["c_test.dart"]
	if got := c.exitErrors(t); len(got) != 2 || got[0] != first || got[1] != first {
		t.Fatalf("compiler exit errors on %q, want 2 on %q", got, first)
	}
	if strings.Count(c.stdout.String(), "  Error: The Dart compiler exited unexpectedly.\n  package:flutter_tools/src/base/common.dart 36:3  throwToolExit\n") != 2 {
		t.Fatalf("expanded output lacks 2 compiler exit errors:\n%s", c.stdout.String())
	}
	assertTwoLoadFailures(t, c)
}

func TestNoCompilerExitErrorsWhenFirstStockFileCompiles(t *testing.T) {
	c := newCompileExitRun(t, "expanded", []string{"a_test.dart", "b_test.dart", "c_test.dart"}, "b_test.dart", "c_test.dart")
	if got := c.exitErrors(t); len(got) != 0 {
		t.Fatalf("compiler exit errors on %q, want none", got)
	}
	if strings.Contains(c.stdout.String(), compilerExitError) {
		t.Fatalf("output has a compiler exit error:\n%s", c.stdout.String())
	}
	assertTwoLoadFailures(t, c)
}

func assertTwoLoadFailures(t *testing.T, c *compileExitRun) {
	t.Helper()
	if c.r.report.OK() {
		t.Fatal("report OK with broken files")
	}
	failed := 0
	for _, res := range c.r.report.Results {
		if res.Failed() {
			failed++
		}
	}
	if len(c.r.report.Results) != 2 || failed != 2 {
		t.Fatalf("results = %+v, want 2 failed load tests", c.r.report.Results)
	}
	out := c.stdout.String()
	tail := out[strings.LastIndex(out, "Some tests failed."):]
	want := "Some tests failed.\n\nFailing tests:\n  " + c.files["b_test.dart"] + ": loading " + c.files["b_test.dart"] +
		"\n  " + c.files["c_test.dart"] + ": loading " + c.files["c_test.dart"] + "\n"
	if tail != want || !strings.Contains(out, "+0 -2: Some tests failed.") {
		t.Fatalf("closing output = %q, want %q with -2", out, want)
	}
}

func TestCompilerExitErrorRendersAfterCompletionInEveryReporter(t *testing.T) {
	for _, reporter := range []string{"compact", "github"} {
		c := newCompileExitRun(t, reporter, []string{"b_test.dart", "a_test.dart"}, "b_test.dart")
		if got := c.exitErrors(t); len(got) != 1 {
			t.Fatalf("%s: compiler exit errors %q, want 1", reporter, got)
		}
		out := c.stdout.String()
		if strings.Count(out, compilerExitError) != 1 {
			t.Fatalf("%s: want one compiler exit error:\n%s", reporter, out)
		}
		if reporter == "github" && !strings.Contains(out, "::group::❌ loading "+c.files["b_test.dart"]+" (failed after test completion)\n"+compilerExitError+"\n") {
			t.Fatalf("github output lacks the after-completion group:\n%s", out)
		}
		if reporter == "github" && !strings.Contains(out, "0 tests passed, 1 failed.") {
			t.Fatalf("github counts changed:\n%s", out)
		}
	}
}

type fakeRunFixture struct {
	root       string
	files      map[string]string
	compileLog string
}

func (f *fakeRunFixture) compileCalls(t *testing.T) int {
	t.Helper()
	b, err := os.ReadFile(f.compileLog)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

func newFakeRunFixture(t *testing.T, testSources map[string]string) *fakeRunFixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake Flutter SDK uses POSIX shell scripts")
	}
	base := t.TempDir()
	if canonical, err := filepath.EvalSymlinks(base); err == nil {
		base = canonical
	}
	flutterRoot := filepath.Join(base, "flutter")
	appRoot := filepath.Join(base, "app")
	cacheHome := filepath.Join(base, "xdg-cache")
	t.Setenv("FLUTTER_ROOT", flutterRoot)
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	t.Setenv("HOME", base)
	t.Setenv("DARTGO_TEST_TESTER_EXIT", "")
	t.Setenv("DARTGO_TEST_ON_COMPILE", "")
	t.Setenv("DARTGO_TEST_CRASH_FILE", "")

	engine := HostEngineDir(runtime.GOOS, runtime.GOARCH)
	dartAOT := filepath.Join(flutterRoot, "bin", "cache", "dart-sdk", "bin", "dartaotruntime")
	frontend := filepath.Join(flutterRoot, "bin", "cache", "dart-sdk", "bin", "snapshots", "frontend_server_aot.dart.snapshot")
	platformDir := filepath.Join(flutterRoot, "bin", "cache", "artifacts", "engine", "common", "flutter_patched_sdk")
	tester := filepath.Join(flutterRoot, "bin", "cache", "artifacts", "engine", engine, "flutter_tester")
	toolsPC := filepath.Join(flutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
	rootDep := filepath.Join(flutterRoot, "root_dep.dart")
	compileLog := filepath.Join(base, "compile.log")

	for _, dir := range []string{
		filepath.Dir(dartAOT),
		filepath.Dir(frontend),
		platformDir,
		filepath.Dir(tester),
		filepath.Dir(toolsPC),
		filepath.Join(appRoot, ".dart_tool"),
		filepath.Join(appRoot, "build", "unit_test_assets"),
		filepath.Join(appRoot, "test"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for p, body := range map[string]string{
		frontend: "snap",
		filepath.Join(platformDir, "platform_strong.dill"): "platform",
		toolsPC:                                `{"configVersion":2,"packages":[]}`,
		rootDep:                                "void dep() {}\n",
		filepath.Join(appRoot, "pubspec.yaml"): "name: app\n",
		filepath.Join(appRoot, ".dart_tool", "package_config.json"):        `{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.0"}]}`,
		filepath.Join(flutterRoot, "bin", "cache", "flutter.version.json"): `{"frameworkVersion":"3.50.1","channel":"stable","repositoryUrl":"https://example.invalid","frameworkRevision":"1234567890abcdef","engineRevision":"abcdef1234567890","dartSdkVersion":"3.14.0"}`,
	} {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fakeFrontend := fmt.Sprintf(`#!/bin/sh
set -eu
dill=
while [ "$#" -gt 0 ]; do
  arg=$1; shift
  case "$arg" in
    --output-dill) dill=$1; shift ;;
  esac
done
compile_script() {
  script=$1
  base=$(basename "$script")
  if [ "$base" = "root.dart" ]; then
    printf 'root-dill' > "$dill"
    printf 'result k1\nk1\n+file://%s\nk1 %%s 0\n' "$dill"
    return
  fi
  printf '%%s\n' "$base" >> %q
  errs=0
  diags=
  deps=
  for tf in $(grep " as test" "$script" | sed "s/.*'file:\/\/\([^']*\)'.*/\1/"); do
    if [ -n "${DARTGO_TEST_CRASH_FILE:-}" ] && [ "$tf" = "$DARTGO_TEST_CRASH_FILE" ]; then
      echo 'fatal compiler crash' >&2
      exit 137
    fi
    if grep -q "// BROKEN" "$tf" 2>/dev/null; then
      errs=$((errs + 1))
      bn=$(basename "$tf")
      if [ -n "$diags" ]; then
        diags="${diags}
"
      fi
      diags="${diags}test/${bn}:2:8: Error: broken ${bn}"
    else
      deps="${deps}+file://${tf}
"
    fi
  done
  if [ -n "${DARTGO_TEST_ON_COMPILE:-}" ] && [ -x "$DARTGO_TEST_ON_COMPILE" ]; then
    "$DARTGO_TEST_ON_COMPILE" "$script"
  fi
  if [ "$errs" -gt 0 ]; then
    printf 'result k2\n%%s\nk2\nk2 %%s %%d\n' "$diags" "$dill" "$errs"
  else
    printf 'child-dill' > "$dill"
    printf 'result k2\nk2\n%%sk2 %%s 0\n' "$deps" "$dill"
  fi
}
while IFS= read -r line; do
  case "$line" in
    compile\ *)
      uri=$(printf '%%s\n' "$line" | awk '{print $2}')
      compile_script "${uri#file://}"
      ;;
    recompile\ *)
      uri=$(printf '%%s\n' "$line" | awk '{print $2}')
      key=$(printf '%%s\n' "$line" | awk '{print $3}')
      while IFS= read -r sub; do
        [ "$sub" = "$key" ] && break
      done
      compile_script "${uri#file://}"
      ;;
    quit)
      exit 0
      ;;
  esac
done
`, rootDep, compileLog)
	if err := os.WriteFile(dartAOT, []byte(fakeFrontend), 0o755); err != nil {
		t.Fatal(err)
	}

	fakeTester := `#!/bin/sh
set -eu
if [ -n "${DARTGO_TEST_TESTER_EXIT:-}" ]; then
  exit "$DARTGO_TEST_TESTER_EXIT"
fi
if [ -n "${DARTGO_PRESTART+x}" ]; then
  # Prestarted: wait for the go line; end of input means no work.
  read -r _ || exit 0
fi
events="${DARTGO_TEST_SPEC%.spec.json}.events.jsonl"
: > "$events"
sid=0
tid=1
for p in $(tr ',"[]{}' '\n' < "$DARTGO_TEST_SPEC" | grep '\.dart$' | grep -v '/child[0-9]*\.dart$'); do
  gid=$((tid + 1))
  test_id=$((tid + 2))
  printf '{"suite":{"id":%d,"platform":"vm","path":"%s"},"type":"suite","time":1}\n' "$sid" "$p" >> "$events"
  printf '{"test":{"id":%d,"name":"loading %s","suiteID":%d,"groupIDs":[]},"type":"testStart","time":1}\n' "$tid" "$p" "$sid" >> "$events"
  printf '{"testID":%d,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":2}\n' "$tid" >> "$events"
  printf '{"group":{"id":%d,"suiteID":%d,"parentID":null,"name":"","testCount":1},"type":"group","time":2}\n' "$gid" "$sid" >> "$events"
  printf '{"test":{"id":%d,"name":"passes","suiteID":%d,"groupIDs":[%d]},"type":"testStart","time":3}\n' "$test_id" "$sid" "$gid" >> "$events"
  printf '{"testID":%d,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":4}\n' "$test_id" >> "$events"
  sid=$((sid + 10))
  tid=$((tid + 10))
done
printf '{"success":true,"type":"done","time":5}\n' >> "$events"
`
	if err := os.WriteFile(tester, []byte(fakeTester), 0o755); err != nil {
		t.Fatal(err)
	}

	files := make(map[string]string, len(testSources))
	for name, src := range testSources {
		p := filepath.Join(appRoot, "test", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		files[name] = p
	}
	time.Sleep(25 * time.Millisecond)
	return &fakeRunFixture{root: appRoot, files: files, compileLog: compileLog}
}

func TestRunDoesNotWriteCompileDiagnosticsOnSetupFailedHandoff(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"bad_test.dart":  "// BROKEN\nvoid main() {}\n",
		"good_test.dart": "void main() {}\n",
	})
	t.Setenv("DARTGO_TEST_TESTER_EXIT", "64")
	var out, errOut bytes.Buffer
	_, err := Run(context.Background(), Options{
		Root:      fx.root,
		Paths:     []string{"test/bad_test.dart", "test/good_test.dart"},
		Jobs:      1,
		ChunkSize: 1,
		Out:       &out,
		Err:       &errOut,
		Reporter:  "expanded",
	})
	var pre *PreflightError
	if !errors.As(err, &pre) {
		t.Fatalf("Run() err = %v, want *PreflightError for setupFailed handoff", err)
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr received compile diagnostics before handoff to flutter test:\n%s", errOut.String())
	}
}

func TestWriteCompileDiagnosticsIsIdempotent(t *testing.T) {
	c := newCompileExitRun(t, "expanded", []string{"a_test.dart"}, "a_test.dart")
	before := c.stderr.String()
	c.r.writeCompileDiagnostics()
	if got := c.stderr.String(); got != before {
		t.Fatalf("second writeCompileDiagnostics duplicated stderr:\nbefore: %q\nafter:  %q", before, got)
	}
}

func TestStockCompileOrderMatchesDiscoverThroughSymlinkedRoot(t *testing.T) {
	base := t.TempDir()
	physical := filepath.Join(base, "physical")
	if err := os.MkdirAll(filepath.Join(physical, "test"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a_test.dart", "b_test.dart"} {
		if err := os.WriteFile(filepath.Join(physical, "test", name), []byte("void main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(physical, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	args := []string{"test/b_test.dart", "test/a_test.dart"}
	files, err := Discover(alias, args)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut, jsonW bytes.Buffer
	r := &runner{
		opts:      Options{Root: alias, Paths: args, Out: &out, Err: &errOut, Reporter: "expanded"},
		startedAt: time.Now(),
		merger:    NewJSONMerger(&jsonW),
		live:      newLiveReporter(&out, "expanded", true, "", new(bool)),
		timing:    map[string]float64{},
	}
	for _, f := range files {
		if strings.HasSuffix(f.Path, "b_test.dart") {
			r.emitCompileFailure(cachedCompileFailure{Path: f.Path, Diagnostics: "test/b_test.dart:1:1: Error: broken"})
		}
	}
	r.writeCompileDiagnostics()
	if err := r.merger.Finish(r.report.OK(), 10); err != nil {
		t.Fatal(err)
	}
	r.live.Finish(&r.report)
	if !strings.Contains(errOut.String(), "Error: broken") {
		t.Fatalf("symlinked root dropped stderr diagnostics: %q", errOut.String())
	}
	if !strings.Contains(out.String(), compilerExitError) {
		t.Fatalf("symlinked root dropped compiler exit error:\n%s", out.String())
	}
}

func TestRunUsesDiscoveryStockOrderEvenIfTreeChangesDuringCompile(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"b_test.dart": "// BROKEN\nvoid main() {}\n",
	})
	// After diagnosing b_test.dart, replace it with a different file in test/.
	// A second stockPaths walk in noteCompilerExit would see only the new file
	// as stockFirst and drop b_test.dart's compiler exit error.
	marker := filepath.Join(fx.root, ".hook-ran")
	hook := filepath.Join(fx.root, "hook.sh")
	added := filepath.Join(fx.root, "test", "000_added_test.dart")
	hookBody := fmt.Sprintf("#!/bin/sh\nif [ ! -f %q ]; then\n  : > %q\n  rm -f %q\n  printf 'void main() {}\\n' > %q\nfi\n",
		marker, marker, fx.files["b_test.dart"], added)
	if err := os.WriteFile(hook, []byte(hookBody), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_TEST_ON_COMPILE", hook)

	var out, errOut, jsonW bytes.Buffer
	rep, err := Run(context.Background(), Options{
		Root:      fx.root,
		Jobs:      1,
		ChunkSize: 10,
		Out:       &out,
		Err:       &errOut,
		JSON:      []io.Writer{&jsonW},
		Reporter:  "expanded",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if rep.OK() {
		t.Fatal("report should fail when files do not compile")
	}
	if !strings.Contains(errOut.String(), "broken b_test.dart") {
		t.Fatalf("stderr lost diagnostic after tree changed during compile:\n%s", errOut.String())
	}
	if got := strings.Count(out.String(), compilerExitError); got != 1 {
		t.Fatalf("got %d compiler exit errors, want 1:\n%s", got, out.String())
	}
}

func TestWriteCompileDiagnosticsFallsBackWhenPathNotInOrder(t *testing.T) {
	var errOut bytes.Buffer
	r := compileFailureRunner(&errOut)
	r.emitCompileFailure(cachedCompileFailure{
		Path:        "/nonexistent/test/bad_test.dart",
		Diagnostics: "test/bad_test.dart:1:1: Error: orphaned",
	})
	r.writeCompileDiagnostics()
	if got, want := errOut.String(), "test/bad_test.dart:1:1: Error: orphaned\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestCompileOnlyFailFastStopsAndDoesNotHandOff(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "// BROKEN\nvoid main() {}\n",
		"b_test.dart": "// BROKEN\nvoid main() {}\n",
	})
	var out, errOut bytes.Buffer
	rep, err := Run(context.Background(), Options{
		Root:        fx.root,
		Paths:       []string{"test/a_test.dart", "test/b_test.dart"},
		Jobs:        1,
		ChunkSize:   1,
		CompileOnly: true,
		FailFast:    true,
		Out:         &out,
		Err:         &errOut,
	})
	if err != nil {
		t.Fatalf("CompileOnly + FailFast returned error %v (would hand off to flutter test)", err)
	}
	if rep == nil || rep.OK() {
		t.Fatalf("CompileOnly + FailFast report = %+v, want failing report", rep)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("CompileOnly + FailFast emitted %d results, want 1: %+v", len(rep.Results), rep.Results)
	}
	if strings.Count(errOut.String(), "Compilation failed for testPath=") != 1 {
		t.Fatalf("CompileOnly + FailFast stderr should have 1 failure:\n%s", errOut.String())
	}
}

func TestCompileOnlyFatalAfterFailureDoesNotHandOff(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "// BROKEN\nvoid main() {}\n",
		"b_test.dart": "void main() {}\n",
	})
	t.Setenv("DARTGO_TEST_CRASH_FILE", fx.files["b_test.dart"])
	var out, errOut bytes.Buffer
	_, err := Run(context.Background(), Options{
		Root:        fx.root,
		Paths:       []string{"test/a_test.dart", "test/b_test.dart"},
		Jobs:        1,
		ChunkSize:   1,
		CompileOnly: true,
		Out:         &out,
		Err:         &errOut,
	})
	if err == nil {
		t.Fatal("expected fatal compile error")
	}
	var pre *PreflightError
	if errors.As(err, &pre) {
		t.Fatalf("CompileOnly wrapped fatal error in PreflightError after emitting failure to stderr: %v", err)
	}
}

func TestShardStateResultsDoesNotAliasErrorsSlice(t *testing.T) {
	st := NewShardState()
	for _, line := range []string{
		`{"suite":{"id":0,"platform":"vm","path":"/p/a_test.dart"},"type":"suite","time":0}`,
		`{"test":{"id":1,"name":"loading /p/a_test.dart","suiteID":0,"groupIDs":[]},"type":"testStart","time":0}`,
		`{"testID":1,"error":"err1","stackTrace":"","isFailure":false,"type":"error","time":0}`,
		`{"testID":1,"error":"err2","stackTrace":"","isFailure":false,"type":"error","time":0}`,
		`{"testID":1,"error":"err3","stackTrace":"","isFailure":false,"type":"error","time":0}`,
		`{"testID":1,"result":"error","skipped":false,"hidden":false,"type":"testDone","time":0}`,
	} {
		st.Feed([]byte(line))
	}
	res := st.Results(nil)
	res[0].Errors = append(res[0].Errors, TestError{Message: "from-caller"})
	st.Feed([]byte(`{"testID":1,"error":"from-shard","stackTrace":"","isFailure":false,"type":"error","time":1}`))
	if got := res[0].Errors[3].Message; got != "from-caller" {
		t.Fatalf("ShardState.Feed overwrote caller's Results slice: got %q, want %q", got, "from-caller")
	}
}

func TestConcurrentEmitCompileFailureIsRaceFree(t *testing.T) {
	root := t.TempDir()
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	names := []string{"c_test.dart", "a_test.dart", "b_test.dart", "d_test.dart"}
	files := map[string]string{}
	args := make([]string, len(names))
	for i, name := range names {
		p := filepath.Join(root, "test", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("void main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files[name] = p
		args[i] = "test/" + name
	}
	var out, errOut, jsonW bytes.Buffer
	r := &runner{
		opts:      Options{Root: root, Paths: args, Out: &out, Err: &errOut, Reporter: "expanded"},
		startedAt: time.Now(),
		merger:    NewJSONMerger(&jsonW),
		live:      newLiveReporter(&out, "expanded", true, "", new(bool)),
		timing:    map[string]float64{},
	}
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			r.emitCompileFailure(cachedCompileFailure{
				Path:        files[name],
				Diagnostics: "test/" + name + ":1:1: Error: broken " + name,
			})
		}(name)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 20 {
			_ = r.totals()
		}
	}()
	wg.Wait()
	r.writeCompileDiagnostics()
	if err := r.merger.Finish(r.report.OK(), 10); err != nil {
		t.Fatal(err)
	}
	r.live.Finish(&r.report)

	st := NewShardState()
	if err := st.ReadEventsStrict(bytes.NewReader(jsonW.Bytes())); err != nil {
		t.Fatalf("merged JSON invalid: %v\n%s", err, jsonW.String())
	}
	if n := strings.Count(out.String(), compilerExitError); n != len(names) {
		t.Fatalf("got %d compiler exit errors, want %d", n, len(names))
	}
	wantStderr := "test/c_test.dart:1:1: Error: broken c_test.dart\n" +
		"test/a_test.dart:1:1: Error: broken a_test.dart\n" +
		"test/b_test.dart:1:1: Error: broken b_test.dart\n" +
		"test/d_test.dart:1:1: Error: broken d_test.dart\n"
	if got := errOut.String(); got != wantStderr {
		t.Fatalf("stderr = %q, want %q", got, wantStderr)
	}
}

func TestRunCompileExitsFreshAndWarmErrorCacheReplay(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
		"b_test.dart": "// BROKEN\nvoid main() {}\n",
		"c_test.dart": "// BROKEN\nvoid main() {}\n",
	})
	runOnce := func(paths []string, chunkSize int) (stdout, stderr, jsonStr string, rep *Report) {
		t.Helper()
		var out, errOut, jsonW bytes.Buffer
		r, err := Run(context.Background(), Options{
			Root:      fx.root,
			Paths:     paths,
			Jobs:      2,
			ChunkSize: chunkSize,
			Out:       &out,
			Err:       &errOut,
			JSON:      []io.Writer{&jsonW},
			Reporter:  "expanded",
		})
		if err != nil {
			t.Fatalf("Run(%v) error = %v", paths, err)
		}
		st := NewShardState()
		if err := st.ReadEventsStrict(bytes.NewReader(jsonW.Bytes())); err != nil {
			t.Fatalf("Run(%v) invalid merged JSON: %v\n%s", paths, err, jsonW.String())
		}
		return out.String(), errOut.String(), jsonW.String(), r
	}

	// Run 1: fresh pipelined multi-chunk compile, first stock file (c) is broken.
	// Run 2: warm all-cached error-partition cache replay (0 compiles).
	pathsFirstBroken := []string{"test/c_test.dart", "test/a_test.dart", "test/b_test.dart"}
	wantStderr := "test/c_test.dart:2:8: Error: broken c_test.dart\ntest/b_test.dart:2:8: Error: broken b_test.dart\n"
	var afterFresh int
	for i, label := range []string{"fresh-pipelined", "warm-all-cached"} {
		out, errStr, jsonStr, rep := runOnce(pathsFirstBroken, 1)
		if i == 0 {
			afterFresh = fx.compileCalls(t)
			if afterFresh == 0 {
				t.Fatal("fresh run did not invoke the compiler")
			}
		} else if got := fx.compileCalls(t); got != afterFresh {
			t.Fatalf("warm run compiled again: %d calls vs %d after fresh", got, afterFresh)
		}
		if rep.OK() {
			t.Fatalf("%s: report unexpectedly OK", label)
		}
		if errStr != wantStderr {
			t.Fatalf("%s: stderr = %q, want %q", label, errStr, wantStderr)
		}
		if got := strings.Count(out, compilerExitError); got != 2 {
			t.Fatalf("%s: got %d compiler exit errors, want 2:\n%s", label, got, out)
		}
		if !strings.Contains(out, "+1 -2: Some tests failed.") {
			t.Fatalf("%s: counts changed:\n%s", label, out)
		}
		if !strings.Contains(jsonStr, `"success":false`) {
			t.Fatalf("%s: JSON done.success is not false:\n%s", label, jsonStr)
		}
	}

	// Run 3: warm cache hit with reversed Paths so compiling a_test.dart is first.
	pathsFirstGood := []string{"test/a_test.dart", "test/b_test.dart", "test/c_test.dart"}
	out, errStr, _, rep := runOnce(pathsFirstGood, 1)
	if got := fx.compileCalls(t); got != afterFresh {
		t.Fatalf("reversed warm run missed error-partition cache: %d calls vs %d", got, afterFresh)
	}
	if rep.OK() {
		t.Fatal("reversed warm run unexpectedly OK")
	}
	wantReversedStderr := "test/b_test.dart:2:8: Error: broken b_test.dart\ntest/c_test.dart:2:8: Error: broken c_test.dart\n"
	if errStr != wantReversedStderr {
		t.Fatalf("reversed warm stderr = %q, want %q", errStr, wantReversedStderr)
	}
	if strings.Contains(out, compilerExitError) {
		t.Fatalf("reversed warm run emitted compiler exit error although first stock file compiled:\n%s", out)
	}
}

func TestRunFailFastStopsEarlyOnCompileFailures(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "// BROKEN\nvoid main() {}\n",
		"b_test.dart": "// BROKEN\nvoid main() {}\n",
	})
	for _, label := range []string{"fresh", "warm"} {
		var out, errOut, jsonW bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:      fx.root,
			Paths:     []string{"test/a_test.dart", "test/b_test.dart"},
			Jobs:      1,
			ChunkSize: 1,
			FailFast:  true,
			Out:       &out,
			Err:       &errOut,
			JSON:      []io.Writer{&jsonW},
			Reporter:  "expanded",
		})
		if err != nil {
			t.Fatalf("%s: Run() error = %v", label, err)
		}
		if rep.OK() || len(rep.Results) != 1 {
			t.Fatalf("%s: FailFast results = %+v, want 1 failure", label, rep.Results)
		}
		wantStderr := "test/a_test.dart:2:8: Error: broken a_test.dart\n"
		if errOut.String() != wantStderr {
			t.Fatalf("%s: FailFast stderr = %q, want %q", label, errOut.String(), wantStderr)
		}
		if got := strings.Count(out.String(), compilerExitError); got != 1 {
			t.Fatalf("%s: FailFast got %d compiler exit errors, want 1:\n%s", label, got, out.String())
		}
	}
}

func TestCompileExitEdgeStatesAndPathForms(t *testing.T) {
	t.Run("no compile failures writes no stderr", func(t *testing.T) {
		fx := newFakeRunFixture(t, map[string]string{
			"a_test.dart": "void main() {}\n",
			"b_test.dart": "void main() {}\n",
		})
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:     fx.root,
			Jobs:     1,
			Out:      &out,
			Err:      &errOut,
			Reporter: "expanded",
		})
		if err != nil || !rep.OK() {
			t.Fatalf("Run() = %+v, %v; want clean pass", rep, err)
		}
		if errOut.Len() != 0 {
			t.Fatalf("unexpected stderr on clean run: %q", errOut.String())
		}
	})

	t.Run("all files broken fresh and warm", func(t *testing.T) {
		fx := newFakeRunFixture(t, map[string]string{
			"a_test.dart": "// BROKEN\nvoid main() {}\n",
			"b_test.dart": "// BROKEN\nvoid main() {}\n",
		})
		paths := []string{"test/b_test.dart", "test/a_test.dart"}
		wantStderr := "test/b_test.dart:2:8: Error: broken b_test.dart\ntest/a_test.dart:2:8: Error: broken a_test.dart\n"
		var afterFresh int
		for i, label := range []string{"fresh", "warm"} {
			var out, errOut, jsonW bytes.Buffer
			rep, err := Run(context.Background(), Options{
				Root:     fx.root,
				Paths:    paths,
				Jobs:     1,
				Out:      &out,
				Err:      &errOut,
				JSON:     []io.Writer{&jsonW},
				Reporter: "expanded",
			})
			if err != nil || rep.OK() {
				t.Fatalf("%s: Run() = %+v, %v; want failing report", label, rep, err)
			}
			if i == 0 {
				afterFresh = fx.compileCalls(t)
			} else if got := fx.compileCalls(t); got != afterFresh {
				t.Fatalf("warm all-broken run missed cache: %d vs %d", got, afterFresh)
			}
			if errOut.String() != wantStderr {
				t.Fatalf("%s: stderr = %q, want %q", label, errOut.String(), wantStderr)
			}
			if got := strings.Count(out.String(), compilerExitError); got != 2 {
				t.Fatalf("%s: got %d compiler exit errors, want 2:\n%s", label, got, out.String())
			}
			if !strings.Contains(out.String(), "+0 -2: Some tests failed.") {
				t.Fatalf("%s: counts changed:\n%s", label, out.String())
			}
		}
	})

	t.Run("first stock file missing emits stderr without compiler exit error", func(t *testing.T) {
		fx := newFakeRunFixture(t, map[string]string{
			"b_test.dart": "// BROKEN\nvoid main() {}\n",
		})
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:     fx.root,
			Paths:    []string{"test/missing_test.dart", "test/b_test.dart"},
			Jobs:     1,
			Out:      &out,
			Err:      &errOut,
			Reporter: "expanded",
		})
		if err != nil || rep.OK() {
			t.Fatalf("Run() = %+v, %v; want failing report", rep, err)
		}
		if got, want := errOut.String(), "test/b_test.dart:2:8: Error: broken b_test.dart\n"; got != want {
			t.Fatalf("stderr = %q, want %q", got, want)
		}
		if strings.Contains(out.String(), compilerExitError) {
			t.Fatalf("missing first file emitted compiler exit error:\n%s", out.String())
		}
	})

	t.Run("duplicate file and file-before-dir deduplicate in stock order while Discover stays sorted", func(t *testing.T) {
		root := t.TempDir()
		if canonical, err := filepath.EvalSymlinks(root); err == nil {
			root = canonical
		}
		for _, name := range []string{"a_test.dart", "z_test.dart"} {
			p := filepath.Join(root, "test", name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("void main() {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		args := []string{"test/z_test.dart", "test/z_test.dart", "test"}
		files, order, first, err := discoverWithOrder(root, args)
		if err != nil {
			t.Fatal(err)
		}
		aPath := filepath.Join(root, "test", "a_test.dart")
		zPath := filepath.Join(root, "test", "z_test.dart")
		if len(files) != 2 || files[0].Path != aPath || files[1].Path != zPath {
			t.Fatalf("Discover order changed: %+v", files)
		}
		if len(order) != 2 || order[0] != zPath || order[1] != aPath || first != zPath {
			t.Fatalf("stockOrder = %v, first = %q; want [%s %s], %s", order, first, zPath, aPath, zPath)
		}
		if err := CheckSelection(root, []string{"test/z_missing_test.dart", "test/a_missing_test.dart"}); err == nil || !strings.Contains(err.Error(), "a_missing_test.dart") {
			t.Fatalf("CheckSelection did not stay sorted: %v", err)
		}
	})
}

func TestAssetsFailureAfterCompileStartIsPreflightWithoutOutput(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	var out, errOut bytes.Buffer
	_, err := Run(context.Background(), Options{
		Root:     fx.root,
		Paths:    []string{"test/a_test.dart"},
		Jobs:     1,
		Reporter: "expanded",
		Out:      &out,
		Err:      &errOut,
		AssetsReady: func() error {
			// The chunk compile starts before Run waits for the assets.
			for range 500 {
				if fx.compileCalls(t) > 0 {
					return errors.New("asset build failed")
				}
				time.Sleep(10 * time.Millisecond)
			}
			return errors.New("chunk compile never started")
		},
	})
	var pre *PreflightError
	if !errors.As(err, &pre) || pre.Error() != "asset build failed" {
		t.Fatalf("err = %v, want PreflightError(asset build failed)", err)
	}
	if out.Len() != 0 || errOut.Len() != 0 {
		t.Fatalf("output before hand-off: stdout %q stderr %q", out.String(), errOut.String())
	}
}
