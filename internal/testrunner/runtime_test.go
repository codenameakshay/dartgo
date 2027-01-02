//go:build unix

package testrunner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func runtimeRunner(t *testing.T, tester string) *runner {
	t.Helper()
	dir := t.TempDir()
	return &runner{
		opts:   Options{Root: dir, IdleTimeout: 5 * time.Second, Err: &strings.Builder{}},
		env:    Env{Tester: tester},
		dir:    dir,
		dills:  []string{filepath.Join(dir, "child0.dill")},
		pc:     filepath.Join(dir, "package_config.json"),
		assets: dir,
		timing: map[string]float64{},
	}
}

func writeTester(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tester")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func eventsTester(t *testing.T, events string, exit int) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(src, []byte(events), 0o644); err != nil {
		t.Fatal(err)
	}
	return writeTester(t, fmt.Sprintf(`cat %q > "${DARTGO_TEST_SPEC%%%%.spec.json}.events.jsonl"
exit %d
`, src, exit))
}

func retryTester(t *testing.T, first, second string, firstExit int) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"first": first, "second": second} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return writeTester(t, fmt.Sprintf(`
events="${DARTGO_TEST_SPEC%%%%.spec.json}.events.jsonl"
case "$DARTGO_TEST_SPEC" in
  */tester-1.spec.json) cat %[1]q/first > "$events"; exit %[2]d ;;
  *) cat %[1]q/second > "$events"; exit 0 ;;
esac
`, dir, firstExit))
}

func completedEvents() string {
	return strings.Join([]string{
		`{"suite":{"id":0,"platform":"vm","path":"/p/a_test.dart"},"type":"suite","time":10}`,
		`{"test":{"id":1,"name":"loading /p/a_test.dart","suiteID":0},"type":"testStart","time":10}`,
		`{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":20}`,
		`{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":1},"type":"group","time":21}`,
		`{"test":{"id":3,"name":"passes","suiteID":0},"type":"testStart","time":22}`,
		`{"testID":3,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":23}`,
		`{"success":true,"type":"done","time":24}`,
	}, "\n") + "\n"
}

func TestRunJobRejectsNonzeroExitAfterSuccessfulDoneEvent(t *testing.T) {
	events := completedEvents()
	tester := eventsTester(t, events, 7)
	r := runtimeRunner(t, tester)
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, false)
	if r.report.Crashed != 1 || r.report.OK() {
		t.Fatalf("nonzero tester exit was accepted: crashes=%d report=%+v", r.report.Crashed, r.report)
	}
}

func TestRunJobRerunsExitZeroWithoutDoneDuringTeardown(t *testing.T) {
	events := strings.Replace(completedEvents(), `{"success":true,"type":"done","time":24}`,
		`{"test":{"id":4,"name":"(tearDownAll)","suiteID":0},"type":"testStart","time":24}`, 1)
	r := runtimeRunner(t, eventsTester(t, events, 0))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, true)
	if r.report.OK() || r.report.Crashed != 2 || len(r.report.Reruns) != 1 || len(r.report.Reruns[0].Files) != 1 {
		t.Fatalf("missing done or unfinished teardown was ignored: %+v", r.report)
	}
}

func TestRunJobRejectsConflictingReporterEvents(t *testing.T) {
	terminal := `{"success":true,"type":"done","time":24}`
	for _, event := range []string{
		`{"success":false,"type":"done","time":23}`,
		`{"testID":3,"result":"failure","skipped":false,"hidden":false,"type":"testDone","time":23}`,
		`{"group":{"id":2,"suiteID":0,"parentID":null,"testCount":0},"type":"group","time":23}`,
	} {
		t.Run(event, func(t *testing.T) {
			events := strings.Replace(completedEvents(), terminal, event+"\n"+terminal, 1)
			r := runtimeRunner(t, eventsTester(t, events, 0))
			r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, false)
			if r.report.OK() {
				t.Fatalf("conflicting reporter events produced a passing report: %+v", r.report)
			}
			if strings.Contains(event, `"result":"failure"`) &&
				!strings.Contains(strings.Join(Normalize(r.report.Results), "\n"), "passes\tfailure") {
				t.Fatalf("conflicting testDone erased the failure: %+v", r.report)
			}
		})
	}
}

