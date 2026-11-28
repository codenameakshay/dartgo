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
}
