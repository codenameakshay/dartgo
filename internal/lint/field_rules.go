package lint

import (
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerFieldRules() {
	defineNode(codeAvoidRenamingMethodParameters, func(c *context, n *ast.MethodDeclaration) {
		s := c.library.Files[0].State
		if s == nil || s.Package == nil || !project.Within(filepath.Join(s.Package.Root, "lib"), s.Path) ||
			n.IsStatic() || n.DocumentationComment() != nil || n.Parameters() == nil || n.DeclaredFragment() == nil {
			return
		}
		fr := n.DeclaredFragment()
		var inherited []model.FormalParameterElement
		if previous := fr.PreviousFragment(); previous != nil {
			if !augmented(n) {
				return
			}
			if f, ok := previous.(model.ExecutableFragment); ok {
				for _, p := range f.FormalParameters() {
					if e, ok := p.Element().(model.FormalParameterElement); ok {
						inherited = append(inherited, e)
					}
				}
			}
		} else {
			owner, ok := fr.Element().EnclosingElement().(model.InterfaceElement)
			if !ok || owner.IsPrivate() {
				return
			}
			uri := owner.Library().Uri()
			if m := owner.GetInheritedConcreteMember(model.NewName(&uri, n.Name().Lexeme())); m != nil {
				inherited = m.FormalParameters()
			}
		}
		var names []*string
		for _, p := range inherited {
			if !p.IsNamed() {
				names = append(names, p.Name())
			}
		}
		wildcard := c.feature(features.FeatureWildcard_variables)
		i := 0
		for _, p := range n.Parameters().Parameters().Slice() {
			if p.IsNamed() {
				continue
			}
			if i == len(names) {
				break
			}
			old := names[i]
			i++
			if token := p.Name(); old != nil && token != nil && token.Lexeme() != *old &&
				(!wildcard || (token.Lexeme() != "_" && *old != "_")) {
				c.report(codeAvoidRenamingMethodParameters, token, token.Lexeme(), *old)
			}
		}
	})
	define(codeUnnecessaryGettersSetters.Name, func(r *registry) {
		check := func(c *context, body ast.ClassBody) {
			block, ok := body.(*ast.BlockClassBody)
			if !ok {
				return
			}
			var getters []*ast.MethodDeclaration
			setters := map[string]*ast.MethodDeclaration{}
			for _, member := range block.Members().Slice() {
				if m, ok := member.(*ast.MethodDeclaration); ok {
					if m.IsGetter() {
						getters = append(getters, m)
					}
					if m.IsSetter() {
						setters[m.Name().Lexeme()] = m
					}
				}
			}
			for _, getter := range getters {
				setter := setters[getter.Name().Lexeme()]
				if setter == nil || getter.DeclaredFragment() == nil || setter.DeclaredFragment() == nil {
					continue
				}
				g, s := getter.DeclaredFragment().Element(), setter.DeclaredFragment().Element()
				if len(g.Metadata().Annotations()) != 0 || len(s.Metadata().Annotations()) != 0 {
					continue
				}
				id, ok := singleBodyExpression(getter.Body()).(*ast.SimpleIdentifier)
				if !ok {
					continue
				}
				if variable, ok := id.Element().(model.GetterElement); ok && variable.IsOriginVariable() &&
					variable.EnclosingElement() == g.EnclosingElement() && variable.Variable().IsPrivate() && simpleSetter(setter) {
					c.report(codeUnnecessaryGettersSetters, getter.Name())
				}
			}
		}
		on(r, func(c *context, n *ast.ClassDeclaration) {
			if !augmented(n) {
				check(c, n.Body())
			}
		})
		on(r, func(c *context, n *ast.ExtensionTypeDeclaration) {
			if !augmented(n) {
				check(c, n.Body())
			}
		})
	})
	define(codePreferFinalFields.Name, func(r *registry) {
		var mutated map[model.Element]bool
		on(r, func(c *context, n *ast.CompilationUnit) {
			if mutated == nil {
				mutated = map[model.Element]bool{}
				for _, f := range c.library.Files {
					ast.Walk(f.Unit, func(n ast.Node) bool {
						switch a := n.(type) {
						case *ast.PrefixExpression:
							if op := a.Operator().Lexeme(); op == "++" || op == "--" {
								mutated[canonical(a.WriteElement())] = true
							}
						case *ast.PostfixExpression:
							mutated[canonical(a.WriteElement())] = true
						case *ast.AssignmentExpression:
							mutated[canonical(a.WriteElement())] = true
						}
						return true
					})
				}
			}
			ast.Walk(n, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FieldDeclaration:
					if !n.IsStatic() && extensionTypeMember(n) || ancestor[*ast.EnumDeclaration](n) != nil {
						return true
					}
					for _, v := range n.Fields().Variables().Slice() {
						if v.DeclaredFragment() == nil || v.IsFinal() || v.IsConst() {
							continue
						}
						field, ok := v.DeclaredFragment().Element().(model.FieldElement)
						if !ok || !candidateFinalField(field, mutated) {
							continue
						}
						set, total := 0, 0
						if class := ancestor[*ast.ClassDeclaration](v); class != nil {
							if body, ok := class.Body().(*ast.BlockClassBody); ok {
								for _, member := range body.Members().Slice() {
									if ctor, ok := member.(*ast.ConstructorDeclaration); ok {
										total++
										if initializesField(ctor, field) {
											set++
										}
									}
								}
							}
						}
						if set > 0 && set == total || set == 0 && field.HasInitializer() {
							c.report(codePreferFinalFields, v, v.Name().Lexeme())
						}
					}
				case *ast.PrimaryConstructorDeclaration:
					// Before Dart 3.12, declaring parameters in primary constructors were not checked.
					if sdkver.Before(3, 12, 0) {
						return true
					}
					switch n.Parent().(type) {
					case *ast.EnumDeclaration, *ast.ExtensionTypeDeclaration:
						return true
					}
					for _, p := range n.FormalParameters().Parameters().Slice() {
						if p.DeclaredFragment() == nil || p.Name() == nil {
							continue
						}
						if e, ok := p.DeclaredFragment().Element().(model.FieldFormalParameterElement); ok && e.IsDeclaring() {
							if f := e.Field(); f != nil && !f.IsFinal() && candidateFinalField(f, mutated) {
								c.report(codePreferFinalFields, p, p.Name().Lexeme())
							}
						}
					}
				}
				return true
			})
		})
	})
}

