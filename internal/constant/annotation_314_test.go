package constant_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/constant"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

func TestAnnotationConstructorArguments314(t *testing.T) {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		t.Skip("DARTGO_SDK is not set")
	}
	for _, test := range []struct {
		source    string
		code      *diagnostic.Code
		highlight string
	}{
		{"class A<T> { const A(); } class B<T> { @A<T>.missing() void f() {} }", diagnostic.ConstWithTypeParameters.DiagnosticCode(), "T"},
		{"class B<T> { @Unknown<T>() void f() {} }", diagnostic.ConstWithTypeParameters.DiagnosticCode(), "T"},
		{"class A<T> { const A(); } class B<T> { @A<T>() void f() {} }", diagnostic.ConstWithTypeParameters.DiagnosticCode(), "T"},
		{"class A<T> { const A.named(); } class B<T> { @A<List<T>>.named() void f() {} }", diagnostic.ConstWithTypeParameters.DiagnosticCode(), "T"},
		{"class A<T> { const A(); } class B<T> { @A<(int, T)>() void f() {} }", diagnostic.ConstWithTypeParameters.DiagnosticCode(), "T"},
		{"class A { const A(int p); } @A('0') void f() {}", diagnostic.ConstConstructorParamTypeMismatch.DiagnosticCode(), "'0'"},
		{"class A<T> { const A.named(T p); } @A<int>.named('0') void f() {}", diagnostic.ConstConstructorParamTypeMismatch.DiagnosticCode(), "'0'"},
		{"extension type const A(int p) {} @A('0') void f() {}", diagnostic.ConstConstructorParamTypeMismatch.DiagnosticCode(), "'0'"},
		{"class A { A.named(); } @A.named() void f() {}", diagnostic.ConstWithNonConst.DiagnosticCode(), "A.named()"},
		{"class Foo { Foo(); } @ Foo() void f() {}", diagnostic.ConstWithNonConst.DiagnosticCode(), "Foo()"},
		{"class Foo { Foo(); } @Foo() void f() {}", diagnostic.ConstWithNonConst.DiagnosticCode(), "Foo()"},
		{"import 'lib1.dart' deferred as a; @a.C() void f() {}", diagnostic.ConstDeferredClass.DiagnosticCode(), "a.C"},
		{"import 'lib1.dart' deferred as a; @a.C.name() void f() {}", diagnostic.ConstDeferredClass.DiagnosticCode(), "a.C.name"},
	} {
		source := test.source
		t.Run(source, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "lib1.dart"), []byte("class C { const C(); const C.name(); }"), 0600); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "test.dart")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
			g.Discover([]string{path})
			file := g.Add(path)
			g.ComputeCycles([]*libgraph.File{file})
			parse := func(f *libgraph.File) *ast.CompilationUnit {
				text, cached := f.SourceText()
				if !cached {
					data, err := os.ReadFile(f.Path)
					if err != nil {
						t.Fatal(err)
					}
					text = astbuilder.Decode(data)
				}
				fs := f.Features
				if fs == nil {
					fs = features.Latest()
				}
				lang := features.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
				return astbuilder.ParseLink(text, fs, fs.RestrictToVersion(lang), lang).Unit
			}
			linked, err := link.LinkProject(g, parse)
			if err != nil {
				t.Fatal(err)
			}
			lib := linked.Libraries[file.URIString()]
			fs := features.Latest()
			unit := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion).Unit
			listener := constant.NewRecordingDiagnosticListener()
			if err := resolve.ResolveLibraryDiagnostics(lib, []*ast.CompilationUnit{unit}, nil, nil, lib.Internal().InheritanceManager(), resolve.NewAnalysisOptions(false, false, false), nil); err != nil {
				t.Fatal(err)
			}
			reporter := constant.NewDiagnosticReporter(listener, lib.FirstFragment().(model.LibraryFragmentImpl).Source())
			unit.Accept(constant.NewConstantVerifier(reporter, lib, lib.DeclaredVariables(), false))
			count := 0
			for _, d := range listener.Diagnostics() {
				if d.Code == test.code {
					count++
					if d.Offset != strings.LastIndex(source, test.highlight) || d.Length != len(test.highlight) {
						t.Errorf("range = %d,%d", d.Offset, d.Length)
					}
				}
			}
			if count != 1 {
				t.Fatalf("constant diagnostics = %d, want 1", count)
			}
		})
	}
}
