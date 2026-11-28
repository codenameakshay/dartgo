package libgraph

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSourceSizeChanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int64
		want string
	}{
		{"unknown", 0, "abcdef"},
		{"grew", 5, "abcde"},
		{"shrank", 9, "abcdef"},
		{"huge stat", math.MaxInt64, "abcdef"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := make([]byte, 8)
			src := strings.NewReader("abcdef")
			got, err := readSourceBytes(&buf, tc.size, func(p []byte) (int, error) {
				n, err := src.Read(p[:min(len(p), 2)])
				if n > 0 && src.Len() == 0 {
					return n, io.EOF
				}
				return n, err
			})
			if err != nil || string(got) != tc.want || string(buf) != tc.want {
				t.Fatalf("read %q, buffered %q, err %v; want %q", got, buf, err, tc.want)
			}
		})
	}
}

func TestReadSourceGrowsBuffer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.dart")
	want := strings.Repeat("// source\n", maxPooledBuffer/10+100)
	if err := os.WriteFile(path, []byte(want), 0600); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 32)
	got, err := readSource(path, &buf)
	if err != nil || string(got) != want {
		t.Fatalf("read %d of %d bytes, err %v", len(got), len(want), err)
	}
}
