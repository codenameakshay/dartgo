package main

import (
	"bufio"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

const (
	analysisMemoryLimit = 4600 << 20
	// Analysis is a short batch job whose live heap grows until the end, so most
	// collections at the default 100 find little garbage. A high percent with the
	// soft limit below spends far less CPU in the collector.
	analysisGCPercent = 800
)

// setAnalysisMemoryLimit tunes the collector for analysis. It leaves room in the RSS
// budget for memory outside the Go runtime and stays under 60% of the machine's (or
// container's) memory. GOGC and GOMEMLIMIT override each setting.
func setAnalysisMemoryLimit() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(analysisGCPercent)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		limit := int64(analysisMemoryLimit)
		if ram := totalMemory(); ram > 0 {
			limit = min(limit, ram/5*3)
		}
		debug.SetMemoryLimit(limit)
	}
}

// totalMemory returns the memory available to this process in bytes on Linux: the
// cgroup v2 limit when one is set, else MemTotal. It returns 0 when unknown.
// ponytail: Linux only; other systems keep the fixed limit.
func totalMemory() int64 {
	var total int64
	if f, err := os.Open("/proc/meminfo"); err == nil {
		s := bufio.NewScanner(f)
		for s.Scan() {
			if rest, ok := strings.CutPrefix(s.Text(), "MemTotal:"); ok {
				kb, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(rest), " kB"), 10, 64)
				total = kb << 10
				break
			}
		}
		f.Close()
	}
	if b, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 && (total == 0 || n < total) {
			total = n
		}
	}
	return total
}
