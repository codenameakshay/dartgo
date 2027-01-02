package cli

import (
	"runtime"
	"slices"
	"strings"
	"testing"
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
		{"one target is enough", []uint64{limit + 1, limit}, []string{"b", "c"}},
		{"down to the last target", []uint64{limit + 1, limit + 1, limit}, []string{"c"}},
		{"the libraries are too much", []uint64{limit + 1, limit + 1, limit + 1}, nil},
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
			capDaemonMemory(&state, limit)
			if (state != start) != (tc.want == nil) || !slices.Equal(state.recent, tc.want) {
				t.Errorf("replaced = %v, targets = %v, want %v", state != start, state.recent, tc.want)
			}
			if reads != len(tc.held) || frees < reads {
				t.Errorf("%d readings after %d collections, want %d", reads, frees, len(tc.held))
			}
		})
	}
}
