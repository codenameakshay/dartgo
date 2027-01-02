package cli

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWorkerForgetsTheLeastRecentlyUsedTarget(t *testing.T) {
	t.Setenv("DARTGO_DAEMON_MAX_PACKAGES", "2")
	w := newWorkerState()
	keep := func(key string) { w.keepDiscovery(key, &discovery{}) }
	keep("a")
	keep("b")
	keep("a") // used again, so b is the oldest
	keep("c")
	if got := strings.Join(w.recent, ""); got != "ac" || len(w.discoveries) != 2 || w.discoveries["a"] == nil || w.discoveries["c"] == nil {
		t.Fatalf("kept %q and %d discoveries, want a and c", got, len(w.discoveries))
	}
	for _, bad := range []string{"", "0", "-1", "x"} {
		t.Setenv("DARTGO_DAEMON_MAX_PACKAGES", bad)
		if got := newWorkerState().maxDiscoveries; got != maxDiscoveries {
			t.Errorf("DARTGO_DAEMON_MAX_PACKAGES=%q keeps %d targets, want %d", bad, got, maxDiscoveries)
		}
	}
}

func TestCapDaemonMemory(t *testing.T) {
	const limit = 1000
	for _, tc := range []struct {
		name string
		held []uint64 // what the worker holds at each reading
		want []string // the targets it still knows, or nil after it dropped everything
	}{
		{"below the limit", []uint64{limit}, []string{"a", "b", "c"}},
		{"the last target fits", []uint64{limit + 1, limit}, []string{"c"}},
		{"the libraries are too much", []uint64{limit + 1, limit + 1}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origRead, origFree := daemonReadMemStats, daemonFreeMemory
			t.Cleanup(func() { daemonReadMemStats, daemonFreeMemory = origRead, origFree })
			reads, frees := 0, 0
			daemonFreeMemory = func() { frees++ }
			daemonReadMemStats = func(m *runtime.MemStats) {
				m.Sys, m.HeapReleased = tc.held[reads]+500, 500 // released memory does not count
				reads++
			}
			start := newWorkerState()
			for _, key := range []string{"a", "b", "c"} {
				start.keepDiscovery(key, &discovery{})
			}
			state := start
			capDaemonMemory(new(sync.Mutex), &state, limit, func() bool { return true })
			if (state != start) != (tc.want == nil) || !slices.Equal(state.recent, tc.want) {
				t.Errorf("replaced = %v, targets = %v, want %v", state != start, state.recent, tc.want)
			}
			if reads != len(tc.held) || frees < reads || frees > 3 {
				t.Errorf("%d readings after %d collections, want %d after at most 3", reads, frees, len(tc.held))
			}
		})
	}
}

// A request can come while the worker frees memory. It must not wait for that, and what it
// loads must stay.
func TestCapDaemonMemoryGivesWayToARequest(t *testing.T) {
	origRead, origFree := daemonReadMemStats, daemonFreeMemory
	t.Cleanup(func() { daemonReadMemStats, daemonFreeMemory = origRead, origFree })
	daemonReadMemStats = func(m *runtime.MemStats) { m.Sys = 1 << 40 }
	for at := 1; at <= 2; at++ { // during the first collection, and during the second
		var mu sync.Mutex
		state := newWorkerState()
		state.keepDiscovery("old", &discovery{})
		state.keepDiscovery("last", &discovery{})
		arrived, frees := false, 0
		var loaded *workerState
		daemonFreeMemory = func() {
			if frees++; frees != at {
				return
			}
			if !mu.TryLock() {
				t.Fatal("a request has to wait for the collection")
			}
			arrived = true
			state.keepDiscovery("new", &discovery{})
			loaded = state
			mu.Unlock()
		}
		capDaemonMemory(&mu, &state, 1, func() bool { return !arrived })
		if state != loaded || state.discoveries["new"] == nil || state.discoveries["last"] == nil {
			t.Errorf("request during collection %d: kept %v", at, state.recent)
		}
		if frees != at {
			t.Errorf("request during collection %d: %d collections", at, frees)
		}
	}
}

func TestWhenQuietTellsARunningFunctionAboutARequest(t *testing.T) {
	seen := make(chan [2]bool, 1)
	running, requested := make(chan struct{}), make(chan struct{})
	busy, quiet := whenQuiet(time.Millisecond, func(idle func() bool) {
		before := idle()
		close(running)
		<-requested
		seen <- [2]bool{before, idle()}
	})
	quiet()
	<-running
	busy()
	close(requested)
	if got := <-seen; got != [2]bool{true, false} {
		t.Errorf("idle before and after the request: %v", got)
	}
}
