//go:build unix

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "_analyze-daemon" {
		if metaFile := os.Getenv("DARTGO_TEST_DAEMON_META_FILE"); metaFile != "" {
			pgid, _ := syscall.Getpgid(0)
			wd, _ := os.Getwd()
			meta := fmt.Sprintf("pid=%d\npgid=%d\nwd=%s\n", os.Getpid(), pgid, wd)
			tmp := metaFile + ".tmp"
			if err := os.WriteFile(tmp, []byte(meta), 0600); err == nil {
				_ = os.Rename(tmp, metaFile)
			}
		}
		if os.Getenv("DARTGO_TEST_DAEMON_HELPER") == "serve" {
			os.Exit(analyzeDaemonMain(os.Args[2:]))
		}
		os.Exit(2)
	}
	code := m.Run()
	os.RemoveAll(builtDir)
	os.Exit(code)
}

// builtDir is a folder tests share a built command in ("" when none was built).
var builtDir string

func parseDaemonTestMeta(t *testing.T, path string) (pid, pgid int, wd string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read daemon meta file %q: %v", path, err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch k {
		case "pid":
			pid, err = strconv.Atoi(v)
			if err != nil {
				t.Fatalf("parse pid %q: %v", v, err)
			}
		case "pgid":
			pgid, err = strconv.Atoi(v)
			if err != nil {
				t.Fatalf("parse pgid %q: %v", v, err)
			}
		case "wd":
			wd = v
		}
	}
	return pid, pgid, wd
}

