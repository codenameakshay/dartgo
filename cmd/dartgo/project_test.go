package main

import "testing"

func TestProjectRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--define=missing_value", "."},
		{"--define==value", "."},
		{"first", "second", "."},
	} {
		if status := projectMain(args); status != 64 {
			t.Errorf("projectMain(%q) = %d, want usage error", args, status)
		}
	}
}
