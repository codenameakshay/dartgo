//go:build linux || darwin

package replay

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("full") }

// A buffered writer drops everything after a failed write, so the record would lack it.
func TestARunWhoseOutputFailedIsNotRecorded(t *testing.T) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "DARTGO_") {
			t.Setenv(name, "")
		}
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for _, tc := range []struct {
		w    io.Writer
		want bool
	}{{io.Discard, true}, {failingWriter{}, false}} {
		args := []string{"format", "none"}
		r := Record(args)
		io.WriteString(r.Stdout(tc.w), "")
		r.Save(0)
		if _, ok := Try(args); ok != tc.want {
			t.Errorf("replayed = %v after writing to %T", ok, tc.w)
		}
		os.RemoveAll(r.dir)
	}
}