func TestRunJobReportsFailureWithUnexpectedSuitePath(t *testing.T) {
	events := strings.Replace(completedEvents(), `{"success":true,"type":"done","time":24}`, strings.Join([]string{
		`{"suite":{"id":4,"path":"/p/alias_test.dart"},"type":"suite"}`,
		`{"test":{"id":5,"name":"failed outside selected paths","suiteID":4},"type":"testStart"}`,
		`{"testID":5,"result":"failure","type":"testDone"}`,
		`{"success":false,"type":"done","time":24}`,
	}, "\n"), 1)
	r := runtimeRunner(t, eventsTester(t, events, 1))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, false)
	if r.report.OK() || !strings.Contains(strings.Join(Normalize(r.report.Results), "\n"), "failed outside selected paths\tfailure") {
		t.Fatalf("tester exit 1 was reported as passing: %+v", r.report)
	}
}

func TestRunJobAcceptsStockNoTestsTerminalExit(t *testing.T) {
	// Flutter's stock reporter emits a successfully loaded hidden test and a
	// successful terminal event, but no root group, then exits 79.
	events := strings.Join([]string{
		`{"protocolVersion":"0.1.1","type":"start","time":0}`,
		`{"suite":{"id":0,"platform":"vm","path":"/p/empty_test.dart"},"type":"suite","time":0}`,
		`{"test":{"id":1,"name":"loading /p/empty_test.dart","suiteID":0},"type":"testStart","time":0}`,
		`{"count":1,"time":3,"type":"allSuites"}`,
		`{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":1029}`,
		`{"success":true,"type":"done","time":1041}`,
	}, "\n") + "\n"
	tester := eventsTester(t, events, 79)
	r := runtimeRunner(t, tester)
	r.report.Files = 1
	r.runJob(context.Background(), Job{Files: []string{"/p/empty_test.dart"}}, true)
	if r.report.Crashed != 0 || !r.report.OK() || len(Normalize(r.report.Results)) != 0 || !r.report.NoTests() {
		t.Fatalf("successful empty shard was treated as a crash: %+v", r.report)
	}
}

func TestExecuteCancellationKillsTesterDescendants(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "descendant.pid")
	tester := writeTester(t, fmt.Sprintf(`
sleep 30 &
echo $! > %q
wait
`, pidPath))
	r := runtimeRunner(t, tester)
	r.opts.IdleTimeout = 0
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan jobOutcome, 1)
	go func() { done <- r.execute(ctx, 1, Job{Files: []string{"/p/a_test.dart"}}, NewShardState()) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(pidPath); err == nil {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("tester did not start its descendant")
		}
		time.Sleep(10 * time.Millisecond)
	}
	pidBytes, err := os.ReadFile(pidPath)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("execute did not return after cancellation")
	}
	defer func() { _ = syscall.Kill(pid, syscall.SIGKILL) }()
	var killErr error
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if killErr = syscall.Kill(pid, 0); errors.Is(killErr, syscall.ESRCH) {
			return
		}
	}
	t.Fatalf("tester descendant %d survived cancellation: %v", pid, killErr)
}

