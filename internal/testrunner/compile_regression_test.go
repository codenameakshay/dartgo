package testrunner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParseFrontendOutputDistinguishesWarningsAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		out   string
		want  string
		count int
		ok    bool
	}{
		{"warning", "result 7\nWarning: unused import\n7 /tmp/out.dill 0\n", "Warning: unused import", 0, true},
		{"error", "result 8\nError: expected ;\n8 /tmp/out.dill 1\n", "Error: expected ;", 1, true},
		{"compiler crash text", "frontend server failed to start\n", "frontend server failed to start", 0, false},
		{"malformed error count", "result 9\n9 /tmp/out.dill nope\n", "result 9\n9 /tmp/out.dill nope", 0, false},
		{"path with spaces", "result 11\r\n11 /tmp/out file.dill 0\r\n", "", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diag, count, ok := parseFrontendOutput(tc.out)
			if tc.name == "path with spaces" {
				diag, _, count, ok = parseFrontendOutputForDill(tc.out, "/tmp/out file.dill")
			}
			if diag != tc.want || count != tc.count || ok != tc.ok {
				t.Fatalf("parseFrontendOutput() = (%q, %d, %v), want (%q, %d, %v)", diag, count, ok, tc.want, tc.count, tc.ok)
			}
		})
	}
	if _, _, _, ok := parseFrontendOutputForDill("result 12\n12 /tmp/other.dill 0\n", "/tmp/expected.dill"); ok {
		t.Fatal("accepted a completion record for a different dill")
	}
}

func TestCompileAcceptsWarningsButRejectsFrontendErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	for _, tc := range []struct {
		name    string
		mode    string
		wantErr bool
	}{
		{"warnings are not errors", "warning", false},
		{"frontend error count fails", "error", true},
		{"successful protocol without dill fails", "missing-dill", true},
		{"stale dill with unframed output fails", "unframed", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, root, script, dill := compileFixture(t, tc.mode)
			if tc.mode == "unframed" {
				if err := os.WriteFile(dill, []byte("stale dill"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Compile() error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestCompileCancellationKillsFrontendProcessGroup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses POSIX process groups")
	}
	env, root, script, dill := compileFixture(t, "hang-child")
	marker := filepath.Join(root, "child.pid")
	t.Setenv("DARTGO_TEST_FRONTEND_MARKER", marker)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- env.Compile(ctx, root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
	}()
	var pid int
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if pidBytes, err := os.ReadFile(marker); err == nil {
			if _, scanErr := fmt.Sscan(string(pidBytes), &pid); scanErr == nil && pid > 0 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if pid == 0 {
		cancel()
		<-done
		t.Fatal("frontend did not record a valid child PID before timeout")
	}
	defer syscall.Kill(pid, syscall.SIGKILL)
	canceledAt := time.Now()
	cancel()
	select {
	case err := <-done:
		if err == nil || time.Since(canceledAt) > 2*time.Second {
			t.Fatalf("Compile() after cancellation = %v, elapsed %s", err, time.Since(canceledAt))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Compile() did not return promptly after cancellation")
	}
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if syscall.Kill(pid, 0) != nil {
			return
		}
	}
	t.Fatalf("frontend descendant %d survived cancellation", pid)
}

func TestCompileKillsPipeHoldingDescendantAfterFrontendExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses POSIX process groups")
	}
	env, root, script, dill := compileFixture(t, "exit-child")
	marker := filepath.Join(root, "child.pid")
	t.Setenv("DARTGO_TEST_FRONTEND_MARKER", marker)
	started := time.Now()
	err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
	if err == nil || time.Since(started) > 2*time.Second {
		t.Fatalf("Compile() after frontend exited with a pipe-holding child = %v, elapsed %s", err, time.Since(started))
	}
	pidBytes, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("frontend did not record child PID: %v", err)
	}
	var pid int
	if _, err := fmt.Sscan(string(pidBytes), &pid); err != nil || pid <= 0 {
		t.Fatalf("invalid child PID %q: %v", pidBytes, err)
	}
	defer syscall.Kill(pid, syscall.SIGKILL)
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if syscall.Kill(pid, 0) != nil {
			return
		}
	}
	t.Fatalf("pipe-holding descendant %d survived frontend exit", pid)
}

