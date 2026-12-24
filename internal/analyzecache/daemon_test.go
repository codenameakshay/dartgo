//go:build unix

package analyzecache

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
)

func TestDaemonConfigAndSocketPath(t *testing.T) {
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_NO_DAEMON", "")
	t.Setenv("DARTGO_TIMING", "")
	t.Setenv("DARTGO_PHASE_TIMINGS", "")
	t.Setenv("DARTGO_CYCLE_TIMINGS", "")
	if DaemonDisabled() {
		t.Fatal("expected DaemonDisabled() == false by default")
	}

	for _, envVar := range []string{"DARTGO_NO_DAEMON", "DARTGO_NO_CACHE", "DARTGO_TIMING", "DARTGO_PHASE_TIMINGS", "DARTGO_CYCLE_TIMINGS"} {
		t.Setenv(envVar, "1")
		if !DaemonDisabled() {
			t.Fatalf("expected DaemonDisabled() == true when %s=1", envVar)
		}
		t.Setenv(envVar, "")
	}

	t.Setenv("DARTGO_DAEMON_IDLE", "")
	if got := DaemonIdleTimeout(); got != 10*time.Minute {
		t.Fatalf("DaemonIdleTimeout() by default = %v, want 10m", got)
	}
	t.Setenv("DARTGO_DAEMON_IDLE", "250ms")
	if got := DaemonIdleTimeout(); got != 250*time.Millisecond {
		t.Fatalf("DaemonIdleTimeout() = %v, want 250ms", got)
	}
	t.Setenv("DARTGO_DAEMON_IDLE", "invalid")
	if got := DaemonIdleTimeout(); got != defaultDaemonIdle {
		t.Fatalf("DaemonIdleTimeout() on invalid = %v, want %v", got, defaultDaemonIdle)
	}

	t.Setenv("PUB_CACHE", "/pub/a")
	s1 := DaemonSocketPath("v1", "/sdk/a", "/cache/1")
	s2 := DaemonSocketPath("v2", "/sdk/a", "/cache/1")
	s3 := DaemonSocketPath("v1", "/sdk/b", "/cache/1")
	s4 := DaemonSocketPath("v1", "/sdk/a", "/cache/2")
	t.Setenv("PUB_CACHE", "/pub/b")
	s5 := DaemonSocketPath("v1", "/sdk/a", "/cache/1")
	if len(s1) > 96 {
		t.Fatalf("socket path too long for macOS sun_path: %d (%q)", len(s1), s1)
	}
	if s1 == s2 || s1 == s3 || s1 == s4 || s1 == s5 {
		t.Fatalf("socket paths must be distinct across version/sdk/cache/PUB_CACHE: %q %q %q %q %q", s1, s2, s3, s4, s5)
	}
}

func TestDaemonServeCallPanicRecoveryStaleSocketAndIdleExit(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	// Keep temp socket path short for macOS sun_path (104 byte limit).
	dir, err := os.MkdirTemp("/tmp", "dg-dtest-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "worker.sock")

	// Create a stale socket file first (no listener) to verify stale cleanup.
	staleLn, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	// Close without removing? Go's UnixListener unlinks on Close, so create a
	// regular stub file at sock path to simulate a stale socket entry.
	_ = staleLn.Close()
	if err := os.WriteFile(sock, nil, 0600); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	var afterCalls atomic.Int32
	wantItems := []FinalItem{
		{
			File:     "/proj/lib/a.dart",
			Line:     3,
			Column:   7,
			Severity: diagnostic.SeverityError,
			Message:  "Bad type.",
			Code:     "invalid_assignment",
		},
	}

	done := make(chan error, 1)
	go func() {
		done <- ServeDaemon(sock, 300*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			calls.Add(1)
			switch req.TargetItems[0] {
			case "/ok":
				return wantItems, nil
			case "/err":
				return nil, errors.New("unsupported option")
			case "/panic":
				panic("simulated handler crash")
			default:
				return nil, nil
			}
		}, func() bool {
			afterCalls.Add(1)
			return false
		})
	}()

	// Wait for socket to be ready.
	ready := false
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	// Normal RPC returns exact items.
	got, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk", UsePlugins: true}, false)
	if !ok || aerr != nil || !reflect.DeepEqual(got, wantItems) {
		t.Fatalf("CallDaemon(/ok) = (%+v, %v, %v), want (%+v, nil, true)", got, aerr, ok, wantItems)
	}

	// Analysis error is forwarded cleanly (ok == true, aerr != nil).
	_, aerr, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/err"}, SDK: "/sdk"}, false)
	if !ok || aerr == nil || aerr.Error() != "unsupported option" {
		t.Fatalf("CallDaemon(/err) = (%v, %v), want (unsupported option, true)", aerr, ok)
	}

	// Handler panic triggers immediate transparent fallback (ok == false) even
	// with autoSpawn == true, without retrying for the spawn wait limit.
	panicStart := time.Now()
	_, _, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/panic"}, SDK: "/sdk"}, true)
	if ok {
		t.Fatal("expected ok == false on handler panic for transparent fallback")
	}
	if dt := time.Since(panicStart); dt > 300*time.Millisecond {
		t.Fatalf("mid-flight RPC failure retried instead of falling back immediately (%v)", dt)
	}

	// Concurrent requests serialize cleanly after panic recovery.
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, err, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk"}, false)
			if !ok || err != nil || !reflect.DeepEqual(items, wantItems) {
				t.Errorf("concurrent CallDaemon failed: items=%+v err=%v ok=%v", items, err, ok)
			}
		}()
	}
	wg.Wait()

	if calls.Load() != 7 {
		t.Fatalf("calls = %d, want 7", calls.Load())
	}
	// The last reply can arrive before its afterRequest finishes, so only the
	// first six are guaranteed done here.
	if afterCalls.Load() < 6 {
		t.Fatalf("afterCalls = %d, want at least 6", afterCalls.Load())
	}

	// Wait for idle timeout to cleanly shut down and unlink socket.
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down after idle timeout")
	}
	if afterCalls.Load() != 7 {
		t.Fatalf("afterCalls = %d, want 7 (afterRequest also runs after a panic)", afterCalls.Load())
	}
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("expected socket to be unlinked on shutdown, stat err=%v", err)
	}
}

