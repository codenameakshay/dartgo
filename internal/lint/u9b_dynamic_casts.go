package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bDynamicCasts() {
	define(codeNoDynamicCasts.Name, func(r *registry) {
		check := func(c *context, e ast.Expression, t model.DartType) {
			if e == nil || t == nil || !dynamicType(e.StaticType()) || dynamicType(t) {
				return
			}
			if c.library.Element != nil && t.Equal(c.library.Element.TypeProvider().ObjectQuestionType()) {
				return
			}
			if _, explicit := e.UnParenthesized().(*ast.AsExpression); !explicit {
				c.report(codeNoDynamicCasts, e)
			}
		}
		checkBool := func(c *context, e ast.Expression) {
			if c.library.Element != nil {
				check(c, e, c.library.Element.TypeProvider().BoolType())
			}
		}
		on(r, func(c *context, n *ast.ArgumentList) {
			for _, arg := range n.Arguments().Slice() {
				if p := ast.ArgumentCorrespondingParameter(arg); p != nil {
					check(c, arg.ArgumentExpression(), p.Type())
				}
			}
		})
		on(r, func(c *context, n *ast.AssignmentExpression) { check(c, n.RightHandSide(), n.WriteType()) })
		on(r, func(c *context, n *ast.BinaryExpression) {
			if op := n.Operator().Lexeme(); op == "&&" || op == "||" {
				checkBool(c, n.LeftOperand())
				checkBool(c, n.RightOperand())
			}
		})
		on(r, func(c *context, n *ast.ConditionalExpression) { checkBool(c, n.Condition()) })
		on(r, func(c *context, n *ast.DoStatement) { checkBool(c, n.Condition()) })
		on(r, func(c *context, n *ast.WhileStatement) { checkBool(c, n.Condition()) })
		on(r, func(c *context, n *ast.IfStatement) {
			// Before Dart 3.14, if-case expressions were also checked for implicit cast to bool.
			if sdkver.Before(3, 14, 0) || n.CaseClause() == nil {
				checkBool(c, n.Expression())
			}
		})
		on(r, func(c *context, n *ast.IfElement) {
			if sdkver.Before(3, 14, 0) || n.CaseClause() == nil {
				checkBool(c, n.Expression())
			}
		})
		on(r, func(c *context, n *ast.WhenClause) { checkBool(c, n.Expression()) })
		on(r, func(c *context, n *ast.PrefixExpression) {
			if n.Operator().Lexeme() == "!" {
				checkBool(c, n.Operand())
			}
		})
		checkFor := func(c *context, parts ast.ForLoopParts, await bool) {
			switch p := parts.(type) {
			case ast.ForParts:
				checkBool(c, p.Condition())
			case ast.ForEachParts:
				if c.library.Element == nil {
					return
				}
				pvd := c.library.Element.TypeProvider()
				t := pvd.IterableType(pvd.DynamicType())
				if await {
					t = pvd.StreamType(pvd.DynamicType())
				}
				e := p.Iterable()
				check(c, e, t)
				var variable model.DartType
				switch p := p.(type) {
				case *ast.ForEachPartsWithDeclaration:
					variable = annotationType(p.LoopVariable().Type())
				case *ast.ForEachPartsWithIdentifier:
					variable = p.Identifier().StaticType()
				}
				if variable != nil && !dynamicType(variable) && !isVoidType(variable) && !variable.Equal(pvd.ObjectQuestionType()) &&
					(dynamicType(e.StaticType()) || dynamicType(typeArgument(e.StaticType(), 0))) {
					c.report(codeNoDynamicCasts, e)
				}
			}
		}
		on(r, func(c *context, n *ast.ForStatement) { checkFor(c, n.ForLoopParts(), n.AwaitKeyword() != nil) })
		if !sdkver.Before(3, 14, 0) {
			// Before Dart 3.14, ForElement and RecordLiteral were not checked.
			on(r, func(c *context, n *ast.ForElement) { checkFor(c, n.ForLoopParts(), n.AwaitKeyword() != nil) })
			on(r, func(c *context, n *ast.RecordLiteral) {
				t, ok := n.StaticType().(model.RecordType)
				if !ok {
					return
				}
				index := 0
				for _, field := range n.Fields().Slice() {
					var target model.DartType
					if named, ok := field.(*ast.RecordLiteralNamedField); ok {
						for _, f := range t.NamedFields() {
							if f.Name() == named.Name().Lexeme() {
								target = f.Type()
							}
						}
					} else {
						if index < len(t.PositionalFields()) {
							target = t.PositionalFields()[index].Type()
						}
						index++
					}
					check(c, field.FieldExpression(), target)
				}
			})
		}

		ret := func(c *context, b ast.FunctionBody) model.DartType {
			if b == nil {
				return nil
			}
			if ctor, ok := b.Parent().(*ast.ConstructorDeclaration); ok {
				return executableReturnType(ctor.DeclaredFragment())
			}
			t := lintBodyReturnType(b)
			if t != nil && b.IsAsynchronous() && c.library.Element != nil {
				return c.library.Element.TypeSystem().Flatten(t)
			}
			return t
		}
		on(r, func(c *context, n *ast.ReturnStatement) {
			check(c, n.Expression(), ret(c, ancestor[ast.FunctionBody](n)))
		})
		on(r, func(c *context, n *ast.ExpressionFunctionBody) { check(c, n.Expression(), ret(c, n)) })
		on(r, func(c *context, n *ast.YieldStatement) {
			t := ret(c, ancestor[ast.FunctionBody](n))
			if n.Star() == nil {
				t = typeArgument(t, 0)
			}
			check(c, n.Expression(), t)
		})
		on(r, func(c *context, n *ast.VariableDeclaration) {
			if p, ok := n.Parent().(*ast.VariableDeclarationList); ok {
				check(c, n.Initializer(), annotationType(p.Type()))
			}
		})
		var collection func(*context, ast.CollectionElement, model.DartType, model.DartType)
		collection = func(c *context, e ast.CollectionElement, a, b model.DartType) {
			switch e := e.(type) {
			case ast.Expression:
				if b == nil {
					check(c, e, a)
				}
			case *ast.MapLiteralEntry:
				if b != nil {
					check(c, e.Key(), a)
					check(c, e.Value(), b)
				}
			case *ast.IfElement:
				collection(c, e.ThenElement(), a, b)
				collection(c, e.ElseElement(), a, b)
			case *ast.ForElement:
				collection(c, e.Body(), a, b)
			case *ast.SpreadElement:
				if c.library.Element != nil {
					p := c.library.Element.TypeProvider()
					if b == nil {
						check(c, e.Expression(), p.IterableType(a))
					} else {
						check(c, e.Expression(), p.MapType(a, b))
					}
				}
			}
		}
		on(r, func(c *context, n *ast.ListLiteral) {
			if t := typeArgument(n.StaticType(), 0); t != nil {
				for _, e := range n.Elements().Slice() {
					collection(c, e, t, nil)
				}
			}
		})
		on(r, func(c *context, n *ast.SetOrMapLiteral) {
			a, b := typeArgument(n.StaticType(), 0), typeArgument(n.StaticType(), 1)
			if a != nil && (n.IsSet() || n.IsMap() && b != nil) {
				for _, e := range n.Elements().Slice() {
					collection(c, e, a, b)
				}
			}
		})
	})
}
