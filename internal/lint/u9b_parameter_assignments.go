package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bParameterAssignments() {
	define(codeParameterAssignments.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionExpression) { checkParameterAssignments(c, n.Parameters(), n.Body()) })
		on(r, func(c *context, n *ast.MethodDeclaration) { checkParameterAssignments(c, n.Parameters(), n.Body()) })
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			checkParameterAssignments(c, n.Parameters(), n.Body())
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, primary constructors were not checked.
			on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
				if body := n.Body(); body != nil {
					checkParameterAssignments(c, n.FormalParameters(), body.Body())
				}
			})
		}
	})
}

func checkParameterAssignments(c *context, list *ast.FormalParameterList, body ast.FunctionBody) {
	if list == nil || body == nil {
		return
	}
	for _, p := range list.Parameters().Slice() {
		if p.DeclaredFragment() == nil || p.Name() == nil {
			continue
		}
		e, ok := p.DeclaredFragment().Element().(model.VariableElement)
		if !ok || !isMutated(body, e) {
			continue
		}
		implicitNull := p.IsOptional() && p.DefaultClause() == nil
		assigned := false
		matches := func(e1 ast.Expression) bool {
			id, ok := e1.(*ast.SimpleIdentifier)
			return ok && id.Element() == e
		}
		report := func(at ast.Node) { c.report(codeParameterAssignments, at, p.Name().Lexeme()) }
		ast.Walk(body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.AssignmentExpression:
				if !matches(n.LeftHandSide()) {
					return false
				}
				if !implicitNull {
					report(n)
					return false
				}
				if n.Operator().Lexeme() != "??=" || assigned {
					report(n)
				}
				if n.Operator().Lexeme() == "??=" {
					assigned = true
				}
			case *ast.PrefixExpression:
				// Before Dart 3.13, any prefix/postfix operator on a parameter was reported, not just ++/--.
				if !implicitNull && (sdkver.Before(3, 13, 0) || isIncrement(n.Operator().Lexeme())) && matches(n.Operand()) {
					report(n)
				}
			case *ast.PostfixExpression:
				if !implicitNull && (sdkver.Before(3, 13, 0) || isIncrement(n.Operator().Lexeme())) && matches(n.Operand()) {
					report(n)
				}
			case *ast.PatternAssignment:
				pattern := n.Pattern()
				check := func(p ast.Node) {
					if variable, ok := p.(*ast.AssignedVariablePattern); ok && variable.Element() == e {
						report(pattern)
					}
				}
				switch p := pattern.(type) {
				case *ast.RecordPattern:
					for _, f := range p.Fields().Slice() {
						check(f.Pattern())
					}
				case *ast.ObjectPattern:
					for _, f := range p.Fields().Slice() {
						check(f.Pattern())
					}
				case *ast.ListPattern:
					for _, x := range p.Elements().Slice() {
						check(x)
					}
				case *ast.MapPattern:
					for _, x := range p.Elements().Slice() {
						if entry, ok := x.(*ast.MapPatternEntry); ok {
							check(entry.Value())
						}
					}
				}
			}
			return true
		})
	}
}
