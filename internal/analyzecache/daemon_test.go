//go:build unix

package analyzecache

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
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
		}, func() {
			afterCalls.Add(1)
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
	// with autoSpawn == true, without retrying for 1.5s!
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
	if afterCalls.Load() != 6 {
		t.Fatalf("afterCalls = %d, want 6 (panic skips afterRequest)", afterCalls.Load())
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
