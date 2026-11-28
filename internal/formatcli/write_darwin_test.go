package formatcli

import (
	"bytes"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestInPlaceWriteKeepsOriginalAfterShortWrite(t *testing.T) {
	const original = "var x=1;"
	if path := os.Getenv("DARTGO_TEST_LIMITED_WRITE"); path != "" {
		var limit syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		limit.Cur = uint64(len(original) + 1)
		signal.Ignore(syscall.SIGXFSZ)
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		Run([]string{path}, os.Stdin, &stdout, &stderr)
		if !strings.Contains(stderr.String(), "File too large") {
			t.Fatalf("expected the write to hit the size limit, stderr %q", &stderr)
		}
		return
	}
	dir := t.TempDir()
	path, link := filepath.Join(dir, "input.dart"), filepath.Join(dir, "link.dart")
	write(t, path, original)
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, link); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestInPlaceWriteKeepsOriginalAfterShortWrite$")
	cmd.Env = append(os.Environ(), "DARTGO_TEST_LIMITED_WRITE="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("formatter subprocess: %v: %s", err, out)
	}
	for _, name := range []string{path, link} {
		if data, err := os.ReadFile(name); err != nil || string(data) != original {
			t.Errorf("%s after failed rewrite = %q (%v), want %q", name, data, err, original)
		}
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != 0o640 {
			t.Errorf("%s permissions changed: %v (%v)", name, info, err)
		}
	}
}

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
