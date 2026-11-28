//go:build unix

package libgraph

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestReadSourceRejectsSpecialFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe.dart")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/dev/null", path} {
		if _, err := readSource(path, new([]byte)); err == nil {
			t.Errorf("accepted %s as source", path)
		}
	}
}