func TestDaemonPrivateDirAndSocketOwnershipUnlink(t *testing.T) {
	base, err := os.MkdirTemp("/tmp", "dg-own-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })

	// Private socket dir enforces 0700 and rejects symlinks.
	privDir := filepath.Join(base, "priv")
	if err := ensurePrivateSocketDir(privDir); err != nil {
		t.Fatalf("ensurePrivateSocketDir failed: %v", err)
	}
	st, err := os.Stat(privDir)
	if err != nil || st.Mode().Perm() != 0700 {
		t.Fatalf("expected 0700 perms on socket dir, got %v (err=%v)", st.Mode().Perm(), err)
	}
	symDir := filepath.Join(base, "sym")
	if err := os.Symlink(privDir, symDir); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateSocketDir(symDir); err == nil {
		t.Fatal("expected ensurePrivateSocketDir to reject symlink")
	}

	// Simulate shutdown race: Daemon A binds sock, closes listener without
	// unlinking, Daemon B replaces sock (possibly reusing the exact same inode
	// on Linux ext4!), then Daemon A runs unlinkOwnedSocket(sock, ownerA) ->
	// MUST NOT unlink Daemon B's live socket!
	sock := filepath.Join(privDir, "worker.sock")
	lnA, ownerA, ownedA, err := listenDaemonSocket(sock)
	if err != nil || !ownedA || !ownerA.id.valid || ownerA.token == "" {
		t.Fatalf("Daemon A listen failed: owned=%v owner=%+v err=%v", ownedA, ownerA, err)
	}
	_ = lnA.Close() // SetUnlinkOnClose(false) preserves sock until replacement

	lnB, ownerB, ownedB, err := listenDaemonSocket(sock)
	if err != nil || !ownedB || !ownerB.id.valid || ownerB.token == "" {
		t.Fatalf("Daemon B listen failed: owned=%v owner=%+v err=%v", ownedB, ownerB, err)
	}
	defer func() {
		_ = lnB.Close()
		unlinkOwnedSocket(sock, ownerB)
	}()
	if ownerA.token == ownerB.token {
		t.Fatalf("expected distinct owner tokens for A and B, both %q", ownerA.token)
	}

	// Daemon A finishes draining and attempts cleanup: MUST leave Daemon B's socket intact,
	// even if the filesystem recycled the same (dev, ino)!
	unlinkOwnedSocket(sock, ownerA)
	if got := socketID(sock); !got.valid || got != ownerB.id {
		t.Fatalf("Daemon A unlinked Daemon B's live socket! got=%+v want=%+v", got, ownerB.id)
	}
	// Prove Daemon B's socket is still live and connectable.
	accepted := make(chan struct{}, 1)
	go func() {
		if c, err := lnB.Accept(); err == nil {
			_ = c.Close()
			accepted <- struct{}{}
		}
	}()
	if conn, err := net.DialTimeout("unix", sock, time.Second); err != nil {
		t.Fatalf("Daemon B socket no longer connectable after Daemon A cleanup: %v", err)
	} else {
		_ = conn.Close()
	}
	select {
	case <-accepted:
	case <-time.After(time.Second):
		t.Fatal("Daemon B did not accept connection on live socket")
	}

	// Concurrent startup while Daemon B is alive: Daemon C must see owned==false and leave B intact.
	lnC, _, ownedC, err := listenDaemonSocket(sock)
	if err != nil || ownedC || lnC != nil {
		t.Fatalf("expected Daemon C to yield to live Daemon B: owned=%v err=%v", ownedC, err)
	}
	if got := socketID(sock); !got.valid || got != ownerB.id {
		t.Fatalf("Daemon C disturbed Daemon B's socket! got=%+v want=%+v", got, ownerB.id)
	}
}

func TestDaemonClientVerifiesDirDeadlinesAndProfilingBypass(t *testing.T) {
	// 1. Profiling env vars must bypass daemon so two processes never race on profile files.
	for _, env := range []string{"DARTGO_CPUPROFILE", "DARTGO_ALLOCPROFILE", "DARTGO_HEAPPROFILE"} {
		t.Run("bypass_"+env, func(t *testing.T) {
			t.Setenv("DARTGO_NO_DAEMON", "")
			t.Setenv("DARTGO_NO_CACHE", "")
			t.Setenv(env, "/tmp/out.prof")
			if !DaemonDisabled() {
				t.Fatalf("expected DaemonDisabled()=true when %s is set", env)
			}
		})
	}

	// 2. Client must refuse to dial a socket inside a directory with non-0700 perms.
	shortBase, err := os.MkdirTemp("/tmp", "dgtest-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(shortBase) })
	badDir := filepath.Join(shortBase, "wide")
	if err := os.Mkdir(badDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(badDir, 0755); err != nil {
		t.Fatal(err)
	}
	badSock := filepath.Join(badDir, "evil.sock")
	ln, err := net.Listen("unix", badSock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	dialedEvil := make(chan struct{}, 1)
	go func() {
		if c, err := ln.Accept(); err == nil {
			dialedEvil <- struct{}{}
			_ = c.Close()
		}
	}()
	_, _, ok := CallDaemon(badSock, DaemonRequest{TargetItems: []string{"/a"}, SDK: "/sdk"}, true)
	if ok {
		t.Fatal("expected CallDaemon to reject socket in 0755 directory")
	}
	select {
	case <-dialedEvil:
		t.Fatal("client dialed socket in untrusted 0755 directory before verifying ownership/perms")
	case <-time.After(30 * time.Millisecond):
	}

	// 3. Connected client RPC deadline + stalled incomplete client does not block daemon shutdown.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	origFrame, origRPC := daemonFrameDeadline, daemonRPCTimeout
	daemonFrameDeadline = 120 * time.Millisecond
	daemonRPCTimeout = 150 * time.Millisecond
	t.Cleanup(func() {
		daemonFrameDeadline = origFrame
		daemonRPCTimeout = origRPC
	})

	goodDir := filepath.Join(shortBase, "priv")
	if err := ensurePrivateSocketDir(goodDir); err != nil {
		t.Fatal(err)
	}
	goodSock := filepath.Join(goodDir, "ad.sock")
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(goodSock, 200*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			if len(req.TargetItems) == 1 && req.TargetItems[0] == "/hang" {
				time.Sleep(500 * time.Millisecond)
			}
			return nil, nil
		}, nil)
	}()

	// Wait until socket is ready.
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		if _, _, ok := CallDaemon(goodSock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk"}, false); ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Client waiting on a hung handler must time out promptly and fall back.
	t0 := time.Now()
	if _, _, ok := CallDaemon(goodSock, DaemonRequest{TargetItems: []string{"/hang"}, SDK: "/sdk"}, false); ok {
		t.Fatal("expected hung RPC to time out and return ok=false")
	}
	if elapsed := time.Since(t0); elapsed > 400*time.Millisecond {
		t.Fatalf("hung RPC took %v, expected bounded timeout near 150ms", elapsed)
	}

	// Stalled client that connects without sending a frame must NOT prevent idle shutdown.
	stalled, err := net.DialTimeout("unix", goodSock, time.Second)
	if err != nil {
		t.Fatalf("dial stalled conn: %v", err)
	}
	defer stalled.Close()

	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stalled incomplete connection prevented ServeDaemon idle shutdown")
	}

	// 4. Relative PUB_CACHE / SDK / cacheDir canonicalize identically from different CWDs.
	base := t.TempDir()
	realSDK := filepath.Join(base, "real-sdk")
	_ = os.MkdirAll(realSDK, 0755)
	_ = os.WriteFile(filepath.Join(realSDK, "version"), []byte("3.14.0\n"), 0644)
	linkDir := filepath.Join(base, "proj")
	_ = os.MkdirAll(linkDir, 0755)
	linkSDK := filepath.Join(linkDir, "sdk-link")
	if err := os.Symlink(realSDK, linkSDK); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(base, "cache")
	_ = os.MkdirAll(cacheDir, 0755)
	t.Setenv("PUB_CACHE", filepath.Join(base, "pub"))
	p1 := DaemonSocketPath("v1", realSDK, cacheDir)
	p2 := DaemonSocketPath("v1", linkSDK, cacheDir)
	if p1 != p2 {
		t.Fatalf("expected symlinked SDK to canonicalize to same socket path: %q vs %q", p1, p2)
	}
	// Relative TMPDIR must still produce an absolute socket path.
	t.Setenv("TMPDIR", "rel-tmp")
	pRel := DaemonSocketPath("v1", realSDK, cacheDir)
	if !filepath.IsAbs(pRel) {
		t.Fatalf("expected absolute socket path even with relative TMPDIR, got %q", pRel)
	}
}

func TestDaemonRPCTimeoutParsing(t *testing.T) {
	orig := daemonRPCTimeout
	t.Cleanup(func() { daemonRPCTimeout = orig })

	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	if got := DaemonRPCTimeout(); got != 5*time.Minute {
		t.Fatalf("DaemonRPCTimeout() unset = %v, want 5m", got)
	}

	// Test override of package var is still honored when env var is unset.
	daemonRPCTimeout = 123 * time.Millisecond
	if got := DaemonRPCTimeout(); got != 123*time.Millisecond {
		t.Fatalf("DaemonRPCTimeout() with var override = %v, want 123ms", got)
	}
	daemonRPCTimeout = orig

	cases := []struct {
		raw  string
		want time.Duration
	}{
		{"0", 0},
		{"0s", 0},
		{"  0ms  ", 0},
		{"100ms", 100 * time.Millisecond},
		{"2m", 2 * time.Minute},
		{"-1s", orig},
		{"-5ms", orig},
		{"invalid", orig},
		{"   ", orig},
	}
	for _, tc := range cases {
		t.Setenv("DARTGO_DAEMON_TIMEOUT", tc.raw)
		if got := DaemonRPCTimeout(); got != tc.want {
			t.Fatalf("DaemonRPCTimeout(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestDaemonRPCTimeoutRuntime(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	dir, err := os.MkdirTemp("/tmp", "dg-to-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "worker.sock")

	origRPC := daemonRPCTimeout
	daemonRPCTimeout = 100 * time.Millisecond
	t.Cleanup(func() { daemonRPCTimeout = origRPC })

	wantItems := []FinalItem{{File: "/proj/lib/slow.dart", Line: 1, Column: 1, Message: "ok"}}
	done := make(chan error, 1)
	go func() {
		done <- ServeDaemon(sock, 300*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			if len(req.TargetItems) == 1 && req.TargetItems[0] == "/slow" {
				time.Sleep(250 * time.Millisecond)
			}
			return wantItems, nil
		}, nil)
	}()

	ready := false
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	// DARTGO_DAEMON_TIMEOUT=0 disables the wait limit even when handler exceeds daemonRPCTimeout.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "0")
	got, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/slow"}, SDK: "/sdk"}, false)
	if !ok || aerr != nil || !reflect.DeepEqual(got, wantItems) {
		t.Fatalf("CallDaemon with timeout=0 = (%+v, %v, %v), want (%+v, nil, true)", got, aerr, ok, wantItems)
	}

	// Dynamic per-client override against the same already-running worker: short timeout falls back promptly.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "80ms")
	t0 := time.Now()
	if _, _, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/slow"}, SDK: "/sdk"}, false); ok {
		t.Fatal("expected CallDaemon with DARTGO_DAEMON_TIMEOUT=80ms to time out and fall back")
	}
	if dt := time.Since(t0); dt > 220*time.Millisecond {
		t.Fatalf("short DARTGO_DAEMON_TIMEOUT took %v, expected prompt fallback near 80ms", dt)
	}

	// Dynamic per-client override back to a generous timeout succeeds against the same worker.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "1s")
	got, aerr, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/slow"}, SDK: "/sdk"}, false)
	if !ok || aerr != nil || !reflect.DeepEqual(got, wantItems) {
		t.Fatalf("CallDaemon with timeout=1s = (%+v, %v, %v), want (%+v, nil, true)", got, aerr, ok, wantItems)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down after idle timeout")
	}
}

func TestDaemonSocketPathIndependentOfTMPDIR(t *testing.T) {
	base := t.TempDir()
	sdkDir := filepath.Join(base, "sdk")
	cacheDir := filepath.Join(base, "cache")
	_ = os.MkdirAll(sdkDir, 0755)
	_ = os.MkdirAll(cacheDir, 0755)
	t.Setenv("PUB_CACHE", filepath.Join(base, "pub"))

	wantDir := filepath.Join("/tmp", fmt.Sprintf("dg-%d", os.Getuid()))
	tmpdirs := []string{
		"",
		"/var/folders/xx/yy/T",
		t.TempDir(),
		"rel-tmp",
	}
	var first string
	for _, td := range tmpdirs {
		t.Setenv("TMPDIR", td)
		got := DaemonSocketPath("v1", sdkDir, cacheDir)
		if filepath.Dir(got) != wantDir {
			t.Fatalf("TMPDIR=%q: dir = %q, want %q", td, filepath.Dir(got), wantDir)
		}
		name := filepath.Base(got)
		if !strings.HasPrefix(name, "ad-") || !strings.HasSuffix(name, ".sock") {
			t.Fatalf("TMPDIR=%q: unexpected socket name %q", td, name)
		}
		if len(got) > 96 {
			t.Fatalf("TMPDIR=%q: socket path too long (%d): %q", td, len(got), got)
		}
		if first == "" {
			first = got
		} else if got != first {
			t.Fatalf("TMPDIR=%q produced %q, want identical %q", td, got, first)
		}
	}
}

func TestDaemonSpawnWaitEarlyExitAndCompetingOwner(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	if daemonSpawnWaitLimit != 30*time.Second {
		t.Fatalf("daemonSpawnWaitLimit = %v, want 30s", daemonSpawnWaitLimit)
	}

	t.Run("slow_start_beyond_old_limit", func(t *testing.T) {
		dir, err := os.MkdirTemp("/tmp", "dg-slow-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		sock := filepath.Join(dir, "worker.sock")

		wantItems := []FinalItem{{File: "/proj/lib/a.dart", Line: 2, Column: 3, Message: "slow-start"}}
		serveDone := make(chan error, 1)

		origSpawn := spawnDaemon
		t.Cleanup(func() { spawnDaemon = origSpawn })
		spawnDaemon = func(s, sdk string, idle time.Duration) (<-chan struct{}, error) {
			exited := make(chan struct{})
			go func() {
				defer close(exited)
				time.Sleep(1600 * time.Millisecond)
				serveDone <- ServeDaemon(s, 200*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
					return wantItems, nil
				}, nil)
			}()
			return exited, nil
		}

		t0 := time.Now()
		got, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk"}, true)
		if !ok || aerr != nil || !reflect.DeepEqual(got, wantItems) {
			t.Fatalf("CallDaemon slow start = (%+v, %v, %v), want (%+v, nil, true)", got, aerr, ok, wantItems)
		}
		if dt := time.Since(t0); dt < 1500*time.Millisecond {
			t.Fatalf("expected slow start to wait >1.5s, got %v", dt)
		}

		select {
		case err := <-serveDone:
			if err != nil {
				t.Fatalf("ServeDaemon returned error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("daemon did not shut down after idle timeout")
		}
	})

	t.Run("early_exit_without_listening", func(t *testing.T) {
		dir, err := os.MkdirTemp("/tmp", "dg-exit-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		sock := filepath.Join(dir, "worker.sock")

		origSpawn := spawnDaemon
		t.Cleanup(func() { spawnDaemon = origSpawn })
		spawnDaemon = func(s, sdk string, idle time.Duration) (<-chan struct{}, error) {
			exited := make(chan struct{})
			go func() {
				time.Sleep(20 * time.Millisecond)
				close(exited)
			}()
			return exited, nil
		}

		t0 := time.Now()
		if _, _, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk"}, true); ok {
			t.Fatal("expected ok == false when spawned worker exits without listening")
		}
		if dt := time.Since(t0); dt > time.Second {
			t.Fatalf("early-exit fallback took %v, expected far less than 30s", dt)
		}
	})

	t.Run("exit_because_another_worker_owns_socket", func(t *testing.T) {
		dir, err := os.MkdirTemp("/tmp", "dg-race-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		sock := filepath.Join(dir, "worker.sock")

		wantItems := []FinalItem{{File: "/proj/lib/race.dart", Line: 4, Column: 5, Message: "winner"}}
		winnerDone := make(chan error, 1)
		loserDone := make(chan error, 1)

		origSpawn := spawnDaemon
		t.Cleanup(func() { spawnDaemon = origSpawn })
		spawnDaemon = func(s, sdk string, idle time.Duration) (<-chan struct{}, error) {
			exited := make(chan struct{})
			go func() {
				defer close(exited)
				// Wait briefly so CallDaemon enters its backoff sleep before the
				// winning worker binds and our spawned worker exits on !owned.
				time.Sleep(40 * time.Millisecond)
				go func() {
					winnerDone <- ServeDaemon(s, 250*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
						return wantItems, nil
					}, nil)
				}()
				for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
					if c, derr := net.DialTimeout("unix", s, 50*time.Millisecond); derr == nil {
						_ = c.Close()
						break
					}
					time.Sleep(2 * time.Millisecond)
				}
				// Spawned worker tries to listen, sees winner already owns sock, and exits cleanly.
				loserDone <- ServeDaemon(s, 250*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
					return nil, errors.New("loser should never serve")
				}, nil)
			}()
			return exited, nil
		}

		t0 := time.Now()
		got, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/ok"}, SDK: "/sdk"}, true)
		if !ok || aerr != nil || !reflect.DeepEqual(got, wantItems) {
			t.Fatalf("CallDaemon post-exit dial = (%+v, %v, %v), want (%+v, nil, true)", got, aerr, ok, wantItems)
		}
		if dt := time.Since(t0); dt > 2*time.Second {
			t.Fatalf("post-exit dial took %v, expected prompt completion", dt)
		}
		if err := <-loserDone; err != nil {
			t.Fatalf("competing ServeDaemon returned error: %v", err)
		}
		select {
		case err := <-winnerDone:
			if err != nil {
				t.Fatalf("winning ServeDaemon returned error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("winning daemon did not shut down after idle timeout")
		}
	})
}

func TestDaemonSkipsDisconnectedQueuedRequest(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	dir, err := os.MkdirTemp("/tmp", "dg-disc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "worker.sock")

	blockEntered := make(chan struct{})
	unblock := make(chan struct{})
	var abandonedRuns atomic.Int32
	var liveRuns atomic.Int32
	var afterCalls atomic.Int32

	wantBlock := []FinalItem{{File: "/proj/lib/block.dart", Line: 1, Column: 1, Message: "block"}}
	wantLive := []FinalItem{{File: "/proj/lib/live.dart", Line: 2, Column: 2, Message: "live"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 300*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/block":
				close(blockEntered)
				<-unblock
				return wantBlock, nil
			case "/abandoned":
				abandonedRuns.Add(1)
				return nil, nil
			case "/live":
				liveRuns.Add(1)
				return wantLive, nil
			default:
				return nil, nil
			}
		}, func() bool {
			afterCalls.Add(1)
			return false
		})
	}()

	ready := false
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	type callRes struct {
		items []FinalItem
		err   error
		ok    bool
	}
	blockResCh := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/block"}, SDK: "/sdk"}, false)
		blockResCh <- callRes{items, aerr, ok}
	}()
	select {
	case <-blockEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("blocking request never entered handler")
	}

	// Queue a request whose client times out and disconnects while waiting on reqMu.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "80ms")
	if _, _, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/abandoned"}, SDK: "/sdk"}, false); ok {
		t.Fatal("expected abandoned queued request to time out on client")
	}
	// Give the kernel a brief moment to deliver the close to the worker socket.
	time.Sleep(30 * time.Millisecond)

	// Queue a live request behind the active request while still blocked.
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	liveResCh := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/live"}, SDK: "/sdk"}, false)
		liveResCh <- callRes{items, aerr, ok}
	}()
	time.Sleep(30 * time.Millisecond)

	close(unblock)

	blockRes := <-blockResCh
	if !blockRes.ok || blockRes.err != nil || !reflect.DeepEqual(blockRes.items, wantBlock) {
		t.Fatalf("block request = %+v, want ok with %+v", blockRes, wantBlock)
	}
	liveRes := <-liveResCh
	if !liveRes.ok || liveRes.err != nil || !reflect.DeepEqual(liveRes.items, wantLive) {
		t.Fatalf("live request = %+v, want ok with %+v", liveRes, wantLive)
	}

	if got := abandonedRuns.Load(); got != 0 {
		t.Fatalf("abandoned request ran handler %d times, want 0", got)
	}
	if got := liveRuns.Load(); got != 1 {
		t.Fatalf("live request ran handler %d times, want 1", got)
	}

	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down after idle timeout")
	}
	if got := afterCalls.Load(); got != 2 {
		t.Fatalf("afterCalls = %d, want 2 (abandoned request must skip afterRequest)", got)
	}
}