func TestRunReportsNoTestsBeforeCheckingBuiltAssets(t *testing.T) {
	flutterRoot := t.TempDir()
	engine := HostEngineDir(runtime.GOOS, runtime.GOARCH)
	for _, path := range []string{
		filepath.Join("bin", "cache", "dart-sdk", "bin", "dartaotruntime"),
		filepath.Join("bin", "cache", "dart-sdk", "bin", "snapshots", "frontend_server_aot.dart.snapshot"),
		filepath.Join("bin", "cache", "artifacts", "engine", "common", "flutter_patched_sdk"),
		filepath.Join("bin", "cache", "artifacts", "engine", engine, "flutter_tester"),
	} {
		full := filepath.Join(flutterRoot, path)
		if strings.HasSuffix(path, "flutter_patched_sdk") {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("FLUTTER_ROOT", flutterRoot)
	_, err := Run(context.Background(), Options{Root: t.TempDir(), Err: &strings.Builder{}})
	if err == nil || !strings.Contains(err.Error(), "no test files found") {
		t.Fatalf("empty selection did not fail during preflight: %v", err)
	}
}

// flutter test exports FLUTTER_ROOT, so a test can find the SDK it runs with.
func TestTestersGetTheResolvedFlutterRoot(t *testing.T) {
	newFakeRunFixture(t, nil)
	root := os.Getenv("FLUTTER_ROOT")
	flutter := filepath.Join(root, "bin", "flutter")
	if err := os.WriteFile(flutter, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "flutter")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, flutterRoot, path string }{
		{"from PATH", "", filepath.Join(link, "bin")},
		{"from a link in FLUTTER_ROOT", link, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FLUTTER_ROOT", tc.flutterRoot)
			t.Setenv("PATH", tc.path+string(filepath.ListSeparator)+os.Getenv("PATH"))
			env, err := FindEnv()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("/bin/sh", "-c", `printf %s "$FLUTTER_ROOT"`)
			cmd.Env = env.testerEnviron()
			out, err := cmd.Output()
			if err != nil || string(out) != root {
				t.Fatalf("FLUTTER_ROOT = %q (%v), want %q", out, err, root)
			}
		})
	}
}

