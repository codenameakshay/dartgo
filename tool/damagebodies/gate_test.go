package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDamageCorpusRefusesExistingOutput(t *testing.T) {
	// Run the script in a scratch checkout without a Go module. It must reject
	// existing output before it starts the fixture selection or generation.
	root := t.TempDir()
	script, err := os.ReadFile("../damage-corpus.sh")
	if err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(root, "tool")
	output := filepath.Join(root, "output")
	for _, dir := range []string{tool, output} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(tool, "damage-corpus.sh")
	if err := os.WriteFile(path, script, 0644); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(output, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	log, err := exec.Command("sh", path, output).CombinedOutput()
	if err == nil || !strings.Contains(string(log), "output already exists") {
		t.Errorf("expected an existing-output error, got %v: %s", err, log)
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep" {
		t.Errorf("existing file changed: %q (%v)", data, err)
	}
}
