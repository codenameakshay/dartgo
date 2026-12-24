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
	defaultDaemonIdle = 10 * time.Minute
	maxDaemonMsgBytes = 64 << 20
	daemonDialTimeout = 250 * time.Millisecond
)

var (
	// daemonFrameDeadline bounds individual frame reads/writes on both client and server.
	daemonFrameDeadline = 5 * time.Second
	// daemonRPCTimeout bounds how long a client waits for a connected daemon to reply.
	daemonRPCTimeout = 5 * time.Minute
	// daemonSpawnWaitLimit bounds how long a client waits for a freshly spawned worker to listen.
	daemonSpawnWaitLimit = 30 * time.Second
	// spawnDaemon launches a detached worker; overridden in unit tests.
	spawnDaemon = spawnDetachedDaemon
	// daemonAfterFunc schedules the idle timer; overridden in unit tests.
	daemonAfterFunc = time.AfterFunc
	// daemonCheckInterval is how often a worker checks that clients can still reach it.
	daemonCheckInterval = 30 * time.Second
	// daemonOnAdmit is called in unit tests right after a request is admitted into active/wg.
	daemonOnAdmit func()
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
	// output on stderr (daemon stderr is redirected to /dev/null) or profiling
	// (so two processes never race on the same profile output path).
	if os.Getenv("DARTGO_TIMING") != "" || os.Getenv("DARTGO_PHASE_TIMINGS") != "" || os.Getenv("DARTGO_CYCLE_TIMINGS") != "" ||
		os.Getenv("DARTGO_CPUPROFILE") != "" || os.Getenv("DARTGO_ALLOCPROFILE") != "" || os.Getenv("DARTGO_HEAPPROFILE") != "" {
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

// DaemonRPCTimeout returns how long a client waits for a connected resident
// worker to reply. A return value of 0 disables the wait limit so the client
// waits indefinitely for the reply.
func DaemonRPCTimeout() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("DARTGO_DAEMON_TIMEOUT")); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d >= 0 {
			return d
		}
	}
	return daemonRPCTimeout
}

// CanonicalPath resolves relative paths and symlinks (when the path exists) so
// daemon keys and requests never depend on the daemon's launch directory.
func CanonicalPath(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

// daemonChildEnv returns os.Environ() with path-valued env vars canonicalized
// against the caller's working directory so the detached worker (running in "/")
// never resolves relative FLUTTER_ROOT, PUB_CACHE, or cache paths wrong.
func daemonChildEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			out = append(out, kv)
			continue
		}
		switch k {
		case "FLUTTER_ROOT", "PUB_CACHE", "DARTGO_SDK", "XDG_CACHE_HOME":
			if v != "" {
				v = CanonicalPath(v)
			}
			out = append(out, k+"="+v)
		default:
			out = append(out, kv)
		}
	}
	return out
}

// DaemonSocketPath returns a short Unix domain socket path inside a per-user
// 0700 directory, uniquely keyed by binary fingerprint, Dart/Flutter SDK
// fingerprint, canonical PUB_CACHE, UID, and canonical cache directory.
func DaemonSocketPath(version, sdkDir, cacheDir string) string {
	sdkDir = CanonicalPath(sdkDir)
	cacheDir = CanonicalPath(cacheDir)
	pubCache := CanonicalPath(os.Getenv("PUB_CACHE"))
	binFP := BinaryFingerprint(version)
	sdkFP := SDKFingerprint(sdkDir)
	h := sha256.New()
	h.Write([]byte("daemon-v1\x00"))
	h.Write(binFP[:])
	h.Write(sdkFP[:])
	writeHashString(h, cacheDir)
	writeHashString(h, pubCache)
	uid := os.Getuid()
	var ub [8]byte
	binary.LittleEndian.PutUint64(ub[:], uint64(uid))
	h.Write(ub[:])
	key := hex.EncodeToString(h.Sum(nil))[:16]

	// Always place sockets under /tmp/dg-<uid> rather than os.TempDir() so
	// callers with different TMPDIR values share the same resident worker and
	// stay well within macOS's 104-byte sun_path limit.
	return filepath.Join("/tmp", fmt.Sprintf("dg-%d", uid), fmt.Sprintf("ad-%s.sock", key))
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
	exited, err := spawnDaemon(sockPath, req.SDK, DaemonIdleTimeout())
	if err != nil {
		return nil, nil, false
	}
	deadline := time.Now().Add(daemonSpawnWaitLimit)
	backoff := 5 * time.Millisecond
	const maxBackoff = 25 * time.Millisecond
	for {
		items, aerr, dialed, ok = dialAndCall(sockPath, req)
		if ok {
			return items, aerr, true
		}
		if dialed {
			return nil, nil, false
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			return nil, nil, false
		}
		wait := backoff
		if wait > rem {
			wait = rem
		}
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-exited:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			// A spawned worker also exits cleanly when another live worker
			// already owns the socket, so attempt one final dial before
			// falling back in-process.
			if items, aerr, _, ok = dialAndCall(sockPath, req); ok {
				return items, aerr, true
			}
			return nil, nil, false
		case <-timer.C:
		}
	}
}