func TestDaemonAfterRequestRunsBeforeNextQueuedRequest(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	dir, err := os.MkdirTemp("/tmp", "dg-after-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "worker.sock")

	req1Entered := make(chan struct{})
	allowReq1Return := make(chan struct{})
	after1Started := make(chan struct{})
	allowAfter1Finish := make(chan struct{})
	req2Started := make(chan struct{})

	var (
		eventsMu   sync.Mutex
		events     []string
		afterCount atomic.Int32
	)
	record := func(ev string) {
		eventsMu.Lock()
		events = append(events, ev)
		eventsMu.Unlock()
	}

	want1 := []FinalItem{{File: "/proj/lib/1.dart", Line: 1, Column: 1, Message: "first"}}
	want2 := []FinalItem{{File: "/proj/lib/2.dart", Line: 2, Column: 2, Message: "second"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 300*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/first":
				close(req1Entered)
				<-allowReq1Return
				record("handler1_end")
				return want1, nil
			case "/second":
				record("handler2_start")
				close(req2Started)
				return want2, nil
			default:
				return nil, nil
			}
		}, func() bool {
			if afterCount.Add(1) == 1 {
				record("after1_start")
				close(after1Started)
				<-allowAfter1Finish
				record("after1_end")
			}
			return false
		})
	}()

	ready := false
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	type callRes struct {
		items []FinalItem
		err   error
		ok    bool
	}
	res1Ch := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/first"}, SDK: "/sdk"}, false)
		res1Ch <- callRes{items, aerr, ok}
	}()
	select {
	case <-req1Entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first request never entered handler")
	}

	// Queue second request behind first.
	res2Ch := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/second"}, SDK: "/sdk"}, false)
		res2Ch <- callRes{items, aerr, ok}
	}()
	time.Sleep(30 * time.Millisecond)

	// Let handler 1 return while afterRequest 1 stays blocked.
	close(allowReq1Return)

	// Client 1 must receive its reply BEFORE afterRequest 1 finishes.
	select {
	case res1 := <-res1Ch:
		if !res1.ok || res1.err != nil || !reflect.DeepEqual(res1.items, want1) {
			t.Fatalf("first request = %+v, want ok with %+v", res1, want1)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first client did not receive response before afterRequest finished")
	}

	// Ensure afterRequest 1 has started, and verify handler 2 cannot start until afterRequest 1 finishes.
	select {
	case <-after1Started:
	case <-time.After(2 * time.Second):
		t.Fatal("afterRequest 1 did not start")
	}
	select {
	case <-req2Started:
		t.Fatal("second request handler started before first request afterRequest finished")
	case <-time.After(80 * time.Millisecond):
	}

	close(allowAfter1Finish)

	select {
	case res2 := <-res2Ch:
		if !res2.ok || res2.err != nil || !reflect.DeepEqual(res2.items, want2) {
			t.Fatalf("second request = %+v, want ok with %+v", res2, want2)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second request did not complete after afterRequest 1 finished")
	}

	eventsMu.Lock()
	gotEvents := append([]string(nil), events...)
	eventsMu.Unlock()
	wantEvents := []string{"handler1_end", "after1_start", "after1_end", "handler2_start"}
	if !reflect.DeepEqual(gotEvents, wantEvents) {
		t.Fatalf("event order = %v, want %v", gotEvents, wantEvents)
	}

	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down after idle timeout")
	}
}

