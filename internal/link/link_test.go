package link

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"weak"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

func testSDK(t *testing.T) string {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		home, _ := os.UserHomeDir()
		sdk = filepath.Join(home, "fvm", "versions", "stable", "bin", "cache", "dart-sdk")
	}
	if _, err := os.Stat(filepath.Join(sdk, "lib", "core", "core.dart")); err != nil {
		t.Skip("no Dart SDK at " + sdk)
	}
	return sdk
}

func parseLink(f *libgraph.File) *ast.CompilationUnit {
	var source string
	if f.Exists {
		if data, err := os.ReadFile(f.Path); err == nil {
			source = astbuilder.Decode(data)
		}
	}
	fs := f.Features
	if fs == nil {
		fs = features.Latest()
	}
	lang := features.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
	return astbuilder.ParseLink(source, fs, fs.RestrictToVersion(lang), lang).Unit
}

func TestLinkProjectOneClass(t *testing.T) {
	sdk := testSDK(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(path, []byte("class A {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover([]string{path})
	lib := g.Add(path)
	g.ComputeCycles([]*libgraph.File{lib})
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	a := res.Libraries[lib.URIString()]
	if a == nil {
		t.Fatalf("no element for %s", lib.URIString())
	}
	if classes := a.Classes(); len(classes) != 1 || *classes[0].Name() != "A" {
		t.Fatalf("classes = %v", classes)
	}
	if res.Libraries["dart:core"] == nil || res.Libraries["dart:async"] == nil {
		t.Fatal("dart:core and dart:async not linked")
	}
}

func projectFromSources(t *testing.T, sources map[string]string, roots ...string) *libgraph.Graph {
	t.Helper()
	sdk := testSDK(t)
	dir := t.TempDir()
	for name, source := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for i, root := range roots {
		roots[i] = filepath.Join(dir, root)
	}
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover(roots)
	var libs []*libgraph.File
	for _, root := range roots {
		libs = append(libs, g.Add(root))
	}
	g.ComputeCycles(libs)
	return g
}

func TestLinkProjectParallelImportedTypes(t *testing.T) {
	previous := runtime.GOMAXPROCS(4)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	g := projectFromSources(t, map[string]string{
		"shared.dart": "class Base<T> {} typedef Alias = int; mixin M<T> on Base<T> {}",
		"export.dart": "export 'shared.dart';",
		"a.dart":      "import 'export.dart' as p; class A extends p.Base<int> with p.M { p.Alias get item => 1; }",
		"b.dart":      "import 'export.dart' as p; class B extends p.Base<String> with p.M { p.Alias get item => 1; }",
	}, "a.dart", "b.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		var want string
		switch {
		case strings.HasSuffix(uri, "/a.dart"):
			want = "M<int>"
		case strings.HasSuffix(uri, "/b.dart"):
			want = "M<String>"
		default:
			continue
		}
		c := lib.Classes()[0]
		if ms := c.Mixins(); len(ms) != 1 || ms[0].GetDisplayString(false, false, false) != want {
			t.Fatalf("%s: mixins = %v, want %s", uri, ms, want)
		}
		if got := c.Getters()[0].ReturnType().GetDisplayString(false, false, false); got != "int" {
			t.Fatalf("%s: getter type = %s, want int", uri, got)
		}
	}
}

func TestLinkProjectParallelMultiLibraryCycle(t *testing.T) {
	previous := runtime.GOMAXPROCS(4)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	makeLib := func(name, next string) string {
		var b strings.Builder
		b.WriteString("import '" + next + "';\n")
		b.WriteString("class Tag { const Tag(this.v); final int v; }\n")
		b.WriteString("class Base" + name + " { const Base" + name + "({this.x = 1}); final int x; int m() => x; }\n")
		b.WriteString("mixin Mix" + name + " on Base" + name + " { int callSuper() => super.m(); }\n")
		b.WriteString("@Tag(1)\nclass C" + name + " extends Base" + name + " with Mix" + name + " {\n")
		b.WriteString("  const C" + name + "({super.x = 2});\n")
		for i := 0; i < 32; i++ {
			b.WriteString("  static const int k" + strings.Repeat("a", i%5+1) + string(rune('0'+i%10)) + string(rune('a'+i/10)) + " = 1 + 2;\n")
		}
		b.WriteString("  void f([int p = 3, String q = 'ok']) {}\n")
		b.WriteString("}\n")
		return b.String()
	}
	g := projectFromSources(t, map[string]string{
		"a.dart": makeLib("A", "b.dart"),
		"b.dart": makeLib("B", "c.dart"),
		"c.dart": makeLib("C", "d.dart"),
		"d.dart": makeLib("D", "a.dart"),
	}, "a.dart", "b.dart", "c.dart", "d.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Libraries) < 4 {
		t.Fatalf("linked %d libraries, want >= 4", len(res.Libraries))
	}
}

func TestLinkProjectPanicDoesNotPublishCycle(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"a.dart":          "import 'b.dart'; part 'part.dart'; class A {}",
		"b.dart":          "import 'a.dart'; class B {}",
		"part.dart":       "part of 'a.dart';",
		"dependent.dart":  "import 'b.dart'; class C {}",
		"transitive.dart": "import 'dependent.dart'; class D {}",
		"other.dart":      "class E {}",
	}, "transitive.dart", "other.dart")
	res, err := LinkProject(g, func(f *libgraph.File) *ast.CompilationUnit {
		if filepath.Base(f.Path) == "part.dart" {
			panic("part parse failure")
		}
		return parseLink(f)
	})
	if err == nil {
		t.Fatal("expected a link error")
	}
	for _, want := range []string{"a.dart: part parse failure", "dependent.dart not linked", "transitive.dart not linked"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
	for _, cycle := range g.Cycles {
		for _, file := range cycle.Libraries {
			uri := file.URIString()
			switch filepath.Base(file.Path) {
			case "a.dart", "b.dart", "dependent.dart", "transitive.dart":
				if res.Libraries[uri] != nil || res.Factory.RootReference().LibraryIfExists(uri) != nil {
					t.Errorf("failed cycle published %s", uri)
				}
			case "other.dart":
				if lib := res.Libraries[uri]; lib == nil || res.Factory.LibraryOfUri2(uri) != lib || *lib.Classes()[0].Name() != "E" {
					t.Errorf("independent library did not link: %s", uri)
				}
			}
		}
	}
}

func TestLinkProjectRetainsConstantSyntaxWithoutUnit(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"constants.dart": `
const before = 0;
@deprecated
class C {
  final int value;
  const C([int n = 3]) : value = n + 1;
}
const answer = 6 * 7;
int after() => 0;
`,
	}, "constants.dart")
	var unit weak.Pointer[ast.CompilationUnit]
	var uri string
	res, err := LinkProject(g, func(f *libgraph.File) *ast.CompilationUnit {
		u := parseLink(f)
		if filepath.Base(f.Path) == "constants.dart" {
			unit, uri = weak.Make(u), f.URIString()
		}
		return u
	})
	if err != nil {
		t.Fatal(err)
	}
	lib := res.Libraries[uri]
	if got := lib.TopLevelVariables()[1].Type().GetDisplayString(false, false, false); got != "int" {
		t.Errorf("inferred type = %s, want int", got)
	}
	class := lib.Classes()[0]
	constructor := class.Constructors()[0].(model.ConstructorElementImpl)
	nodes := []struct {
		node ast.Node
		want string
	}{
		{lib.TopLevelVariables()[1].(model.VariableElementImpl).ConstantInitializer().(ast.Node), "6 * 7"},
		{constructor.FormalParameters()[0].(model.VariableElementImpl).ConstantInitializer().(ast.Node), "3"},
		{constructor.ConstantInitializers()[0].(ast.Node), "value = n + 1"},
		{class.Metadata().Annotations()[0].(model.ElementAnnotationImpl).AnnotationAst().(ast.Node), "@ deprecated"},
	}
	for _, n := range nodes {
		if got := ToSource(n.node); got != n.want {
			t.Errorf("retained syntax = %q, want %q", got, n.want)
		}
		if n.node.Parent() != nil || n.node.BeginToken().Previous != nil || n.node.EndToken().Next != nil {
			t.Errorf("%q still points into the surrounding file", n.want)
		}
	}
	runtime.GC()
	if unit.Value() != nil {
		t.Error("the linked library still retains its compilation unit")
	}
	runtime.KeepAlive(res)
}

