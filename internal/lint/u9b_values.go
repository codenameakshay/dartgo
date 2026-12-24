package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerU9bValues() {
	defineNode(codeAvoidRedundantArgumentValues, func(c *context, n *ast.ArgumentList) {
		if verify.ComputeConstantValue == nil {
			return
		}
		var redirect model.ConstructorElement
		var ctor model.ConstructorElement
		switch owner := n.Parent().(type) {
		case *ast.MethodInvocation, *ast.FunctionExpressionInvocation, *ast.DotShorthandInvocation:
		case *ast.InstanceCreationExpression:
			ctor = owner.ConstructorName().Element()
		case *ast.DotShorthandConstructorInvocation:
			ctor = owner.Element()
		case *ast.Annotation:
			ctor, _ = owner.Element().(model.ConstructorElement)
		case *ast.EnumConstantArguments:
			if decl, ok := owner.Parent().(*ast.EnumConstantDeclaration); ok {
				ctor = decl.ConstructorElement()
			}
		default:
			return
		}
		if ctor != nil && ctor.IsFactory() {
			seen := map[model.Element]bool{ctor.BaseElement(): true}
			for e := ctor.RedirectedConstructor(); e != nil; e = e.RedirectedConstructor() {
				if seen[e.BaseElement()] {
					return
				}
				seen[e.BaseElement()] = true
				redirect = e
			}
		}
		args := n.Arguments().Slice()
		for i := len(args) - 1; i >= 0; i-- {
			a := args[i]
			var p model.FormalParameterElement = ast.ArgumentCorrespondingParameter(a)
			if redirect != nil {
				p = redirectedArgumentParameter(redirect.FormalParameters(), args, i)
			}
			if p == nil {
				continue
			}
			value, known := p.ComputeConstantValue().(knownConstant)
			if p.IsOptional() && !p.IsRequired() && !p.Metadata().HasRequired() && known && value.HasKnownValue() {
				e := a.ArgumentExpression()
				if r := verify.ComputeConstantValue(e); r != nil {
					if actual, ok := r.Value().(knownConstant); ok && actual.HasKnownValue() && actual.Equal(value) {
						c.report(codeAvoidRedundantArgumentValues, e)
					}
				}
			}
			if p.IsOptionalPositional() {
				return
			}
		}
	})
	define(codeUseNamedConstants.Name, func(r *registry) {
		check := func(c *context, n ast.Expression, constant bool) {
			if !constant || c.library.Element == nil || verify.ComputeConstantValue == nil {
				return
			}
			t, ok := n.StaticType().(model.InterfaceType)
			if !ok {
				return
			}
			owner, ok := t.Element().(model.InterfaceElement)
			if !ok {
				return
			}
			switch owner.(type) {
			case model.ClassElement, model.ExtensionTypeElement:
			default:
				return
			}
			if v := ancestor[*ast.VariableDeclaration](n); v != nil && v.DeclaredFragment() != nil &&
				v.DeclaredFragment().Element().EnclosingElement() == owner {
				return
			}
			for _, field := range owner.Fields() {
				if !field.IsStatic() || !field.IsConst() || !field.IsAccessibleIn(c.library.Element) {
					continue
				}
				if r := verify.ComputeConstantValue(n); r != nil {
					if value, ok := r.Value().(knownConstant); ok && value.Equal(field.ComputeConstantValue()) {
						c.report(codeUseNamedConstants, n, owner.DisplayName()+"."+field.DisplayName())
						return
					}
				}
			}
		}
		on(r, func(c *context, n *ast.InstanceCreationExpression) { check(c, n, n.IsConst()) })
		on(r, func(c *context, n *ast.DotShorthandConstructorInvocation) { check(c, n, n.IsConst()) })
	})
	define(codeUnnecessaryNullAwareOperatorOnExtensionOnNullable.Name, func(r *registry) {
		check := func(c *context, target ast.Expression, e model.Element, op *scanner.Token) {
			if target == nil || op == nil || e == nil || c.library.Element == nil {
				return
			}
			if _, override := target.(*ast.ExtensionOverride); !override {
				if t := target.StaticType(); t == nil || t.NullabilitySuffix() != model.NullabilitySuffix_question {
					return
				}
			}
			if ext, ok := e.EnclosingElement().(model.ExtensionElement); ok && c.library.Element.TypeSystem().IsNullable(ext.ExtendedType()) {
				c.report(codeUnnecessaryNullAwareOperatorOnExtensionOnNullable, op)
			}
		}
		on(r, func(c *context, n *ast.MethodInvocation) {
			if n.IsNullAware() {
				check(c, n.RealTarget(), n.MethodName().Element(), n.Operator())
			}
		})
		on(r, func(c *context, n *ast.IndexExpression) {
			if n.IsNullAware() {
				var e model.Element = n.Element()
				if n.InSetterContext() {
					if a := ancestor[*ast.AssignmentExpression](n); a != nil {
						e = a.WriteElement()
					}
				}
				check(c, n.RealTarget(), e, n.Question())
			}
		})
		on(r, func(c *context, n *ast.PropertyAccess) {
			if n.IsNullAware() {
				e := n.PropertyName().Element()
				for p := n.Parent(); p != nil; p = p.Parent() {
					if _, wrapper := p.(*ast.ParenthesizedExpression); wrapper {
						continue
					}
					if a, ok := p.(*ast.AssignmentExpression); ok {
						e = a.WriteElement()
					}
					break
				}
				check(c, n.RealTarget(), e, n.Operator())
			}
		})
	})
}

func redirectedArgumentParameter(params []model.FormalParameterElement, args []ast.Argument, i int) model.FormalParameterElement {
	if named, ok := args[i].(*ast.NamedArgument); ok {
		for _, p := range params {
			if p.IsNamed() && p.DisplayName() == named.Name().Lexeme() {
				return p
			}
		}
		return nil
	}
	pos := -1
	for _, a := range args[:i+1] {
		if _, named := a.(*ast.NamedArgument); !named {
			pos++
		}
	}
	if pos >= 0 && pos < len(params) && params[pos].IsPositional() {
		return params[pos]
	}
	return nil
}
