package libgraph

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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

func TestSourceCacheSharesSnapshotAcrossGraphs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.dart")
	missing := filepath.Join(dir, "missing.dart")
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "\ufefflibrary first;")
	ctx := NewContext(project.Locate(dir)[0], "", nil)
	cache := new(SourceCache)
	g := NewWithSources(ctx, cache)
	g.Discover([]string{path, missing})
	first := g.Add(path)
	write(path, "library second;")
	write(missing, "library restored;")
	g = NewWithSources(ctx, cache)
	g.Discover([]string{path, missing})
	second := g.Add(path)
	if text, cached := second.SourceText(); !cached || text != "library first;" || first.Hash != second.Hash || second.LibraryNameOrEmpty() != "first" {
		t.Fatalf("second graph did not reuse the first snapshot: %q, %v", text, cached)
	}
	if g.Add(missing).Exists {
		t.Fatal("second graph did not reuse the failed read")
	}
	g = NewWithSources(ctx, new(SourceCache))
	g.Discover([]string{path, missing})
	if text, _ := g.Add(path).SourceText(); text != "library second;" || !g.Add(missing).Exists {
		t.Fatalf("fresh run did not read the new files: %q", text)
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

func TestConcurrentURIResolutionUsesOneSnapshot(t *testing.T) {
	var g Graph
	var lookups atomic.Int32
	first, duplicate := make(chan struct{}), make(chan struct{})
	release := make(chan struct{})
	resolve := func() resolvedURI {
		switch lookups.Add(1) {
		case 1:
			close(first)
		case 2:
			close(duplicate)
		}
		<-release
		return resolvedURI{path: "b.dart", ok: true}
	}
	var wg sync.WaitGroup
	read := func() {
		defer wg.Done()
		if got := g.resolveURI("package:a/b.dart", resolve); !got.ok || got.path != "b.dart" {
			t.Errorf("resolved %v, want b.dart", got)
		}
	}
	wg.Add(1)
	go read()
	<-first
	for range 12 {
		wg.Add(1)
		go read()
	}
	select {
	case <-duplicate:
	case <-time.After(15 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	if n := lookups.Load(); n != 1 {
		t.Fatalf("resolved the same URI %d times, want once", n)
	}
}

// A nested package with no analysis_options.yaml of its own uses its parent's options,
// through the options map the analyzer's ContextBuilderImpl shares between contexts.
func TestNestedPackageUsesParentOptions(t *testing.T) {
	dir := t.TempDir()
	for name, contents := range map[string]string{
		"analysis_options.yaml":                  "linter:\n  rules:\n    - prefer_single_quotes\n",
		"pubspec.yaml":                           "name: outer\n",
		".dart_tool/package_config.json":         `{"configVersion":2,"packages":[{"name":"outer","rootUri":"../","packageUri":"lib/"}]}`,
		"lib/a.dart":                             "",
		"example/pubspec.yaml":                   "name: example\n",
		"example/.dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"example","rootUri":"../","packageUri":"lib/"}]}`,
		"example/lib/b.dart":                     "",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	roots := project.Locate(dir)
	if len(roots) != 2 {
		t.Fatalf("got %d context roots, want 2", len(roots))
	}
	contexts := NewContexts(roots, "", nil)
	for _, r := range roots {
		for _, path := range r.AnalyzedFiles() {
			if o := contexts[r].OptionsFor(path); len(o.LintRules) != 1 || o.LintRules[0] != "prefer_single_quotes" {
				t.Errorf("%s: lint rules %v", path, o.LintRules)
			}
		}
	}
}
