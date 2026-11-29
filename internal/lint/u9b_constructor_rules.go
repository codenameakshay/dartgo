package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func init() {
	define(codeTightenTypeOfInitializingFormals.Name, func(r *registry) {
		onConstructors(r, func(c *context, _ ast.Node, _ model.ConstructorFragmentImpl, list *ast.FormalParameterList, init []ast.ConstructorInitializer) {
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
					if p.IsDeclaring() {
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
		onConstructors(r, func(c *context, _ ast.Node, f model.ConstructorFragmentImpl, list *ast.FormalParameterList, init []ast.ConstructorInitializer) {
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
			for _, m := range members {
				if f, ok := m.(*ast.FieldDeclaration); ok {
					for _, v := range f.Fields().Variables().Slice() {
						if e := v.Initializer(); e != nil {
							ast.Walk(e, visit)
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
