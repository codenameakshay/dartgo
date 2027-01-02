package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/tosource"
)

func registerNulls() {
	define(codeNullCheckOnNullableTypeParameter.Name, func(r *registry) {
		on(r, func(c *context, n *ast.NullAssertPattern) {
			if c.library.Element == nil {
				return
			}
			if t, ok := n.MatchedValueType().(model.TypeParameterType); ok && c.library.Element.TypeSystem().IsNullable(t) {
				c.report(codeNullCheckOnNullableTypeParameter, n.Operator())
			}
		})
		on(r, func(c *context, n *ast.PostfixExpression) {
			if n.Operator().Type != scanner.TokenTypeBang || c.library.Element == nil {
				return
			}
			ts := c.library.Element.TypeSystem()
			if t, ok := n.Operand().StaticType().(model.TypeParameterType); ok && ts.IsNullable(t) {
				if expected := nullCheckExpectedType(n, true); expected != nil && ts.IsPotentiallyNullable(expected) &&
					ts.PromoteToNonNull(t).Equal(ts.PromoteToNonNull(expected)) {
					c.report(codeNullCheckOnNullableTypeParameter, n.Operator())
				}
			}
		})
	})
	defineNode(codeUseNullAwareElements, func(c *context, n *ast.IfElement) {
		if n.ElseKeyword() != nil || !c.feature(features.FeatureNull_aware_elements) {
			return
		}
		var element model.Element
		if expr, equals := nullComparison(n.Expression(), false); expr != nil && !equals {
			element = accessElement(expr)
		} else if clause := n.CaseClause(); clause != nil && (sdkver.Before(3, 12, 0) || clause.GuardedPattern().WhenClause() == nil) {
			if nc, ok := clause.GuardedPattern().Pattern().(*ast.NullCheckPattern); ok {
				if v, ok := nc.Pattern().(*ast.DeclaredVariablePattern); ok && v.DeclaredFragment() != nil {
					element = v.DeclaredFragment().Element()
				}
			}
		}
		if element == nil {
			return
		}
		_, promotable := element.(model.PromotableElementImpl)
		_, getter := element.(model.GetterElement)
		matches := func(node ast.Node) bool {
			if getter {
				p, ok := node.(*ast.PostfixExpression)
				if !ok || p.Operator().Type != scanner.TokenTypeBang {
					return false
				}
				node = p.Operand()
			} else if !promotable {
				return false
			}
			id, ok := node.(*ast.SimpleIdentifier)
			return ok && canonical(id.Element()) == canonical(element)
		}
		found := false
		switch e := n.ThenElement().(type) {
		case *ast.MapLiteralEntry:
			found = matches(e.Key()) || matches(e.Value())
		case *ast.SpreadElement:
			// Before Dart 3.12, spread elements were not reported by use_null_aware_elements.
			if !sdkver.Before(3, 12, 0) {
				found = matches(e.Expression())
			}
		default:
			found = matches(e)
		}
		if found {
			c.report(codeUseNullAwareElements, n.IfKeyword())
		}
	})
	defineNode(codePreferIfNullOperators, func(c *context, n *ast.ConditionalExpression) {
		expr, isEqual := nullComparison(n.Condition(), false)
		if expr == nil {
			return
		}
		branch := n.ThenExpression()
		if isEqual {
			branch = n.ElseExpression()
		}
		if tosource.ToSource(expr) == tosource.ToSource(branch) {
			c.report(codePreferIfNullOperators, n)
		}
	})
	defineNode(codePreferNullAwareOperators, func(c *context, n *ast.ConditionalExpression) {
		expr, equal := nullComparison(n.Condition(), false)
		if expr == nil {
			return
		}
		nullBranch, other := n.ElseExpression(), n.ThenExpression()
		if equal {
			nullBranch, other = other, nullBranch
		}
		if _, ok := nullBranch.(*ast.NullLiteral); !ok {
			return
		}
		text := tosource.ToSource(expr)
		for other != nil {
			switch p := other.(type) {
			case *ast.PrefixedIdentifier:
				other = p.Prefix()
			case *ast.MethodInvocation:
				other = p.Target()
			case *ast.PostfixExpression:
				if p.Operator().Type != scanner.TokenTypeBang {
					return
				}
				other = p.Operand()
			case *ast.PropertyAccess:
				other = p.Target()
			default:
				return
			}
			if other != nil && tosource.ToSource(other) == text {
				c.report(codePreferNullAwareOperators, n)
				return
			}
		}
	})
	defineNode(codePreferConditionalAssignment, func(c *context, n *ast.IfStatement) {
		if n.ElseStatement() != nil {
			return
		}
		tested, equal := nullComparison(n.Expression().UnParenthesized(), true)
		if tested == nil || !equal {
			return
		}
		body := n.ThenStatement()
		for {
			b, ok := body.(*ast.Block)
			if !ok {
				break
			}
			if b.Statements().Len() != 1 {
				return
			}
			body = b.Statements().First()
		}
		if s, ok := body.(*ast.ExpressionStatement); ok {
			if a, ok := s.Expression().(*ast.AssignmentExpression); ok {
				if sameIdentifiers(tested, a.LeftHandSide(), a.WriteElement()) {
					c.report(codePreferConditionalAssignment, n)
				}
			}
		}
	})
}

