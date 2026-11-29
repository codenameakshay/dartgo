package main

import (
	"os"
	"os/exec"
	"runtime/debug"
	"testing"
)

func TestAnalysisMemoryLimitHonorsOverride(t *testing.T) {
	const override = 8 << 30
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(override))

	t.Setenv("GOMEMLIMIT", "8GiB")
	setAnalysisMemoryLimit()
	if got := debug.SetMemoryLimit(-1); got != override {
		t.Fatalf("memory limit = %d, want override %d", got, override)
	}

	t.Setenv("GOMEMLIMIT", "")
	setAnalysisMemoryLimit()
	if got := debug.SetMemoryLimit(-1); got != analysisMemoryLimit {
		t.Fatalf("memory limit = %d, want default %d", got, analysisMemoryLimit)
	}
}

// Start a fresh runtime so Go parses GOMEMLIMIT just as it would at CLI startup.
func TestAnalysisMemoryLimitAtStartup(t *testing.T) {
	if os.Getenv("DARTGO_TEST_MEMORY_CHILD") == "1" {
		before := debug.SetMemoryLimit(-1)
		setAnalysisMemoryLimit()
		if got := debug.SetMemoryLimit(-1); got != before {
			t.Fatalf("%s: runtime limit changed from %d to %d", os.Getenv("GOMEMLIMIT"), before, got)
		}
		return
	}
	for _, limit := range []string{"256MiB", "off"} {
		t.Run(limit, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestAnalysisMemoryLimitAtStartup$")
			cmd.Env = append(os.Environ(), "DARTGO_TEST_MEMORY_CHILD=1", "GOMEMLIMIT="+limit)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
		})
	}
}
