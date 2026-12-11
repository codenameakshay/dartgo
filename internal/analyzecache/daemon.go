package analyzecache

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultDaemonIdle    = 60 * time.Second
	maxDaemonMsgBytes    = 64 << 20
	daemonDialTimeout    = 250 * time.Millisecond
	daemonSpawnWaitLimit = 1500 * time.Millisecond
)

// DaemonRequest is sent from a CLI invocation to the resident analyze worker.
type DaemonRequest struct {
	TargetItems []string `json:"targetItems"`
	SDK         string   `json:"sdk"`
	UsePlugins  bool     `json:"usePlugins"`
	CacheDir    string   `json:"cacheDir,omitempty"`
}

// DaemonResponse is returned by the resident analyze worker.
type DaemonResponse struct {
	Items []FinalItem `json:"items,omitempty"`
	Err   string      `json:"err,omitempty"`
}

// DaemonDisabled reports whether the resident analyze worker is disabled.
func DaemonDisabled() bool {
	if !daemonSupported || Disabled() {
		return true
	}
	// Bypass the detached worker when the caller asked for diagnostic timing
	// output on stderr (daemon stderr is redirected to /dev/null).
	if os.Getenv("DARTGO_TIMING") != "" || os.Getenv("DARTGO_PHASE_TIMINGS") != "" || os.Getenv("DARTGO_CYCLE_TIMINGS") != "" {
		return true
	}
	v := strings.TrimSpace(os.Getenv("DARTGO_NO_DAEMON"))
	return v == "1" || strings.EqualFold(v, "true")
}

// DaemonIdleTimeout returns the configured idle timeout for the resident worker.
func DaemonIdleTimeout() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("DARTGO_DAEMON_IDLE")); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d >= 100*time.Millisecond {
			return d
		}
	}
	return defaultDaemonIdle
}

// DaemonSocketPath returns a short Unix domain socket path inside a per-user
// 0700 directory, uniquely keyed by binary fingerprint, Dart/Flutter SDK
// fingerprint, PUB_CACHE, UID, and cache directory.
func DaemonSocketPath(version, sdkDir, cacheDir string) string {
	binFP := BinaryFingerprint(version)
	sdkFP := SDKFingerprint(sdkDir)
	h := sha256.New()
	h.Write([]byte("daemon-v1\x00"))
	h.Write(binFP[:])
	h.Write(sdkFP[:])
	writeHashString(h, cacheDir)
	writeHashString(h, os.Getenv("PUB_CACHE"))
	uid := os.Getuid()
	var ub [8]byte
	binary.LittleEndian.PutUint64(ub[:], uint64(uid))
	h.Write(ub[:])
	key := hex.EncodeToString(h.Sum(nil))[:16]

	subDir := fmt.Sprintf("dg-%d", uid)
	name := fmt.Sprintf("ad-%s.sock", key)
	// Unix sun_path is 104 bytes on macOS; keep the socket path (and +".lock") safely short.
	if tmp := os.TempDir(); len(filepath.Join(tmp, subDir, name)) <= 90 {
		return filepath.Join(tmp, subDir, name)
	}
	return filepath.Join("/tmp", subDir, name)
}

// CallDaemon sends req to the resident analyze worker at sockPath, spawning
// a detached worker first when autoSpawn is true and no worker is listening.
// Returns (items, analysisErr, true) when the worker handled the request, or
// (nil, nil, false) on any transport/spawn/RPC failure so the caller can fall
// back transparently to in-process analysis.
func CallDaemon(sockPath string, req DaemonRequest, autoSpawn bool) ([]FinalItem, error, bool) {
	if !daemonSupported || sockPath == "" {
		return nil, nil, false
	}
	items, aerr, dialed, ok := dialAndCall(sockPath, req)
	if ok {
		return items, aerr, true
	}
	if dialed || !autoSpawn {
		// Post-connect RPC failure (e.g. handler panic or oversized message):
		// fall back in-process immediately without respawning or retrying.
		return nil, nil, false
	}
	if err := spawnDetachedDaemon(sockPath, req.SDK, DaemonIdleTimeout()); err != nil {
		return nil, nil, false
	}
	deadline := time.Now().Add(daemonSpawnWaitLimit)
	for time.Now().Before(deadline) {
		items, aerr, dialed, ok = dialAndCall(sockPath, req)
		if ok {
			return items, aerr, true
		}
		if dialed {
			return nil, nil, false
		}
		time.Sleep(5 * time.Millisecond)
	}
	return nil, nil, false
}

func dialAndCall(sockPath string, req DaemonRequest) (items []FinalItem, analysisErr error, dialed bool, ok bool) {
	conn, err := net.DialTimeout("unix", sockPath, daemonDialTimeout)
	if err != nil {
		return nil, nil, false, false
	}
	defer conn.Close()
	if err := writeFramedJSON(conn, req); err != nil {
		return nil, nil, true, false
	}
	var resp DaemonResponse
	if err := readFramedJSON(conn, &resp); err != nil {
		return nil, nil, true, false
	}
	if resp.Err != "" {
		return nil, errors.New(resp.Err), true, true
	}
	return resp.Items, nil, true, true
}

