package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerU9bMiscStatements() {
	defineNode(codeUseTestThrowsMatchers, func(c *context, n *ast.TryStatement) {
		if n.CatchClauses().Len() != 1 || n.FinallyBlock() != nil || n.Body().Statements().IsEmpty() {
			return
		}
		if s, ok := n.Body().Statements().Last().(*ast.ExpressionStatement); ok {
			if call, ok := s.Expression().(*ast.MethodInvocation); ok {
				if e, ok := call.MethodName().Element().(model.TopLevelFunctionElement); ok &&
					elementIs(e, "fail", "package:test_api/src/frontend/expect.dart") {
					c.report(codeUseTestThrowsMatchers, s)
				}
			}
		}
	})
	defineNode(codePreferForeach, func(c *context, n *ast.ForStatement) {
		p, ok := n.ForLoopParts().(*ast.ForEachPartsWithDeclaration)
		if !ok || p.LoopVariable().DeclaredFragment() == nil {
			return
		}
		e := p.LoopVariable().DeclaredFragment().Element()
		var body ast.Statement = n.Body()
		if b, ok := body.(*ast.Block); ok && b.Statements().Len() == 1 {
			body = b.Statements().First()
		}
		s, ok := body.(*ast.ExpressionStatement)
		if !ok {
			return
		}
		var args *ast.ArgumentList
		var target ast.Expression
		switch call := s.Expression().UnParenthesized().(type) {
		case *ast.FunctionExpressionInvocation:
			args = call.ArgumentList()
		case *ast.MethodInvocation:
			args, target = call.ArgumentList(), call.Target()
		default:
			return
		}
		a := args.Arguments()
		if a.Len() != 1 {
			return
		}
		arg, positional := a.First().(ast.Expression)
		if positional && expressionReference(arg) == e {
			var found bool
			if target != nil {
				ast.Walk(target, func(n ast.Node) bool {
					if expr, ok := n.(ast.Expression); ok && expressionReference(expr) == e {
						found = true
					}
					return !found
				})
			}
			if !found {
				c.report(codePreferForeach, n)
			}
		}
	})
	define(codeUseStringBuffers.Name, func(r *registry) {
		on(r, func(c *context, n *ast.DoStatement) { checkLoopStrings(c, n.Body()) })
		on(r, func(c *context, n *ast.ForStatement) { checkLoopStrings(c, n.Body()) })
		on(r, func(c *context, n *ast.WhileStatement) { checkLoopStrings(c, n.Body()) })
	})
	define(codeRequireTrailingCommas.Name, func(r *registry) {
		check := func(c *context, first, last, at *scanner.Token, node ast.Node) {
			if node == nil || first == nil || last == nil || at == nil || c.line(first.Offset) == c.line(last.End()) {
				return
			}
			if c.library.Element != nil && c.library.Element.LanguageVersion().Effective().OpGe(model.NewVersion(3, 7, 0)) {
				return
			}
			if next := node.EndToken().Next; next != nil && next.Lexeme() == "," {
				return
			}
			p, param := node.(ast.FormalParameter)
			if (!param || !p.IsNamed()) && c.line(node.Offset()) != c.line(node.End()) {
				switch e := node.(type) {
				case ast.StringLiteral, *ast.SetOrMapLiteral, *ast.ListLiteral:
					return
				case *ast.FunctionExpression:
					if _, block := e.Body().(*ast.BlockFunctionBody); block {
						return
					}
				case *ast.FunctionExpressionInvocation:
					if _, fn := e.Function().(*ast.FunctionExpression); fn {
						args := e.ArgumentList()
						if c.line(args.LeftParenthesis().Offset) == c.line(args.RightParenthesis().End()) {
							return
						}
					}
				}
			}
			c.report(codeRequireTrailingCommas, at)
		}
		on(r, func(c *context, n *ast.ArgumentList) {
			if !n.Arguments().IsEmpty() {
				check(c, n.LeftParenthesis(), n.RightParenthesis(), n.RightParenthesis(), n.Arguments().Last())
			}
		})
		on(r, func(c *context, n *ast.AssertStatement) {
			e := n.Message()
			if e == nil {
				e = n.Condition()
			}
			check(c, n.LeftParenthesis(), n.RightParenthesis(), n.RightParenthesis(), e)
		})
		on(r, func(c *context, n *ast.AssertInitializer) {
			e := n.Message()
			if e == nil {
				e = n.Condition()
			}
			check(c, n.LeftParenthesis(), n.RightParenthesis(), n.RightParenthesis(), e)
		})
		on(r, func(c *context, n *ast.FormalParameterList) {
			if p, ok := n.Parent().(*ast.PrimaryConstructorDeclaration); ok {
				if _, ext := p.Parent().(*ast.ExtensionTypeDeclaration); ext {
					return
				}
			}
			at := n.RightDelimiter()
			if at == nil {
				at = n.RightParenthesis()
			}
			if !n.Parameters().IsEmpty() {
				check(c, n.LeftParenthesis(), n.RightParenthesis(), at, n.Parameters().Last())
			}
		})
		on(r, func(c *context, n *ast.ListLiteral) {
			if !n.Elements().IsEmpty() {
				check(c, n.LeftBracket(), n.RightBracket(), n.RightBracket(), n.Elements().Last())
			}
		})
		on(r, func(c *context, n *ast.SetOrMapLiteral) {
			if !n.Elements().IsEmpty() {
				check(c, n.LeftBracket(), n.RightBracket(), n.RightBracket(), n.Elements().Last())
			}
		})
	})
}

func checkLoopStrings(c *context, body ast.Statement) {
	locals := map[model.Element]bool{}
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.Block, *ast.ExpressionStatement:
			return true
		case *ast.ParenthesizedExpression:
			ast.Walk(n.UnParenthesized(), visit)
		case *ast.VariableDeclarationStatement:
			for _, variable := range n.Variables().Variables().Slice() {
				if f := variable.DeclaredFragment(); f != nil {
					locals[f.Element()] = true
				}
			}
		case *ast.AssignmentExpression:
			if id, ok := n.LeftHandSide().(*ast.SimpleIdentifier); ok && n.WriteType() != nil && n.WriteType().IsDartCoreString() {
				switch n.Operator().Lexeme() {
				case "+=":
					if !locals[n.WriteElement()] {
						c.report(codeUseStringBuffers, n)
					}
				case "=":
					if stringPrefixElement(n.RightHandSide()) == id.Element() {
						c.report(codeUseStringBuffers, id)
					}
				}
			}
		}
		return false
	}
	ast.Walk(body, visit)
}

func stringPrefixElement(expr ast.Expression) model.Element {
	switch n := expr.UnParenthesized().(type) {
	case *ast.BinaryExpression:
		if n.Operator().Lexeme() == "+" {
			return stringPrefixElement(n.LeftOperand())
		}
	case *ast.StringInterpolation:
		if p := n.Elements(); p.Len() > 1 {
			first, ok := p.First().(*ast.InterpolationString)
			second, interpolation := p.At(1).(*ast.InterpolationExpression)
			if ok && interpolation && first.Value() == "" {
				return stringPrefixElement(second.Expression())
			}
		}
	case *ast.SimpleIdentifier:
		return n.Element()
	}
	return nil
}
