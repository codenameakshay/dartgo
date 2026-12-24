package lint

import "github.com/codenameakshay/dartgo/internal/ast"

func registerAvoidEmptyElse() {
	define("avoid_empty_else", func(r *registry) {
		on(r, func(c *context, n *ast.IfStatement) {
			if e, ok := n.ElseStatement().(*ast.EmptyStatement); ok && !e.Semicolon().IsSyntheticToken() {
				c.report(codeAvoidEmptyElse, e)
			}
		})
	})
}
