package astbuilder

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func TestOverflowingDoubleLiteral(t *testing.T) {
	res := ParseString([]byte("var n = 1e999;"))
	if res.Threw || res.Unit == nil || len(res.Diagnostics) != 0 {
		t.Fatalf("overflow is a valid double literal: %+v", res)
	}
	decl := res.Unit.Declarations().First().(*ast.TopLevelVariableDeclaration)
	n := decl.Variables().Variables().First().Initializer().(*ast.DoubleLiteral)
	if !math.IsInf(n.Value(), 1) {
		t.Fatalf("got %v, want positive infinity", n.Value())
	}
}

func kinds(res Result) string {
	var b strings.Builder
	ast.Walk(res.Unit, func(n ast.Node) bool {
		fmt.Fprintf(&b, "%v(%d,%d) ", n.NodeKind(), n.Offset(), n.End())
		return true
	})
	return b.String()
}

func TestParseClass(t *testing.T) {
	res := ParseString([]byte("class A { int x = 1; }\n"))
	if res.Threw || len(res.Diagnostics) != 0 {
		t.Fatalf("threw=%v diagnostics=%v", res.Threw, res.Diagnostics)
	}
	want := "CompilationUnit(0,23) ClassDeclaration(0,22) NameWithTypeParameters(6,7) BlockClassBody(8,22) FieldDeclaration(10,20) VariableDeclarationList(10,19) NamedType(10,13) VariableDeclaration(14,19) IntegerLiteral(18,19) "
	if got := kinds(res); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestParseRecovery(t *testing.T) {
	res := ParseString([]byte("var a = 1 +;\n"))
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Code.Name != "missing_identifier" || res.Diagnostics[0].Message != "Expected an identifier." {
		t.Fatalf("diagnostics: %+v", res.Diagnostics)
	}
}

func TestLanguageVersionOverride(t *testing.T) {
	res := ParseString([]byte("// @dart = 2.12\nvar a = 1;\n"))
	if o := res.Version.Override; o == nil || o.Major != 2 || o.Minor != 12 {
		t.Fatalf("override %v", o)
	}
	res = ParseString([]byte("// @dart = 99.1\nvar a = 1;\n"))
	if res.Version.Override != nil || len(res.Diagnostics) != 1 || res.Diagnostics[0].Code.Name != "invalid_language_version_override" {
		t.Fatalf("override %v diagnostics %+v", res.Version.Override, res.Diagnostics)
	}
}

func TestDecode(t *testing.T) {
	if got := Decode([]byte("\xef\xbb\xbfa\xe2\x82b\xff")); got != "a�b�" {
		t.Fatalf("got %q", got)
	}
}

func TestParseInParallel(t *testing.T) {
	sources := [][]byte{
		[]byte("class A<T> extends B with C { A(this.x); final x; void f(int a, {b}) async { await g(a); } }\nvar s = 'a${1 + 2}b';\n"),
		[]byte("// @dart = 2.12\nvar x = 1;"),
		[]byte("/// 😀 [name]\n/// {@template name}\n/// {@endtemplate}\nvar x = a?..b();"),
		[]byte("class C() { this {} }\nvar x = switch (1) { 1 => (a: 2,), _ => null };"),
	}
	want := make([]string, len(sources))
	for i, src := range sources {
		res := ParseString(src)
		if err := inspectTree(res); err != nil || len(res.Diagnostics) != 0 {
			t.Fatalf("seed %d: tree error %v, diagnostics %v", i, err, res.Diagnostics)
		}
		want[i] = kinds(res)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 16 {
				for j, src := range sources {
					res := ParseString(src)
					if err := inspectTree(res); err != nil || len(res.Diagnostics) != 0 {
						t.Errorf("parallel seed %d: tree error %v, diagnostics %v", j, err, res.Diagnostics)
						return
					}
					if got := kinds(res); got != want[j] {
						t.Errorf("parallel seed %d differs", j)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
}

func TestProps(t *testing.T) {
	res := ParseString([]byte("class A { static const x = 1; late final y = 'a'; get g => a?..b; }\nvoid f({required int p}) {}\n"))
	if res.Threw || len(res.Diagnostics) != 0 {
		t.Fatalf("threw=%v diagnostics=%v", res.Threw, res.Diagnostics)
	}
	got := map[string]bool{}
	ast.Walk(res.Unit, func(n ast.Node) bool {
		for _, p := range ast.Props(n) {
			if p.Kind == ast.PropBool && p.Bool {
				got[n.NodeKind().String()+"."+p.Name] = true
			}
			if p.Kind == ast.PropEnum {
				got[n.NodeKind().String()+"."+p.Name+"="+p.Text] = true
			}
		}
		return true
	})
	for _, want := range []string{
		"VariableDeclarationList.isConst", "VariableDeclaration.isConst", "VariableDeclarationList.isLate",
		"VariableDeclaration.isFinal", "FieldDeclaration.isStatic", "MethodDeclaration.isGetter",
		"RegularFormalParameter.isRequired", "RegularFormalParameter.kind=NAMED_REQUIRED",
		"CascadeExpression.isNullAware", "IntegerLiteral.inConstantContext",
	} {
		if !got[want] {
			t.Errorf("missing %s", want)
		}
	}
}

func TestPrimaryConstructorTriviality(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   bool
	}{
		{"class A() {}", true},
		{"class A() { this {} }", false},
		{"class A(int x) {}", false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			r := ParseString([]byte(tc.source))
			if r.Threw || r.Unit == nil || len(r.Diagnostics) != 0 {
				t.Fatalf("failed to parse primary constructor: %+v", r)
			}
			class := r.Unit.Declarations().First().(*ast.ClassDeclaration)
			constructor := class.NamePart().(*ast.PrimaryConstructorDeclaration)
			for _, p := range ast.Props(constructor) {
				if p.Name == "isTrivial" {
					if p.Kind != ast.PropBool || p.Bool != tc.want {
						t.Fatalf("got %+v, want isTrivial=%v", p, tc.want)
					}
					return
				}
			}
			t.Fatal("isTrivial is absent from the checked properties")
		})
	}
}
