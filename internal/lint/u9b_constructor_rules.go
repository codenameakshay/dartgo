package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bConstructorRules() {
	define(codeUsePrimaryConstructors.Name, func(r *registry) {
		check := func(c *context, name ast.ClassNamePart, members []ast.ClassMember) {
			if !c.feature(features.FeaturePrimary_constructors) {
				return
			}
			if _, primary := name.(*ast.PrimaryConstructorDeclaration); primary {
				return
			}
			var hasConstructor bool
			var root *ast.ConstructorDeclaration
			for _, m := range members {
				if n, ok := m.(*ast.ConstructorDeclaration); ok {
					if n.ExternalKeyword() != nil {
						return
					}
					hasConstructor = true
					if n.FactoryKeyword() != nil {
						continue
					}
					if init := n.Initializers(); !init.IsEmpty() {
						if redirect, ok := init.Last().(*ast.RedirectingConstructorInvocation); ok && redirect.Element() != nil {
							continue
						}
					}
					if root != nil {
						return
					}
					root = n
				}
			}
			if !hasConstructor {
				c.report(codeUsePrimaryConstructors, name.TypeName())
			} else if root != nil {
				if name := root.Name(); name != nil {
					c.report(codeUsePrimaryConstructors, name)
				} else if id := root.TypeName(); id != nil {
					c.report(codeUsePrimaryConstructors, id)
				} else if k := root.NewKeyword(); k != nil {
					c.report(codeUsePrimaryConstructors, k)
				}
			}
		}
		on(r, func(c *context, n *ast.ClassDeclaration) { check(c, n.NamePart(), n.Body().Members().Slice()) })
		on(r, func(c *context, n *ast.EnumDeclaration) { check(c, n.NamePart(), n.Body().Members().Slice()) })
	})
	define(codePreferAssertsInInitializerLists.Name, func(r *registry) {
		check := func(c *context, e model.ConstructorElement, body ast.FunctionBody) {
			b, ok := body.(*ast.BlockFunctionBody)
			if !ok || e == nil || e.IsFactory() {
				return
			}
			allowed := map[model.Element]bool{}
			for _, p := range e.FormalParameters() {
				if s, ok := p.(model.SuperFormalParameterElement); ok {
					p = s.SuperConstructorParameter()
				}
				if p, ok := p.(model.FieldFormalParameterElement); ok && p.Field() != nil && p.Field().Getter() != nil {
					allowed[p.Field().Getter().BaseElement()] = true
				}
			}
			owners := map[model.Element]bool{}
			var add func(model.InterfaceElement)
			add = func(owner model.InterfaceElement) {
				if owners[owner] {
					return
				}
				owners[owner] = true
				for _, t := range owner.Mixins() {
					add(t.Element().(model.InterfaceElement))
				}
				if super := owner.Supertype(); super != nil {
					add(super.Element().(model.InterfaceElement))
				}
			}
			if owner, ok := e.EnclosingElement().(model.ClassElement); ok {
				add(owner)
			}
			requiresInstance := func(element model.Element) bool {
				switch e := element.(type) {
				case model.MethodElement:
					return !e.IsStatic() && owners[e.EnclosingElement()]
				case model.PropertyAccessorElement:
					return !e.IsStatic() && owners[e.EnclosingElement()] && !allowed[e.BaseElement()]
				}
				return false
			}
			for _, s := range b.Block().Statements().Slice() {
				a, ok := s.(*ast.AssertStatement)
				if !ok {
					break
				}
				needsInstance := false
				ast.Walk(a, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ThisExpression:
						needsInstance = true
					case *ast.SimpleIdentifier:
						needsInstance = needsInstance || requiresInstance(n.Element())
					case interface{ WriteElement() model.Element }:
						needsInstance = needsInstance || requiresInstance(n.WriteElement())
					}
					return !needsInstance
				})
				if !needsInstance {
					c.report(codePreferAssertsInInitializerLists, a.BeginToken())
				}
			}
		}
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if f := n.DeclaredFragment(); f != nil {
				e, _ := f.Element().(model.ConstructorElement)
				check(c, e, n.Body())
			}
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, primary constructor bodies were not checked.
			on(r, func(c *context, n *ast.PrimaryConstructorBody) { check(c, primaryBodyElement(n), n.Body()) })
		}
	})
	define(codeTightenTypeOfInitializingFormals.Name, func(r *registry) {
		onConstructors(r, func(c *context, n ast.Node, _ model.ConstructorFragmentImpl, list *ast.FormalParameterList, init []ast.ConstructorInitializer) {
			if _, primary := n.(*ast.PrimaryConstructorDeclaration); primary && sdkver.Before(3, 12, 0) {
				return
			}
			for _, initializer := range init {
				a, ok := initializer.(*ast.AssertInitializer)
				if !ok || c.library.Element == nil {
					continue
				}
				other, equals := nullComparison(a.Condition(), false)
				id, ok := other.(ast.Identifier)
				if !ok || equals || id.StaticType() == nil || !c.library.Element.TypeSystem().IsNullable(id.StaticType()) {
					continue
				}
				e := expressionReference(id)
				switch p := e.(type) {
				case model.FieldFormalParameterElement:
					// Before Dart 3.12, declaring parameters were also reported.
					if !sdkver.Before(3, 12, 0) && p.IsDeclaring() {
						continue
					}
				case model.SuperFormalParameterElement:
				default:
					continue
				}
				for _, p := range list.Parameters().Slice() {
					if f := p.DeclaredFragment(); f != nil && f.Element() == e {
						c.report(codeTightenTypeOfInitializingFormals, p)
						break
					}
				}
			}
		})
	})
	define(codeMatchingSuperParameters.Name, func(r *registry) {
		onConstructors(r, func(c *context, n ast.Node, f model.ConstructorFragmentImpl, list *ast.FormalParameterList, init []ast.ConstructorInitializer) {
			if _, primary := n.(*ast.PrimaryConstructorDeclaration); primary && sdkver.Before(3, 12, 0) {
				return
			}
			var positional []*ast.SuperFormalParameter
			for _, p := range list.Parameters().Slice() {
				if p, ok := p.(*ast.SuperFormalParameter); ok && p.IsPositional() {
					positional = append(positional, p)
				}
			}
			if len(positional) == 0 || f == nil {
				return
			}
			var super model.ConstructorElement
			for _, initializer := range init {
				if s, ok := initializer.(*ast.SuperConstructorInvocation); ok {
					super = s.Element()
					break
				}
			}
			if super == nil {
				if owner, ok := f.Element().EnclosingElement().(model.ClassElement); ok && owner.Supertype() != nil {
					super = owner.Supertype().Element().(model.InterfaceElement).UnnamedConstructor()
				}
			}
			if super == nil {
				return
			}
			var params []model.FormalParameterElement
			for _, p := range super.FormalParameters() {
				if p.IsPositional() {
					params = append(params, p)
				}
			}
			if len(params) < len(positional) {
				return
			}
			for i, p := range positional {
				if name := params[i].Name(); name != nil && p.Name().Lexeme() != *name {
					c.report(codeMatchingSuperParameters, p, p.Name().Lexeme(), *name)
				}
			}
		})
	})
	define(codeAvoidUnusedConstructorParameters.Name, func(r *registry) {
		onConstructors(r, func(c *context, n ast.Node, _ model.ConstructorFragmentImpl, list *ast.FormalParameterList, init []ast.ConstructorInitializer) {
			var body ast.FunctionBody
			var members []ast.ClassMember
			switch n := n.(type) {
			case *ast.ConstructorDeclaration:
				if augmented(n) || n.RedirectedConstructor() != nil || n.ExternalKeyword() != nil {
					return
				}
				body = n.Body()
			case *ast.PrimaryConstructorDeclaration:
				if sdkver.Before(3, 12, 0) {
					return
				}
				if b := n.Body(); b != nil {
					body = b.Body()
				}
				switch p := n.Parent().(type) {
				case *ast.ClassDeclaration:
					members = p.Body().Members().Slice()
				case *ast.EnumDeclaration:
					members = p.Body().Members().Slice()
				case *ast.ExtensionTypeDeclaration:
					members = p.Body().Members().Slice()
				}
			}
			unused := map[model.Element]bool{}
			for _, p := range list.Parameters().Slice() {
				if f := p.DeclaredFragment(); f != nil && p.Name() != nil && !underscores(p.Name().Lexeme()) {
					e := f.Element()
					switch e.(type) {
					case model.FieldFormalParameterElement, model.SuperFormalParameterElement:
					default:
						if !e.Metadata().HasDeprecated() {
							unused[e] = true
						}
					}
				}
			}
			if len(unused) == 0 {
				return
			}
			visit := func(n ast.Node) bool {
				if id, ok := n.(*ast.SimpleIdentifier); ok {
					delete(unused, id.Element())
				}
				return len(unused) > 0
			}
			if body != nil {
				ast.Walk(body, visit)
			}
			for _, i := range init {
				ast.Walk(i, visit)
			}
			// Before Dart 3.13, field initializers were not searched for primary constructor parameter uses.
			if !sdkver.Before(3, 13, 0) {
				for _, m := range members {
					if f, ok := m.(*ast.FieldDeclaration); ok {
						for _, v := range f.Fields().Variables().Slice() {
							if e := v.Initializer(); e != nil {
								ast.Walk(e, visit)
							}
						}
					}
				}
			}
			for _, p := range list.Parameters().Slice() {
				if f := p.DeclaredFragment(); f != nil && unused[f.Element()] {
					c.report(codeAvoidUnusedConstructorParameters, p, p.Name().Lexeme())
				}
			}
		})
	})
	defineNode(codeUseDeclaringParameters, func(c *context, n *ast.PrimaryConstructorDeclaration) {
		for _, p := range n.FormalParameters().Parameters().Slice() {
			if p.Name() == nil || p.DeclaredFragment() == nil {
				continue
			}
			e := p.DeclaredFragment().Element().(model.FormalParameterElement)
			switch p := p.(type) {
			case *ast.FieldFormalParameter:
				if e, ok := e.(model.FieldFormalParameterElement); ok && e.Field() != nil && (p.Type() == nil || e.Field().Type().Equal(e.Type())) {
					c.report(codeUseDeclaringParameters, p.Name())
				}
			case *ast.RegularFormalParameter:
				if p.ConstFinalOrVarKeyword() == nil && n.Body() != nil && declaringAssignment(n.Body(), e) {
					c.report(codeUseDeclaringParameters, p.Name())
				}
			}
		}
	})
}

func declaringAssignment(body *ast.PrimaryConstructorBody, p model.FormalParameterElement) bool {
	matches := func(e model.Element, expr ast.Expression) bool {
		id, isID := expr.(*ast.SimpleIdentifier)
		f, isField := canonical(e).(model.FieldElement)
		if !isID || id.Element() != p || !isField || f.Name() == nil || p.Name() == nil || !f.Type().Equal(p.Type()) {
			return false
		}
		a, b := *p.Name(), *f.Name()
		return a == b || strings.TrimPrefix(a, "_") == b || a == strings.TrimPrefix(b, "_")
	}
	for _, i := range body.Initializers().Slice() {
		if field, ok := i.(*ast.ConstructorFieldInitializer); ok && matches(field.FieldName().Element(), field.Expression()) {
			return true
		}
	}
	if b, ok := body.Body().(*ast.BlockFunctionBody); ok {
		for _, s := range b.Block().Statements().Slice() {
			if s, ok := s.(*ast.ExpressionStatement); ok {
				if a, ok := s.Expression().(*ast.AssignmentExpression); ok && matches(a.WriteElement(), a.RightHandSide()) {
					return true
				}
			}
		}
	}
	return false
}