// TestDaemonRetiresWhenAfterRequestAsks checks the worker's memory backstop: when
// afterRequest reports that the worker should retire, the client it just served
// keeps its reply, the worker stops accepting connections, still answers the
// request queued behind it, then exits long before its idle timeout and removes
// its socket, and a fresh worker can take the same socket.
func TestDaemonRetiresWhenAfterRequestAsks(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	dir, err := os.MkdirTemp("/tmp", "dg-retire-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "worker.sock")

	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	queuedEntered := make(chan struct{})
	releaseQueued := make(chan struct{})
	var releaseFirstOnce, releaseQueuedOnce sync.Once
	closeFirst := func() { releaseFirstOnce.Do(func() { close(releaseFirst) }) }
	closeQueued := func() { releaseQueuedOnce.Do(func() { close(releaseQueued) }) }
	t.Cleanup(func() {
		closeFirst()
		closeQueued()
	})
	// Signal when the second request is admitted instead of sleeping.
	var admits atomic.Int32
	secondAdmitted := make(chan struct{})
	origOnAdmit := daemonOnAdmit
	daemonOnAdmit = func() {
		if admits.Add(1) == 2 {
			close(secondAdmitted)
		}
	}
	t.Cleanup(func() { daemonOnAdmit = origOnAdmit })
	var handled, afterCalls atomic.Int32
	want := []FinalItem{{File: "/proj/lib/a.dart", Line: 1, Column: 1, Message: "first"}}
	wantQueued := []FinalItem{{File: "/proj/lib/b.dart", Line: 2, Column: 2, Message: "queued"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 10*time.Second, func(req DaemonRequest) ([]FinalItem, error) {
			handled.Add(1)
			switch req.TargetItems[0] {
			case "/first":
				close(firstEntered)
				<-releaseFirst
				return want, nil
			case "/queued":
				close(queuedEntered)
				<-releaseQueued
				return wantQueued, nil
			}
			return nil, nil
		}, func() bool {
			afterCalls.Add(1)
			return true
		})
	}()

	ready := false
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	type callRes struct {
		items []FinalItem
		err   error
		ok    bool
	}
	firstCh := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/first"}, SDK: "/sdk"}, false)
		firstCh <- callRes{items, aerr, ok}
	}()
	select {
	case <-firstEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("first request never entered the handler")
	}
	queuedCh := make(chan callRes, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/queued"}, SDK: "/sdk"}, false)
		queuedCh <- callRes{items, aerr, ok}
	}()
	select {
	case <-secondAdmitted:
	case <-time.After(2 * time.Second):
		t.Fatal("the queued request was never admitted")
	}
	closeFirst()

	if res := <-firstCh; !res.ok || res.err != nil || !reflect.DeepEqual(res.items, want) {
		t.Fatalf("first request = %+v, want ok with %+v", res, want)
	}
	select {
	case <-queuedEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("the request queued before the worker retired never ran")
	}
	// While it drains, the retiring worker accepts nothing new: a new client
	// finds no listener at once, so it would start a fresh worker. (Had the
	// worker accepted it, the call would wait behind the queue and time out.)
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "500ms")
	lateStart := time.Now()
	if _, _, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/late"}, SDK: "/sdk"}, false); ok {
		t.Fatal("a retiring worker answered a new request")
	}
	if dt := time.Since(lateStart); dt > 250*time.Millisecond {
		t.Fatalf("a retiring worker accepted a new connection (the call waited %v)", dt)
	}
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	closeQueued()
	select {
	case res := <-queuedCh:
		if !res.ok || res.err != nil || !reflect.DeepEqual(res.items, wantQueued) {
			t.Fatalf("queued request = %+v, want ok with %+v", res, wantQueued)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queued request got no reply from the retiring worker")
	}
	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not exit after afterRequest asked it to retire")
	}
	if got := handled.Load(); got != 2 {
		t.Fatalf("handler ran %d times, want 2 (the first and the queued request)", got)
	}
	if got := afterCalls.Load(); got != 2 {
		t.Fatalf("afterCalls = %d, want 2", got)
	}
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("expected socket %q to be removed after retiring, stat err=%v", sock, err)
	}

	// The next client's fresh worker takes over the same socket.
	nextDone := make(chan error, 1)
	go func() {
		nextDone <- ServeDaemon(sock, 200*time.Millisecond, func(req DaemonRequest) ([]FinalItem, error) {
			return want, nil
		}, nil)
	}()
	var got []FinalItem
	ok := false
	for range 100 {
		if got, _, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/again"}, SDK: "/sdk"}, false); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("fresh worker = (%+v, %v), want ok with %+v", got, ok, want)
	}
	select {
	case err := <-nextDone:
		if err != nil {
			t.Fatalf("fresh ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("fresh worker did not shut down after idle timeout")
	}
}

type daemonCallResult struct {
	items []FinalItem
	err   error
	ok    bool
}

func callDaemonAsync(sock, target string) <-chan daemonCallResult {
	ch := make(chan daemonCallResult, 1)
	go func() {
		items, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{target}, SDK: "/sdk"}, false)
		ch <- daemonCallResult{items, aerr, ok}
	}()
	return ch
}

