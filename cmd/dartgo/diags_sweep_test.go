package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagsSweepDoesNotCacheOracleFailure(t *testing.T) {
	script, err := os.ReadFile("../../tool/diags-sweep.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := writeDiagsFixture(t, map[string]string{
		"tool/diags-sweep.sh":                      string(script),
		"testdata/fixtures/diagnostics/one/a.dart": "",
		"testdata/fixtures/diagnostic_codes.txt":   "",
		"oracle/bin/diags.dart":                    "",
		"oracle/lib/analysis_common.dart":          "",
		"oracle/lib/diags_dump.dart":               "",
		"oracle/lib/vendor/.keep":                  "",
	})
	for name, body := range map[string]string{
		"oracle-diags": "#!/bin/sh\necho 'partial dump'\necho 'oracle failed' >&2\nexit 1\n",
		"dartgo-diags": "#!/bin/sh\nexit 0\n",
	} {
		if err := os.MkdirAll(filepath.Join(dir, "out"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "out", name), []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("sh", filepath.Join(dir, "tool", "diags-sweep.sh"))
	cmd.Env = append(os.Environ(), "DARTGO_IN_HEAVY=1", "DARTGO_PREBUILT=1", "DIAGS_STRIDE=1")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "oracle failed") {
		t.Errorf("expected reported oracle failure, got %v:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "diags-oracle", "one.txt")); !os.IsNotExist(err) {
		t.Errorf("a failed oracle must not populate the cache; stat returned %v", err)
	}
}

func TestLintSweepInputs(t *testing.T) {
	dir := writeDiagsFixture(t, map[string]string{
		"testdata/fixtures/linter-rules/prefer_iterable_whereType__test_closure/lib/test.dart": "",
		"testdata/fixtures/linter-rules/prefer_iterable__test_other/lib/test.dart":             "",
	})
	helper, err := filepath.Abs("../../tool/lint-fixtures.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", `. "$1" && lint_fixtures "$2"`, "sh", helper, "prefer_iterable_wheretype")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "testdata/fixtures/linter-rules/prefer_iterable_whereType__test_closure\n" {
		t.Fatalf("selected %q: %v", out, err)
	}
}
