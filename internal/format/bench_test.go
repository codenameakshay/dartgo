package format

import (
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkFormatFiles formats the 20 files in testdata/bench on one goroutine;
// one op is all 20 files.
func BenchmarkFormatFiles(b *testing.B) {
	paths, err := filepath.Glob("testdata/bench/*.dart")
	if err != nil || len(paths) == 0 {
		b.Fatal("no benchmark files")
	}
	srcs := make([]string, len(paths))
	for i, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			b.Fatal(err)
		}
		srcs[i] = string(data)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		for i, src := range srcs {
			if _, err := Format(src, Options{}); err != nil {
				b.Fatal(paths[i], err)
			}
		}
	}
}