func simpleSetter(setter *ast.MethodDeclaration) bool {
	var e ast.Expression
	switch b := setter.Body().(type) {
	case *ast.ExpressionFunctionBody:
		e = b.Expression()
	case *ast.BlockFunctionBody:
		if s := b.Block().Statements(); s.Len() == 1 {
			if stmt, ok := s.First().(*ast.ExpressionStatement); ok {
				e = stmt.Expression()
			}
		}
	}
	a, ok := e.(*ast.AssignmentExpression)
	if !ok || a.Operator().Type != scanner.TokenTypeEq {
		return false
	}
	if _, ok := a.LeftHandSide().(*ast.SimpleIdentifier); !ok {
		return false
	}
	id, ok := a.RightHandSide().(*ast.SimpleIdentifier)
	if !ok {
		return false
	}
	target, ok := a.WriteElement().(model.SetterElement)
	if !ok || target.IsOriginDeclaration() || a.WriteType() == nil || !a.WriteType().Equal(id.StaticType()) {
		return false
	}
	if params := setter.Parameters(); params != nil && params.Parameters().Len() == 1 {
		if p := params.Parameters().First().DeclaredFragment(); p != nil {
			if e, ok := id.Element().(model.FormalParameterElement); ok {
				return e == p.Element()
			}
		}
	}
	return false
}

func candidateFinalField(f model.FieldElement, mutated map[model.Element]bool) bool {
	name := f.Name()
	if name == nil || !strings.HasPrefix(*name, "_") || mutated[f.BaseElement()] {
		return false
	}
	if e, ok := f.EnclosingElement().(model.InterfaceElement); ok {
		uri := f.Library().Uri()
		return len(e.GetOverridden(model.NewName(&uri, *name+"="))) == 0
	}
	return true
}

func initializesField(ctor *ast.ConstructorDeclaration, f model.FieldElement) bool {
	for _, i := range ctor.Initializers().Slice() {
		if set, ok := i.(*ast.ConstructorFieldInitializer); ok && canonical(set.FieldName().Element()) == f {
			return true
		}
	}
	for _, p := range ctor.Parameters().Parameters().Slice() {
		if fr := p.DeclaredFragment(); fr != nil {
			if param, ok := fr.Element().(model.FieldFormalParameterElement); ok && param.Field() == f {
				return true
			}
		}
	}
	return false
}
