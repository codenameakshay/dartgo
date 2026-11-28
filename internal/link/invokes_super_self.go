//go:build wip

package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// invokesSuperSelfSkipped is invokesSuperSelf for a body the link-mode parse
// skipped: it scans the tokens between the braces the empty block kept. ok is
// false when the body was parsed, and the AST visitor applies.
// It matches what _SuperVisitor finds: `super.name` read (not the left side of an
// assignment) or a binary `super <name> ...` for a reading member, and
// `super.name <assignment op>` for a setter.
func invokesSuperSelfSkipped(node *ast.MethodDeclaration) (found, ok bool) {
	body, isBlock := node.Body().(*ast.BlockFunctionBody)
	if !isBlock {
		return false, false
	}
	block := body.Block()
	open, close := block.LeftBracket(), block.RightBracket()
	if block.Statements().Len() > 0 || open == nil || close == nil || open.Next == close {
		return false, false
	}
	name, writing := node.Name().Lexeme(), node.IsSetter()
	for t := open.Next; t != nil && t != close; t = t.Next {
		if t.Keyword() != scanner.KeywordSuper || t.Next == nil {
			continue
		}
		next := t.Next
		if next.Type == scanner.TokenTypePeriod {
			property := next.Next
			if property == nil || property.Lexeme() != name {
				continue
			}
			assigned := property.Next != nil && property.Next.Type.IsAssignmentOperator()
			if assigned == writing {
				return true, true
			}
			continue
		}
		if !writing && next.Type.IsBinaryOperator && next.Lexeme() == name {
			return true, true
		}
	}
	return false, true
}
