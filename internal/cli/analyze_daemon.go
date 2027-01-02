package cli

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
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
	daemonTrimDelay = 5 * time.Second
	// daemonCapDelay is how long it is without a request before it also drops what it keeps
	// for the next one, if that is over the limit of DARTGO_DAEMON_MAX_MB.
	daemonCapDelay = 30 * time.Second
	// daemonMaxMB is that limit by default. One large app with Flutter stays below it.
	daemonMaxMB = 1536
	// daemonGCPercent is lower than that of a single analysis. What the worker keeps lies
	// between garbage, and after a late collection it is spread over twice the memory.
	daemonGCPercent = 100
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
	// recent are the keys of discoveries, the last used one at the end.
	recent []string
	// maxDiscoveries is how many of them to keep.
	maxDiscoveries int
	// packages are the packages of each context root at its last discovery, by name.
	packages map[string]map[string]packageVersion
}

func newWorkerState() *workerState {
	return &workerState{links: link.NewShared(), sources: new(libgraph.SourceMemo), hashes: new(analyzecache.Hashes), discoveries: map[string]*discovery{}, maxDiscoveries: envCount("DARTGO_DAEMON_MAX_PACKAGES", maxDiscoveries), packages: map[string]map[string]packageVersion{}}
}

// envCount is the whole number above zero in the environment variable name, or def.
func envCount(name string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name))); err == nil && n > 0 {
		return n
	}
	return def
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
	state := newWorkerState()
	var store *analyzecache.Store
	if sdk != "" {
		store = openAnalyzeCache(sdk)
	}
	exe, _ := os.Executable()
	reachable := workerReachable(exe, sockPath, sdk, store.Dir())
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(daemonGCPercent)
	}
	var stateMu sync.Mutex // requests come one at a time, but the cap has its own timer
	limit := uint64(envCount("DARTGO_DAEMON_MAX_MB", daemonMaxMB)) << 20
	trimBusy, trimQuiet := whenQuiet(daemonTrimDelay, func(func() bool) { daemonFreeMemory() })
	capBusy, capQuiet := whenQuiet(daemonCapDelay, func(idle func() bool) {
		capDaemonMemory(&stateMu, &state, limit, idle)
	})
	busy := func() { trimBusy(); capBusy() }
	defer busy() // stops the timers
	quiet := func() { trimQuiet(); capQuiet() }
	err := analyzecache.ServeDaemonWhile(sockPath, idle, reachable, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
		busy()
		stateMu.Lock()
		defer stateMu.Unlock()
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
		stateMu.Lock()
		defer stateMu.Unlock()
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
// without a call to busy. busy can come while f runs or is about to, so f gets a function that
// says whether it did not.
func whenQuiet(delay time.Duration, f func(idle func() bool)) (busy, quiet func()) {
	var (
		mu    sync.Mutex
		timer *time.Timer
		turn  atomic.Uint64 // each call of busy and quiet begins a new one
	)
	next := func() uint64 { // mu is held
		if timer != nil {
			timer.Stop()
		}
		return turn.Add(1)
	}
	busy = func() {
		mu.Lock()
		defer mu.Unlock()
		next()
	}
	quiet = func() {
		mu.Lock()
		defer mu.Unlock()
		mine := next()
		idle := func() bool { return turn.Load() == mine }
		timer = time.AfterFunc(delay, func() {
			if idle() { // Stop does not hold back a timer that already went off
				f(idle)
			}
		})
	}
	return busy, quiet
}

// daemonReadMemStats, daemonGC and daemonFreeMemory are the runtime calls daemonHousekeeping
// and capDaemonMemory make; tests replace them to simulate a heap that a reset does not free.
var (
	daemonReadMemStats = runtime.ReadMemStats
	daemonGC           = runtime.GC
	daemonFreeMemory   = debug.FreeOSMemory
)

// capDaemonMemory makes an idle worker hold less than limit bytes. First it forgets all targets
// but the last one. The linked libraries, which are most of the memory, refer to each other and
// can only go together, so they go last. The next request then links again, as the first one did.
//
// It stops as soon as a request arrived, which idle says. mu guards state, and is not held during
// a collection: a request would wait for that.
func capDaemonMemory(mu *sync.Mutex, state **workerState, limit uint64, idle func() bool) {
	for _, drop := range []func(){
		func() { (*state).keepNewest(1) },
		func() { *state = newWorkerState() },
	} {
		daemonFreeMemory()
		var m runtime.MemStats
		daemonReadMemStats(&m)
		if m.Sys-m.HeapReleased <= limit {
			return
		}
		mu.Lock()
		still := idle()
		if still {
			drop()
		}
		mu.Unlock()
		if !still {
			return
		}
	}
	daemonFreeMemory()
}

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
