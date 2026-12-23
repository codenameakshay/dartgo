package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerStrings() {
	defineNode(codeUnnecessaryBraceInStringInterps, func(c *context, n *ast.InterpolationExpression) {
		bracket := n.RightBracket()
		if bracket == nil || tokenStartsIdentifier(bracket.Next) {
			return
		}
		switch e := n.Expression().(type) {
		case *ast.SimpleIdentifier:
			if strings.Contains(e.Name(), "$") {
				return
			}
		case *ast.ThisExpression:
		case *ast.TypeLiteral:
			t := e.Type()
			if t.TypeArguments() != nil || t.ImportPrefix() != nil || t.Question() != nil || strings.Contains(t.Name().Lexeme(), "$") {
				return
			}
		default:
			return
		}
		c.report(codeUnnecessaryBraceInStringInterps, n)
	})
	defineNode(codePreferInterpolationToComposeStrings, func(c *context, n *ast.BinaryExpression) {
		if n.Operator().Type != scanner.TokenTypePlus {
			return
		}
		operands := chainedAdditions(n)
		for i := 0; i+1 < len(operands); i++ {
			a, b := operands[i], operands[i+1]
			_, leftString := a.(ast.StringLiteral)
			_, rightString := b.(ast.StringLiteral)
			if leftString == rightString || rawString(a) || rawString(b) || toStringWithArgs(a) || toStringWithArgs(b) {
				continue
			}
			if t := a.StaticType(); t != nil && t.IsDartCoreString() {
				c.reportSpan(codePreferInterpolationToComposeStrings, a.Offset(), b.End())
				i++
			}
		}
	})
}

func tokenStartsIdentifier(token *scanner.Token) bool {
	if token == nil || !token.IsStringToken() || token.Lexeme() == "" {
		return false
	}
	c := token.Lexeme()[0]
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func rawString(e ast.Expression) bool {
	s, ok := e.(*ast.SimpleStringLiteral)
	return ok && s.IsRaw()
}

func toStringWithArgs(e ast.Expression) bool {
	n, ok := e.(*ast.MethodInvocation)
	return ok && n.MethodName().Name() == "toString" && !n.ArgumentList().Arguments().IsEmpty()
}

func chainedAdditions(e ast.Expression) []ast.Expression {
	if n, ok := e.(*ast.BinaryExpression); ok {
		if n.Operator().Type == scanner.TokenTypePlus {
			return append(chainedAdditions(n.LeftOperand()), n.RightOperand())
		}
		return nil
	}
	return []ast.Expression{e}
}
