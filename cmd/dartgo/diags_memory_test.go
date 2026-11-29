package main

import (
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
