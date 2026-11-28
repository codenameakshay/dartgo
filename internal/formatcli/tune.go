package formatcli

import (
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

const gcFloor = 330 << 20

// TuneRuntime sets the scheduler and collector for a short-lived batch process, unless
// the user set GOMAXPROCS, GOGC or GOMEMLIMIT. Past about two thirds of the cores the
// extra Ps only add collector and spinning overhead, so it uses two thirds. The heap
// may grow to gcFloor (or three times the live heap, if that is larger) before a
// collection starts.
func TuneRuntime() {
	if os.Getenv("GOMAXPROCS") == "" {
		runtime.GOMAXPROCS(max(1, runtime.NumCPU()*2/3))
	}
	if os.Getenv("GOGC") != "" || os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	debug.SetGCPercent(-1)
	debug.SetMemoryLimit(gcFloor)
	go func() {
		sample := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
		for range time.Tick(100 * time.Millisecond) {
			metrics.Read(sample)
			if sample[0].Value.Kind() == metrics.KindUint64 {
				debug.SetMemoryLimit(max(gcFloor, int64(sample[0].Value.Uint64())*3))
			}
		}
	}()
}
