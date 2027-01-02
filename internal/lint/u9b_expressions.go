package lint

import (
	"math"
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func interfaceCheckType(t model.DartType) model.DartType {
	if t == nil {
		return nil
	}
	if p, ok := t.(model.TypeParameterTypeImpl); ok {
		if bound := p.PromotedBound(); bound != nil {
			return interfaceCheckType(bound)
		}
		return interfaceCheckType(p.Bound())
	}
	if sdkver.Before(3, 12, 0) {
		// Before Dart 3.12, typeForInterfaceCheck did not erase extension types.
		return t
	}
	return t.ExtensionTypeErasure()
}

func registerU9bExpressions() {
	defineNode(codeAvoidBoolLiteralsInConditionalExpressions, func(c *context, n *ast.ConditionalExpression) {
		a, b := n.ThenExpression().UnParenthesized(), n.ElseExpression().UnParenthesized()
		if nonNullableBool(c, a.StaticType()) && nonNullableBool(c, b.StaticType()) {
			for _, e := range []ast.Expression{a, b} {
				if _, literal := e.(*ast.BooleanLiteral); literal {
					c.report(codeAvoidBoolLiteralsInConditionalExpressions, n)
				}
			}
		}
	})
	defineNode(codeAvoidCatchingErrorsClass, func(c *context, n *ast.CatchClause) {
		if a := n.ExceptionType(); a != nil {
			t := a.Type()
			if hasInterface(interfaceCheckType(t), dartError) {
				if it, ok := t.(model.InterfaceType); ok && dartError(it.Element()) {
					c.report(codeAvoidCatchingErrorsClass, n)
					return
				}
				c.report(codeAvoidCatchingErrorsSubclass, n, t.GetDisplayString(false, true, true))
			}
		}
	})
	defineNode(codeAvoidDoubleAndIntChecks, func(c *context, n *ast.IfStatement) {
		other, ok := n.ElseStatement().(*ast.IfStatement)
		if !ok {
			return
		}
		a, ok1 := n.Expression().(*ast.IsExpression)
		b, ok2 := other.Expression().(*ast.IsExpression)
		if !ok1 || !ok2 || c.library.Element == nil {
			return
		}
		provider := c.library.Element.TypeProvider()
		doubleType, intType := a.Type().Type(), b.Type().Type()
		if doubleType == nil || intType == nil || !doubleType.Equal(provider.DoubleType()) || !intType.Equal(provider.IntType()) {
			return
		}
		x, ok1 := a.Expression().(*ast.SimpleIdentifier)
		y, ok2 := b.Expression().(*ast.SimpleIdentifier)
		if ok1 && ok2 && x.Name() == y.Name() {
			switch x.Element().(type) {
			case model.FormalParameterElement, model.LocalVariableElement:
				c.report(codeAvoidDoubleAndIntChecks, b)
			}
		}
	})
	defineNode(codeCastNullableToNonNullable, func(c *context, n *ast.AsExpression) {
		from, to := n.Expression().StaticType(), n.Type().Type()
		ts := c.library.Element.TypeSystem()
		if _, invalid := from.(model.InvalidType); from != nil && to != nil &&
			!invalid && !dynamicType(from) && ts.IsNullable(from) && ts.IsNonNullable(to) {
			c.report(codeCastNullableToNonNullable, n)
		}
	})
	define(codeDoNotUseEnvironment.Name, func(r *registry) {
		check := func(c *context, at ast.Node, name string, t model.DartType) {
			if t != nil && (t.IsDartCoreBool() && name == "hasEnvironment" ||
				name == "fromEnvironment" && (t.IsDartCoreBool() || t.IsDartCoreInt() || t.IsDartCoreString())) {
				c.report(codeDoNotUseEnvironment, at)
			}
		}
		on(r, func(c *context, n *ast.DotShorthandConstructorInvocation) {
			check(c, n.ConstructorName(), n.ConstructorName().Name(), n.StaticType())
		})
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			ctor := n.ConstructorName()
			if e := ctor.Element(); e != nil && e.IsFactory() && ctor.Name() != nil {
				check(c, ctor, ctor.Name().Name(), n.StaticType())
			}
		})
	})
	defineNode(codeNoLiteralBoolComparisons, func(c *context, n *ast.BinaryExpression) {
		switch n.Operator().Lexeme() {
		case "==", "!=", "|", "||", "&", "&&", "^":
			a, b := n.LeftOperand(), n.RightOperand()
			if _, ok := b.(*ast.BooleanLiteral); ok && nonNullableBool(c, a.StaticType()) {
				c.report(codeNoLiteralBoolComparisons, b)
			} else if _, ok := a.(*ast.BooleanLiteral); ok && nonNullableBool(c, b.StaticType()) {
				c.report(codeNoLiteralBoolComparisons, a)
			}
		}
	})
	defineNode(codeOnlyThrowErrors, func(c *context, n *ast.ThrowExpression) {
		e := n.Expression()
		t := interfaceCheckType(e.StaticType())
		_, literal := e.(ast.Literal)
		_, never := e.StaticType().(model.NeverType)
		if literal || t != nil && !never && !dynamicType(t) &&
			!hasInterface(t, func(e model.Element) bool {
				return dartError(e) || elementInNamedLibrary(e, "Exception", "dart.core")
			}) {
			c.report(codeOnlyThrowErrors, e)
		}
	})
	defineNode(codePreferIntLiterals, func(c *context, n *ast.DoubleLiteral) {
		v := n.Value()
		// Dart's truncate saturates at MaxInt64. Dart compares the result
		// with the original double using the rounded double boundary.
		if v > float64(math.MaxInt64) || v != math.Trunc(v) {
			return
		}
		expr := ast.Expression(n)
		if p, ok := n.Parent().(*ast.PrefixExpression); ok {
			if p.Operator().Lexeme() != "-" {
				return
			}
			expr = p
		}
		if t := contextualDouble(expr); t != nil && t.IsDartCoreDouble() {
			c.report(codePreferIntLiterals, n)
		}
	})
	defineNode(codeUseIsEvenRatherThanModulo, func(c *context, n *ast.BinaryExpression) {
		if n.Operator().Lexeme() != "==" || n.InConstantContext() {
			return
		}
		left, ok1 := n.LeftOperand().(*ast.BinaryExpression)
		right, ok2 := n.RightOperand().(*ast.IntegerLiteral)
		if !ok1 || !ok2 || left.Operator().Lexeme() != "%" ||
			!coreInt(left.StaticType()) || !coreInt(right.StaticType()) || right.Value() == nil ||
			(!sdkver.Before(3, 14, 0) && *right.Value() != 0 && *right.Value() != 1) {
			return
		}
		mod, ok := left.RightOperand().(*ast.IntegerLiteral)
		if !ok || mod.Value() == nil || *mod.Value() != 2 || !coreInt(mod.StaticType()) {
			return
		}
		if a := ancestor[*ast.AssertInitializer](n); a != nil {
			if ctor, ok := a.Parent().(*ast.ConstructorDeclaration); ok && ctor.ConstKeyword() != nil {
				return
			}
		}
		name := "isOdd"
		if *right.Value() == 0 {
			name = "isEven"
		}
		c.report(codeUseIsEvenRatherThanModulo, n, name)
	})
	defineNode(codeUseTruncatingDivision, func(c *context, n *ast.BinaryExpression) {
		if n.Operator().Lexeme() != "/" || !coreInt(n.LeftOperand().StaticType()) || !coreInt(n.RightOperand().StaticType()) {
			return
		}
		if e := n.Element(); e == nil || e.Library() == nil || !e.Library().IsDartCore() {
			return
		}
		p, ok := n.Parent().(*ast.ParenthesizedExpression)
		if !ok {
			return
		}
		for {
			outer, ok := p.Parent().(*ast.ParenthesizedExpression)
			if !ok {
				break
			}
			p = outer
		}
		if call, ok := p.Parent().(*ast.MethodInvocation); ok && call.MethodName().Name() == "toInt" &&
			call.ArgumentList().Arguments().IsEmpty() {
			c.report(codeUseTruncatingDivision, call)
		}
	})
	defineNode(codeThrowInFinally, func(c *context, n *ast.ThrowExpression) {
		if t := ancestor[*ast.TryStatement](n); t != nil && t.FinallyBlock() != nil {
			for p := n.Parent(); p != t; p = p.Parent() {
				if p == t.FinallyBlock() {
					c.report(codeThrowInFinally, n, "throw")
					return
				}
				if _, body := p.(ast.FunctionBody); body {
					return
				}
			}
		}
	})
	define(codeUnnecessaryAwaitInReturn.Name, func(r *registry) {
		check := func(c *context, n ast.Node, e ast.Expression) {
			if e == nil {
				return
			}
			await, ok := e.UnParenthesized().(*ast.AwaitExpression)
			if !ok {
				return
			}
			t := await.Expression().StaticType()
			if t == nil || !t.IsDartAsyncFuture() {
				return
			}
			for p := n.Parent(); p != nil; p = p.Parent() {
				var fr model.Fragment
				switch node := p.(type) {
				case *ast.FunctionExpression:
					fr = node.DeclaredFragment()
				case *ast.MethodDeclaration:
					fr = node.DeclaredFragment()
				case *ast.Block:
					if _, inTry := node.Parent().(*ast.TryStatement); inTry {
						return
					}
					continue
				default:
					continue
				}
				if fr != nil {
					ret := fr.Element().(model.ExecutableElement).ReturnType()
					if ret.IsDartAsyncFuture() && c.library.Element.TypeSystem().IsSubtypeOf(t, ret) {
						c.report(codeUnnecessaryAwaitInReturn, await.AwaitKeyword())
					}
				}
				return
			}
		}
		on(r, func(c *context, n *ast.ReturnStatement) { check(c, n, n.Expression()) })
		on(r, func(c *context, n *ast.ExpressionFunctionBody) { check(c, n, n.Expression()) })
	})
	define(codeNoopPrimitiveOperations.Name, func(r *registry) {
		stringCall := func(c *context, e ast.Expression) {
			if call, ok := e.(*ast.MethodInvocation); ok && call.RealTarget() != nil &&
				call.MethodName().Name() == "toString" && call.ArgumentList().Arguments().IsEmpty() {
				if _, super := call.RealTarget().(*ast.SuperExpression); !super {
					c.report(codeNoopPrimitiveOperations, call.MethodName())
				}
			}
		}
		on(r, func(c *context, n *ast.AdjacentStrings) {
			for i := 1; i+1 < n.Strings().Len(); i++ {
				if s := n.Strings().At(i).StringValue(); s != nil && *s == "" {
					c.report(codeNoopPrimitiveOperations, n.Strings().At(i))
				}
			}
		})
		on(r, func(c *context, n *ast.InterpolationExpression) { stringCall(c, n.Expression()) })
		on(r, func(c *context, n *ast.MethodInvocation) {
			target := n.RealTarget()
			name := n.MethodName().Name()
			if target == nil || target.StaticType() == nil {
				if fn, ok := n.MethodName().Element().(model.TopLevelFunctionElement); ok &&
					elementInNamedLibrary(fn, "print", "dart.core") && n.ArgumentList().Arguments().Len() == 1 {
					stringCall(c, n.ArgumentList().Arguments().First().ArgumentExpression())
				}
				return
			}
			t := target.StaticType()
			if t.IsDartCoreString() && name == "toString" && c.library.Element.TypeSystem().IsNonNullable(t) ||
				t.IsDartCoreInt() && slices.Contains([]string{"toInt", "round", "ceil", "floor", "truncate"}, name) ||
				t.IsDartCoreDouble() && name == "toDouble" {
				c.report(codeNoopPrimitiveOperations, n.MethodName())
			}
		})
	})
	define(codeAvoidDynamicCalls.Name, func(r *registry) {
		report := func(c *context, e ast.Expression, t model.DartType, function bool) bool {
			if e == nil || t == nil || !dynamicType(t) && !(function && t.IsDartCoreFunction()) {
				return false
			}
			if _, cast := e.UnParenthesized().(*ast.AsExpression); cast {
				return false
			}
			c.report(codeAvoidDynamicCalls, e)
			return true
		}
		receiver := func(c *context, e ast.Expression) bool {
			return e != nil && report(c, e, e.StaticType(), false)
		}
		property := func(c *context, e ast.Expression, name string) {
			switch name {
			case "hashCode", "noSuchMethod", "runtimeType", "toString":
			default:
				receiver(c, e)
			}
		}
		on(r, func(c *context, n *ast.AssignmentExpression) {
			if dynamicType(n.ReadType()) && n.Operator().Type != scanner.TokenTypeQuestionQuestionEq {
				c.report(codeAvoidDynamicCalls, n)
			}
		})
		on(r, func(c *context, n *ast.BinaryExpression) {
			if op := n.Operator(); op.IsUserDefinableOperator() && op.Lexeme() != "==" && op.Lexeme() != "!=" {
				receiver(c, n.LeftOperand())
			}
		})
		on(r, func(c *context, n *ast.FunctionExpressionInvocation) {
			report(c, n.Function(), n.Function().StaticType(), true)
		})
		on(r, func(c *context, n *ast.IndexExpression) { receiver(c, n.RealTarget()) })
		on(r, func(c *context, n *ast.MethodInvocation) {
			name := n.MethodName()
			args := n.ArgumentList().Arguments()
			if n.Target() != nil {
				_, named := args.FirstOrNull().(*ast.NamedArgument)
				if name.Name() == "noSuchMethod" && args.Len() == 1 && !named ||
					name.Name() == "toString" && args.IsEmpty() {
					return
				}
			}
			t := n.StaticInvokeType()
			if target := n.RealTarget(); target != nil {
				if _, cast := target.UnParenthesized().(*ast.AsExpression); cast || receiver(c, target) {
					return
				}
				if _, function := target.StaticType().(model.FunctionType); function && name.Name() == "call" {
					return
				}
			}
			report(c, name, t, true)
		})
		on(r, func(c *context, n *ast.PostfixExpression) {
			if n.Operator().Lexeme() != "!" && !receiver(c, n.Operand()) && dynamicType(n.ReadType()) {
				c.report(codeAvoidDynamicCalls, n)
			}
		})
		on(r, func(c *context, n *ast.PrefixExpression) {
			if !receiver(c, n.Operand()) && dynamicType(n.ReadType()) {
				c.report(codeAvoidDynamicCalls, n)
			}
		})
		on(r, func(c *context, n *ast.PrefixedIdentifier) { property(c, n.Prefix(), n.Identifier().Name()) })
		on(r, func(c *context, n *ast.PropertyAccess) { property(c, n.RealTarget(), n.PropertyName().Name()) })
	})
}

