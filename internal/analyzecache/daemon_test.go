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
	if DaemonDisabled() {
		t.Fatal("expected DaemonDisabled() == false by default")
	}

	t.Setenv("DARTGO_NO_DAEMON", "1")
	if !DaemonDisabled() {
		t.Fatal("expected DaemonDisabled() == true for DARTGO_NO_DAEMON=1")
	}
	t.Setenv("DARTGO_NO_DAEMON", "")

	t.Setenv("DARTGO_NO_CACHE", "1")
	if !DaemonDisabled() {
		t.Fatal("expected DaemonDisabled() == true when DARTGO_NO_CACHE=1")
	}
	t.Setenv("DARTGO_NO_CACHE", "")

	t.Setenv("DARTGO_DAEMON_IDLE", "250ms")
	if got := DaemonIdleTimeout(); got != 250*time.Millisecond {
		t.Fatalf("DaemonIdleTimeout() = %v, want 250ms", got)
	}
	t.Setenv("DARTGO_DAEMON_IDLE", "invalid")
	if got := DaemonIdleTimeout(); got != defaultDaemonIdle {
		t.Fatalf("DaemonIdleTimeout() on invalid = %v, want %v", got, defaultDaemonIdle)
	}

	s1 := DaemonSocketPath("v1", "/sdk/a", "/cache/1")
	s2 := DaemonSocketPath("v2", "/sdk/a", "/cache/1")
	s3 := DaemonSocketPath("v1", "/sdk/b", "/cache/1")
	s4 := DaemonSocketPath("v1", "/sdk/a", "/cache/2")
	if len(s1) > 96 {
		t.Fatalf("socket path too long for macOS sun_path: %d (%q)", len(s1), s1)
	}
	if s1 == s2 || s1 == s3 || s1 == s4 {
		t.Fatalf("socket paths must be distinct: %q %q %q %q", s1, s2, s3, s4)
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

	// Handler panic triggers transparent fallback (ok == false), and daemon survives!
	_, _, ok = CallDaemon(sock, DaemonRequest{TargetItems: []string{"/panic"}, SDK: "/sdk"}, false)
	if ok {
		t.Fatal("expected ok == false on handler panic for transparent fallback")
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
