package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"weak"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

func writeResolvedSource(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolvedParallelProjects(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, name := range []string{
		"assignment__test_compound_plus_int_context_int",
		"record_literal__test_hasContext_named_extraInContext",
		"field_promotion__test_super_get_inGenericClass",
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("../../testdata/fixtures/resolution", name)
			var want bytes.Buffer
			if err := runResolved(&want, "hash", dir, sdk, nil); err != nil {
				t.Fatal(err)
			}
			t.Parallel()
			var got bytes.Buffer
			if err := runResolved(&got, "hash", dir, sdk, nil); err != nil {
				t.Fatal(err)
			}
			if got.Len() == 0 || !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatalf("parallel resolution differs from sequential: got %q, want %q", &got, &want)
			}
		})
	}
}

func TestResolvedParallelLibrariesShareInheritedMembers(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := t.TempDir()
	shared := writeResolvedSource(t, dir, "shared.dart", `
class Parent { int get value => 1; }
class Shared extends Parent {}
class Generic<T> {}
extension Display on Shared {}
T pick<T extends num>(T value) => value;
`)
	const consumer = "import 'shared.dart'; int read(Shared s) { final other = s as Shared?; return other?.value ?? pick(0); }"
	a := writeResolvedSource(t, dir, "a.dart", consumer)
	b := writeResolvedSource(t, dir, "b.dart", consumer)
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover([]string{a, b})
	libraries := []*libgraph.File{g.Add(a), g.Add(b)}
	g.ComputeCycles(libraries)
	res, err := link.LinkProject(g, elementsParse(true))
	if err != nil {
		t.Fatal(err)
	}
	sharedLib := res.Libraries[g.Add(shared).URIString()]
	classes := sharedLib.Classes()
	scope := sharedLib.FirstFragment().(model.LibraryFragmentImpl).Scope().(model.LibraryFragmentScope)
	parent, generic := classes[1], classes[2]
	manager := res.Factory.AnalysisSession().InheritanceManager()
	name := model.NewName(nil, "value")
	pick := sharedLib.TopLevelFunctions()[0]
	for _, lib := range append(libraries, g.Add(shared)) {
		t.Run(filepath.Base(lib.Path), func(t *testing.T) {
			unit := elementsParse(false)(lib)
			t.Parallel()
			if err := resolveLibrary(res, []*libgraph.File{lib}, []*ast.CompilationUnit{unit}); err != nil {
				t.Fatal(err)
			}
			// Consumers of the resolved model can query the same cold shared cache.
			member := manager.GetInherited(parent, name)
			if member == nil || !strings.HasPrefix(member.Type().GetDisplayString(false, false, false), "int Function") {
				t.Fatalf("wrong inherited getter: %v", member)
			}
			if got := generic.ThisType().GetDisplayString(false, false, false); got != "Generic<T>" {
				t.Fatalf("wrong generic this type: %s", got)
			}
			extensions := scope.AccessibleExtensions()
			if len(extensions) == 0 || extensions[0].Name() == nil || *extensions[0].Name() != "Display" {
				t.Fatalf("shared scope did not expose its local extension first: %v", extensions)
			}
			if got := pick.TypeParameters()[0].Bound().GetDisplayString(false, false, false); got != "num" {
				t.Fatalf("wrong imported type parameter bound: %s", got)
			}
			if got := pick.FormalParameters()[0].Type().GetDisplayString(false, false, false); got != "T" {
				t.Fatalf("wrong imported parameter type: %s", got)
			}
		})
	}
}

func TestResolvedProjectCanBeCollected(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	released := func() weak.Pointer[link.Factory] {
		dir := t.TempDir()
		path := writeResolvedSource(t, dir, "main.dart", `
class Parent { int method() => 1; }
class Child extends Parent {}
int read(Child child) => child.method();
`)
		g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
		g.Discover([]string{path})
		lib := g.Add(path)
		g.ComputeCycles([]*libgraph.File{lib})
		res, err := link.LinkProject(g, elementsParse(true))
		if err != nil {
			t.Fatal(err)
		}
		if err := resolveLibrary(res, []*libgraph.File{lib}, []*ast.CompilationUnit{elementsParse(false)(lib)}); err != nil {
			t.Fatal(err)
		}
		return weak.Make(res.Factory.(*link.Factory))
	}()
	runtime.GC()
	if released.Value() != nil {
		t.Fatal("resolver retained the linked project after the request completed")
	}
}
