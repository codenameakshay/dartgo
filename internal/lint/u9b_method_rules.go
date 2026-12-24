package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerU9bMethodRules() {
	defineNode(codeUseSettersToChangeProperties, func(c *context, n *ast.MethodDeclaration) {
		if n.IsSetter() || n.IsGetter() || hasOverride(n) || n.Parameters() == nil || n.Parameters().Parameters().Len() != 1 ||
			!isVoidType(annotationType(n.ReturnType())) {
			return
		}
		if e, ok := oneStatementExpression(n.Body()).(*ast.AssignmentExpression); ok && e.Operator().Lexeme() == "=" {
			f := n.Parameters().Parameters().First().DeclaredFragment()
			if _, field := canonical(e.WriteElement()).(model.FieldElement); field && f != nil &&
				canonical(expressionReference(e.RightHandSide())) == f.Element() {
				c.report(codeUseSettersToChangeProperties, n.Name())
			}
		}
	})
	defineNode(codePreferConstructorsOverStaticMethods, func(c *context, n *ast.MethodDeclaration) {
		if !n.IsStatic() || n.TypeParameters() != nil || n.DeclaredFragment() == nil {
			return
		}
		t := annotationType(n.ReturnType())
		if t == nil {
			return
		}
		owner, ok := n.DeclaredFragment().Element().EnclosingElement().(model.InterfaceElement)
		if !ok || len(owner.TypeParameters()) > 0 || !t.Equal(owner.ThisType()) {
			return
		}
		switch owner.(type) {
		case model.ClassElement, model.ExtensionTypeElement:
		default:
			return
		}
		found := false
		ast.Walk(n.Body(), func(n ast.Node) bool {
			if i, ok := n.(*ast.InstanceCreationExpression); ok {
				found = t.Equal(i.StaticType())
				return !found
			}
			return true
		})
		if found {
			c.report(codePreferConstructorsOverStaticMethods, n.Name())
		}
	})
	defineNode(codeAvoidReturningThis, func(c *context, n *ast.MethodDeclaration) {
		if n.IsOperator() || n.DeclaredFragment() == nil || hasOverride(n) {
			return
		}
		e := n.DeclaredFragment().Element()
		switch e.EnclosingElement().(type) {
		case model.ClassElement, model.EnumElement, model.MixinElement:
		default:
			return
		}
		if t, ok := executableReturnType(n.DeclaredFragment()).(model.InterfaceType); !ok || t.Element() != e.EnclosingElement() {
			return
		}
		switch b := n.Body().(type) {
		case *ast.ExpressionFunctionBody:
			if _, self := b.Expression().(*ast.ThisExpression); self {
				c.report(codeAvoidReturningThis, n.Name())
			}
		case *ast.BlockFunctionBody:
			var first ast.Expression
			valid := true
			ast.Walk(b, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FunctionExpression:
					return false
				case *ast.ReturnStatement:
					if _, self := n.Expression().(*ast.ThisExpression); !self {
						valid = false
					} else if first == nil {
						first = n.Expression()
					}
				}
				return valid
			})
			if valid && first != nil {
				c.report(codeAvoidReturningThis, first)
			}
		}
	})
	define(codeNoRuntimetypeTostring.Name, func(r *registry) {
		on(r, func(c *context, n *ast.MethodInvocation) {
			if n.MethodName().Name() == "toString" && runtimeTypeAccess(n.RealTarget()) && !runtimeTypeException(n) {
				c.report(codeNoRuntimetypeTostring, n.MethodName())
			}
		})
		on(r, func(c *context, n *ast.InterpolationExpression) {
			if runtimeTypeAccess(n.Expression()) && !runtimeTypeException(n) {
				c.report(codeNoRuntimetypeTostring, n.Expression())
			}
		})
	})
	define(codeAvoidTypeToString.Name, func(r *registry) {
		check := func(c *context, n *ast.SimpleIdentifier, target ast.Expression, use ast.Node) {
			if n.Name() != "toString" || n.Element() == nil || c.library.Element == nil {
				return
			}
			owner, ok := n.Element().EnclosingElement().(model.ClassElement)
			if !ok || !owner.IsDartCoreObject() {
				return
			}
			var t model.DartType
			if target != nil {
				t, _ = target.StaticType().(model.InterfaceType)
			}
			if t == nil {
				for parent := use.Parent(); parent != nil; parent = parent.Parent() {
					switch p := parent.(type) {
					case *ast.ClassDeclaration:
						if f := p.DeclaredFragment(); f != nil {
							t = f.Element().(model.InterfaceElement).ThisType()
						}
					case *ast.MixinDeclaration:
						if f := p.DeclaredFragment(); f != nil {
							t = f.Element().(model.InterfaceElement).ThisType()
						}
					case *ast.ExtensionDeclaration:
						if clause := p.OnClause(); clause != nil {
							t, _ = clause.ExtendedType().Type().(model.InterfaceType)
						}
					default:
						continue
					}
					break
				}
			}
			if t != nil && c.library.Element.TypeSystem().IsSubtypeOf(t, c.library.Element.TypeProvider().TypeType()) {
				c.report(codeAvoidTypeToString, n)
			}
		}
		on(r, func(c *context, n *ast.MethodInvocation) { check(c, n.MethodName(), n.RealTarget(), n) })
		on(r, func(c *context, n *ast.ArgumentList) {
			for _, a := range n.Arguments().Slice() {
				switch e := a.ArgumentExpression().(type) {
				case *ast.SimpleIdentifier:
					check(c, e, nil, n)
				case *ast.PrefixedIdentifier:
					if _, iface := e.Prefix().StaticType().(model.InterfaceType); iface {
						check(c, e.Identifier(), e.Prefix(), n)
					}
				case *ast.PropertyAccess:
					check(c, e.PropertyName(), e.RealTarget(), n)
				}
			}
		})
	})
}

