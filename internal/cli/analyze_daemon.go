package cli

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

const (
	// daemonGCTriggerBytes triggers a GC pass after a request when HeapInuse
	// exceeds this threshold so temporary AST/resolver allocations don't linger.
	daemonGCTriggerBytes = 2800 << 20
	// daemonResetLiveBytes resets the worker state only if live HeapAlloc
	// STILL exceeds this limit after GC.
	daemonResetLiveBytes = 1800 << 20
	// daemonTrimDelay is how long the worker is without a request before it returns the
	// memory it does not use to the system.
	daemonTrimDelay = 30 * time.Second
)

// daemonAutoSpawn controls whether collectAnalyze spawns a detached resident
// worker. Tests disable it so `go test` binaries never exec themselves.
var daemonAutoSpawn = true

// workerState is what the worker keeps from one request to the next.
type workerState struct {
	links   *link.Shared
	sources *libgraph.SourceMemo
	hashes  *analyzecache.Hashes
	// discoveries are by discoveryKey.
	discoveries map[string]*discovery
	// packages are the packages of each context root at its last discovery, by name.
	packages map[string]map[string]packageVersion
}

func newWorkerState() *workerState {
	return &workerState{links: link.NewShared(), sources: new(libgraph.SourceMemo), hashes: new(analyzecache.Hashes), discoveries: map[string]*discovery{}, packages: map[string]map[string]packageVersion{}}
}

// analyzeDaemonMain runs the detached resident analyze worker that keeps
// immutable linked cycles (Dart SDK, Flutter framework, hosted packages) hot
// in a link.Shared store across consecutive `dartgo analyze` invocations.
func analyzeDaemonMain(args []string) int {
	var sockPath, sdk string
	idle := analyzecache.DaemonIdleTimeout()
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--socket="):
			sockPath = strings.TrimPrefix(a, "--socket=")
		case strings.HasPrefix(a, "--sdk="):
			sdk = strings.TrimPrefix(a, "--sdk=")
		case strings.HasPrefix(a, "--idle="):
			if d, err := time.ParseDuration(strings.TrimPrefix(a, "--idle=")); err == nil && d >= 100*time.Millisecond {
				idle = d
			}
		}
	}
	if sockPath == "" {
		fmt.Fprintln(os.Stderr, "dartgo _analyze-daemon: --socket is required")
		return 64
	}
	analyzecache.CloseInheritedFiles()
	if sdk != "" && !formatcli.UseSDKAt(sdk) {
		return 1
	}
	state := newWorkerState()
	var store *analyzecache.Store
	if sdk != "" {
		store = openAnalyzeCache(sdk)
	}
	exe, _ := os.Executable()
	reachable := workerReachable(exe, sockPath, sdk, store.Dir())
	busy, quiet := whenQuiet(daemonTrimDelay, debug.FreeOSMemory)
	err := analyzecache.ServeDaemonWhile(sockPath, idle, reachable, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
		busy()
		reqStore := store
		if reqStore == nil || (req.CacheDir != "" && reqStore.Dir() != req.CacheDir) {
			if req.CacheDir != "" {
				reqStore = analyzecache.OpenAt(req.CacheDir, version, req.SDK)
			} else {
				reqStore = openAnalyzeCache(req.SDK)
			}
		}
		reqStore.UseHashes(state.hashes)
		items, err := collectAnalyzeLocal(req.TargetItems, req.SDK, req.UsePlugins, reqStore, state)
		if err != nil {
			return nil, err
		}
		return toCachedFinalItems(items), nil
	}, func() bool {
		defer quiet()
		return daemonHousekeeping(&state)
	})
	if err != nil {
		return 1
	}
	return 0
}

// workerReachable returns a function that says whether a later run can still ask the worker
// at sockPath. None does after dartgo or the SDK was replaced: the socket path depends on
// both. A worker whose cache folder was deleted is most likely done too.
func workerReachable(exe, sockPath, sdk, cacheDir string) func() bool {
	started, startErr := os.Stat(exe)
	// Without the folder at the start, its absence later would prove nothing.
	cached := cacheDir != "" && os.MkdirAll(cacheDir, 0o755) == nil
	return func() bool {
		now, err := os.Stat(exe)
		if startErr != nil || err != nil || !os.SameFile(started, now) || started.Size() != now.Size() || !started.ModTime().Equal(now.ModTime()) {
			return false
		}
		if cacheDir == "" {
			return true
		}
		if cached && !project.IsDir(cacheDir) {
			return false
		}
		return analyzecache.DaemonSocketPath(version, sdk, cacheDir) == sockPath
	}
}

// whenQuiet returns two functions: f runs once when delay has passed after a call to quiet
// without a call to busy.
func whenQuiet(delay time.Duration, f func()) (busy, quiet func()) {
	timer := time.AfterFunc(time.Hour, f)
	timer.Stop()
	return func() { timer.Stop() }, func() { timer.Reset(delay) }
}

// daemonReadMemStats and daemonGC are the runtime calls daemonHousekeeping
// makes; tests replace them to simulate a heap that a reset does not free.
var (
	daemonReadMemStats = runtime.ReadMemStats
	daemonGC           = runtime.GC
)

// daemonHousekeeping runs after each worker request. When the heap in use is
// large it collects; when the live heap is still over daemonResetLiveBytes it
// drops the worker state and collects again. If even that leaves the live
// heap over the limit, something outside the cache holds the memory, so it
// reports that the worker should retire: a fresh worker starts from nothing,
// while this one would only grow with every request.
func daemonHousekeeping(state **workerState) (retire bool) {
	var m runtime.MemStats
	daemonReadMemStats(&m)
	if m.HeapInuse <= daemonGCTriggerBytes {
		return false
	}
	daemonGC()
	daemonReadMemStats(&m)
	if m.HeapAlloc <= daemonResetLiveBytes {
		return false
	}
	*state = newWorkerState()
	daemonGC()
	daemonReadMemStats(&m)
	return m.HeapAlloc > daemonResetLiveBytes
}
