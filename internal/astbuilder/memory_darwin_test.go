package astbuilder

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

// TestFlutterASTMemory measures file-at-a-time parsing without building a dump
// or retaining earlier trees. Run with DARTGO_FLUTTER_AST_ROOT and verbose tests.
func TestFlutterASTMemory(t *testing.T) {
	root := os.Getenv("DARTGO_FLUTTER_AST_ROOT")
	if root == "" {
		t.Skip("set DARTGO_FLUTTER_AST_ROOT to the Flutter package")
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	files, threw := 0, 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".dart" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		r := ParseString(data)
		if r.Threw || r.Unit == nil {
			threw++
			t.Errorf("no tree for %s", path)
		}
		return nil
	})
	if err != nil || files == 0 {
		t.Fatalf("read Flutter package: %v (%d Dart files)", err, files)
	}
	runtime.ReadMemStats(&after)
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d files (%d without a tree), peak RSS %.2f MiB, %.1f allocations/file, %.0f allocated bytes/file (includes file I/O)",
		files, threw, float64(usage.Maxrss)/(1<<20),
		float64(after.Mallocs-before.Mallocs)/float64(files),
		float64(after.TotalAlloc-before.TotalAlloc)/float64(files))
}