func newDaemonTestSock(t *testing.T, prefix string) string {
	t.Helper()
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
	dir, err := os.MkdirTemp("/tmp", prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "worker.sock")
}

func waitDaemonReady(t *testing.T, sock string) {
	t.Helper()
	for range 100 {
		if _, _, ok := CallDaemon(sock, DaemonRequest{}, false); ok {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("daemon did not become ready")
}

// closeOnce returns a func that closes ch at most once and also runs it at
// cleanup, so a failing test never leaves a handler (and ServeDaemon) blocked.
func closeOnce(t *testing.T, ch chan struct{}) func() {
	var once sync.Once
	closer := func() { once.Do(func() { close(ch) }) }
	t.Cleanup(closer)
	return closer
}

// admitSignal installs a daemonOnAdmit hook and returns a channel that is
// closed when the nth request has been admitted.
func admitSignal(t *testing.T, n int32) <-chan struct{} {
	t.Helper()
	var admits atomic.Int32
	reached := make(chan struct{})
	orig := daemonOnAdmit
	daemonOnAdmit = func() {
		if admits.Add(1) == n {
			close(reached)
		}
	}
	t.Cleanup(func() { daemonOnAdmit = orig })
	return reached
}

func waitSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func waitCall(t *testing.T, ch <-chan daemonCallResult, what string) daemonCallResult {
	t.Helper()
	select {
	case res := <-ch:
		return res
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
	return daemonCallResult{}
}

func waitServe(t *testing.T, ch <-chan error, what string) {
	t.Helper()
	select {
	case err := <-ch:
		if err != nil {
			t.Fatalf("ServeDaemon returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("ServeDaemon did not exit: %s", what)
	}
}

func requireOKItems(t *testing.T, name string, res daemonCallResult, want []FinalItem) {
	t.Helper()
	if !res.ok || res.err != nil || !reflect.DeepEqual(res.items, want) {
		t.Fatalf("%s = %+v, want ok with %+v", name, res, want)
	}
}

func requireSocketGone(t *testing.T, sock string) {
	t.Helper()
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("expected socket %q to be removed, stat err=%v", sock, err)
	}
}

// requireRejectedPromptly checks that a retiring worker no longer accepts connections.
func requireRejectedPromptly(t *testing.T, sock string) {
	t.Helper()
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "500ms")
	start := time.Now()
	if _, _, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/late"}, SDK: "/sdk"}, false); ok {
		t.Fatal("a retiring worker answered a new request")
	}
	if dt := time.Since(start); dt > 250*time.Millisecond {
		t.Fatalf("a retiring worker accepted a new connection (the call waited %v)", dt)
	}
	t.Setenv("DARTGO_DAEMON_TIMEOUT", "")
}

// A panic in afterRequest must not crash the worker: it is recovered, retires
// the worker, and the queued request is still answered.
func TestDaemonAfterRequestPanicRetiresAndDrainsQueue(t *testing.T) {
	sock := newDaemonTestSock(t, "dg-apanic-")
	secondAdmitted := admitSignal(t, 2)
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	queuedEntered := make(chan struct{})
	releaseQueued := make(chan struct{})
	closeFirst := closeOnce(t, releaseFirst)
	closeQueued := closeOnce(t, releaseQueued)
	var afterCalls atomic.Int32
	want := []FinalItem{{File: "/proj/lib/a.dart", Line: 1, Column: 1, Message: "first"}}
	wantQueued := []FinalItem{{File: "/proj/lib/b.dart", Line: 2, Column: 2, Message: "queued"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 10*time.Second, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/first":
				close(firstEntered)
				<-releaseFirst
				return want, nil
			case "/queued":
				close(queuedEntered)
				<-releaseQueued
				return wantQueued, nil
			}
			return nil, nil
		}, func() bool {
			if afterCalls.Add(1) == 1 {
				panic("simulated afterRequest crash")
			}
			return false
		})
	}()
	waitDaemonReady(t, sock)

	firstCh := callDaemonAsync(sock, "/first")
	waitSignal(t, firstEntered, "first request to enter the handler")
	queuedCh := callDaemonAsync(sock, "/queued")
	waitSignal(t, secondAdmitted, "the queued request to be admitted")
	closeFirst()

	requireOKItems(t, "first request", waitCall(t, firstCh, "first reply"), want)
	waitSignal(t, queuedEntered, "the queued request to run after the panic")
	requireRejectedPromptly(t, sock)
	closeQueued()
	requireOKItems(t, "queued request", waitCall(t, queuedCh, "queued reply"), wantQueued)

	waitServe(t, serveDone, "worker should retire after afterRequest panicked")
	if got := afterCalls.Load(); got != 2 {
		t.Fatalf("afterCalls = %d, want 2", got)
	}
	requireSocketGone(t, sock)
}