func TestAnalyzeDaemonReusesSharedLinksAcrossEditsAndPackages(t *testing.T) {
	sdk, store := setupRealAnalyzeEnv(t)

	sockDir, err := os.MkdirTemp("/tmp", "dg-ad-it-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "worker.sock")

	shared := newWorkerState()
	done := make(chan error, 1)
	go func() {
		done <- analyzecache.ServeDaemon(sock, 5*time.Second, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
			items, err := collectAnalyzeLocal(req.TargetItems, req.SDK, req.UsePlugins, store, shared)
			if err != nil {
				return nil, err
			}
			return toCachedFinalItems(items), nil
		}, nil)
	}()
	t.Cleanup(func() {
		// Trigger quick shutdown by removing nothing; let idle or test exit finish.
	})

	// Wait for daemon readiness.
	ready := false
	for range 100 {
		if _, _, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	makePkg := func(name string, files map[string]string) string {
		dir := t.TempDir()
		for rel, content := range files {
			full := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
		writePkgConfig(t, dir, []map[string]string{
			{"name": name, "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
		})
		return dir
	}

	callAndCompare := func(dir string) []analyzecache.FinalItem {
		t.Helper()
		got, aerr, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{
			TargetItems: []string{dir},
			SDK:         sdk,
			UsePlugins:  true,
			CacheDir:    store.Dir(),
		}, false)
		if !ok || aerr != nil {
			t.Fatalf("CallDaemon(%s) failed: ok=%v err=%v", dir, ok, aerr)
		}
		wantItems, err := collectAnalyzeLocal([]string{dir}, sdk, true, nil, nil)
		if err != nil {
			t.Fatalf("uncached collectAnalyzeLocal failed: %v", err)
		}
		want := toCachedFinalItems(wantItems)
		if len(got) != len(want) || (len(got) > 0 && !reflect.DeepEqual(got, want)) {
			t.Fatalf("daemon vs uncached mismatch:\ndaemon:   %+v\nuncached: %+v", got, want)
		}
		return got
	}

	pkg1 := makePkg("pkg_one", map[string]string{
		"pubspec.yaml": "name: pkg_one\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/a.dart":   "int a() => 1;\n",
		"lib/b.dart":   "int b() => 2;\n",
		"lib/c.dart":   "import 'b.dart';\nint c() => b() + 1;\n",
	})

	// 1. Cold run populates shared SDK cycles.
	if items := callAndCompare(pkg1); len(items) != 0 {
		t.Fatalf("expected 0 issues on clean pkg1, got %+v", items)
	}
	reusedAfterCold := shared.links.Reused()

	// 2. Single-file edit on c.dart introduces type error; SDK cycles are reused!
	_ = os.WriteFile(filepath.Join(pkg1, "lib", "c.dart"), []byte("import 'b.dart';\nString c() => b();\n"), 0644)
	items := callAndCompare(pkg1)
	if len(items) != 1 || items[0].Code != "return_of_invalid_type" {
		t.Fatalf("expected return_of_invalid_type after c.dart edit, got %+v", items)
	}
	if shared.links.Reused() <= reusedAfterCold {
		t.Fatalf("expected shared SDK cycles to be reused on edit (reused=%d, before=%d)", shared.links.Reused(), reusedAfterCold)
	}

	// 3. Edit b.dart (imported by c.dart) -> c.dart must see updated return type!
	reusedBeforeDepEdit := shared.links.Reused()
	_ = os.WriteFile(filepath.Join(pkg1, "lib", "b.dart"), []byte("String b() => 'fixed';\n"), 0644)
	if items := callAndCompare(pkg1); len(items) != 0 {
		t.Fatalf("expected 0 issues after b.dart returns String, got %+v", items)
	}
	if shared.links.Reused() <= reusedBeforeDepEdit {
		t.Fatalf("expected shared SDK cycles reused on dep edit")
	}

	// 4. Separate package (monorepo jump) reuses hot SDK cycles!
	reusedBeforePkg2 := shared.links.Reused()
	pkg2 := makePkg("pkg_two", map[string]string{
		"pubspec.yaml":  "name: pkg_two\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/main.dart": "import 'dart:async';\nvoid run() {}\n",
	})
	items2 := callAndCompare(pkg2)
	if len(items2) != 1 || !strings.Contains(items2[0].Code, "unused_import") {
		t.Fatalf("expected unused_import on pkg2, got %+v", items2)
	}
	if shared.links.Reused() <= reusedBeforePkg2 {
		t.Fatalf("expected monorepo pkg2 to reuse hot SDK cycles (reused=%d, before=%d)", shared.links.Reused(), reusedBeforePkg2)
	}
}

func TestAnalyzePreLinkNarrowingPreservesOrphanPartDocImportParity(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	root := t.TempDir()
	for rel, content := range map[string]string{
		"pubspec.yaml":          "name: docimp_pkg\nenvironment:\n  sdk: '>=3.14.0 <4.0.0'\n",
		"analysis_options.yaml": "linter:\n  rules:\n    - comment_references\n",
		"lib/orphan.dart":       "part of 'missing_owner.dart';\nclass OrphanType {}\n",
		"lib/a.dart":            "/// @docImport 'orphan.dart';\n/// See [OrphanType].\nint a() => 1;\n",
	} {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Cold run populates per-library cache for both lib/orphan.dart and lib/a.dart.
	_, _, _ = assertMatchesUncached(t, root, "--no-pub")

	// Edit ONLY lib/a.dart so lib/orphan.dart hits the per-library cache while
	// lib/a.dart misses and exercises narrowed linking with @docImport to the
	// orphan part. Output must match DARTGO_NO_CACHE=1 byte-for-byte.
	aPath := filepath.Join(root, "lib", "a.dart")
	if err := os.WriteFile(aPath, []byte("/// @docImport 'orphan.dart';\n/// See [OrphanType] again.\nint a() => 2;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hitsBefore := store.Stats.LibHits.Load()
	missesBefore := store.Stats.LibMisses.Load()
	_, _, _ = assertMatchesUncached(t, root, "--no-pub")
	if store.Stats.LibHits.Load()-hitsBefore != 1 || store.Stats.LibMisses.Load()-missesBefore != 1 {
		t.Fatalf("expected 1 lib hit (orphan.dart) and 1 lib miss (a.dart), got %d / %d",
			store.Stats.LibHits.Load()-hitsBefore, store.Stats.LibMisses.Load()-missesBefore)
	}
}

func TestAnalyzeDaemonSubprocessSpawnSetsidAndCleanExit(t *testing.T) {
	sockDir, err := os.MkdirTemp("/tmp", "dg-sub-ok-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "worker.sock")
	metaFile := filepath.Join(t.TempDir(), "meta")

	t.Setenv("DARTGO_TEST_DAEMON_HELPER", "serve")
	t.Setenv("DARTGO_TEST_DAEMON_META_FILE", metaFile)
	t.Setenv("DARTGO_DAEMON_IDLE", "400ms")
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "0")

	// Auto-spawn a real detached `_analyze-daemon` child process via spawnDetachedDaemon.
	if _, aerr, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{}, true); !ok || aerr != nil {
		t.Fatalf("CallDaemon(autoSpawn=true) failed: ok=%v err=%v", ok, aerr)
	}

	childPID, childPGID, childWD := parseDaemonTestMeta(t, metaFile)
	t.Cleanup(func() {
		if childPID > 0 {
			_ = syscall.Kill(childPID, syscall.SIGTERM)
		}
	})
	parentPGID, err := syscall.Getpgid(0)
	if err != nil {
		t.Fatalf("Getpgid(0): %v", err)
	}
	if childPID <= 0 || childPGID != childPID {
		t.Fatalf("expected detached child to lead its own session/pgrp (Setsid): pid=%d pgid=%d", childPID, childPGID)
	}
	if childPGID == parentPGID {
		t.Fatalf("expected detached child pgid (%d) != parent pgid (%d)", childPGID, parentPGID)
	}
	if childWD != "/" {
		t.Fatalf("expected detached child cwd %q, want %q", childWD, "/")
	}

	// Overlapping requests with DARTGO_DAEMON_TIMEOUT=0 against the live subprocess.
	missingTarget := filepath.Join(t.TempDir(), "does_not_exist.dart")
	cacheDir := t.TempDir()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, aerr, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{
				TargetItems: []string{missingTarget},
				SDK:         "/nonexistent-sdk",
				CacheDir:    cacheDir,
			}, false)
			if !ok {
				t.Errorf("overlapping CallDaemon fell back unexpectedly")
			}
			if aerr == nil {
				t.Errorf("expected analysis error for missing target %q", missingTarget)
			}
		}()
	}
	wg.Wait()

	// Wait for idle exit; child must exit cleanly, unlink socket, and be reaped (ESRCH, no zombie).
	reaped := false
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		if errors.Is(syscall.Kill(childPID, 0), syscall.ESRCH) {
			reaped = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !reaped {
		t.Fatalf("spawned daemon pid %d did not exit and get reaped cleanly (possible zombie or hung idle exit)", childPID)
	}
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("expected socket %q to be unlinked after idle exit, stat err=%v", sock, err)
	}
}

func TestAnalyzeDaemonSubprocessEarlyExitReapsChild(t *testing.T) {
	sockDir, err := os.MkdirTemp("/tmp", "dg-sub-fail-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "worker.sock")
	metaFile := filepath.Join(t.TempDir(), "meta")

	t.Setenv("DARTGO_TEST_DAEMON_HELPER", "exit-fail")
	t.Setenv("DARTGO_TEST_DAEMON_META_FILE", metaFile)
	t.Setenv("DARTGO_DAEMON_IDLE", "400ms")
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")

	t0 := time.Now()
	_, _, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{}, true)
	elapsed := time.Since(t0)
	if ok {
		t.Fatal("expected CallDaemon to return ok=false when spawned child exits without listening")
	}
	if elapsed > 2*time.Second {
		t.Fatalf("early-exit CallDaemon took %v, expected prompt fallback far below 30s spawn limit", elapsed)
	}

	childPID, childPGID, _ := parseDaemonTestMeta(t, metaFile)
	parentPGID, err := syscall.Getpgid(0)
	if err != nil {
		t.Fatalf("Getpgid(0): %v", err)
	}
	if childPID <= 0 || childPGID != childPID || childPGID == parentPGID {
		t.Fatalf("expected spawned child to run with Setsid: pid=%d pgid=%d parentPGID=%d", childPID, childPGID, parentPGID)
	}
	// CallDaemon only wakes on <-exited after cmd.Wait() returns, so the child must already be reaped (no zombie).
	if err := syscall.Kill(childPID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("expected exited child pid %d to be reaped (ESRCH), got Kill(0) err=%v", childPID, err)
	}
}

func TestAnalyzeDaemonTimeoutZeroOverlappingRequests(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "0")
	sockDir, err := os.MkdirTemp("/tmp", "dg-sub-to0-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "worker.sock")

	var (
		inFlight    atomic.Int32
		maxInFlight atomic.Int32
		afterCalls  atomic.Int32
	)
	done := make(chan error, 1)
	go func() {
		done <- analyzecache.ServeDaemon(sock, 400*time.Millisecond, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
			cur := inFlight.Add(1)
			for {
				prev := maxInFlight.Load()
				if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(100 * time.Millisecond)
			inFlight.Add(-1)
			return []analyzecache.FinalItem{{
				File:    req.TargetItems[0],
				Line:    1,
				Column:  1,
				Message: "ok",
			}}, nil
		}, func() bool {
			time.Sleep(25 * time.Millisecond)
			afterCalls.Add(1)
			return false
		})
	}()

	ready := false
	for range 100 {
		if _, _, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	const n = 4
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			target := fmt.Sprintf("/proj/pkg_%d/lib/a.dart", idx)
			got, aerr, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{
				TargetItems: []string{target},
				SDK:         "/sdk",
			}, false)
			if !ok || aerr != nil {
				t.Errorf("request %d failed: ok=%v err=%v", idx, ok, aerr)
				return
			}
			if len(got) != 1 || got[0].File != target {
				t.Errorf("request %d got %+v, want single item for %q", idx, got, target)
			}
		}(i)
	}
	wg.Wait()

	if got := maxInFlight.Load(); got != 1 {
		t.Fatalf("maxInFlight = %d, want 1 (serialized)", got)
	}
	if got := afterCalls.Load(); got < n-1 {
		t.Fatalf("afterCalls before shutdown = %d, want at least %d (afterRequest runs before next queued request)", got, n-1)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down after idle timeout")
	}
	if got := afterCalls.Load(); got != n {
		t.Fatalf("afterCalls after shutdown = %d, want %d", got, n)
	}
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("expected socket %q to be unlinked after idle exit, stat err=%v", sock, err)
	}
}

