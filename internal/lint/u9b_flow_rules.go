package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerU9bFlowRules() {
	defineNode(codeAvoidCatchesWithoutOnClauses, func(c *context, n *ast.CatchClause) {
		p := n.ExceptionParameter()
		if n.OnKeyword() != nil || n.CatchKeyword() == nil || p == nil || p.DeclaredFragment() == nil {
			return
		}
		e := p.DeclaredFragment().Element()
		valid, canRethrow := false, true
		check := func(node ast.Node) {
			ast.Walk(node, func(node ast.Node) bool {
				if id, ok := node.(*ast.SimpleIdentifier); ok && id.Element() == e {
					valid = true
				}
				return !valid
			})
		}
		ast.Walk(n.Body(), func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CatchClause:
				canRethrow = false
			case *ast.RethrowExpression:
				valid = canRethrow
			case *ast.ThrowExpression:
				check(node.Expression())
			case *ast.FunctionExpressionInvocation:
				if _, ok := node.StaticType().(model.NeverType); ok {
					check(node.ArgumentList())
					return false
				}
			case *ast.InstanceCreationExpression:
				if name := node.ConstructorName().Name(); name != nil && name.Name() == "error" &&
					node.StaticType() != nil && node.StaticType().IsDartAsyncFuture() {
					check(node.ArgumentList())
				}
			case *ast.MethodInvocation:
				_, never := node.StaticType().(model.NeverType)
				target := node.RealTarget()
				switch {
				case never:
					check(node.ArgumentList())
				case target != nil && node.MethodName().Name() == "completeError" &&
					extendsCompleter(target.StaticType()):
					check(node.ArgumentList())
				case target != nil && node.MethodName().Name() == "reportError":
					if e, ok := expressionReference(target).(model.ClassElement); ok && e.DisplayName() == "FlutterError" {
						check(node.ArgumentList())
					}
				}
			}
			return true
		})
		if !valid {
			c.report(codeAvoidCatchesWithoutOnClauses, n.CatchKeyword())
		}
	})
	define(codeLiteralOnlyBooleanExpressions.Name, func(r *registry) {
		check := func(c *context, node ast.Node, condition ast.Expression) {
			if literalOnly(condition) {
				c.report(codeLiteralOnlyBooleanExpressions, node)
			}
		}
		on(r, func(c *context, n *ast.DoStatement) { check(c, n, n.Condition()) })
		on(r, func(c *context, n *ast.ForStatement) {
			if parts, ok := n.ForLoopParts().(ast.ForParts); ok {
				check(c, n, parts.Condition())
			}
		})
		on(r, func(c *context, n *ast.IfStatement) {
			if n.CaseClause() == nil {
				check(c, n, n.Expression())
			}
		})
		on(r, func(c *context, n *ast.WhenClause) { check(c, n, n.Expression()) })
		on(r, func(c *context, n *ast.WhileStatement) {
			if b, ok := n.Condition().(*ast.BooleanLiteral); !ok || !b.Value() {
				check(c, n, n.Condition())
			}
		})
	})
	defineNode(codeNoSelfAssignments, func(c *context, n *ast.AssignmentExpression) {
		left, leftOK := n.LeftHandSide().(ast.Identifier)
		right, rightOK := n.RightHandSide().(ast.Identifier)
		if n.Operator().Lexeme() == "=" && leftOK && rightOK && left.Name() == right.Name() {
			c.report(codeNoSelfAssignments, n)
		}
	})
	defineNode(codeInvalidCasePatterns, func(c *context, n *ast.SwitchCase) {
		e := n.Expression().UnParenthesized()
		var invalid bool
		switch node := e.(type) {
		case *ast.SetOrMapLiteral:
			invalid = node.ConstKeyword() == nil
		case *ast.ListLiteral:
			invalid = node.ConstKeyword() == nil
		case *ast.MethodInvocation:
			invalid = node.MethodName().Name() == "identical" && elementInNamedLibrary(node.MethodName().Element(), "identical", "dart.core")
		case *ast.PrefixExpression:
			_, integer := node.Operand().(*ast.IntegerLiteral)
			invalid = !integer
		case *ast.BinaryExpression, *ast.ConditionalExpression, *ast.IsExpression:
			invalid = true
		case *ast.PropertyAccess:
			invalid = node.PropertyName().Name() == "length" && elementInNamedLibrary(node.PropertyName().Element(), "length", "dart.core")
		case *ast.InstanceCreationExpression:
			invalid = node.IsConst() && (node.Keyword() == nil || node.Keyword().Lexeme() != "const")
		case *ast.SimpleIdentifier:
			invalid = node.Name() == "_"
		}
		if invalid {
			c.report(codeInvalidCasePatterns, e)
		}
	})
	define(codePreferNullAwareMethodCalls.Name, func(r *registry) {
		check := func(c *context, condition, e ast.Expression) {
			binary, ok := condition.(*ast.BinaryExpression)
			if !ok || binary.Operator().Lexeme() != "!=" {
				return
			}
			if _, ok := binary.RightOperand().(*ast.NullLiteral); !ok {
				return
			}
			if call, ok := e.(*ast.FunctionExpressionInvocation); ok {
				if target, ok := call.Function().(*ast.PostfixExpression); ok && target.Operator().Lexeme() == "!" &&
					target.Operand().ToSource() == binary.LeftOperand().ToSource() {
					c.report(codePreferNullAwareMethodCalls, e)
				}
			}
		}
		on(r, func(c *context, n *ast.ConditionalExpression) {
			if _, ok := n.ElseExpression().(*ast.NullLiteral); ok {
				check(c, n.Condition(), n.ThenExpression())
			}
		})
		on(r, func(c *context, n *ast.IfStatement) {
			if n.ElseKeyword() != nil {
				return
			}
			body := n.ThenStatement()
			if block, ok := body.(*ast.Block); ok && block.Statements().Len() == 1 {
				body = block.Statements().First()
			}
			if stmt, ok := body.(*ast.ExpressionStatement); ok {
				check(c, n.Expression(), stmt.Expression())
			}
		})
	})
}

func extendsCompleter(t model.DartType) bool {
	it, _ := interfaceCheckType(t).(model.InterfaceType)
	seen := map[model.Element]bool{}
	for it != nil && !seen[it.Element()] {
		if e, ok := it.Element().(model.ClassElement); ok && elementInNamedLibrary(e, "Completer", "dart.async") {
			return true
		}
		seen[it.Element()] = true
		it = it.Superclass()
	}
	return false
}

func literalOnly(e ast.Expression) bool {
	if e == nil {
		return false
	}
	switch n := e.UnParenthesized().(type) {
	case ast.StringLiteral:
		if verify.ComputeConstantValue == nil {
			return false
		}
		result := verify.ComputeConstantValue(n)
		// Before Dart 3.13, computeConstantValue() != null was checked instead of ?.value != null.
		return result != nil && (sdkver.Before(3, 13, 0) || result.Value() != nil)
	case ast.Literal:
		return true
	case *ast.PrefixExpression:
		return literalOnly(n.Operand())
	case *ast.BinaryExpression:
		return literalOnly(n.LeftOperand()) && (n.Operator().Lexeme() == "??" || literalOnly(n.RightOperand()))
	case *ast.IsExpression:
		_, parameter := n.Type().Type().(model.TypeParameterType)
		return !parameter && literalOnly(n.Expression())
	}
	return false
}