func TestFindEnvAndRunWithRelativeFlutterRoot(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
	})
	realSDK := os.Getenv("FLUTTER_ROOT")
	if err := os.WriteFile(filepath.Join(realSDK, "bin", "flutter"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gotFile := filepath.Join(filepath.Dir(realSDK), "seen-flutter-root")
	tester := filepath.Join(realSDK, "bin", "cache", "artifacts", "engine", HostEngineDir(runtime.GOOS, runtime.GOARCH), "flutter_tester")
	origTester, err := os.ReadFile(tester)
	if err != nil {
		t.Fatal(err)
	}
	recordingTester := strings.Replace(string(origTester), "\n",
		"\nprintf %s \"$FLUTTER_ROOT\" > \""+gotFile+"\"\n", 1)
	if err := os.WriteFile(tester, []byte(recordingTester), 0o755); err != nil {
		t.Fatal(err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(fx.root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	// 1. Relative FLUTTER_ROOT (../flutter) must work end-to-end (compile + tester) and pass physical FLUTTER_ROOT.
	t.Setenv("FLUTTER_ROOT", "../flutter")
	rep, err := Run(context.Background(), Options{
		Root:     fx.root,
		AppName:  "app",
		Jobs:     1,
		NoAssets: true,
		Out:      &strings.Builder{},
		Err:      &strings.Builder{},
	})
	if err != nil || !rep.OK() {
		t.Fatalf("Run with relative FLUTTER_ROOT failed: rep=%+v err=%v", rep, err)
	}
	seen, err := os.ReadFile(gotFile)
	if err != nil || string(seen) != realSDK {
		t.Fatalf("tester saw FLUTTER_ROOT=%q (%v), want %q", seen, err, realSDK)
	}

	// 2. Relative symlink FLUTTER_ROOT (../links/flutter) also resolves to the physical SDK.
	linksDir := filepath.Join(filepath.Dir(realSDK), "links")
	if err := os.MkdirAll(linksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realSDK, filepath.Join(linksDir, "flutter")); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(gotFile)
	t.Setenv("FLUTTER_ROOT", "../links/flutter")
	rep, err = Run(context.Background(), Options{
		Root:     fx.root,
		AppName:  "app",
		Jobs:     1,
		NoAssets: true,
		Out:      &strings.Builder{},
		Err:      &strings.Builder{},
	})
	if err != nil || !rep.OK() {
		t.Fatalf("Run with relative symlink FLUTTER_ROOT failed: rep=%+v err=%v", rep, err)
	}
	seen, err = os.ReadFile(gotFile)
	if err != nil || string(seen) != realSDK {
		t.Fatalf("tester saw FLUTTER_ROOT=%q (%v), want %q", seen, err, realSDK)
	}
}

func TestRunHandsOffWhenNamedPathHasNoTests(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Run(context.Background(), Options{Root: root, Paths: []string{"empty"}, Err: &strings.Builder{}})
	var pre *PreflightError
	if !errors.As(err, &pre) || !errors.Is(err, ErrNoTestsSelected) {
		t.Fatalf("named empty directory = %v; want a preflight ErrNoTestsSelected", err)
	}
}

func TestRunJobKeepsCompletedFileFailuresWhenRetryingMissingFiles(t *testing.T) {
	first := strings.Join([]string{
		suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A, errA, t2Afail,
		`{"suite":{"id":6,"platform":"vm","path":"/p/b_test.dart"},"type":"suite","time":52}`,
		`{"test":{"id":7,"name":"loading /p/b_test.dart","suiteID":6},"type":"testStart","time":53}`,
	}, "\n") + "\n"
	second := strings.ReplaceAll(completedEvents(), "/p/a_test.dart", "/p/b_test.dart")
	r := runtimeRunner(t, retryTester(t, first, second, 0))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart", "/p/b_test.dart"}}, true)
	if r.report.Crashed != 1 || len(r.report.Reruns) != 1 || strings.Join(r.report.Reruns[0].Files, ",") != "/p/b_test.dart" {
		t.Fatalf("only the unfinished file should be retried: %+v", r.report)
	}
	want := "/p/a_test.dart\tone\tsuccess\tfalse\n/p/a_test.dart\ttwo\tfailure\tfalse\n/p/b_test.dart\tpasses\tsuccess\tfalse"
	if got := strings.Join(Normalize(r.report.Results), "\n"); got != want {
		t.Fatalf("retry changed the completed file's outcomes: %q, want %q", got, want)
	}
}

func TestRetryResultsKeepObservedFailuresWithoutCollapsingDuplicateNames(t *testing.T) {
	r := &runner{}
	first := []TestResult{
		{File: "/p/a_test.dart", Name: "same", Result: "failure", Errors: []TestError{{Message: "first failure"}}},
		{File: "/p/a_test.dart", Name: "same", Result: "success", ordinal: 1},
		{File: "/p/a_test.dart", Name: "other", Result: "success"},
	}
	r.addResults(first)
	r.addResults([]TestResult{
		{File: "/p/a_test.dart", Name: "same", Result: "success"},
		{File: "/p/a_test.dart", Name: "same", Result: "success", ordinal: 1},
		{File: "/p/a_test.dart", Name: "other", Result: "success"},
	})
	if len(r.report.Results) != 3 || !r.report.Results[0].Failed() || r.report.Results[1].Failed() {
		t.Fatalf("retry erased the first failure or collapsed same-name tests: %+v", r.report.Results)
	}
}

func TestRetryKeepsDiagnosticsFromBothFailures(t *testing.T) {
	r := &runner{}
	first := TestError{Message: "first assertion", Failure: true}
	second := TestError{Message: "retry exception"}
	r.addResults([]TestResult{{File: "/p/a_test.dart", Name: "same", Result: "failure", Errors: []TestError{first}}})
	r.addResults([]TestResult{{File: "/p/a_test.dart", Name: "same", Result: "error", Errors: []TestError{first, second}}})
	if results := r.report.Results; len(results) != 1 || results[0].Result != "error" ||
		len(results[0].Errors) != 2 || results[0].Errors[0] != first || results[0].Errors[1] != second {
		t.Fatalf("retry did not retain both diagnostics for one test: %+v", results)
	}
}

func TestRetryKeepsFailuresFromBothSameNameTests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		first  []string
		second []string
		failed int
	}{
		{
			name:   "same registration site",
			failed: 1,
			first: []string{
				`{"test":{"id":3,"name":"same","suiteID":0},"type":"testStart"}`,
				t1Aok,
				`{"test":{"id":4,"name":"same","suiteID":0},"type":"testStart"}`,
			},
			second: []string{
				`{"test":{"id":3,"name":"same","suiteID":0},"type":"testStart"}`,
				`{"test":{"id":4,"name":"same","suiteID":0},"type":"testStart"}`,
			},
		},
		{
			name:   "earlier registration did not run before crash",
			failed: 2,
			first: []string{
				`{"test":{"id":4,"name":"same","suiteID":0,"url":"file:///p/a_test.dart","line":20,"column":3},"type":"testStart"}`,
			},
			second: []string{
				`{"test":{"id":3,"name":"same","suiteID":0,"url":"file:///p/a_test.dart","line":10,"column":3},"type":"testStart"}`,
				`{"test":{"id":4,"name":"same","suiteID":0,"url":"file:///p/a_test.dart","line":20,"column":3},"type":"testStart"}`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, retry := NewShardState(), NewShardState()
			feed(first, suiteA)
			feed(first, tc.first...)
			feed(first, t2Afail)
			feed(retry, suiteA)
			feed(retry, tc.second...)
			feed(retry, `{"testID":3,"result":"failure","type":"testDone"}`, `{"testID":4,"result":"success","type":"testDone"}`)
			r := &runner{}
			r.addResults(first.ObservedFailures(pathSet([]string{"/p/a_test.dart"})))
			r.addResults(retry.Results(nil))
			failed := 0
			for _, res := range r.report.Results {
				if res.Failed() {
					failed++
				}
			}
			if len(r.report.Results) != 2 || failed != tc.failed {
				t.Fatalf("retry produced %d failed rows of %d, want %d of 2: %+v", failed, len(r.report.Results), tc.failed, r.report.Results)
			}
		})
	}
}

func TestExecuteIdleTimeoutKillsTesterDescendants(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "descendant.pid")
	tester := writeTester(t, fmt.Sprintf(`
sleep 30 &
echo $! > %q
wait
`, pidPath))
	r := runtimeRunner(t, tester)
	r.opts.IdleTimeout = 5 * time.Second
	out := r.execute(context.Background(), 1, Job{Files: []string{"/p/a_test.dart"}}, NewShardState())
	if !out.timedOut {
		t.Fatal("idle timeout did not fire")
	}
	pidBytes, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.Kill(pid, syscall.SIGKILL) }()
	// The killed process can take a moment to go, and in a container whose init does not
	// reap orphans it stays a zombie, which is dead but still answers signal 0.
	deadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) || isZombie(pid) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("tester descendant %d survived idle timeout: %v", pid, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// isZombie reports whether pid has exited but not been reaped. Only Linux exposes the
// state in /proc; elsewhere it reports false.
func isZombie(pid int) bool {
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	// The state follows the parenthesized command name: "pid (comm) S ...".
	i := strings.LastIndexByte(string(stat), ')')
	return i >= 0 && i+2 < len(stat) && stat[i+2] == 'Z'
}

func TestRunJobRerunDoesNotReplaceRecordedFailureWithPass(t *testing.T) {
	first := strings.Join([]string{
		`{"suite":{"id":0,"platform":"vm","path":"/p/a_test.dart"},"type":"suite","time":10}`,
		`{"test":{"id":1,"name":"loading /p/a_test.dart","suiteID":0},"type":"testStart","time":10}`,
		`{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":11}`,
		`{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":2},"type":"group","time":12}`,
		`{"test":{"id":3,"name":"asserts","suiteID":0},"type":"testStart","time":13}`,
		`{"testID":3,"error":"expected 1","stackTrace":"s","isFailure":true,"type":"error","time":14}`,
		`{"testID":3,"result":"failure","skipped":false,"hidden":false,"type":"testDone","time":15}`,
		`{"test":{"id":4,"name":"crashes","suiteID":0},"type":"testStart","time":16}`,
	}, "\n") + "\n"
	second := strings.Replace(strings.Replace(completedEvents(), "passes", "asserts", 1), `"testCount":1`, `"testCount":2`, 1)
	second = strings.Replace(second, `{"success":true`, `{"test":{"id":5,"name":"crashes","suiteID":0},"type":"testStart","time":23}`+"\n"+
		`{"testID":5,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":23}`+"\n"+`{"success":true`, 1)
	r := runtimeRunner(t, retryTester(t, first, second, 7))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, true)
	var asserts, crashes []TestResult
	for _, result := range r.report.Results {
		switch result.Name {
		case "asserts":
			asserts = append(asserts, result)
		case "crashes":
			crashes = append(crashes, result)
		}
	}
	if len(asserts) != 1 || !asserts[0].Failed() {
		t.Fatalf("rerun replaced the recorded failure: %+v", r.report.Results)
	}
	if len(crashes) != 1 || crashes[0].Failed() {
		t.Fatalf("unfinished test from the crashed attempt leaked as a failure: %+v", r.report.Results)
	}
}

