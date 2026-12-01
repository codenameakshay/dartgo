package tool

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResolvedGateRetriesFailedOracle(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "tool/resolved-gate.sh"), mustRead(t, "resolved-gate.sh"))
	put(t, filepath.Join(dir, "testdata/fixtures/resolution/retry/lib/test.dart"), "")
	put(t, filepath.Join(dir, "out/oracle-resolved"), `#!/bin/sh
if [ ! -f out/attempt ]; then
 touch out/attempt
 printf 'partial dump\n'
 printf 'temporary failure\n' >&2
 exit 1
fi
printf 'complete dump\n'
`)
	put(t, filepath.Join(dir, "out/dartgo"), "#!/bin/sh\nprintf 'complete dump\\n'\n")
	put(t, filepath.Join(dir, "go"), "#!/bin/sh\nexit 0\n")
	run := func() ([]byte, error) {
		cmd := exec.Command("sh", filepath.Join(dir, "tool/resolved-gate.sh"), "full")
		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GO="+filepath.Join(dir, "go"), "DARTGO_IN_HEAVY=1")
		return cmd.CombinedOutput()
	}
	if out, err := run(); err == nil {
		t.Fatalf("failed oracle accepted: %s", out)
	}
	cache := filepath.Join(dir, "out/resolved-oracle/retry.txt")
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("failed oracle cached: %v", err)
	}
	if out, err := run(); err != nil || !strings.Contains(string(out), "1 pass, 0 fail") {
		t.Fatalf("retry: %v %s", err, out)
	}
	if got := mustRead(t, cache); got != "complete dump\n" {
		t.Fatalf("cache: %q", got)
	}
}

func TestOracleGatesRefreshChangedFixture(t *testing.T) {
	for _, tc := range []struct {
		script, fixtures, oracle, cache, binary string
		args                                    []string
	}{
		{"resolved-gate.sh", "resolution", "out/oracle-resolved", "out/resolved-oracle/changed.txt", "out/dartgo", []string{"full"}},
		{"diags-sweep.sh", "diagnostics", "out/oracle-diags", "out/diags-oracle/changed.txt", "out/dartgo-diags", nil},
	} {
		t.Run(tc.script, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, "tool", tc.script), mustRead(t, tc.script))
			fixture := filepath.Join(dir, "testdata/fixtures", tc.fixtures, "changed/lib/test.dart")
			put(t, fixture, "before\n")
			put(t, filepath.Join(dir, "testdata/fixtures/_packages/.keep"), "")
			put(t, filepath.Join(dir, "testdata/fixtures/diagnostic_codes.txt"), "")
			put(t, filepath.Join(dir, tc.oracle), "#!/bin/sh\ncat \"$2/lib/test.dart\"\n")
			put(t, filepath.Join(dir, tc.binary), "#!/bin/sh\ncat \"$3/lib/test.dart\"\n")
			put(t, filepath.Join(dir, "go"), "#!/bin/sh\nexit 0\n")
			run := func() {
				t.Helper()
				cmd := exec.Command("sh", append([]string{filepath.Join(dir, "tool", tc.script)}, tc.args...)...)
				cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GO="+filepath.Join(dir, "go"), "DARTGO_IN_HEAVY=1")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("gate: %v %s", err, out)
				}
			}
			run()
			put(t, fixture, "after\n")
			now := time.Now().Add(time.Second)
			if err := os.Chtimes(fixture, now, now); err != nil {
				t.Fatal(err)
			}
			run()
			if got := mustRead(t, filepath.Join(dir, tc.cache)); got != "after\n" {
				t.Fatalf("cache: %q", got)
			}
		})
	}
}

func TestOracleGatesRefreshChangedSDK(t *testing.T) {
	for _, tc := range []struct {
		script, fixtures, oracle, cache, binary string
		args                                    []string
	}{
		{"resolved-gate.sh", "resolution", "out/oracle-resolved", "out/resolved-oracle/changed.txt", "out/dartgo", []string{"full"}},
		{"diags-sweep.sh", "diagnostics", "out/oracle-diags", "out/diags-oracle/changed.txt", "out/dartgo-diags", nil},
	} {
		t.Run(tc.script, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, "tool", tc.script), mustRead(t, tc.script))
			put(t, filepath.Join(dir, "testdata/fixtures", tc.fixtures, "changed/lib/test.dart"), "")
			put(t, filepath.Join(dir, "testdata/fixtures/_packages/.keep"), "")
			put(t, filepath.Join(dir, "testdata/fixtures/diagnostic_codes.txt"), "")
			put(t, filepath.Join(dir, tc.oracle), "#!/bin/sh\ncat \"$DARTGO_SDK/result\"\n")
			put(t, filepath.Join(dir, tc.binary), "#!/bin/sh\ncat \"$DARTGO_SDK/result\"\n")
			put(t, filepath.Join(dir, "go"), "#!/bin/sh\nexit 0\n")
			for _, sdk := range []struct{ path, version, result string }{
				{"sdk1", "3.14.0", "first"},
				{"sdk2", "3.14.0", "second"},
				{"sdk2", "3.14.1", "third"},
			} {
				root := filepath.Join(dir, sdk.path)
				put(t, filepath.Join(root, "version"), sdk.version)
				put(t, filepath.Join(root, "result"), sdk.result+"\n")
				cmd := exec.Command("sh", append([]string{filepath.Join(dir, "tool", tc.script)}, tc.args...)...)
				cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GO="+filepath.Join(dir, "go"), "DARTGO_IN_HEAVY=1", "DARTGO_SDK="+root)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("gate: %v %s", err, out)
				}
				if got := mustRead(t, filepath.Join(dir, tc.cache)); got != sdk.result+"\n" {
					t.Fatalf("cache for %s %s: %q", sdk.path, sdk.version, got)
				}
			}
		})
	}
}
