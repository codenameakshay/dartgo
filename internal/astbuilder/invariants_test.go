package astbuilder

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func TestChildEntitiesUseSourceOrder(t *testing.T) {
	r := ParseString([]byte("@a\n/// doc\n@b\nvoid f() {}"))
	if r.Threw || r.Unit == nil || len(r.Diagnostics) != 0 {
		t.Fatalf("failed to parse annotated declaration: %+v", r)
	}
	f := r.Unit.Declarations().First().(*ast.FunctionDeclaration)
	es := f.ChildEntities()
	if len(es) < 3 || es[0].Node != f.Metadata().At(0) ||
		es[1].Node != f.DocumentationComment() || es[2].Node != f.Metadata().At(1) {
		t.Fatalf("want @a, doc comment, @b in source order, got %+v", es)
	}
	body := f.FunctionExpression().Body().(*ast.BlockFunctionBody).Block()
	if f.BeginToken() != f.Metadata().First().AtSign() || f.EndToken() != body.RightBracket() {
		t.Fatal("function boundaries must be the first annotation and body closing token")
	}
}

func TestBuilderReparentsInvocationTarget(t *testing.T) {
	r := ParseString([]byte("var x = (a.b).c();"))
	if err := inspectTree(r); err != nil || len(r.Diagnostics) != 0 {
		t.Fatalf("tree error %v, diagnostics %v", err, r.Diagnostics)
	}
	decl := r.Unit.Declarations().First().(*ast.TopLevelVariableDeclaration)
	call := decl.Variables().Variables().First().Initializer().(*ast.MethodInvocation)
	target := call.Target().(*ast.ParenthesizedExpression)
	selector := target.Expression().(*ast.PrefixedIdentifier)
	if target.Parent() != call || selector.Parent() != target || selector.Identifier().Parent() != selector {
		t.Fatal("the invocation did not adopt its receiver subtree")
	}
	if call.BeginToken() != target.LeftParenthesis() || call.EndToken() != call.ArgumentList().RightParenthesis() ||
		call.EndToken().Next != decl.Semicolon() || decl.Semicolon().Previous != call.EndToken() {
		t.Fatal("invocation boundaries must be its receiver and argument-list closing token")
	}
}

func TestReplaceChildKeepsNewParent(t *testing.T) {
	r := ParseString([]byte("var x = [a, b];"))
	if r.Threw || r.Unit == nil {
		t.Fatal("failed to parse list")
	}
	declaration := r.Unit.Declarations().First().(*ast.TopLevelVariableDeclaration)
	list := declaration.Variables().Variables().First().Initializer().(*ast.ListLiteral)
	old := list.Elements().First().(*ast.SimpleIdentifier)
	// Building the replacement already moves a child out of the old slot.
	replacement := ast.NewParenthesizedExpression(old, list.LeftBracket(), list.RightBracket())
	list.ReplaceChild(old, replacement)
	if list.Elements().First() != replacement || replacement.Parent() != list || old.Parent() != replacement {
		t.Fatal("list replacement did not keep the new parent links")
	}
	next := ast.NewSimpleIdentifier(list.Elements().Last().BeginToken())
	replacement.ReplaceChild(old, next)
	if replacement.Expression() != next || next.Parent() != replacement {
		t.Fatal("single-slot replacement did not set the parent")
	}
}

func TestReplaceChildIdentity(t *testing.T) {
	r := ParseString([]byte("var x = a;"))
	if r.Threw || r.Unit == nil {
		t.Fatal("failed to parse declaration")
	}
	declaration := r.Unit.Declarations().First().(*ast.TopLevelVariableDeclaration)
	leaf := declaration.Variables().Variables().First().Initializer().(*ast.SimpleIdentifier)
	// Dart's AstNodeImpl treats an identity replacement as a no-op, including
	// when the receiver is a leaf.
	leaf.ReplaceChild(leaf, leaf)
	if leaf.Parent() == nil || leaf.Token().Lexeme() != "a" {
		t.Fatal("identity replacement changed the leaf")
	}
}
