package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/link"
)

const (
	// daemonGCTriggerBytes triggers a GC pass after a request when HeapInuse
	// exceeds this threshold so temporary AST/resolver allocations don't linger.
	daemonGCTriggerBytes = 2800 << 20
	// daemonResetLiveBytes resets the shared link cache only if live HeapAlloc
	// STILL exceeds this limit after GC.
	daemonResetLiveBytes = 1800 << 20
)

// daemonAutoSpawn controls whether collectAnalyze spawns a detached resident
// worker. Tests disable it so `go test` binaries never exec themselves.
var daemonAutoSpawn = true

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
	shared := link.NewShared()
	var store *analyzecache.Store
	if sdk != "" {
		store = openAnalyzeCache(sdk)
	}
	err := analyzecache.ServeDaemon(sockPath, idle, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
		reqStore := store
		if reqStore == nil || (req.CacheDir != "" && reqStore.Dir() != req.CacheDir) {
			if req.CacheDir != "" {
				reqStore = analyzecache.OpenAt(req.CacheDir, version, req.SDK)
			} else {
				reqStore = openAnalyzeCache(req.SDK)
			}
		}
		items, err := collectAnalyzeLocal(req.TargetItems, req.SDK, req.UsePlugins, reqStore, shared)
		if err != nil {
			return nil, err
		}
		return toCachedFinalItems(items), nil
	}, func() {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		if m.HeapInuse > daemonGCTriggerBytes {
			runtime.GC()
			runtime.ReadMemStats(&m)
			if m.HeapAlloc > daemonResetLiveBytes {
				shared = link.NewShared()
				runtime.GC()
			}
		}
	})
	if err != nil {
		return 1
	}
	return 0
}
