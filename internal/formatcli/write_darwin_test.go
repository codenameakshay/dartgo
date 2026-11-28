package formatcli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteDoesNotDropMacFileMetadata(t *testing.T) {
	for _, tc := range []struct {
		name string
		cmd  []string
		list []string
		want string
	}{
		{"xattr", []string{"/usr/bin/xattr", "-w", "user.dartgo.test", "preserve"}, []string{"/usr/bin/xattr", "-l"}, "user.dartgo.test: preserve"},
		{"ACL", []string{"/bin/chmod", "+a", "everyone allow read"}, []string{"/bin/ls", "-le"}, "allow read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.dart")
			const source = "void  f() {}\n"
			write(t, path, source)
			if out, err := exec.Command(tc.cmd[0], append(tc.cmd[1:], path)...).CombinedOutput(); err != nil {
				t.Fatalf("add %s: %v: %s", tc.name, err, out)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "void f() {}\n" {
				t.Fatalf("target changed to %q (%v)", got, err)
			}
			if after, err := os.Stat(path); err != nil || !os.SameFile(before, after) {
				t.Fatalf("the file was replaced instead of rewritten: %v", err)
			}
			if out, err := exec.Command(tc.list[0], append(tc.list[1:], path)...).CombinedOutput(); err != nil || !strings.Contains(string(out), tc.want) {
				t.Fatalf("metadata lost: %v: %s", err, out)
			}
		})
	}
}