// Once the worker retires, the idle timer must be stopped and never re-armed,
// even by requests that finish during the drain or a late timer callback.
func TestDaemonIdleTimerStopsOnRetireAndDoesNotLeakAfterExit(t *testing.T) {
	sock := newDaemonTestSock(t, "dg-idle-")
	secondAdmitted := admitSignal(t, 2)

	var (
		timerMu   sync.Mutex
		timers    int
		callbacks []func()
		handles   []*time.Timer
	)
	timerCount := func() int {
		timerMu.Lock()
		defer timerMu.Unlock()
		return timers
	}
	origAfter := daemonAfterFunc
	daemonAfterFunc = func(d time.Duration, f func()) *time.Timer {
		tm := time.AfterFunc(time.Hour, func() {})
		timerMu.Lock()
		timers++
		callbacks = append(callbacks, f)
		handles = append(handles, tm)
		timerMu.Unlock()
		return tm
	}
	t.Cleanup(func() {
		daemonAfterFunc = origAfter
		timerMu.Lock()
		for _, tm := range handles {
			tm.Stop()
		}
		timerMu.Unlock()
	})

	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	queuedEntered := make(chan struct{})
	releaseQueued := make(chan struct{})
	closeFirst := closeOnce(t, releaseFirst)
	closeQueued := closeOnce(t, releaseQueued)
	var afterCalls atomic.Int32
	want := []FinalItem{{File: "/proj/lib/a.dart", Line: 1, Column: 1, Message: "first"}}
	wantQueued := []FinalItem{{File: "/proj/lib/b.dart", Line: 2, Column: 2, Message: "queued"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 10*time.Second, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/first":
				close(firstEntered)
				<-releaseFirst
				return want, nil
			case "/queued":
				close(queuedEntered)
				<-releaseQueued
				return wantQueued, nil
			}
			return nil, nil
		}, func() bool { return afterCalls.Add(1) == 1 })
	}()
	waitDaemonReady(t, sock)
	if got := timerCount(); got != 1 {
		t.Fatalf("timers after startup = %d, want 1", got)
	}

	timerMu.Lock()
	startup := callbacks[0]
	timerMu.Unlock()

	firstCh := callDaemonAsync(sock, "/first")
	waitSignal(t, firstEntered, "first request to enter the handler")
	startup() // a timer firing while a request is active must not re-arm a new timer
	if got := timerCount(); got != 1 {
		t.Fatalf("timers after callback while active = %d, want 1", got)
	}
	queuedCh := callDaemonAsync(sock, "/queued")
	waitSignal(t, secondAdmitted, "the queued request to be admitted")
	closeFirst()
	requireOKItems(t, "first request", waitCall(t, firstCh, "first reply"), want)
	waitSignal(t, queuedEntered, "the queued request to run while draining")
	if got := timerCount(); got != 1 {
		t.Fatalf("timers while draining after retire = %d, want 1 (none re-armed)", got)
	}
	closeQueued()
	requireOKItems(t, "queued request", waitCall(t, queuedCh, "queued reply"), wantQueued)
	waitServe(t, serveDone, "worker should retire")

	if got := timerCount(); got != 1 {
		t.Fatalf("timers after exit = %d, want 1", got)
	}
	startup() // a late fire of the startup timer must be a no-op
	if got := timerCount(); got != 1 {
		t.Fatalf("timers after late startup callback = %d, want 1", got)
	}
}

