package link

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

func TestSharedRespectsDirectiveTargetsOutsideCycles(t *testing.T) {
	sdk := testSDK(t)
	dir := t.TempDir()
	write := func(name, source string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("pubspec.yaml", "name: app\n")
	path := write("lib/app.dart", "import 'package:dep/part.dart';\nexport 'package:dep/part.dart';\npart 'package:dep/not_part.dart';\n")
	for _, vendor := range []string{"first", "second"} {
		write(vendor+"/lib/part.dart", "part of 'owner.dart';\n")
		write(vendor+"/lib/not_part.dart", "class NotPart {}\n")
	}
	shared := NewShared()
	for _, vendor := range []string{"first", "second"} {
		write(".dart_tool/package_config.json", fmt.Sprintf(`{"configVersion":2,"packages":[{"name":"app","rootUri":"..","packageUri":"lib/"},{"name":"dep","rootUri":"../%s","packageUri":"lib/"}]}`, vendor))
		g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
		g.Discover([]string{path})
		file := g.Add(path)
		g.ComputeCycles([]*libgraph.File{file})
		res, err := shared.Link(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		fragment := res.Libraries[file.URIString()].FirstFragment().(model.LibraryFragmentImpl)
		directives := []struct {
			name string
			uri  model.DirectiveUri
			file string
		}{
			{"import", fragment.LibraryImports()[0].Uri(), "part.dart"},
			{"export", fragment.LibraryExports()[0].Uri(), "part.dart"},
			{"part", fragment.Parts()[0].Uri(), "not_part.dart"},
		}
		for _, d := range directives {
			source := d.uri.(model.DirectiveUriWithSource).Source()
			if want := filepath.Join(dir, vendor, "lib", d.file); source.FullName() != want {
				t.Errorf("%s source = %q, want %q", d.name, source.FullName(), want)
			}
		}
	}
	// The second context relinks only the library whose dependency moved; it keeps the SDK.
	if shared.Reused() == 0 {
		t.Error("the second context reused no cycle")
	}
}

func TestSharedIsolatesResolvedDeclarations(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"read.dart": "import 'api.dart'; import 'dep.dart'; final callback = accept;",
		"api.dart":  "void accept(int Function(int) f) {}",
		"dep.dart":  "class Dependency {}",
	}, "read.dart")
	files := map[string]*libgraph.File{}
	for _, c := range g.Cycles {
		for _, f := range c.Libraries {
			files[filepath.Base(f.Path)] = f
		}
	}
	api, dep, reader := files["api.dart"], files["dep.dart"], files["read.dart"]
	shared := NewShared()
	before, err := shared.Link(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	parameter := before.Libraries[api.URIString()].TopLevelFunctions()[0].FormalParameters()[0]
	linkedType := parameter.Type()
	after, err := shared.LinkForResolution(g, parseLink, []*libgraph.File{api})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(api.Path)
	if err != nil {
		t.Fatal(err)
	}
	version := features.Version{Major: api.Lang.Major, Minor: api.Lang.Minor}
	unit := astbuilder.ParseFile(string(b), api.Features, api.Features.RestrictToVersion(version), version).Unit
	lib := after.Libraries[api.URIString()]
	err = resolve.ResolveLibrary(lib, []*ast.CompilationUnit{unit}, nil, nil, lib.Internal().InheritanceManager(), resolve.NewAnalysisOptions(false, false, false))
	if err != nil {
		t.Fatal(err)
	}
	if parameter.Type() != linkedType {
		t.Error("body resolution changed the previously linked signature")
	}
	imported := after.Libraries[reader.URIString()].FirstFragment().(model.LibraryFragmentImpl).LibraryImports()
	if imported[0].ImportedLibrary() != lib || imported[0].ImportedLibrary() == before.Libraries[api.URIString()] {
		t.Error("the dependent library does not point to the context's private declaration")
	}
	if imported[1].ImportedLibrary() != before.Libraries[dep.URIString()] {
		t.Error("the independent dependency was not reused")
	}
}

func TestSharedRetainsDeclaredVariablesForMatchingContexts(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": "class A {}"}, "a.dart")
	var uri string
	for _, c := range g.Cycles {
		for _, f := range c.Libraries {
			if filepath.Base(f.Path) == "a.dart" {
				uri = f.URIString()
			}
		}
	}
	shared := NewShared()
	first := map[string]string{"flag": "on"}
	g.Ctx.Declared = first
	if _, err := shared.Link(g, parseLink); err != nil {
		t.Fatal(err)
	}
	first["flag"] = "off"
	for _, want := range []string{"off", "on"} {
		g.Ctx.Declared = map[string]string{"flag": want}
		res, err := shared.Link(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.Libraries[uri].DeclaredVariables().(map[string]string)["flag"]; got != want {
			t.Errorf("library declared flag = %q, want %q", got, want)
		}
	}
}
