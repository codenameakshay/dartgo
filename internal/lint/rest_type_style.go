package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerRestTypeStyle() {
	defineNode(codeAvoidTypesOnClosureParameters, func(c *context, n *ast.FunctionExpression) {
		if _, ok := contextType(n).(model.FunctionType); !ok || n.Parameters() == nil {
			return
		}
		for _, p := range n.Parameters().Parameters().Slice() {
			if p.FunctionTypedSuffix() != nil {
				c.report(codeAvoidTypesOnClosureParameters, p)
			} else if t, ok := p.Type().(*ast.NamedType); ok && !dynamicType(t.Type()) {
				c.report(codeAvoidTypesOnClosureParameters, t)
			}
		}
	})
	defineOmitLocalTypes(codeOmitLocalVariableTypes, false)
	defineOmitLocalTypes(codeOmitObviousLocalVariableTypes, true)
	define(codeOmitObviousPropertyTypes.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FieldDeclaration) {
			checkOmitVariableTypes(c, n.Fields(), codeOmitObviousPropertyTypes, true)
		})
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) {
			checkOmitVariableTypes(c, n.Variables(), codeOmitObviousPropertyTypes, true)
		})
	})
}

func defineOmitLocalTypes(code *diagnostic.Code, obvious bool) {
	define(code.Name, func(r *registry) {
		on(r, func(c *context, n *ast.VariableDeclarationStatement) {
			checkOmitVariableTypes(c, n.Variables(), code, obvious)
		})
		on(r, func(c *context, n *ast.ForStatement) {
			switch p := n.ForLoopParts().(type) {
			case *ast.ForPartsWithDeclarations:
				checkOmitVariableTypes(c, p.Variables(), code, obvious)
			case *ast.ForEachPartsWithDeclaration:
				node := p.LoopVariable().Type()
				t := annotationType(node)
				if t == nil || dynamicType(t) {
					return
				}
				iter := p.Iterable()
				var iterable model.InterfaceType
				if obvious {
					if !obviousType(c, iter) {
						return
					}
					iterable = obviousInterface(iter.StaticType(), model.DartType.IsDartCoreIterable)
				} else if it, ok := iter.StaticType().(model.InterfaceType); ok && c.library.Element != nil {
					iterable = it.AsInstanceOf(c.library.Element.TypeProvider().IterableElement())
				}
				if elem := typeArgument(iterable, 0); elem != nil && elem.Equal(t) {
					c.report(code, node)
				}
			}
		})
	})
}

func checkOmitVariableTypes(c *context, n *ast.VariableDeclarationList, code *diagnostic.Code, obvious bool) {
	t := annotationType(n.Type())
	if t == nil || t.IsDartCoreNull() || !obvious && dynamicType(t) {
		return
	}
	for _, v := range n.Variables().Slice() {
		e := v.Initializer()
		if e == nil || e.StaticType() == nil || !e.StaticType().Equal(t) {
			return
		}
		if obvious {
			if !obviousType(c, e) {
				return
			}
		} else {
			if _, integer := e.(*ast.IntegerLiteral); integer && !t.IsDartCoreInt() {
				return
			}
			if dependsOnDeclaredType(e) {
				return
			}
		}
	}
	c.report(code, n.Type())
}

func dependsOnDeclaredType(e ast.Expression) bool {
	call, ok := e.(*ast.MethodInvocation)
	if !ok || call.TypeArguments() != nil {
		return false
	}
	switch f := call.MethodName().Element().(type) {
	case model.LocalFunctionElement:
		_, ok = f.ReturnType().(model.TypeParameterType)
	case model.TopLevelFunctionElement:
		_, ok = f.ReturnType().(model.TypeParameterType)
	default:
		return false
	}
	return ok
}
