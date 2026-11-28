package libgraph

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
)

func TestDiscoverLoadsNamedPartSiblings(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"part.dart":       "part of example;",
		"a.dart":          "library example; part 'part.dart'; import 'nested/dep.dart';",
		"nested/dep.dart": "library dependency;",
	}
	for name, contents := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	ctx := NewContext(project.Locate(dir)[0], "", nil)
	g := New(ctx)
	part := filepath.Join(dir, "part.dart")
	g.Discover([]string{part})
	if got := g.LibraryOf(g.Add(part)); got == nil || got.Path != filepath.Join(dir, "a.dart") {
		t.Fatalf("part owner = %v", got)
	}
	if got := g.count(); got != len(files) {
		t.Fatalf("discovered %d files, want %d", got, len(files))
	}
}