// Unlike the inference context, this is the SDK lint's set of contexts where a
// null assertion can be removed. In particular, cascade targets do not qualify.
func nullCheckExpectedType(n *ast.PostfixExpression, allowPromotable bool) model.DartType {
	var node ast.Node = n
	for {
		wrapper, ok := node.Parent().(*ast.ParenthesizedExpression)
		if !ok {
			break
		}
		node = wrapper
	}
	parent := node.Parent()
	_, awaited := parent.(*ast.AwaitExpression)
	if awaited {
		parent = parent.Parent()
	}
	switch p := parent.(type) {
	case *ast.ReturnStatement, *ast.ExpressionFunctionBody, *ast.YieldStatement:
		f := ancestor[*ast.FunctionExpression](p)
		if f == nil {
			return nil
		}
		ft, ok := f.StaticType().(model.FunctionType)
		if !ok {
			return nil
		}
		t := ft.ReturnType()
		if _, yield := p.(*ast.YieldStatement); yield {
			if t.IsDartCoreIterable() || t.IsDartAsyncStream() {
				return typeArgument(t, 0)
			}
			return nil
		}
		if k := f.Body().Keyword(); awaited || k != nil && k.Lexeme() == "async" {
			if t.IsDartAsyncFuture() || t.IsDartAsyncFutureOr() {
				return typeArgument(t, 0)
			}
			return nil
		}
		return t
	case *ast.AssignmentExpression:
		if p.Operator().Type == scanner.TokenTypeEq {
			lhs, leftID := p.LeftHandSide().(ast.Identifier)
			rhs, rightID := n.Operand().(ast.Identifier)
			if !leftID || !rightID || lhs.Name() != rhs.Name() {
				// Before Dart 3.13, promotable assignment targets were not excluded.
				if !sdkver.Before(3, 13, 0) && !allowPromotable && leftID {
					switch e := canonical(p.WriteElement()).(type) {
					case model.LocalVariableElement, model.FormalParameterElement:
						return nil
					case model.FieldElement:
						if e.IsPromotable() {
							return nil
						}
					}
				}
				return p.WriteType()
			}
		}
	case *ast.VariableDeclaration:
		if f := p.DeclaredFragment(); f != nil {
			return f.Element().(model.VariableElement).Type()
		}
	case *ast.BinaryExpression:
		if p.RightOperand() == node && p.Element() != nil {
			if params := p.Element().FormalParameters(); len(params) != 0 {
				return params[0].Type()
			}
		}
	case *ast.ListLiteral:
		return typeArgument(p.StaticType(), 0)
	case *ast.SetOrMapLiteral:
		if p.IsSet() {
			return typeArgument(p.StaticType(), 0)
		}
	case *ast.MapLiteralEntry:
		for parent := p.Parent(); parent != nil; parent = parent.Parent() {
			switch m := parent.(type) {
			case *ast.ForElement, *ast.IfElement:
				continue
			case *ast.SetOrMapLiteral:
				if p.Key() == n {
					return typeArgument(m.StaticType(), 0)
				}
				return typeArgument(m.StaticType(), 1)
			}
			break
		}
	}
	if named, ok := parent.(*ast.NamedArgument); ok {
		node, parent = named, named.Parent()
	}
	if args, ok := parent.(*ast.ArgumentList); ok {
		switch call := args.Parent().(type) {
		case *ast.InstanceCreationExpression:
			if ctor := call.ConstructorName().Element(); ctor != nil && ctor.ReturnType().IsDartAsyncFuture() &&
				ctor.Name() != nil && *ctor.Name() == "value" {
				return nil
			}
		case *ast.MethodInvocation:
			if target := call.RealTarget(); target != nil && call.MethodName().Name() == "complete" {
				if t, ok := target.StaticType().(model.InterfaceType); ok && elementIs(t.Element(), "Completer", "dart:async") {
					return nil
				}
			}
		}
		if arg, ok := node.(ast.Argument); ok {
			if param := ast.ArgumentCorrespondingParameter(arg); param != nil {
				return param.Type()
			}
		}
	}
	return nil
}