func TestCompileKillsDescendantAfterDiagnosticFailure(t *testing.T) {
	env, root, script, dill := compileFixture(t, "error-child")
	marker := filepath.Join(root, "child.pid")
	t.Setenv("DARTGO_TEST_FRONTEND_MARKER", marker)
	err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
	if err == nil || !strings.Contains(err.Error(), "Error: expected ;") {
		t.Fatalf("compile did not report the diagnostic: %v", err)
	}
	pidBytes, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	var pid int
	if _, err := fmt.Sscan(string(pidBytes), &pid); err != nil || pid <= 0 {
		t.Fatalf("invalid child PID %q: %v", pidBytes, err)
	}
	defer syscall.Kill(pid, syscall.SIGKILL)
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if syscall.Kill(pid, 0) == syscall.ESRCH {
			return
		}
	}
	t.Fatalf("frontend descendant %d survived a diagnostic failure", pid)
}

func TestCompileRejectsNonzeroFrontendExitEvenWithDill(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	env, root, script, dill := compileFixture(t, "exit")
	err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
	if err == nil {
		t.Fatal("Compile() accepted a frontend process that exited unsuccessfully")
	}
	if !strings.Contains(err.Error(), "exit status") {
		t.Fatalf("Compile() error lost process exit details: %v", err)
	}
}

func TestCompileRejectsUnremovableStaleDill(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	env, root, script, dill := compileFixture(t, "success")
	if err := os.Mkdir(dill, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dill, "keep"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil)
	if err == nil || !strings.Contains(err.Error(), "remove stale compile output") {
		t.Fatalf("Compile() did not reject unremovable stale output: %v", err)
	}
}

