package cli

import (
	"runtime"
	"testing"
	"time"
)

// TestDaemonHousekeeping drives the worker's after-request housekeeping with
// simulated heap readings: it collects only when the heap in use is large,
// drops the shared link store only when the live heap stays over the reset
// limit, and asks the worker to retire only when the live heap is still over
// the limit after the store is dropped.
func TestDaemonHousekeeping(t *testing.T) {
	const (
		small = 100 << 20
		big   = daemonResetLiveBytes + 100<<20
		huge  = daemonGCTriggerBytes + 100<<20
	)
	for _, tc := range []struct {
		name string
		// reads are the (HeapInuse, HeapAlloc) pairs successive reads return.
		reads      [][2]uint64
		wantGCs    int
		wantReset  bool
		wantRetire bool
	}{
		{"small heap", [][2]uint64{{small, small}}, 0, false, false},
		{"garbage only", [][2]uint64{{huge, huge}, {small, small}}, 1, false, false},
		{"store freed", [][2]uint64{{huge, huge}, {big, big}, {small, small}}, 2, true, false},
		{"store reset frees too little", [][2]uint64{{huge, huge}, {big, big}, {big, big}}, 2, true, true},
		{"at trigger limit", [][2]uint64{{daemonGCTriggerBytes, daemonResetLiveBytes + 1}}, 0, false, false},
		{"at reset limit after gc", [][2]uint64{{huge, huge}, {daemonResetLiveBytes, daemonResetLiveBytes}}, 1, false, false},
		{"at reset limit after store reset", [][2]uint64{{huge, huge}, {big, big}, {daemonResetLiveBytes, daemonResetLiveBytes}}, 2, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads, gcs := 0, 0
			origRead, origGC := daemonReadMemStats, daemonGC
			t.Cleanup(func() { daemonReadMemStats, daemonGC = origRead, origGC })
			daemonReadMemStats = func(m *runtime.MemStats) {
				if reads >= len(tc.reads) {
					t.Fatalf("read %d of the heap, want %d reads", reads+1, len(tc.reads))
				}
				m.HeapInuse, m.HeapAlloc = tc.reads[reads][0], tc.reads[reads][1]
				reads++
			}
			daemonGC = func() { gcs++ }

			start := newWorkerState()
			shared := start
			retire := daemonHousekeeping(&shared)
			if retire != tc.wantRetire {
				t.Errorf("retire = %v, want %v", retire, tc.wantRetire)
			}
			if reset := shared != start; reset != tc.wantReset {
				t.Errorf("store reset = %v, want %v", reset, tc.wantReset)
			}
			if gcs != tc.wantGCs {
				t.Errorf("collections = %d, want %d", gcs, tc.wantGCs)
			}
			if reads != len(tc.reads) {
				t.Errorf("heap reads = %d, want %d", reads, len(tc.reads))
			}
		})
	}
}

func TestWhenQuietRunsOnceAndOnlyWithoutRequests(t *testing.T) {
	const delay = 60 * time.Millisecond
	ran := make(chan struct{}, 10)
	busy, quiet := whenQuiet(delay, func(func() bool) { ran <- struct{}{} })
	expect := func(want int, when string) {
		t.Helper()
		time.Sleep(4 * delay)
		if got := len(ran); got != want {
			t.Fatalf("%s: ran %d times in total, want %d", when, got, want)
		}
	}
	expect(0, "before the first request")
	busy()
	quiet()
	busy()
	expect(0, "during a request")
	quiet()
	expect(1, "after the request")
}
