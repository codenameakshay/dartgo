package resolve_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// This integration test uses the same SDK and oracle as the conformance gates.
func TestAudit314Oracle(t *testing.T) {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		t.Skip("set DARTGO_SDK to run SDK-backed oracle comparisons")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(root, "out/oracle-diags")
	if _, err := os.Stat(oracle); err != nil {
		t.Skip("build out/oracle-diags with tool/diags-sweep.sh first")
	}
	binary := os.Getenv("DARTGO_TEST_BINARY")
	if binary == "" {
		binary = filepath.Join(t.TempDir(), "dartgo")
		build := exec.Command("go", "build", "-o", binary, "./cmd/dartgo")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, "internal/resolve/testdata/audit_314"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		t.Run(name, func(t *testing.T) {
			fixture := filepath.Join(root, "internal/resolve/testdata/audit_314", name)
			want, err := exec.Command(oracle, "dump", fixture, "--sdk="+sdk).CombinedOutput()
			if err != nil {
				t.Fatalf("oracle: %v\n%s", err, want)
			}
			got, err := exec.Command(binary, "diags", "dump", fixture).CombinedOutput()
			if err != nil {
				t.Fatalf("dartgo: %v\n%s", err, got)
			}
			if !bytes.Equal(want, got) {
				t.Errorf("oracle:\n%sdartgo:\n%s", want, got)
			}
		})
	}
}
