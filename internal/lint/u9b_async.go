package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bAsync() {
	define(codeAsyncReturnWithNoAwait.Name, func(r *registry) {
		check := func(c *context, body ast.FunctionBody, value ast.Expression, at *scanner.Token) {
			if body == nil || value == nil || !body.IsAsynchronous() || body.IsGenerator() || c.library.Element == nil {
				return
			}
			t := value.StaticType()
			p, ts := c.library.Element.TypeProvider(), c.library.Element.TypeSystem()
			if !futureLike(t, p, true) {
				return
			}
			if ret := lintBodyReturnType(body); ret != nil && ts.IsAssignableTo(t, p.FutureOrType(ts.FutureValueType(ret)), false) {
				c.report(codeAsyncReturnWithNoAwait, at)
			}
		}
		on(r, func(c *context, n *ast.ReturnStatement) {
			for parent := n.Parent(); parent != nil; parent = parent.Parent() {
				switch p := parent.(type) {
				case ast.FunctionBody:
					check(c, p, n.Expression(), n.ReturnKeyword())
					return
				case *ast.Block:
					if t, ok := p.Parent().(*ast.TryStatement); ok && t.Body() == p {
						return
					}
				}
			}
		})
		on(r, func(c *context, n *ast.ExpressionFunctionBody) { check(c, n, n.Expression(), n.FunctionDefinition()) })
	})
	for _, code := range []*diagnostic.Code{codeDiscardedFutures, codeUnawaitedFutures} {
		define(code.Name, func(r *registry) {
			async := code == codeUnawaitedFutures
			check := func(c *context, e ast.Expression, stmt bool) {
				body := ancestor[ast.FunctionBody](e)
				if body == nil || body.IsAsynchronous() != async || c.library.Element == nil {
					return
				}
				t := e.StaticType()
				// Before Dart 3.14, unawaited_futures only matched interface types implementing Future
				// (ignoring FutureOr and type parameter bounds).
				var match bool
				if async && sdkver.Before(3, 14, 0) {
					match = isOrImplementsFuture(t, false)
				} else {
					match = futureLike(t, c.library.Element.TypeProvider(), true)
				}
				if !match || awaitNotRequired(e) {
					return
				}

				var at ast.Node = e
				switch e := e.(type) {
				case *ast.AssignmentExpression:
					return
				case *ast.AwaitExpression:
					if stmt {
						return
					}
				case *ast.MethodInvocation:
					if method := e.MethodName().Element(); stmt && e.MethodName().Name() == "putIfAbsent" && method != nil {
						if owner, ok := method.EnclosingElement().(model.ClassElement); ok && elementInNamedLibrary(owner, "Map", "dart.core") {
							return
						}
					}
					at = e.MethodName()
				case *ast.InstanceCreationExpression:
					ctor := e.ConstructorName()
					if stmt && e.StaticType().IsDartAsyncFuture() && ctor.Name() != nil && ctor.Name().Name() == "delayed" &&
						e.ArgumentList().Arguments().Len() == 2 {
						return
					}
					at = ctor
				case *ast.FunctionExpressionInvocation:
					at = e.Function()
				case *ast.PrefixedIdentifier:
					at = e.Identifier()
				case *ast.PropertyAccess:
					at = e.PropertyName()
				}
				reportCode := code
				if !sdkver.Before(3, 14, 0) && t.IsDartAsyncFutureOr() {
					if async {
						reportCode = codeUnawaitedFutureOr
					} else {
						reportCode = codeDiscardedFutureOr
					}
				}
				c.report(reportCode, at)
			}
			on(r, func(c *context, n *ast.ExpressionStatement) { check(c, n.Expression(), true) })
			on(r, func(c *context, n *ast.InterpolationExpression) { check(c, n.Expression(), false) })
			on(r, func(c *context, n *ast.CascadeExpression) {
				for _, e := range n.CascadeSections().Slice() {
					check(c, e, false)
				}
			})
		})
	}
	defineNode(codeUnnecessaryUnawaited, func(c *context, n *ast.MethodInvocation) {
		args := n.ArgumentList().Arguments()
		if n.Target() == nil && args.Len() == 1 && elementInNamedLibrary(n.MethodName().Element(), "unawaited", "dart.async") {
			e := futureExpressionElement(args.First().ArgumentExpression().UnParenthesized())
			if hasAwaitNotRequired(e) {
				c.report(codeUnnecessaryUnawaited, n.MethodName())
			}
		}
	})
	define(codeUnnecessaryAsync.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionExpression) {
			var t model.DartType
			if decl, ok := n.Parent().(*ast.FunctionDeclaration); ok {
				t = executableReturnType(decl.DeclaredFragment())
			} else if body, ok := n.Body().BodyContext().(interface{ ImposedType() model.TypeImpl }); ok {
				t = body.ImposedType()
			}
			checkUnnecessaryAsync(c, n.Body(), t)
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			checkUnnecessaryAsync(c, n.Body(), executableReturnType(n.DeclaredFragment()))
		})
	})
}

