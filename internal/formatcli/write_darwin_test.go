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
	}{
		{"xattr", []string{"/usr/bin/xattr", "-w", "user.dartgo.test", "preserve"}},
		{"ACL", []string{"/bin/chmod", "+a", "everyone allow read"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.dart")
			const source = "void  f() {}\n"
			write(t, path, source)
			if out, err := exec.Command(tc.cmd[0], append(tc.cmd[1:], path)...).CombinedOutput(); err != nil {
				t.Fatalf("add %s: %v: %s", tc.name, err, out)
			}
			var stdout, stderr bytes.Buffer
			if rc := Run([]string{path}, os.Stdin, &stdout, &stderr); rc != 65 || !strings.Contains(stderr.String(), "file has extended metadata") {
				t.Errorf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != source {
				t.Fatalf("target changed to %q (%v)", got, err)
			}
		})
	}
}
