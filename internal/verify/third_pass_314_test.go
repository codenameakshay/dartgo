package verify

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
)

func TestThisDiagnosticOwnedByResolver(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("var value = this;", fs, fs, features.CurrentVersion)
	node := parsed.Unit.Declarations().Slice()[0].(*ast.TopLevelVariableDeclaration).Variables().Variables().Slice()[0].Initializer().(*ast.ThisExpression)
	r := diagnostic.NewReporter()
	v := &errorVerifierObj{f_diagnosticReporter: r, f__thisContextStack: []ThisContext{ThisContext_topLevel}}
	v.self = v
	node.Accept(v)
	if len(r.Diagnostics) != 0 {
		t.Fatalf("verifier must leave invalid-this reporting to resolver: got %d diagnostics", len(r.Diagnostics))
	}
}

func TestCallablePropertyUseResultRange(t *testing.T) {
	const source = "var value = a.b;"
	fs := features.Latest()
	parsed := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion)
	receiver := parsed.Unit.Declarations().Slice()[0].(*ast.TopLevelVariableDeclaration).Variables().Variables().Slice()[0].Initializer()
	invocation := ast.NewFunctionExpressionInvocation(nil, receiver, nil)
	at := ext8_nodeToAnnotate(invocation)
	if got := source[at.Offset():at.End()]; got != "b" {
		t.Fatalf("callable property diagnostic covers %q, want b", got)
	}
}