// A retiring worker that is still draining must not unlink the socket of the
// fresh worker that took over the same path in the meantime.
func TestDaemonRetireTakeoverWhileDrainingKeepsNewSocket(t *testing.T) {
	sock := newDaemonTestSock(t, "dg-take-")
	secondAdmitted := admitSignal(t, 2)
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	queuedEntered := make(chan struct{})
	releaseQueued := make(chan struct{})
	closeFirst := closeOnce(t, releaseFirst)
	closeQueued := closeOnce(t, releaseQueued)
	var afterCalls atomic.Int32
	wantA1 := []FinalItem{{File: "/proj/lib/a1.dart", Line: 1, Column: 1, Message: "A first"}}
	wantA2 := []FinalItem{{File: "/proj/lib/a2.dart", Line: 2, Column: 2, Message: "A queued"}}
	wantB := []FinalItem{{File: "/proj/lib/b.dart", Line: 3, Column: 3, Message: "B"}}

	aDone := make(chan error, 1)
	go func() {
		aDone <- ServeDaemon(sock, 10*time.Second, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/first":
				close(firstEntered)
				<-releaseFirst
				return wantA1, nil
			case "/queued":
				close(queuedEntered)
				<-releaseQueued
				return wantA2, nil
			}
			return nil, nil
		}, func() bool { return afterCalls.Add(1) == 1 })
	}()
	waitDaemonReady(t, sock)

	bDone := make(chan error, 1)
	origSpawn := spawnDaemon
	t.Cleanup(func() { spawnDaemon = origSpawn })
	spawnDaemon = func(s, sdk string, idle time.Duration) (<-chan struct{}, error) {
		exited := make(chan struct{})
		go func() {
			defer close(exited)
			bDone <- ServeDaemon(s, time.Second, func(req DaemonRequest) ([]FinalItem, error) {
				return wantB, nil
			}, nil)
		}()
		return exited, nil
	}

	firstCh := callDaemonAsync(sock, "/first")
	waitSignal(t, firstEntered, "first request to enter the handler")
	queuedCh := callDaemonAsync(sock, "/queued")
	waitSignal(t, secondAdmitted, "the queued request to be admitted")
	closeFirst()
	requireOKItems(t, "first request", waitCall(t, firstCh, "first reply"), wantA1)
	// Worker A has retired (stopped listening) and is draining the queued request.
	waitSignal(t, queuedEntered, "the queued request to block in worker A")

	// A new client finds no listener, so it starts worker B on the same path.
	got, aerr, ok := CallDaemon(sock, DaemonRequest{TargetItems: []string{"/third"}, SDK: "/sdk"}, true)
	if !ok || aerr != nil || !reflect.DeepEqual(got, wantB) {
		t.Fatalf("third client = (%+v, %v, %v), want worker B's reply %+v", got, aerr, ok, wantB)
	}

	closeQueued()
	waitServe(t, aDone, "worker A should exit after draining")
	requireOKItems(t, "queued request", waitCall(t, queuedCh, "queued reply"), wantA2)

	// Worker A's cleanup must have left worker B's socket alone.
	got, aerr, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/fourth"}, SDK: "/sdk"}, false)
	if !ok || aerr != nil || !reflect.DeepEqual(got, wantB) {
		t.Fatalf("fourth client = (%+v, %v, %v), want worker B's reply %+v", got, aerr, ok, wantB)
	}
	select {
	case err := <-bDone:
		if err != nil {
			t.Fatalf("worker B ServeDaemon returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("worker B did not shut down after idle timeout")
	}
}

// A handler panic must retire the worker the same way a normal request does,
// while the request queued behind it is still answered.
func TestDaemonRetiresAfterHandlerPanic(t *testing.T) {
	sock := newDaemonTestSock(t, "dg-hpanic-")
	secondAdmitted := admitSignal(t, 2)
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	closeFirst := closeOnce(t, releaseFirst)
	var afterCalls atomic.Int32
	wantQueued := []FinalItem{{File: "/proj/lib/b.dart", Line: 2, Column: 2, Message: "queued"}}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeDaemon(sock, 10*time.Second, func(req DaemonRequest) ([]FinalItem, error) {
			switch req.TargetItems[0] {
			case "/first":
				close(firstEntered)
				<-releaseFirst
				panic("simulated handler crash")
			case "/queued":
				return wantQueued, nil
			}
			return nil, nil
		}, func() bool { return afterCalls.Add(1) == 1 })
	}()
	waitDaemonReady(t, sock)

	firstCh := callDaemonAsync(sock, "/first")
	waitSignal(t, firstEntered, "first request to enter the handler")
	queuedCh := callDaemonAsync(sock, "/queued")
	waitSignal(t, secondAdmitted, "the queued request to be admitted")
	closeFirst()

	if res := waitCall(t, firstCh, "first call result"); res.ok {
		t.Fatalf("first request = %+v, want ok == false after a handler panic", res)
	}
	requireOKItems(t, "queued request", waitCall(t, queuedCh, "queued reply"), wantQueued)
	waitServe(t, serveDone, "worker should retire long before its 10s idle timeout")
	if got := afterCalls.Load(); got != 2 {
		t.Fatalf("afterCalls = %d, want 2", got)
	}
	requireSocketGone(t, sock)
}

