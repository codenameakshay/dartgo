package formatcli

import (
	"os"
	"runtime"
	"runtime/debug"
)

const gcFloor = 330 << 20

// TuneRuntime sets the scheduler and collector for a short-lived batch process, unless
// the user set GOMAXPROCS, GOGC or GOMEMLIMIT. Keep the runtime's GC pacing and use
// a fixed soft limit so a temporary increase in the live heap cannot raise it.
func TuneRuntime() {
	if os.Getenv("GOMAXPROCS") != "" || os.Getenv("GOGC") != "" || os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	runtime.GOMAXPROCS(max(1, runtime.NumCPU()*2/3))
	debug.SetGCPercent(800)
	debug.SetMemoryLimit(gcFloor)
}