func isOrImplementsFuture(t model.DartType, futureOr bool) bool {
	it, ok := t.(model.InterfaceType)
	if !ok {
		return false
	}
	if it.IsDartAsyncFuture() || futureOr && it.IsDartAsyncFutureOr() {
		return true
	}
	for _, super := range it.Element().(model.InterfaceElement).AllSupertypes() {
		if super.IsDartAsyncFuture() {
			return true
		}
	}
	return false
}

func futureLike(t model.DartType, p model.TypeProvider, futureOr bool) bool {
	if t == nil {
		return false
	}
	if sdkver.Before(3, 13, 0) {
		// Before Dart 3.13, only direct Future/FutureOr and interface supertypes matched (not type parameter bounds).
		return isOrImplementsFuture(t, futureOr)
	}
	return t.AsInstanceOf(p.FutureElement()) != nil || futureOr && t.AsInstanceOf(p.FutureOrElement()) != nil
}

func lintBodyReturnType(body ast.FunctionBody) model.DartType {
	switch n := body.Parent().(type) {
	case *ast.MethodDeclaration:
		return executableReturnType(n.DeclaredFragment())
	case *ast.FunctionExpression:
		return executableReturnType(n.DeclaredFragment())
	}
	return nil
}

func futureExpressionElement(e ast.Expression) model.Element {
	switch n := e.(type) {
	case *ast.MethodInvocation:
		return n.MethodName().Element()
	case *ast.PropertyAccess:
		return n.PropertyName().Element()
	case *ast.BinaryExpression:
		return n.Element()
	case *ast.PrefixExpression:
		return n.Element()
	default:
		return elementOf(n)
	}
}

func awaitNotRequired(e ast.Expression) bool {
	if !sdkver.Before(3, 12, 0) {
		if n, ok := e.(*ast.FunctionExpressionInvocation); ok {
			if t := n.Function().StaticType(); t != nil && t.Alias() != nil && t.Alias().Element().Metadata().HasAwaitNotRequired() {
				return true
			}
		}
	}
	if _, simple := e.(*ast.SimpleIdentifier); simple {
		return false
	}
	element := futureExpressionElement(e)
	if element == nil {
		return false
	}
	if hasAwaitNotRequired(element) {
		return true
	}
	if owner, ok := element.EnclosingElement().(model.InterfaceElement); ok && element.Name() != nil {
		name := model.Name_forElement(element)
		if name != nil {
			for _, member := range owner.GetOverridden(name) {
				if hasAwaitNotRequired(member) {
					return true
				}
			}
		}
	}
	return false
}

func hasAwaitNotRequired(element model.Element) bool {
	if element == nil {
		return false
	}
	if element.Metadata().HasAwaitNotRequired() {
		return true
	}
	if getter, ok := element.(model.PropertyAccessorElement); ok && getter.Variable() != nil {
		return getter.Variable().Metadata().HasAwaitNotRequired()
	}
	return false
}

func checkUnnecessaryAsync(c *context, body ast.FunctionBody, t model.DartType) {
	ctx, ok := body.BodyContext().(interface{ MayCompleteNormally() bool })
	if !ok || !body.IsAsynchronous() || body.IsGenerator() || c.library.Element == nil {
		return
	}
	hasAwait, onlyFutures := false, true
	check := func(e ast.Expression) {
		if e == nil {
			onlyFutures = false
			return
		}
		t, ok := e.StaticType().(model.InterfaceType)
		if !ok || t.NullabilitySuffix() != model.NullabilitySuffix_none ||
			!futureLike(t, c.library.Element.TypeProvider(), false) {
			onlyFutures = false
		}
	}
	ast.Walk(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FunctionExpression:
			return false
		case *ast.AwaitExpression:
			hasAwait = true
		case *ast.ForStatement:
			hasAwait = hasAwait || n.AwaitKeyword() != nil
		case *ast.ForElement:
			hasAwait = hasAwait || n.AwaitKeyword() != nil
		case *ast.ReturnStatement:
			check(n.Expression())
		case *ast.ExpressionFunctionBody:
			check(n.Expression())
		}
		return !hasAwait
	})
	if !hasAwait && (t == nil || isVoidType(t) || !sdkver.Before(3, 13, 0) && (dynamicType(t) || t.IsDartCoreObject()) || t.IsDartAsyncFutureOr() ||
		t.IsDartAsyncFuture() && !ctx.MayCompleteNormally() && onlyFutures) {
		c.report(codeUnnecessaryAsync, body.Keyword())
	}
}
