package astbuilder

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Before Dart 3.13, parseString reported scanner errors before parser errors.
func TestParseStringErrorOrder(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	for v, first := range map[string]string{"3.12.2": "expected_token", "3.13.0": "missing_identifier"} {
		sdkver.Set(v)
		got := ParseString([]byte("void main( {\n")).Diagnostics
		if len(got) != 4 || got[0].Code.Name != first {
			t.Errorf("%s: %d errors, first %q, want 4, first %q", v, len(got), got[0].Code.Name, first)
		}
	}
}

// Before Dart 3.12, a comment in front of a parameter's modifier did not belong to the parameter.
func TestParameterCommentBeforeModifier(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	for v, want := range map[string]bool{"3.11.5": false, "3.12.0": true} {
		sdkver.Set(v)
		unit := ParseString([]byte("void f({\n/// doc\nrequired int a}) {}\n")).Unit
		got := false
		ast.Walk(unit, func(n ast.Node) bool {
			_, comment := n.(*ast.Comment)
			got = got || comment
			return true
		})
		if got != want {
			t.Errorf("%s: comment attached: %t, want %t", v, got, want)
		}
	}
}
