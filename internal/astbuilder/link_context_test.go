package astbuilder

import (
	"fmt"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func TestGetterSetterContext(t *testing.T) {
	res := ParseString([]byte(`f() { a[0]; a[1] = 0; a[2] += 0; a[3]++; b; c = 0; d += 0; --e; p.g = 0; p.h; o.i = 0; for (j in k) {} }`))
	var got []string
	ast.Walk(res.Unit, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpression:
			got = append(got, fmt.Sprintf("%s:%v%v", n.Index().BeginToken().Lexeme(), n.InGetterContext(), n.InSetterContext()))
		case *ast.SimpleIdentifier:
			if n.Name() != "f" {
				got = append(got, fmt.Sprintf("%s:%v%v", n.Name(), n.InGetterContext(), n.InSetterContext()))
			}
		}
		return true
	})
	want := "0:truefalse a:truefalse 1:falsetrue a:truefalse 2:truetrue a:truefalse 3:truetrue a:truefalse b:truefalse c:falsetrue d:truetrue e:truetrue p:truefalse g:falsetrue p:truefalse h:truefalse o:truefalse i:falsetrue j:falsetrue k:truefalse"
	if s := strings.Join(got, " "); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}
}
