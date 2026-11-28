package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	shared := writeResolvedSource(t, dir, "shared.dart", "class Parent { int get value => 1; } class Shared extends Parent {}")
	a := writeResolvedSource(t, dir, "a.dart", "import 'shared.dart'; int read(Shared s) => s.value;")
	b := writeResolvedSource(t, dir, "b.dart", "import 'shared.dart'; int read(Shared s) => s.value;")
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover([]string{a, b})
	libraries := []*libgraph.File{g.Add(a), g.Add(b)}
	g.ComputeCycles(libraries)
	res, err := link.LinkProject(g, elementsParse(true))
	if err != nil {
		t.Fatal(err)
	}
	parent := res.Libraries[g.Add(shared).URIString()].Classes()[1]
	manager := res.Factory.AnalysisSession().InheritanceManager()
	name := model.NewName(nil, "value")
	for _, lib := range libraries {
		t.Run(filepath.Base(lib.Path), func(t *testing.T) {
			unit := elementsParse(false)(lib)
			t.Parallel()
			if err := resolveLibrary(res, []*libgraph.File{lib}, []*ast.CompilationUnit{unit}); err != nil {
				t.Fatal(err)
			}
			// Consumers of the resolved model can query the same cold shared cache.
			member := manager.GetInherited(parent, name)
			if member == nil || !strings.HasPrefix(member.Type().GetDisplayString(false, false), "int Function") {
				t.Fatalf("wrong inherited getter: %v", member)
			}
		})
	}
}