// ServeDaemon listens on sockPath and handles analyze requests sequentially
// until idle expires or a termination signal is received. If afterRequest is
// non-nil, it runs under the request lock immediately after replying to the
// client (e.g. for memory housekeeping without adding client latency).
func ServeDaemon(sockPath string, idle time.Duration, handler func(DaemonRequest) ([]FinalItem, error), afterRequest func()) error {
	if !daemonSupported {
		return errors.New("analyzecache: resident daemon not supported on this platform")
	}
	if idle <= 0 {
		idle = defaultDaemonIdle
	}
	ln, owner, owned, err := listenDaemonSocket(sockPath)
	if err != nil {
		return err
	}
	if !owned {
		// Another live daemon already owns this socket.
		return nil
	}

	var stopOnce sync.Once
	stopCh := make(chan struct{})
	stop := func() {
		stopOnce.Do(func() {
			close(stopCh)
			_ = ln.Close()
		})
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			stop()
		case <-stopCh:
		}
	}()

	var (
		reqMu       sync.Mutex
		active      atomic.Int32
		idleMu      sync.Mutex
		idleTimer   *time.Timer
		resetIdleFn func()
	)
	resetIdleFn = func() {
		idleMu.Lock()
		defer idleMu.Unlock()
		if idleTimer != nil {
			idleTimer.Stop()
		}
		idleTimer = time.AfterFunc(idle, func() {
			if active.Load() == 0 {
				stop()
			} else {
				resetIdleFn()
			}
		})
	}
	resetIdleFn()
	defer func() {
		idleMu.Lock()
		if idleTimer != nil {
			idleTimer.Stop()
		}
		idleMu.Unlock()
	}()

	var wg sync.WaitGroup
	defer func() {
		stop()
		wg.Wait()
		unlinkOwnedSocket(sockPath, owner)
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-stopCh:
				return nil
			default:
				if errors.Is(err, net.ErrClosed) {
					return nil
				}
				continue
			}
		}
		active.Add(1)
		resetIdleFn()
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			defer c.Close()
			defer func() {
				active.Add(-1)
				resetIdleFn()
			}()
			var req DaemonRequest
			if err := readFramedJSON(c, &req); err != nil {
				return
			}
			// Empty request is a readiness ping.
			if len(req.TargetItems) == 0 && req.SDK == "" {
				_ = writeFramedJSON(c, DaemonResponse{})
				return
			}
			reqMu.Lock()
			var (
				items   []FinalItem
				aerr    error
				paniced bool
			)
			func() {
				defer func() {
					if r := recover(); r != nil {
						paniced = true
					}
				}()
				items, aerr = handler(req)
			}()
			if paniced {
				reqMu.Unlock()
				// Close connection without response so client transparently falls back.
				return
			}
			var resp DaemonResponse
			if aerr != nil {
				resp.Err = aerr.Error()
			} else {
				resp.Items = items
			}
			_ = writeFramedJSON(c, resp)
			_ = c.Close()
			if afterRequest != nil {
				afterRequest()
			}
			reqMu.Unlock()
		}(conn)
	}
}

type socketOwnership struct {
	id    socketIdentity
	token string
}

func newOwnerToken() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func listenDaemonSocket(sockPath string) (net.Listener, socketOwnership, bool, error) {
	if err := ensurePrivateSocketDir(filepath.Dir(sockPath)); err != nil {
		return nil, socketOwnership{}, false, err
	}
	unlock, err := lockDaemonFile(sockPath + ".lock")
	if err != nil {
		return nil, socketOwnership{}, false, err
	}
	defer unlock()

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		// Check if an existing daemon is alive on this socket.
		if conn, derr := net.DialTimeout("unix", sockPath, 150*time.Millisecond); derr == nil {
			_ = conn.Close()
			return nil, socketOwnership{}, false, nil
		}
		// Stale socket from a crashed worker: remove and retry under the lock.
		_ = os.Remove(sockPath)
		ln, err = net.Listen("unix", sockPath)
		if err != nil {
			return nil, socketOwnership{}, false, err
		}
	}
	if ul, ok := ln.(*net.UnixListener); ok {
		// Manage unlinking explicitly on exit after verifying ownership under
		// flock so closing the listener while draining cannot delete a newer
		// daemon's socket (even when ext4 immediately recycles the freed inode).
		ul.SetUnlinkOnClose(false)
	}
	_ = os.Chmod(sockPath, 0600)
	token := newOwnerToken()
	_ = os.WriteFile(sockPath+".owner", []byte(token), 0600)
	return ln, socketOwnership{id: socketID(sockPath), token: token}, true, nil
}

func unlinkOwnedSocket(sockPath string, owner socketOwnership) {
	if !owner.id.valid || owner.token == "" {
		return
	}
	unlock, err := lockDaemonFile(sockPath + ".lock")
	if err != nil {
		return
	}
	defer unlock()
	curToken, err := os.ReadFile(sockPath + ".owner")
	if err != nil || string(curToken) != owner.token {
		return
	}
	if socketID(sockPath) == owner.id {
		_ = os.Remove(sockPath)
		_ = os.Remove(sockPath + ".owner")
	}
}

func writeFramedJSON(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > maxDaemonMsgBytes {
		return errors.New("analyzecache: message too large")
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(b)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

func readFramedJSON(r io.Reader, dst any) error {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > maxDaemonMsgBytes {
		return errors.New("analyzecache: message too large")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	return json.Unmarshal(buf, dst)
}