func TestCompileInvalidatesWarmCacheForSDKAndPackageConfigChanges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	env, root, script, dill := compileFixture(t, "success")
	cache := filepath.Join(root, "cache")
	packages := filepath.Join(root, "package_config.json")
	log := filepath.Join(root, "argv.log")
	t.Setenv("DARTGO_TEST_FRONTEND_LOG", log)
	compile := func(e Env) {
		t.Helper()
		if err := e.Compile(context.Background(), root, cache, packages, []CompileScript{{script, dill}}, nil); err != nil {
			t.Fatalf("Compile(): %v", err)
		}
	}
	compile(env)
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	changedSDK := env
	changedSDK.Version = map[string]any{"frameworkRevision": "new-sdk-revision"}
	compile(changedSDK)
	assertColdInvocation(t, log, "SDK revision changed")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(packages, []byte(`{"configVersion":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	compile(changedSDK)
	assertColdInvocation(t, log, "package configuration changed")
}

func TestCompileInvalidatesWarmCacheForLockfileAndDefines(t *testing.T) {
	env, root, script, dill := compileFixture(t, "success")
	log := filepath.Join(root, "argv.log")
	lock := filepath.Join(root, "pubspec.lock")
	t.Setenv("DARTGO_TEST_FRONTEND_LOG", log)
	compile := func(lockContents, value string) {
		t.Helper()
		for path, body := range map[string]string{lock: lockContents, log: ""} {
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := env.Compile(context.Background(), root, filepath.Join(root, "cache"),
			filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, []string{"VALUE=" + value}, lock); err != nil {
			t.Fatal(err)
		}
	}
	compile("lock 1", "old")
	compile("lock 1", "old")
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "init=1") {
		t.Fatalf("unchanged inputs did not use a seed: %s", b)
	}
	compile("lock 2", "old")
	assertColdInvocation(t, log, "lockfile changed")
	compile("lock 2", "new")
	assertColdInvocation(t, log, "dart define changed")
}

func TestRememberedPackageConfigDoesNotPreventRetry(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project.json")
	tools := filepath.Join(root, "tools.json")
	lock := filepath.Join(root, "pubspec.lock")
	for path, content := range map[string]string{
		project: `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-1.0.0/"}]}`,
		tools:   `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-2.0.0/"}]}`,
		filepath.Join(root, "package_graph.json"): `{"packages":[{"name":"test_core","dependencies":["analyzer"]}]}`,
		lock: "initial lock",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &runner{dir: root, pc: filepath.Join(root, "merged.json")}
	run := func(wanted string) string {
		t.Helper()
		var attempts []string
		err := r.compileWithPackages(context.Background(), project, tools, lock, func() error {
			b, err := os.ReadFile(r.pc)
			if err != nil {
				return err
			}
			actual := "tools"
			if strings.Contains(string(b), "analyzer-1.0.0") {
				actual = "project"
			}
			attempts = append(attempts, actual)
			if actual != wanted {
				return &CompileError{Diagnostics: "package:analyzer/x.dart: fixture requires " + wanted}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(attempts, ",")
	}
	if got := run("project"); got != "tools,project" {
		t.Fatalf("first compile attempts %q", got)
	}
	if got := run("tools"); got != "project,tools" {
		t.Fatalf("stale preference prevented the SDK retry: %q", got)
	}
	if got := run("project"); got != "tools,project" {
		t.Fatalf("SDK success did not clear the preference: %q", got)
	}
	if err := os.WriteFile(lock, []byte("changed lock"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run("tools"); got != "tools" {
		t.Fatalf("lockfile change did not invalidate the preference: %q", got)
	}
}

func TestPackageConfigWithoutNameIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package_config.json")
	if err := os.WriteFile(path, []byte(`{"packages":[{"rootUri":"../"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readPackages(path); err == nil {
		t.Fatal("malformed package config would panic during merging")
	}
}

func TestCompileRetriesColdAfterWarmIncrementalFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	env, root, script, dill := compileFixture(t, "warm-fails")
	cache := filepath.Join(root, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := compileFingerprint(env, filepath.Join(root, "package_config.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	cacheSeed := filepath.Join(cache, filepath.Base(dill)+"-"+fmt.Sprintf("%x", fingerprint[:8]))
	if err := os.WriteFile(cacheSeed, []byte("warm seed"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, "argv.log")
	t.Setenv("DARTGO_TEST_FRONTEND_LOG", log)
	if err := env.Compile(context.Background(), root, cache, filepath.Join(root, "package_config.json"), []CompileScript{{script, dill}}, nil); err != nil {
		t.Fatalf("Compile() did not recover with a cold retry: %v", err)
	}
	lines, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	invocations := strings.Split(strings.TrimSpace(string(lines)), "\n")
	if len(invocations) != 2 || !strings.Contains(invocations[0], "init=1") || !strings.Contains(invocations[1], "init=0") {
		t.Fatalf("expected warm failure followed by cold retry, got invocations %q", invocations)
	}
}

func TestCompileSeedsLaterScriptsFromTheDillBefore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	env, root, script, dill := compileFixture(t, "success")
	log := filepath.Join(root, "argv.log")
	t.Setenv("DARTGO_TEST_FRONTEND_LOG", log)
	second := filepath.Join(root, "second.dart")
	scripts := []CompileScript{{script, dill}, {second, filepath.Join(root, "second.dill")}}
	if err := env.Compile(context.Background(), root, filepath.Join(root, "cache"), filepath.Join(root, "package_config.json"), scripts, nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil || !strings.HasPrefix(string(b), "success init=0\nsuccess init=1\n") {
		t.Fatalf("want a cold first compile then one seeded from it, got %q, %v", b, err)
	}
}

func compileFixture(t *testing.T, mode string) (Env, string, string, string) {
	t.Helper()
	root := t.TempDir()
	err := os.WriteFile(filepath.Join(root, "fake-frontend"), []byte(fakeFrontendScript), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "test.dart")
	if err := os.WriteFile(script, []byte("void main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	packages := filepath.Join(root, "package_config.json")
	if err := os.WriteFile(packages, []byte(`{"configVersion":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	dill := filepath.Join(root, "out file.dill")
	t.Setenv("DARTGO_TEST_FRONTEND_MODE", mode)
	t.Setenv("DARTGO_TEST_FRONTEND_LOG", "")
	t.Setenv("DARTGO_TEST_FRONTEND_MARKER", "")
	return Env{DartAOT: filepath.Join(root, "fake-frontend"), Frontend: "frontend.snapshot", PlatformDir: "sdk/", Version: map[string]any{}}, root, script, dill
}

func assertColdInvocation(t *testing.T, log, reason string) {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "init=1") {
		t.Fatalf("warm cache reused after %s: %s", reason, b)
	}
}

const fakeFrontendScript = `#!/bin/sh
set -eu
mode=${DARTGO_TEST_FRONTEND_MODE:-success}
dill=
warm=0
while [ "$#" -gt 0 ]; do
  arg=$1
  shift
  case "$arg" in
    --output-dill) dill=$1; shift ;;
    --initialize-from-dill) warm=1 ;;
  esac
done
if [ -n "${DARTGO_TEST_FRONTEND_LOG:-}" ]; then
  printf '%s init=%s\n' "$mode" "$warm" >> "$DARTGO_TEST_FRONTEND_LOG"
fi
if [ "$mode" = warm-fails ] && [ "$warm" = 1 ]; then
  printf 'result warm\nwarm %s 1\n' "$dill"
  exit 1
fi
case "$mode" in
  warning) printf 'result key\nWarning: unused import\nkey %s 0\n' "$dill" ;;
  error) printf 'result key\nError: expected ;\nkey %s 1\n' "$dill" ;;
  error-child) sleep 30 </dev/null >/dev/null 2>&1 & echo $! > "$DARTGO_TEST_FRONTEND_MARKER"; printf 'result key\nError: expected ;\nkey %s 1\n' "$dill" ;;
  exit) printf 'result key\nkey %s 0\n' "$dill"; [ -n "$dill" ] && printf 'dill' > "$dill"; exit 7 ;;
  missing-dill) printf 'result key\nkey %s 0\n' "$dill"; exit 0 ;;
  unframed) printf 'frontend exited before protocol completion\n'; exit 0 ;;
  hang-child) sleep 30 & echo $! > "$DARTGO_TEST_FRONTEND_MARKER"; wait ;;
  exit-child) sleep 30 & echo $! > "$DARTGO_TEST_FRONTEND_MARKER"; printf 'result key\nkey %s 0\n' "$dill"; printf 'dill' > "$dill"; exit 0 ;;
  *) printf 'result key\nkey %s 0\n' "$dill" ;;
esac
[ -n "$dill" ] && printf 'dill' > "$dill"
`

// A project can hold an analyzer that is newer than flutter_tools' while its
// _fe_analyzer_shared is older: the "newer" merge then mixes the two, and the project's own
// set does not suit flutter_tools' test_core. Only test_core's whole closure from
// flutter_tools compiles, and the next run starts with it.
func TestCompileFallsBackToFlutterToolsClosure(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project.json")
	tools := filepath.Join(root, "tools.json")
	lock := filepath.Join(root, "pubspec.lock")
	for path, content := range map[string]string{
		project: `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-10.0.0/"},{"name":"_fe_analyzer_shared","rootUri":"file:///cache/hosted/pub.dev/_fe_analyzer_shared-90.0.0/"}]}`,
		tools:   `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-9.0.0/"},{"name":"_fe_analyzer_shared","rootUri":"file:///cache/hosted/pub.dev/_fe_analyzer_shared-111.0.0/"},{"name":"test_core","rootUri":"file:///cache/hosted/pub.dev/test_core-0.6.0/"}]}`,
		filepath.Join(root, "package_graph.json"): `{"packages":[{"name":"test_core","dependencies":["analyzer"]},{"name":"analyzer","dependencies":["_fe_analyzer_shared"]}]}`,
		lock: "lock",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &runner{dir: root, pc: filepath.Join(root, "merged.json")}
	run := func() string {
		t.Helper()
		var attempts []string
		err := r.compileWithPackages(context.Background(), project, tools, lock, func() error {
			b, _ := os.ReadFile(r.pc)
			got := string(b)
			attempts = append(attempts, fmt.Sprint(strings.Contains(got, "analyzer-9.0.0"), strings.Contains(got, "shared-111.0.0")))
			if strings.Contains(got, "analyzer-9.0.0") && strings.Contains(got, "shared-111.0.0") {
				return nil
			}
			return &CompileError{Diagnostics: "/cache/hosted/pub.dev/analyzer-10.0.0/lib/a.dart: mixed analyzer"}
		})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(attempts, ",")
	}
	if got := run(); got != "false true,false false,true true" {
		t.Fatalf("attempts %q, want newer, project, then all from flutter_tools", got)
	}
	if got := run(); got != "true true" {
		t.Fatalf("the working mode was not remembered: %q", got)
	}
}

// An error that names none of the packages the modes swap fails the same way in every
// mode: the run hands off after one compile instead of three.
func TestCompileErrorInProjectCodeDoesNotRetry(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project.json")
	tools := filepath.Join(root, "tools.json")
	lock := filepath.Join(root, "pubspec.lock")
	for path, content := range map[string]string{
		project: `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-1.0.0/"}]}`,
		tools:   `{"packages":[{"name":"analyzer","rootUri":"file:///cache/hosted/pub.dev/analyzer-2.0.0/"},{"name":"test_core","rootUri":"file:///cache/hosted/pub.dev/test_core-0.6.0/"}]}`,
		filepath.Join(root, "package_graph.json"): `{"packages":[{"name":"test_core","dependencies":["analyzer"]}]}`,
		lock: "lock",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &runner{dir: root, pc: filepath.Join(root, "merged.json")}
	compiles := 0
	err := r.compileWithPackages(context.Background(), project, tools, lock, func() error {
		compiles++
		return &CompileError{Diagnostics: "/app/test/widget_test.dart:3:8: Error: Not found: 'package:flutter_gen/gen_l10n/app_localizations.dart'"}
	})
	if err == nil || compiles != 1 {
		t.Fatalf("compiles %d, err %v; want one failed compile", compiles, err)
	}
}
