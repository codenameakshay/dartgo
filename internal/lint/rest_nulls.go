package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerRestNulls() {
	defineNode(codeAvoidNullChecksInEqualityOperators, func(c *context, n *ast.MethodDeclaration) {
		p := n.Parameters()
		if n.Name().Type != scanner.TokenTypeEqEq || p == nil || p.Parameters().Len() != 1 {
			return
		}
		var param model.Element
		if f := p.Parameters().First().DeclaredFragment(); f != nil {
			param = f.Element()
			if e, ok := param.(model.FormalParameterElement); ok && e.Type().NullabilitySuffix() != model.NullabilitySuffix_question {
				return
			}
		}
		isParam := func(e ast.Expression) bool { return equalityOperandElement(e) == param }
		n.Body().Accept(lintWalk(func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpression:
				a, b := n.LeftOperand(), n.RightOperand()
				switch n.Operator().Type {
				case scanner.TokenTypeQuestionQuestion:
					if isParam(a) {
						c.report(codeAvoidNullChecksInEqualityOperators, n)
					}
				case scanner.TokenTypeEqEq, scanner.TokenTypeBangEq:
					if nullLiteral(a) && isParam(b) || nullLiteral(b) && isParam(a) {
						c.report(codeAvoidNullChecksInEqualityOperators, n)
					}
				}
			case *ast.MethodInvocation:
				if op := n.Operator(); op != nil && op.Type == scanner.TokenTypeQuestionPeriod && isParam(n.Target()) {
					c.report(codeAvoidNullChecksInEqualityOperators, n)
				}
			case *ast.PropertyAccess:
				if n.Operator().Type == scanner.TokenTypeQuestionPeriod && isParam(n.Target()) {
					c.report(codeAvoidNullChecksInEqualityOperators, n)
				}
			}
			return true
		}))
	})
	defineNode(codeUseIfNullToConvertNullsToBools, func(c *context, n *ast.BinaryExpression) {
		b, ok := n.RightOperand().(*ast.BooleanLiteral)
		if !ok || c.library.Element == nil {
			return
		}
		op := n.Operator().Type
		if op == scanner.TokenTypeEqEq && b.Value() || op == scanner.TokenTypeBangEq && !b.Value() {
			t := n.LeftOperand().StaticType()
			if t != nil && t.IsDartCoreBool() && c.library.Element.TypeSystem().IsNullable(t) {
				c.report(codeUseIfNullToConvertNullsToBools, n)
			}
		}
	})
}

func equalityOperandElement(e ast.Expression) model.Element {
	if e != nil {
		switch n := e.UnParenthesized().(type) {
		case ast.Identifier:
			return elementOf(n)
		case *ast.PropertyAccess:
			return n.PropertyName().Element()
		}
	}
	return nil
}
