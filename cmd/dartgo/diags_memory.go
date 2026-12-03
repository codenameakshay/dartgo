package main

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
)

const (
	analysisMemoryLimit = 4600 << 20
	// Analysis is a short batch job whose live heap grows until the end, so most
	// collections at the default 100 find little garbage. A high percent with the
	// soft limit below spends far less CPU in the collector.
	analysisGCPercent = 400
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
// lowest cgroup limit when one is set, else MemTotal. It returns 0 when unknown.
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
	if n := cgroupLimit("/"); n > 0 && (total == 0 || n < total) {
		total = n
	}
	return total
}

// cgroupLimit returns the lowest memory limit of this process's cgroup and its
// parents, for cgroup v2 and v1, with the file system at root. It returns 0 when
// there is none. Unlimited reads as "max" (v2) or a huge number (v1), which the
// caller's comparison with MemTotal drops.
func cgroupLimit(root string) int64 {
	var lowest int64
	read := func(file string) {
		b, err := os.ReadFile(file)
		if err != nil {
			return
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 && (lowest == 0 || n < lowest) {
			lowest = n
		}
	}
	// walk reads the limit of the cgroup at path and of each parent. Inside a cgroup
	// namespace the path is "/", and the mount is the process's own cgroup.
	walk := func(mount, path, name string) {
		for p := filepath.Clean("/" + path); ; p = filepath.Dir(p) {
			read(filepath.Join(root, mount, p, name))
			if p == "/" {
				return
			}
		}
	}
	b, _ := os.ReadFile(filepath.Join(root, "proc/self/cgroup"))
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.SplitN(line, ":", 3)
		switch {
		case len(f) != 3:
		case f[0] == "0" && f[1] == "":
			walk("sys/fs/cgroup", f[2], "memory.max")
		case slices.Contains(strings.Split(f[1], ","), "memory"):
			walk("sys/fs/cgroup/memory", f[2], "memory.limit_in_bytes")
		}
	}
	return lowest
}
