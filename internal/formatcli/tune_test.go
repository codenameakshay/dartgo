package formatcli

import (
	"runtime"
	"runtime/debug"
	"testing"
)

func TestTuneRuntime(t *testing.T) {
	for _, override := range []string{"GOMAXPROCS", "GOGC", "GOMEMLIMIT", ""} {
		t.Run(override, func(t *testing.T) {
			for _, name := range []string{"GOMAXPROCS", "GOGC", "GOMEMLIMIT"} {
				t.Setenv(name, "")
			}
			if override != "" {
				t.Setenv(override, "1")
			}
			const userGC, userLimit = 75, 768 << 20
			defer debug.SetGCPercent(debug.SetGCPercent(userGC))
			defer debug.SetMemoryLimit(debug.SetMemoryLimit(userLimit))
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))

			TuneRuntime()
			gotGC := debug.SetGCPercent(userGC)
			gotLimit := debug.SetMemoryLimit(-1)
			gotProcs := runtime.GOMAXPROCS(0)
			if override != "" {
				if gotGC != userGC || gotLimit != userLimit || gotProcs != 1 {
					t.Fatalf("with %s set, tuning changed GOGC to %d, GOMEMLIMIT to %d, GOMAXPROCS to %d", override, gotGC, gotLimit, gotProcs)
				}
			} else if gotGC <= 0 || gotLimit != gcFloor || gotProcs != max(1, runtime.NumCPU()*2/3) {
				t.Fatalf("want a live heap goal and fixed limit; got GOGC=%d GOMEMLIMIT=%d GOMAXPROCS=%d", gotGC, gotLimit, gotProcs)
			}
		})
	}
}
