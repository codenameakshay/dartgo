package formatcli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAliasesInArgumentOrder(t *testing.T) {
	dir := t.TempDir()
	target, alias := filepath.Join(dir, "target.dart"), filepath.Join(dir, "alias.dart")
	write(t, target, "void  f() {}\n")
	if err := os.Symlink("target.dart", alias); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--show=all", alias, target, alias}, os.Stdin, &stdout, &stderr); rc != 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	want := "Formatted " + alias + "\nUnchanged " + target + "\nUnchanged " + alias + "\nFormatted 3 files (1 changed) in "
	if !strings.HasPrefix(stdout.String(), want) {
		t.Fatalf("stdout %q, want prefix %q", &stdout, want)
	}
	if got, err := os.Readlink(alias); err != nil || got != "target.dart" {
		t.Fatalf("link %q: %v", got, err)
	}
}
