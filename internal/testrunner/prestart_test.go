package testrunner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A job runs on a prestarted tester, which reads its spec only after the go
// line; the tester left without work exits 0 when the pool closes.
func TestPrestartedTesterRunsJobAndIdleOneExits(t *testing.T) {
	src := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(src, []byte(completedEvents()), 0o644); err != nil {
		t.Fatal(err)
	}
	exits := filepath.Join(t.TempDir(), "exits")
	r := runtimeRunner(t, writeTester(t, fmt.Sprintf(`
[ -n "${DARTGO_PRESTART+x}" ] || exit 3
if ! read -r _; then echo idle >> %[2]q; exit 0; fi
grep -q '"uri":"file://' "$DARTGO_TEST_SPEC"
cat %[1]q > "${DARTGO_TEST_SPEC%%.spec.json}.events.jsonl"
`, src, exits)))
	r.prestart(context.Background(), 2, "")
	r.runJob(context.Background(), Job{Files: []string{"/p/a_test.dart"}}, false)
	if !r.report.OK() || r.report.Crashed != 0 || len(r.report.Results) == 0 {
		t.Fatalf("job on prestarted tester failed: %+v", r.report)
	}
	r.closePrestarted()
	if b, _ := os.ReadFile(exits); strings.Count(string(b), "idle") != 1 {
		t.Fatalf("idle testers that exited cleanly = %q, want one", b)
	}
	if len(r.pre) != 0 || r.goPrestarted(func(string) any { return nil }) != nil {
		t.Fatal("pool not empty after close")
	}
}