func typeArgument(t model.DartType, index int) model.DartType {
	if p, ok := t.(model.ParameterizedType); ok {
		if args := p.TypeArguments(); index < len(args) {
			return args[index]
		}
	}
	return nil
}

func accessElement(expr ast.Expression) model.Element {
	switch n := expr.(type) {
	case *ast.PrefixedIdentifier:
		return n.Identifier().Element()
	case *ast.PropertyAccess:
		return n.PropertyName().Element()
	default:
		return elementOf(expr)
	}
}

func nullComparison(expr ast.Expression, unwrap bool) (other ast.Expression, equals bool) {
	bin, ok := expr.(*ast.BinaryExpression)
	if !ok {
		return nil, false
	}
	op := bin.Operator().Type
	if op != scanner.TokenTypeEqEq && op != scanner.TokenTypeBangEq {
		return nil, false
	}
	isNull := func(e ast.Expression) bool {
		if unwrap {
			e = e.UnParenthesized()
		}
		_, ok := e.(*ast.NullLiteral)
		return ok
	}
	if isNull(bin.LeftOperand()) {
		return bin.RightOperand(), op == scanner.TokenTypeEqEq
	}
	if isNull(bin.RightOperand()) {
		return bin.LeftOperand(), op == scanner.TokenTypeEqEq
	}
	return nil, false
}

func canonical(e model.Element) model.Element {
	if a, ok := e.(model.PropertyAccessorElement); ok {
		e = a.Variable()
	}
	if e != nil {
		return e.BaseElement()
	}
	return e
}

func sameIdentifiers(a, b ast.Expression, write model.Element) bool {
	if a == nil || b == nil {
		return false
	}
	equal := func(a, b *ast.SimpleIdentifier) bool {
		e := b.Element()
		if write != nil {
			e = write
		}
		return canonical(a.Element()) == canonical(e)
	}
	switch a := a.UnParenthesized().(type) {
	case *ast.SimpleIdentifier:
		b, ok := b.UnParenthesized().(*ast.SimpleIdentifier)
		return ok && equal(a, b)
	case *ast.PrefixedIdentifier:
		b, ok := b.UnParenthesized().(*ast.PrefixedIdentifier)
		return ok && canonical(a.Prefix().Element()) == canonical(b.Prefix().Element()) && equal(a.Identifier(), b.Identifier())
	case *ast.PropertyAccess:
		b, ok := b.UnParenthesized().(*ast.PropertyAccess)
		return ok && sameIdentifiers(a.Target(), b.Target(), nil) && equal(a.PropertyName(), b.PropertyName())
	}
	return false
}