func TestFileFilteredOutWholeIsNotACrash(t *testing.T) {
	events := completedEvents()
	r := runtimeRunner(t, retryTester(t, events, events, 0))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart", "/p/excluded_test.dart"}}, true)
	if r.report.Crashed != 0 || len(r.report.Reruns) != 0 {
		t.Fatalf("a file removed whole by a tag filter was treated as a crash: %+v", r.report)
	}
	if got := strings.Join(Normalize(r.report.Results), "\n"); got != "/p/a_test.dart\tpasses\tsuccess\tfalse" {
		t.Fatalf("unexpected results %q", got)
	}
}

func TestFileFilteredOutWholeIsNotACrashInFailingJob(t *testing.T) {
	events := strings.NewReplacer(`"result":"success","skipped":false,"hidden":false`, `"result":"failure","skipped":false,"hidden":false`,
		`"success":true`, `"success":false`).Replace(completedEvents())
	r := runtimeRunner(t, eventsTester(t, events, 1))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart", "/p/excluded_test.dart"}}, true)
	if r.report.OK() || r.report.Crashed != 0 || r.report.Testers != 1 {
		t.Fatalf("normal failure with an excluded file: %+v", r.report)
	}
}

func TestUnexpectedTesterExitBeforeResultsIsNoTestsNotAnIdleFailure(t *testing.T) {
	events := completedEvents()
	at := strings.Index(events, `{"testID":3,"result":`)
	if at < 0 {
		t.Fatal("fixture has no test completion")
	}
	events = events[:at]
	r := runtimeRunner(t, eventsTester(t, events, 7))
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, true)
	if r.report.OK() || !r.report.CrashedWithoutResults() {
		t.Fatalf("expected stock's no-completed-tests crash case: %+v", r.report)
	}
	r.report.Results = append(r.report.Results, TestResult{Result: "success"})
	if r.report.CrashedWithoutResults() {
		t.Fatal("a crash after a completed test must be an ordinary failure")
	}
}