func TestLinkProjectRedirectThroughRawGenericAlias(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"redirect.dart": `
abstract class A { factory A() = Alias.named; }
class B<T> implements A { B.named(); }
typedef Alias<T extends num> = B<T>;
`,
	}, "redirect.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if strings.HasSuffix(uri, "/redirect.dart") {
			constructor := lib.Classes()[0].Constructors()[0].(model.ConstructorElementImpl)
			target, ok := constructor.RedirectedConstructor().(model.SubstitutedConstructorElementImpl)
			if !ok || *target.Name() != "named" || *target.EnclosingElement().Name() != "B" {
				t.Fatalf("expected redirect to B<num>.named, got %v", constructor.RedirectedConstructor())
			}
			parameter := lib.Classes()[1].TypeParameters()[0]
			if got := target.Substitution().Map().Get(parameter); got == nil || !got.IsDartCoreNum() {
				t.Errorf("substitution for %s = %v, want num", *parameter.Name(), got)
			}
			return
		}
	}
	t.Fatal("redirect.dart did not link")
}

// An import scope made while the imported library's cycle still links keeps the
// deprecated-export bits of that moment, before the export's metadata is resolved.
func TestLinkProjectImportScopeKeepsDeprecatedExportBitsOfItsCycle(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"a.dart": "import 'b.dart'; void f() { foo(); }",
		"b.dart": "import 'a.dart'; @deprecated export 'c.dart'; void g() { f(); }",
		"c.dart": "void foo() {}",
	}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		r, ok := lib.FirstFragment().(model.LibraryFragmentImpl).Scope().Lookup("foo").(model.PrefixScopeLookupResult)
		if !ok || r.Getter() == nil {
			t.Fatalf("foo not found through the import of b.dart: %v", r)
		}
		if r.GetterIsFromDeprecatedExport() {
			t.Error("foo is from a deprecated export, want the bit read while the cycle linked: false")
		}
		return
	}
	t.Fatal("a.dart not linked")
}

// The analyzer keys imported names by display name, which drops a setter's "=", so
// looking up "x=" finds nothing; "x" finds the setter.
func TestLinkProjectImportScopeLooksUpSettersByDisplayName(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"a.dart": "import 'c.dart';",
		"c.dart": "set x(int v) {}",
	}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		scope := lib.FirstFragment().(model.LibraryFragmentImpl).Scope()
		if r := scope.Lookup("x"); r.Setter() == nil {
			t.Error(`"x" did not find the imported setter`)
		}
		if r := scope.Lookup("x="); r.Getter() != nil || r.Setter() != nil {
			t.Errorf(`"x=" found %v / %v, want nothing`, r.Getter(), r.Setter())
		}
		return
	}
	t.Fatal("a.dart not linked")
}