func dialAndCall(sockPath string, req DaemonRequest) (items []FinalItem, analysisErr error, dialed bool, ok bool) {
	if err := verifyPrivateSocketDir(filepath.Dir(sockPath)); err != nil {
		if os.IsNotExist(err) {
			return nil, nil, false, false
		}
		// Untrusted/unsafe socket directory (e.g. owned by another user or wrong
		// perms): do NOT dial or spawn; immediately fall back in-process.
		return nil, nil, true, false
	}
	conn, err := net.DialTimeout("unix", sockPath, daemonDialTimeout)
	if err != nil {
		return nil, nil, false, false
	}
	defer conn.Close()
	if err := verifyPeerUID(conn); err != nil {
		return nil, nil, true, false
	}
	timeout := DaemonRPCTimeout()
	req.SDK = CanonicalPath(req.SDK)
	req.CacheDir = CanonicalPath(req.CacheDir)
	if daemonFrameDeadline > 0 {
		_ = conn.SetWriteDeadline(time.Now().Add(daemonFrameDeadline))
	}
	if err := writeFramedJSON(conn, req); err != nil {
		return nil, nil, true, false
	}
	if timeout > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(timeout))
	} else {
		_ = conn.SetReadDeadline(time.Time{})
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
// non-nil, it runs under the same request lock immediately after replying to
// the client and before the next queued request starts (e.g. for memory
// housekeeping without adding client latency). It also runs after a request
// whose handler panicked. A panic in afterRequest is recovered and retires the
// worker. When it returns true, the worker retires the way it
// stops on idle: it stops accepting requests, still answers the ones already
// queued, one at a time, and then returns nil. The next client starts a fresh
// worker. Answering the queue keeps those clients from each falling back to a
// full in-process analysis at the same time.
func ServeDaemon(sockPath string, idle time.Duration, handler func(DaemonRequest) ([]FinalItem, error), afterRequest func() (retire bool)) error {
	return ServeDaemonWhile(sockPath, idle, nil, handler, afterRequest)
}

// ServeDaemonWhile is ServeDaemon that also retires the worker once no client can reach
// it any more: when its socket is gone or belongs to another worker, or when reachable,
// if not nil, returns false.
func ServeDaemonWhile(sockPath string, idle time.Duration, reachable func() bool, handler func(DaemonRequest) ([]FinalItem, error), afterRequest func() (retire bool)) error {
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

	var (
		connMu      sync.Mutex
		pendingConn = map[net.Conn]struct{}{}
		admitMu     sync.Mutex
		stopping    bool
		wg          sync.WaitGroup
	)
	var (
		active      atomic.Int32
		idleMu      sync.Mutex
		idleTimer   *time.Timer
		idleStopped bool
		idleGen     uint64
	)
	var stopOnce sync.Once
	stopCh := make(chan struct{})
	stop := func() {
		stopOnce.Do(func() {
			admitMu.Lock()
			stopping = true
			admitMu.Unlock()
			idleMu.Lock()
			idleStopped = true
			idleGen++
			if idleTimer != nil {
				idleTimer.Stop()
				idleTimer = nil
			}
			idleMu.Unlock()
			close(stopCh)
			_ = ln.Close()
			// Close any connections that are still reading their request frame so
			// stalled/incomplete clients never prevent shutdown.
			connMu.Lock()
			for c := range pendingConn {
				_ = c.Close()
			}
			connMu.Unlock()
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

	check := time.NewTicker(daemonCheckInterval)
	go func() {
		defer check.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-check.C:
				if owner.id.valid && socketID(sockPath) != owner.id || reachable != nil && !reachable() {
					stop()
					return
				}
			}
		}
	}()

	var reqMu sync.Mutex
	// pauseIdle cancels the idle timer while a request is active. armIdle
	// (re)starts it only when no request is active and the worker is not
	// stopping; a generation check makes a stale timer callback a no-op.
	pauseIdle := func() {
		idleMu.Lock()
		idleGen++
		if idleTimer != nil {
			idleTimer.Stop()
			idleTimer = nil
		}
		idleMu.Unlock()
	}
	armIdle := func() {
		idleMu.Lock()
		defer idleMu.Unlock()
		if idleStopped || active.Load() != 0 {
			return
		}
		if idleTimer != nil {
			idleTimer.Stop()
		}
		idleGen++
		gen := idleGen
		idleTimer = daemonAfterFunc(idle, func() {
			idleMu.Lock()
			fire := !idleStopped && idleGen == gen && active.Load() == 0
			idleMu.Unlock()
			if fire {
				stop()
			}
		})
	}
	armIdle()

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
		go func(c net.Conn) {
			defer c.Close()
			if err := verifyPeerUID(c); err != nil {
				return
			}
			connMu.Lock()
			select {
			case <-stopCh:
				connMu.Unlock()
				return
			default:
				pendingConn[c] = struct{}{}
			}
			connMu.Unlock()

			if daemonFrameDeadline > 0 {
				_ = c.SetReadDeadline(time.Now().Add(daemonFrameDeadline))
			}
			var req DaemonRequest
			err := readFramedJSON(c, &req)
			connMu.Lock()
			delete(pendingConn, c)
			connMu.Unlock()
			if err != nil {
				return
			}
			_ = c.SetReadDeadline(time.Time{})

			// Empty request is a readiness ping.
			if len(req.TargetItems) == 0 && req.SDK == "" {
				if daemonFrameDeadline > 0 {
					_ = c.SetWriteDeadline(time.Now().Add(daemonFrameDeadline))
				}
				_ = writeFramedJSON(c, DaemonResponse{})
				return
			}

			// Admit the analysis request into active/wg only after reading a complete frame.
			admitMu.Lock()
			if stopping {
				admitMu.Unlock()
				return
			}
			active.Add(1)
			wg.Add(1)
			admitMu.Unlock()
			pauseIdle()
			if fn := daemonOnAdmit; fn != nil {
				fn()
			}
			defer func() {
				if active.Add(-1) == 0 {
					armIdle()
				}
				wg.Done()
			}()

			reqMu.Lock()
			defer reqMu.Unlock()
			if peerDisconnected(c) {
				return
			}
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
			if !paniced {
				var resp DaemonResponse
				if aerr != nil {
					resp.Err = aerr.Error()
				} else {
					resp.Items = items
				}
				if daemonFrameDeadline > 0 {
					_ = c.SetWriteDeadline(time.Now().Add(daemonFrameDeadline))
				}
				_ = writeFramedJSON(c, resp)
			}
			// After a panic the connection closes without a response so the
			// client transparently falls back. Housekeeping still runs: the
			// failed request may have left as much behind as a finished one.
			_ = c.Close()
			if afterRequest != nil {
				retire := false
				func() {
					defer func() {
						if r := recover(); r != nil {
							retire = true
						}
					}()
					retire = afterRequest()
				}()
				if retire {
					stop()
				}
			}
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
