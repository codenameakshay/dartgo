package formatcli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReplacesCompleteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.dart")
	const original = "\xef\xbb\xbfvoid  f() {}\r\n"
	write(t, path, original)
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	before, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() > 0 {
		t.Fatalf("exit %d: %s", rc, &stderr)
	}
	if got, err := io.ReadAll(before); err != nil || string(got) != original {
		t.Fatalf("open reader saw %q (%v), want original bytes", got, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "void f() {}\r\n" {
		t.Fatalf("new reader saw %q (%v)", got, err)
	}
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o640 {
		t.Fatalf("replacement lost its permissions: %v (%v)", st, err)
	}
}

func TestWriteRejectsSourceEditedDuringFormatting(t *testing.T) {
	dir := t.TempDir()
	path, dart := filepath.Join(dir, "input.dart"), filepath.Join(dir, "dart")
	write(t, path, "// @dart=3.6\nvoid  f() {}\n")
	script := `#!/bin/sh
printf '// @dart=3.6\nvoid  g() {}\n' > "$INPUT"
printf '// @dart=3.6\nvoid f() {}\n'
`
	if err := os.WriteFile(dart, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARTGO_DART", dart)
	t.Setenv("INPUT", path)
	var stdout, stderr bytes.Buffer
	if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 65 || !strings.Contains(stderr.String(), "file changed while formatting") {
		t.Errorf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "// @dart=3.6\nvoid  g() {}\n" {
		t.Fatalf("on-disk edit lost: %q (%v)", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("temporary file left behind: %v (%v)", entries, err)
	}
}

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