// A script can hold a lock or read a pipe that dartgo inherits. The worker must not keep
// it open after the run.
func TestAnalyzeDaemonClosesInheritedFiles(t *testing.T) {
	sockDir, err := os.MkdirTemp("/tmp", "dg-fds-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	metaFile := filepath.Join(t.TempDir(), "meta")
	t.Setenv("DARTGO_TEST_DAEMON_HELPER", "serve")
	t.Setenv("DARTGO_TEST_DAEMON_META_FILE", metaFile)
	t.Setenv("DARTGO_DAEMON_IDLE", "20s")
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "0")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	inherited, err := syscall.Dup(int(w.Fd())) // a duplicate is not close-on-exec
	if err != nil {
		t.Fatal(err)
	}
	_, aerr, ok := analyzecache.CallDaemon(filepath.Join(sockDir, "worker.sock"), analyzecache.DaemonRequest{}, true)
	syscall.Close(inherited)
	w.Close()
	if !ok || aerr != nil {
		t.Fatalf("CallDaemon: ok=%v err=%v", ok, aerr)
	}
	pid, _, _ := parseDaemonTestMeta(t, metaFile)
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGTERM) })

	if err := r.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("reading a pipe the worker inherited: %v, want EOF", err)
	}
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("the worker stopped: %v", err)
	}
}