func dartError(e model.Element) bool {
	return elementInNamedLibrary(e, "Error", "dart.core")
}

func nonNullableBool(c *context, t model.DartType) bool {
	return t != nil && t.IsDartCoreBool() && c.library.Element.TypeSystem().IsNonNullable(t)
}

func coreInt(t model.DartType) bool {
	return t != nil && t.IsDartCoreInt()
}

func contextualDouble(e ast.Expression) model.DartType {
	annotation := func(t ast.TypeAnnotation) model.DartType {
		if t == nil {
			return nil
		}
		return t.Type()
	}
	returnType := func(n ast.Node) ast.TypeAnnotation {
		switch p := n.(type) {
		case *ast.FunctionExpression:
			if f, ok := p.Parent().(*ast.FunctionDeclaration); ok {
				return f.ReturnType()
			}
		case *ast.MethodDeclaration:
			return p.ReturnType()
		}
		return nil
	}
	switch p := e.Parent().(type) {
	case *ast.ArgumentList:
		if param := ast.CorrespondingParameter(e); param != nil {
			return param.Type()
		}
	case *ast.NamedArgument:
		if param := ast.ArgumentCorrespondingParameter(p); param != nil {
			return param.Type()
		}
	case *ast.ListLiteral:
		if args := p.TypeArguments(); args != nil && args.Arguments().Len() == 1 {
			return annotation(args.Arguments().First())
		}
	case *ast.ExpressionFunctionBody:
		return annotation(returnType(p.Parent()))
	case *ast.ReturnStatement:
		if body := ancestor[*ast.BlockFunctionBody](p); body != nil {
			return annotation(returnType(body.Parent()))
		}
	case *ast.VariableDeclaration:
		if list, ok := p.Parent().(*ast.VariableDeclarationList); ok {
			return annotation(list.Type())
		}
	}
	return nil
}
