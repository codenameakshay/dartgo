package link

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
)

func TestVariableDocCommentComesFromDeclaration(t *testing.T) {
	fs := features.Latest()
	unit := astbuilder.ParseFile("/// top\nvar a = 0, b = 1;\nclass C {\n  /// field\n  int x = 0;\n}\n", fs, fs, features.CurrentVersion).Unit
	var variables []*ast.VariableDeclaration
	for _, d := range unit.Declarations().Slice() {
		switch d := d.(type) {
		case *ast.TopLevelVariableDeclaration:
			variables = append(variables, d.Variables().Variables().Slice()...)
		case *ast.ClassDeclaration:
			for _, m := range d.Body().Members().Slice() {
				variables = append(variables, m.(*ast.FieldDeclaration).Fields().Variables().Slice()...)
			}
		}
	}
	want := []string{"/// top", "/// top", "/// field"}
	for i, v := range variables {
		if got := docOf(v); got == nil || *got != want[i] {
			t.Errorf("variable %d: doc %v, want %q", i, got, want[i])
		}
	}
}
