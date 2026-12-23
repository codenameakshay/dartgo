package analyzecache

import (
	"crypto/md5"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/libgraph"
)

// A file that changes during a run and changes back has its old content again when the
// result is saved, but the run may have read the other one.
func TestSaveContextSeesAFileChangedAndChangedBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.dart")
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	s := OpenAt(t.TempDir(), "test", t.TempDir())
	target := []string{path}
	for _, changes := range []bool{false, true} {
		time.Sleep(2 * clockMargin)
		snap := s.SnapshotContext(target, nil, time.Now())
		if snap == nil {
			t.Fatal("no snapshot")
		}
		read := "one"
		if changes {
			read = "two"
			write(read)
			write("one")
		}
		os.RemoveAll(filepath.Join(s.Dir(), "ctx"))
		s.SaveContextWithSnapshot(target, false, snap, []*libgraph.File{{Path: path, Exists: true, Size: len(read), Hash: md5.Sum([]byte(read))}}, nil)
		if _, saved := s.LookupContext(target, false); saved == changes {
			t.Errorf("changed during the run: %v, saved: %v", changes, saved)
		}
	}
}
