package testrunner

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