func TestFailFastKeepsCompletedPassFromIncompleteSuite(t *testing.T) {
	events := strings.Replace(completedEvents(), `"testCount":1`, `"testCount":3`, 1)
	events = strings.Replace(events, `{"success":true,"type":"done","time":24}`, strings.Join([]string{
		`{"test":{"id":4,"name":"fails","suiteID":0},"type":"testStart"}`,
		`{"testID":4,"result":"failure","type":"testDone"}`,
		`{"success":false,"type":"done","time":24}`,
	}, "\n"), 1)
	r := runtimeRunner(t, eventsTester(t, events, 1))
	r.opts.FailFast = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.cancel = cancel
	r.runJob(ctx, Job{Files: []string{"/p/a_test.dart"}}, true)
	got := strings.Join(Normalize(r.report.Results), "\n")
	if !strings.Contains(got, "passes\tsuccess") || !strings.Contains(got, "fails\tfailure") || r.report.Crashed != 0 {
		t.Fatalf("fail-fast lost results from an incomplete suite: %q, report=%+v", got, r.report)
	}
}

func TestGitHubLiveReporterAlongsideJSONFile(t *testing.T) {
	r := runtimeRunner(t, eventsTester(t, completedEvents(), 0))
	var out, jsonOut strings.Builder
	r.live = newLiveReporter(&out, "github", false, "", nil)
	r.merger = NewJSONMerger(&jsonOut)
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, false)
	if err := r.merger.Finish(r.report.OK(), 24); err != nil {
		t.Fatal(err)
	}
	r.live.Finish(&r.report)
	st := NewShardState()
	if err := st.ReadEventsStrict(strings.NewReader(jsonOut.String())); err != nil {
		t.Fatal(err)
	}
	if got := Normalize(st.Results(nil)); len(got) != 1 || !strings.Contains(got[0], "passes\tsuccess") {
		t.Fatalf("JSON results: %v", got)
	}
	if got := out.String(); got != "\n::group::✅ Passing tests\n✅ passes\n::endgroup::\n\n🎉 1 test passed.\n" {
		t.Fatalf("github output: %q", got)
	}
}
