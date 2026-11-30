package testcli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropinGitHubComparisonSelectsOneFile(t *testing.T) {
	script, err := filepath.Abs("../../tool/ci-dropin.sh")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	pkg := filepath.Join(root, "pkg")
	for _, dir := range []string{bin, filepath.Join(pkg, "test")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"a_test.dart", "b_test.dart"} {
		if err := os.WriteFile(filepath.Join(pkg, "test", file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(root, "commands")
	t.Setenv("COMMAND_LOG", log)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, tool := range []string{"flutter", "dart", "dartgo"} {
		if err := os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\nprintf '%s\n' \"$*\" >> \"$COMMAND_LOG\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("bash", script, pkg).CombinedOutput(); err != nil {
		t.Fatalf("drop-in script: %v\n%s", err, out)
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(calls), "test --no-pub -r github test/a_test.dart\n") != 2 {
		t.Fatalf("GitHub comparison did not isolate the same file for both tools:\n%s", calls)
	}
}
