package main

import (
	"os"
	"runtime/debug"
)

const analysisMemoryLimit = 4600 << 20

// Leave room in the RSS budget for memory outside the Go runtime. This is a
// soft limit, and callers can override it with GOMEMLIMIT.
func setAnalysisMemoryLimit() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(analysisMemoryLimit)
	}
}
