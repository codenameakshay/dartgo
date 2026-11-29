package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// DARTGO_PHASE_TIMINGS writes wall times to stderr without changing diagnostics.
func diagsPhase(w io.Writer, phase, root string) func() {
	if os.Getenv("DARTGO_PHASE_TIMINGS") == "" {
		return func() {}
	}
	start := time.Now()
	return func() {
		fmt.Fprintf(w, "dartgo phase=%s root=%q wall=%s\n", phase, root, time.Since(start))
	}
}
