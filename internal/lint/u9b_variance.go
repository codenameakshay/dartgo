package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/flow"
	"github.com/codenameakshay/dartgo/internal/model"
)

type typePosition int

const (
	inputPosition  typePosition = -1
	invariant      typePosition = 0
	outputPosition typePosition = 1
)

type checkTypePosition func(typePosition, *ast.NamedType)

func (check checkTypePosition) visit(pos typePosition, node ast.TypeAnnotation) {
	if node == nil || node.BeginToken().IsSynthetic() {
		return
	}
	switch n := node.(type) {
	case *ast.NamedType:
		if args := n.TypeArguments(); args != nil {
			var formals []model.TypeParameterElement
			switch e := n.Element().(type) {
			case model.ClassElement:
				formals = e.TypeParameters()
			case model.EnumElement:
				formals = e.TypeParameters()
			case model.MixinElement:
				formals = e.TypeParameters()
			case model.TypeAliasElement:
				formals = e.TypeParameters()
			}
			for i, arg := range args.Arguments().Slice() {
				p := pos
				if len(formals) == args.Arguments().Len() {
					if f, ok := formals[i].(interface{ Variance() flow.Variance }); ok {
						v := f.Variance()
						if v.IsContravariant() {
							p = -pos
						} else if !v.IsCovariant() {
							p = invariant
						}
					}
				}
				check.visit(p, arg)
			}
		}
		check(pos, n)
	case *ast.GenericFunctionType:
		check.visit(pos, n.ReturnType())
		check.bounds(n.TypeParameters())
		check.parameters(-pos, n.Parameters())
	case *ast.RecordTypeAnnotation:
		for _, f := range n.PositionalFields().Slice() {
			check.visit(pos, f.Type())
		}
		if fields := n.NamedFields(); fields != nil {
			for _, f := range fields.Fields().Slice() {
				check.visit(pos, f.Type())
			}
		}
	}
}

func (check checkTypePosition) bounds(list *ast.TypeParameterList) {
	if list != nil {
		for _, t := range list.TypeParameters().Slice() {
			check.visit(invariant, t.Bound())
		}
	}
}

func (check checkTypePosition) parameters(pos typePosition, list *ast.FormalParameterList) {
	if list == nil {
		return
	}
	for _, p := range list.Parameters().Slice() {
		check.visit(pos, p.Type())
		if suffix := p.FunctionTypedSuffix(); suffix != nil {
			switch p.(type) {
			case *ast.FieldFormalParameter, *ast.SuperFormalParameter:
				continue
			}
			check.bounds(suffix.TypeParameters())
			check.parameters(-pos, suffix.FormalParameters())
		}
	}
}

func futureOrVoid(c *context) checkTypePosition {
	return func(pos typePosition, n *ast.NamedType) {
		if t := n.Type(); pos != inputPosition && t != nil && t.IsDartAsyncFutureOr() && isVoidType(typeArgument(t, 0)) {
			c.report(codeAvoidFutureorVoid, n)
		}
	}
}

func unsafeVariance(c *context) checkTypePosition {
	return func(pos typePosition, n *ast.NamedType) {
		if pos == outputPosition {
			return
		}
		if t, ok := n.Type().(model.TypeParameterType); ok {
			e := t.Element()
			if legacy, ok := e.(interface{ IsLegacyCovariant() bool }); ok && legacy.IsLegacyCovariant() {
				switch e.EnclosingElement().(type) {
				case model.ClassElement, model.MixinElement, model.EnumElement:
					c.report(codeUnsafeVariance, n)
				}
			}
		}
	}
}

func registerU9bVariance() {
	define(codeUnsafeVariance.Name, func(r *registry) {
		on(r, func(c *context, n *ast.VariableDeclarationList) { unsafeVariance(c).visit(outputPosition, n.Type()) })
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if !n.IsStatic() {
				check := unsafeVariance(c)
				check.visit(outputPosition, n.ReturnType())
				check.bounds(n.TypeParameters())
			}
		})
	})
	define(codeAvoidFutureorVoid.Name, func(r *registry) {
		out := func(c *context, t ast.TypeAnnotation) { futureOrVoid(c).visit(outputPosition, t) }
		on(r, func(c *context, n *ast.TypeParameter) { futureOrVoid(c).visit(invariant, n.Bound()) })
		on(r, func(c *context, n *ast.AsExpression) { out(c, n.Type()) })
		on(r, func(c *context, n *ast.CastPattern) { out(c, n.Type()) })
		on(r, func(c *context, n *ast.ExtendsClause) { out(c, n.Superclass()) })
		on(r, func(c *context, n *ast.ExtensionOnClause) { out(c, n.ExtendedType()) })
		on(r, func(c *context, n *ast.IsExpression) { out(c, n.Type()) })
		on(r, func(c *context, n *ast.ObjectPattern) { out(c, n.Type()) })
		on(r, func(c *context, n *ast.VariableDeclarationList) { out(c, n.Type()) })
		on(r, func(c *context, n *ast.ImplementsClause) {
			for _, t := range n.Interfaces().Slice() {
				out(c, t)
			}
		})
		on(r, func(c *context, n *ast.WithClause) {
			for _, t := range n.MixinTypes().Slice() {
				out(c, t)
			}
		})
		on(r, func(c *context, n *ast.MixinOnClause) {
			for _, t := range n.SuperclassConstraints().Slice() {
				out(c, t)
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			for _, p := range n.FormalParameters().Parameters().Slice() {
				if p, ok := p.(*ast.RegularFormalParameter); ok {
					out(c, p.Type())
				}
			}
		})
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			check := futureOrVoid(c)
			check.visit(outputPosition, n.ReturnType())
			check.parameters(inputPosition, n.FunctionExpression().Parameters())
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			check := futureOrVoid(c)
			check.visit(outputPosition, n.ReturnType())
			check.parameters(inputPosition, n.Parameters())
		})
	})
}
