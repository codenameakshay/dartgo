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

func TestDiscoverMissingContent(t *testing.T) {
	dir := t.TempDir()
	invalid := filepath.Join(dir, "invalid.dart")
	unreadable := filepath.Join(dir, "unreadable.dart")
	loop := filepath.Join(dir, "loop.dart")
	if err := os.WriteFile(invalid, []byte{0xff}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unreadable, []byte("import 'not_reached.dart';"), 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("loop.dart", loop); err != nil {
		t.Fatal(err)
	}
	paths := []string{invalid, loop}
	if _, err := os.ReadFile(unreadable); os.IsPermission(err) {
		paths = append(paths, unreadable)
	}
	g := New(NewContext(project.Locate(dir)[0], "", nil))
	g.Discover(paths)
	for _, path := range paths {
		f := g.Add(path)
		if f.Exists || len(f.Imports) != 0 {
			t.Errorf("%s: exists=%v imports=%v", path, f.Exists, f.Imports)
		}
	}
}

func TestDiscoverKeepsOneSnapshotPerFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "changing.dart")
	write := func(contents string) {
		t.Helper()
		next := filepath.Join(dir, "next")
		if err := os.WriteFile(next, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(next, file); err != nil {
			t.Fatal(err)
		}
	}
	ctx := NewContext(project.Locate(dir)[0], "", nil)
	write("library first;")
	g := New(ctx)
	g.Discover([]string{file})
	write("library second;")
	g.Discover([]string{file})
	if got := g.Add(file).LibraryNameOrEmpty(); got != "first" {
		t.Fatalf("snapshot changed to %q", got)
	}
	g = New(ctx)
	g.Discover([]string{file})
	if got := g.Add(file).LibraryNameOrEmpty(); got != "second" {
		t.Fatalf("fresh snapshot = %q", got)
	}
}
