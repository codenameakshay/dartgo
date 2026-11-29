package tosource

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
)

func TestAnnotationToSource(t *testing.T) {
	src := "@Deprecated(\n  'a '\n  'b',\n)\n@A<int>.named(1,2, x: [1, ...?y], m: {1: 2})\n@p.C(-1 + 2 * (3 - 4), const <String>{})\nvoid f() {}\n"
	unit := astbuilder.ParseString([]byte(src)).Unit
	var got []string
	ast.Walk(unit, func(n ast.Node) bool {
		if a, ok := n.(*ast.Annotation); ok {
			got = append(got, ToSource(a))
		}
		return true
	})
	want := []string{"@Deprecated('a ' 'b')", "@A<int>.named(1, 2, x: [1, ...?y], m: {1 : 2})", "@p.C(-1 + 2 * (3 - 4), const <String>{})"}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %q, want %q", got[i], want[i])
		}
	}
}
