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

func TestReadSourceRetriesInterruptions(t *testing.T) {
	statAttempts := 0
	if err := retrySourceStat(func() error {
		statAttempts++
		if statAttempts == 1 {
			return syscall.EINTR
		}
		return nil
	}); err != nil || statAttempts != 2 {
		t.Fatalf("stat attempts = %d, err = %v", statAttempts, err)
	}
	var buf []byte
	reads := 0
	got, err := readSourceBytes(&buf, 4, func(p []byte) (int, error) {
		return retrySourceRead(p, func(p []byte) (int, error) {
			reads++
			if reads%2 == 1 {
				return -1, syscall.EINTR
			}
			return copy(p, "data"[(reads-2):reads]), nil
		})
	})
	if err != nil || string(got) != "data" {
		t.Fatalf("read %q, err %v", got, err)
	}
}