func TestDaemonRetiresWhenNoClientCanReachIt(t *testing.T) {
	orig := daemonCheckInterval
	daemonCheckInterval = 20 * time.Millisecond
	t.Cleanup(func() { daemonCheckInterval = orig })
	for _, tt := range []struct {
		name string
		cut  func(sock string, reachable *atomic.Bool) error
	}{
		{"caller says so", func(_ string, reachable *atomic.Bool) error { reachable.Store(false); return nil }},
		{"socket removed", func(sock string, _ *atomic.Bool) error { return os.Remove(sock) }},
		{"socket replaced", func(sock string, _ *atomic.Bool) error {
			other := sock + ".new"
			if err := os.WriteFile(other, nil, 0o600); err != nil {
				return err
			}
			return os.Rename(other, sock)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sock := newDaemonTestSock(t, "dg-reach-")
			var reachable atomic.Bool
			reachable.Store(true)
			done := make(chan error, 1)
			go func() {
				done <- ServeDaemonWhile(sock, time.Minute, reachable.Load, func(DaemonRequest) ([]FinalItem, error) { return nil, nil }, nil)
			}()
			waitDaemonReady(t, sock)
			select {
			case <-done:
				t.Fatal("the worker stopped while clients could reach it")
			case <-time.After(10 * daemonCheckInterval):
			}
			if err := tt.cut(sock, &reachable); err != nil {
				t.Fatal(err)
			}
			waitServe(t, done, "the worker should retire")
		})
	}
}
