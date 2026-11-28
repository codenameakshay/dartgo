//go:build wip

package link

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
)

func methods(t *testing.T, source string, link bool) []*ast.MethodDeclaration {
	fs := features.Latest()
	parse := astbuilder.ParseFile
	if link {
		parse = astbuilder.ParseLink
	}
	unit := parse(source, fs, fs, features.CurrentVersion).Unit
	var out []*ast.MethodDeclaration
	for _, d := range unit.Declarations().Slice() {
		for _, m := range d.(*ast.ClassDeclaration).Body().Members().Slice() {
			out = append(out, m.(*ast.MethodDeclaration))
		}
	}
	return out
}

func TestInvokesSuperSelfSkippedMatchesVisitor(t *testing.T) {
	trues := 0
	for _, source := range []string{
		"class A { int get foo { super.foo; } }",
		"class A { int get foo { (super.foo).foo = 0; } }",
		"class A { void foo() { super.foo(); } }",
		"class A { void foo() { super.bar(); } }",
		"class A { int get foo { super.foo = 0; } }",
		"class A { set foo(int v) { super.foo = v; } }",
		"class A { set foo(int v) { super.foo += v; } }",
		"class A { set foo(int v) { print(super.foo); } }",
		"class A { int operator +(int o) { return super + o; } }",
		"class A { int operator -(int o) { return super + o; } }",
		"class A { bool operator ==(Object o) { return super == o; } }",
	} {
		full := methods(t, source, false)
		skipped := methods(t, source, true)
		for i, m := range skipped {
			got, ok := invokesSuperSelfSkipped(m)
			if !ok {
				t.Fatalf("%s: body not skipped", source)
			}
			if got {
				trues++
			}
			if want := MethodDeclarationExtension_invokesSuperSelf(full[i]); got != want {
				t.Errorf("%s: token scan %v, visitor %v", source, got, want)
			}
		}
	}
	if trues < 5 {
		t.Fatalf("only %d sources invoke super self", trues)
	}
}
