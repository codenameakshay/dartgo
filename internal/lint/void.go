package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerVoid() {
	define(codeVoidChecks.Name, func(r *registry) {
		on(r, func(c *context, n *ast.AssignedVariablePattern) {
			if e, ok := n.Element().(model.VariableElement); ok {
				checkVoid(c, e.Type(), n.MatchedValueType(), n, nil)
			}
		})
		on(r, func(c *context, n *ast.AssignmentExpression) {
			e := n.RightHandSide()
			checkVoid(c, n.WriteType(), e.StaticType(), n, e)
		})
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			if n.ConstructorName().Element() != nil {
				checkVoidArguments(c, n.ArgumentList())
			}
		})
		on(r, func(c *context, n *ast.MethodInvocation) {
			if _, ok := n.StaticInvokeType().(model.FunctionType); ok {
				checkVoidArguments(c, n.ArgumentList())
			}
		})
		on(r, func(c *context, n *ast.ReturnStatement) {
			e := n.Expression()
			if e == nil {
				return
			}
			for p := n.Parent(); p != nil; p = p.Parent() {
				switch p := p.(type) {
				case *ast.FunctionExpression:
					if t, ok := p.StaticType().(model.FunctionType); ok {
						checkVoid(c, t.ReturnType(), e.StaticType(), n, e)
					}
					return
				case *ast.MethodDeclaration:
					if f := p.DeclaredFragment(); f != nil {
						checkVoid(c, f.Element().(model.ExecutableElement).ReturnType(), e.StaticType(), n, e)
					}
					return
				case *ast.FunctionDeclaration:
					if f := p.DeclaredFragment(); f != nil {
						checkVoid(c, f.Element().(model.ExecutableElement).ReturnType(), e.StaticType(), n, e)
					}
					return
				}
			}
		})
	})
}

func checkVoidArguments(c *context, args *ast.ArgumentList) {
	for _, arg := range args.Arguments().Slice() {
		if p := ast.ArgumentCorrespondingParameter(arg); p != nil {
			e := arg.ArgumentExpression()
			checkVoid(c, p.Type(), e.StaticType(), e, e)
		}
	}
}

func acceptableVoid(t model.DartType, futureOr bool) bool {
	if t == nil {
		return false
	}
	if isVoidType(t) || t.IsDartCoreNull() {
		return true
	}
	if _, ok := t.(model.NeverTypeImpl); ok {
		return true
	}
	if _, dynamic := t.(model.DynamicType); futureOr && (dynamic || t.IsDartAsyncFutureOr()) {
		return true
	}
	if ft, ok := t.(model.InterfaceType); ok && t.IsDartAsyncFuture() && len(ft.TypeArguments()) != 0 {
		return acceptableVoid(ft.TypeArguments()[0], futureOr)
	}
	return false
}

func isVoidType(t model.DartType) bool {
	_, ok := t.(model.VoidType)
	return ok
}

func checkVoid(c *context, expected, actual model.DartType, node ast.Node, checked ast.Expression) {
	if expected == nil || actual == nil {
		return
	}
	if isVoidType(expected) {
		_, dynamic := actual.(model.DynamicType)
		if _, ok := node.(*ast.ReturnStatement); ok && !dynamic {
			return
		}
		if !acceptableVoid(actual, false) {
			c.report(codeVoidChecks, node)
			return
		}
	}
	if ft, ok := expected.(model.FutureOrTypeImpl); ok && isVoidType(ft.TypeArgument()) && !acceptableVoid(actual, true) {
		c.report(codeVoidChecks, node)
		return
	}
	if fn, ok := checked.(*ast.FunctionExpression); ok {
		if _, expr := fn.Body().(*ast.ExpressionFunctionBody); expr {
			return
		}
		want, w := expected.(model.FunctionType)
		got, g := actual.(model.FunctionType)
		if w && g {
			checkVoid(c, want.ReturnType(), got.ReturnType(), node, checked)
		}
	}
}
