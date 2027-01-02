//go:build unix

package testrunner

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func depCacheFixture(t *testing.T) (srcFile, uri, cachedDill string) {
	t.Helper()
	dir := t.TempDir()
	srcFile = filepath.Join(dir, "lib.dart")
	if err := os.WriteFile(srcFile, []byte("const x = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cachedDill = filepath.Join(dir, "cache", "child0.dill-abcd")
	if err := os.MkdirAll(filepath.Dir(cachedDill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachedDill, []byte("dill-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	return srcFile, (&url.URL{Scheme: "file", Path: srcFile}).String(), cachedDill
}

// An edit that keeps the size and restores the mtime (cp -p, rsync -t) must
// still miss the cache, or the old dill runs and reports green.
func TestDepCacheMissesOnMtimePreservingEdit(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("no ctime on this OS")
	}
	srcFile, uri, cachedDill := depCacheFixture(t)
	before, err := os.Stat(srcFile)
	if err != nil {
		t.Fatal(err)
	}
	saveDepManifest(cachedDill, "key1", "entry1", []string{uri}, "", time.Time{})
	if !verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache should hit before the edit")
	}
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(srcFile, []byte("const x = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(srcFile, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	if verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache must miss after a same-size edit with the mtime restored")
	}
}

// A source saved while the compiler runs may have been read before the save.
// Recording its new mtime would make the stale dill look current.
func TestDepManifestNotSavedWhenSourceChangedDuringCompile(t *testing.T) {
	srcFile, uri, cachedDill := depCacheFixture(t)
	time.Sleep(20 * time.Millisecond)
	compileStart := time.Now()
	saveDepManifest(cachedDill, "key1", "entry1", []string{uri}, "", compileStart)
	if !verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache should hit when no source changed after the compile started")
	}
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(srcFile, []byte("const x = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	saveDepManifest(cachedDill, "key1", "entry1", []string{uri}, "", compileStart)
	if verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("a manifest was saved for a dill whose source changed during the compile")
	}
}

func crashingResident(t *testing.T, root string) Env {
	t.Helper()
	fake := filepath.Join(root, "fake-resident")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    compile\ *) echo 'Out of memory' >&2; exit 137 ;;
  esac
done
`
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return Env{DartAOT: fake, Frontend: "fs.snap", PlatformDir: root, Version: map[string]any{}}
}

// A frontend_server that dies says nothing about the test file. Reporting the
// file as a compile failure, and caching that, fails a good file on every
// later run.
func TestCompileChunkCrashIsFatalAndNotCached(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake resident uses a POSIX shell")
	}
	root := t.TempDir()
	env := crashingResident(t, root)
	pc := filepath.Join(root, "package_config.json")
	if err := os.WriteFile(pc, []byte(`{"configVersion":2,"packages":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "gen")
	cacheDir := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	testFile := filepath.Join(root, "a_test.dart")
	src := filepath.Join(dir, "child0.dart")
	for _, p := range []string{testFile, src} {
		if err := os.WriteFile(p, []byte("void main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &runner{
		opts:   Options{Root: root, Err: &bytes.Buffer{}},
		env:    env,
		dir:    dir,
		pc:     pc,
		dills:  []string{filepath.Join(dir, "child0.dill")},
		timing: map[string]float64{},
	}
	key := strings.Repeat("ab", 32)
	prep := &preparedRun{
		cacheDir:     cacheDir,
		childKeyHex:  key,
		chunkMembers: [][]TestFile{{{Path: testFile}}},
		childSrcs:    []string{src},
		entryHashes:  []string{"entry"},
		cachedDills:  []string{filepath.Join(cacheDir, "child0.dill-"+key[:16])},
	}
	rc := newResidentCompiler(env, root, pc, filepath.Join(dir, "resident.dill"), nil, true)
	defer rc.close()

	res := r.compileChunk(context.Background(), rc, prep, []Item{{Path: testFile}}, 0)
	var ce *CompileError
	if !errors.As(res.fatalError, &ce) || !ce.Crashed {
		t.Fatalf("fatalError = %v, failures = %+v; want a crashed CompileError", res.fatalError, res.failures)
	}
	if len(res.failures) != 0 {
		t.Fatalf("a crash was reported as compile failures: %+v", res.failures)
	}
	if _, err := os.Stat(errorCachePath(cacheDir, 0, key)); err == nil {
		t.Fatal("a crash was saved to the compile-error cache")
	}
}

// With --fail-fast the run cancels its own compiles after the first failure.
// That cancel must not turn the run into an error with no summary.
func TestChunkFatalIgnoresCompileCanceledByTheRun(t *testing.T) {
	boom := errors.New("compile of child1.dart canceled")
	if got := chunkFatal(context.Background(), boom); got != boom {
		t.Fatalf("chunkFatal on a live run = %v, want the error", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := chunkFatal(ctx, boom); got != nil {
		t.Fatalf("chunkFatal after the run stopped itself = %v, want nil", got)
	}
}

func compileFailureRunner(errOut *bytes.Buffer) *runner {
	return &runner{
		opts:      Options{Root: "/app", Err: errOut},
		startedAt: time.Now(),
		timing:    map[string]float64{},
	}
}

// A compile failure dartgo reports itself must not hide that package:test
// rejected the arguments: every other file would be dropped without a word.
func TestSetupFailedIgnoresCompileFailureResults(t *testing.T) {
	r := compileFailureRunner(&bytes.Buffer{})
	r.emitCompileFailure(cachedCompileFailure{Path: "/app/test/bad_test.dart", Diagnostics: "Error: x"})
	r.setupError = "package:test rejected the test arguments or configuration"
	if !r.setupFailed() {
		t.Fatal("setupFailed = false with only compile-failure results")
	}
	r.addResults([]TestResult{{File: "/app/test/a_test.dart", Name: "a", Result: "success"}})
	if r.setupFailed() {
		t.Fatal("setupFailed = true although a tester produced a result")
	}
}

func TestCompileOnlyFailurePrintsDiagnostics(t *testing.T) {
	var errOut bytes.Buffer
	r := compileFailureRunner(&errOut)
	r.emitCompileOnlyFailure(cachedCompileFailure{
		Path:        "/app/test/bad_test.dart",
		Diagnostics: "test/bad_test.dart:4:3: Error: Undefined name 'x'.",
	})
	if r.report.OK() {
		t.Fatal("report should not be OK after a compile failure")
	}
	for _, want := range []string{"/app/test/bad_test.dart", "Undefined name 'x'"} {
		if !strings.Contains(errOut.String(), want) {
			t.Fatalf("compile-only output lacks %q:\n%s", want, errOut.String())
		}
	}
}

// The solo host is silent while its /start call waits for a tester slot. That
// wait must not count as idle time, or a green suite is killed and fails.
func TestSoloHostWaitingForSlotIsNotIdle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tester uses a POSIX shell")
	}
	dir := t.TempDir()
	r := &runner{
		opts:   Options{Root: dir, Err: &bytes.Buffer{}, Jobs: 1, IdleTimeout: 200 * time.Millisecond},
		env:    Env{Tester: writeTester(t, "sleep 1\n")},
		dir:    dir,
		pc:     filepath.Join(dir, "pc.json"),
		timing: map[string]float64{},
	}
	ctrl := &soloControlServer{baseURL: "http://127.0.0.1:1"}
	ctrl.waiting.Store(1)
	out := r.executeSoloHost(context.Background(), 1, []string{"/p/a_test.dart"}, ctrl, NewShardState())
	if out.timedOut {
		t.Fatal("solo host was killed as idle while waiting for a tester slot")
	}
	ctrl.waiting.Store(0)
	out = r.executeSoloHost(context.Background(), 2, []string{"/p/a_test.dart"}, ctrl, NewShardState())
	if !out.timedOut {
		t.Fatal("a silent solo host that waits for nothing must still time out")
	}
}

// A file fixed while the failing compile ran must not leave its old
// diagnostics in the cache, where they would be replayed on the next run.
func TestErrorPartitionCacheNotSavedWhenSourceChangedSinceCompile(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, ".cache")
	bad := filepath.Join(root, "bad_test.dart")
	compileStart := time.Now()
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(bad, []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &runner{opts: Options{Root: root}}
	failures := []cachedCompileFailure{{Path: bad, Diagnostics: "bad_test.dart:1:1: Error: old."}}
	key := strings.Repeat("cd", 32)

	r.saveErrorPartitionCache(cacheDir, 0, key, "entry", nil, failures, compileStart)
	if _, err := os.Stat(errorCachePath(cacheDir, 0, key)); err == nil {
		t.Fatal("stale diagnostics were cached for a file edited after the compile started")
	}
	time.Sleep(20 * time.Millisecond)
	r.saveErrorPartitionCache(cacheDir, 0, key, "entry", nil, failures, time.Now())
	if _, err := os.Stat(errorCachePath(cacheDir, 0, key)); err != nil {
		t.Fatalf("diagnostics for an unchanged file were not cached: %v", err)
	}
}