func hasOverride(n *ast.MethodDeclaration) bool {
	f := n.DeclaredFragment()
	if f == nil {
		return false
	}
	switch overriddenMember(f.Element()).(type) {
	case model.GetterElement:
		return n.IsGetter()
	case model.SetterElement:
		return n.IsSetter()
	case model.MethodElement:
		return !n.IsGetter() && !n.IsSetter()
	}
	return false
}

func oneStatementExpression(body ast.FunctionBody) ast.Expression {
	switch n := body.(type) {
	case *ast.ExpressionFunctionBody:
		return n.Expression()
	case *ast.BlockFunctionBody:
		if s := n.Block().Statements(); s.Len() == 1 {
			if expr, ok := s.First().(*ast.ExpressionStatement); ok {
				return expr.Expression()
			}
		}
	}
	return nil
}

func runtimeTypeAccess(e ast.Expression) bool {
	switch e := e.(type) {
	case *ast.PropertyAccess:
		if e.PropertyName().Name() == "runtimeType" {
			switch e.Target().(type) {
			case *ast.ThisExpression, *ast.SuperExpression:
				return true
			}
		}
	case *ast.SimpleIdentifier:
		_, getter := e.Element().(model.GetterElement)
		return getter && e.Name() == "runtimeType"
	}
	return false
}

func runtimeTypeException(n ast.Node) bool {
	for ; n != nil; n = n.Parent() {
		switch p := n.(type) {
		case *ast.AssertInitializer, *ast.AssertStatement, *ast.ThrowExpression, *ast.CatchClause, *ast.MixinDeclaration:
			return true
		case *ast.ClassDeclaration:
			if p.AbstractKeyword() != nil {
				return true
			}
		case *ast.ExtensionDeclaration:
			if p.OnClause() != nil {
				if t, ok := p.OnClause().ExtendedType().Type().(model.InterfaceType); ok {
					e, cls := t.Element().(model.ClassElement)
					return !cls || e.IsAbstract()
				}
			}
		}
	}
	return false
}