func TestWorkerReachable(t *testing.T) {
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name string
		do   func(exe, sdk, cache string) error
		want bool
	}{
		{"nothing changed", func(exe, sdk, cache string) error { return nil }, true},
		{"cache used", func(exe, sdk, cache string) error { write(filepath.Join(cache, "x"), ""); return nil }, true},
		{"dartgo replaced", func(exe, sdk, cache string) error { write(exe+".new", "one"); return os.Rename(exe+".new", exe) }, false},
		{"dartgo removed", func(exe, sdk, cache string) error { return os.Remove(exe) }, false},
		{"SDK upgraded in place", func(exe, sdk, cache string) error { write(filepath.Join(sdk, "version"), "2"); return nil }, false},
		{"cache deleted", func(exe, sdk, cache string) error { return os.RemoveAll(cache) }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			exe, sdk, cache := filepath.Join(dir, "dartgo"), filepath.Join(dir, "sdk"), filepath.Join(dir, "cache")
			write(exe, "one")
			write(filepath.Join(sdk, "version"), "1")
			reachable := workerReachable(exe, analyzecache.DaemonSocketPath(version, sdk, cache), sdk, cache)
			if err := tt.do(exe, sdk, cache); err != nil {
				t.Fatal(err)
			}
			if got := reachable(); got != tt.want {
				t.Fatalf("reachable = %v, want %v", got, tt.want)
			}
		})
	}
}
