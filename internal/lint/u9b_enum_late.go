package lint

import (
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bEnumLate() {
	defineNode(codeUseEnums, checkEnumClass)
	define(codeUseLateForPrivateFieldsAndVariables.Name, func(r *registry) {
		r.after = append(r.after, checkPrivateNullableVariables)
	})
}

func checkEnumClass(c *context, n *ast.ClassDeclaration) {
	if !c.feature(features.FeatureEnhanced_enums) || augmented(n) || n.AbstractKeyword() != nil || n.DeclaredFragment() == nil {
		return
	}
	class := n.DeclaredFragment().Element().(model.ClassElement)
	body, ok := n.Body().(*ast.BlockClassBody)
	if !ok || class.Supertype() != nil && !class.Supertype().IsDartCoreObject() {
		return
	}
	privateConstructor := func(name *scanner.Token) bool {
		return class.IsPrivate() || name != nil && strings.HasPrefix(name.Lexeme(), "_")
	}
	reserved := func(name string) bool {
		return name == "hashCode" || name == "index" || name == "values"
	}
	generative := func(n *ast.InstanceCreationExpression) bool {
		e := n.ConstructorName().Element()
		return e != nil && !e.IsFactory() && e.EnclosingElement() == class
	}
	if p, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration); ok && !sdkver.Before(3, 12, 0) {
		var name *scanner.Token
		if named := p.ConstructorName(); named != nil {
			name = named.Name()
		}
		if p.ConstKeyword() == nil || !privateConstructor(name) {
			return
		}
		for _, p := range p.FormalParameters().Parameters().Slice() {
			if p.Name() != nil && reserved(p.Name().Lexeme()) {
				return
			}
		}
	}
	constants := map[*ast.InstanceCreationExpression]bool{}
	for _, m := range body.Members().Slice() {
		switch m := m.(type) {
		case *ast.ConstructorDeclaration:
			f := m.DeclaredFragment()
			if f == nil || m.ConstKeyword() == nil && !f.Element().(model.ConstructorElement).IsFactory() || !privateConstructor(m.Name()) {
				return
			}
		case *ast.MethodDeclaration:
			if name := m.Name().Lexeme(); reserved(name) || name == "==" {
				return
			}
		case *ast.FieldDeclaration:
			for _, v := range m.Fields().Variables().Slice() {
				if reserved(v.Name().Lexeme()) {
					return
				}
				i, ok := v.Initializer().(*ast.InstanceCreationExpression)
				if !m.IsStatic() || !v.IsConst() || !ok || !generative(i) || v.DeclaredFragment() == nil {
					continue
				}
				if f, ok := v.DeclaredFragment().Element().(model.FieldElement); ok && f.ComputeConstantValue() != nil {
					constants[i] = true
				}
			}
		}
	}
	if len(constants) < 2 {
		return
	}
	valid := true
	ast.Walk(c.file.Unit, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.ClassDeclaration:
			if node != n {
				if f := node.DeclaredFragment(); f != nil {
					other := f.Element().(model.ClassElement)
					matches := func(t model.InterfaceType) bool { return t != nil && t.Element() == class }
					valid = valid && !matches(other.Supertype()) &&
						!slices.ContainsFunc(other.Interfaces(), matches) && !slices.ContainsFunc(other.Mixins(), matches)
				} else {
					valid = false
				}
			}
		case *ast.InstanceCreationExpression:
			valid = valid && (!generative(node) || constants[node])
		}
		return valid
	})
	if valid {
		c.report(codeUseEnums, n.NamePart().TypeName())
	}
}

func checkPrivateNullableVariables(c *context) {
	if c.library.Element == nil {
		return
	}
	ts := c.library.Element.TypeSystem()
	nonNullable := func(t model.DartType) bool { return t != nil && ts.IsNonNullable(t) }
	nullableUse := map[model.Element]bool{}
	for _, f := range c.library.Files {
		ast.Walk(f.Unit, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.EnumDeclaration:
				return false
			case *ast.ClassDeclaration:
				if n.DeclaredFragment() != nil {
					// Before Dart 3.12, classes with a const primary constructor were not skipped.
					if sdkver.Before(3, 12, 0) {
						if p, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration); ok && p.ConstKeyword() != nil {
							return true
						}
					}
					e := n.DeclaredFragment().Element().(model.ClassElement)
					return !slices.ContainsFunc(e.Constructors(), model.ConstructorElement.IsConst)
				}
			case *ast.AssignmentExpression:
				if n.Operator().Type != scanner.TokenTypeEq || !nonNullable(n.RightHandSide().StaticType()) {
					nullableUse[canonical(n.WriteElement())] = true
				}
			case *ast.FieldFormalParameter:
				// Before Dart 3.13, field formal parameters were not treated as nullable assignments.
				if !sdkver.Before(3, 13, 0) {
					if f := n.DeclaredFragment(); f != nil {
						if e, ok := f.Element().(model.FieldFormalParameterElement); ok {
							nullableUse[canonical(e.Field())] = true
						}
					}
				}
			case *ast.SimpleIdentifier:
				var expr ast.Expression = n
				switch p := n.Parent().(type) {
				case *ast.PrefixedIdentifier:
					if p.Identifier() == n {
						expr = p
					}
				case *ast.PropertyAccess:
					if p.PropertyName() == n {
						expr = p
					}
				}
				switch p := expr.Parent().(type) {
				case *ast.PostfixExpression:
					if p.Operand() == expr && p.Operator().Type == scanner.TokenTypeBang {
						return true
					}
				case *ast.AssignmentExpression:
					if p.LeftHandSide() == expr {
						return true
					}
				}
				nullableUse[canonical(n.Element())] = true
			}
			return true
		})
	}
	for _, f := range c.library.Files {
		file := *c
		file.file = f
		ast.Walk(f.Unit, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.EnumDeclaration, *ast.FunctionDeclaration, *ast.MethodDeclaration:
				return false
			case *ast.ClassDeclaration:
				if n.DeclaredFragment() != nil {
					// Before Dart 3.12, classes with a const primary constructor were not skipped.
					if sdkver.Before(3, 12, 0) {
						if p, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration); ok && p.ConstKeyword() != nil {
							return true
						}
					}
					e := n.DeclaredFragment().Element().(model.ClassElement)
					return !slices.ContainsFunc(e.Constructors(), model.ConstructorElement.IsConst)
				}
			case *ast.FieldDeclaration:
				if _, ext := n.Parent().Parent().(*ast.ExtensionTypeDeclaration); ext && !n.IsStatic() {
					return false
				}
			case *ast.VariableDeclaration:
				owner := n.Parent().Parent()
				private := strings.HasPrefix(n.Name().Lexeme(), "_")
				switch owner := owner.(type) {
				case *ast.TopLevelVariableDeclaration:
				case *ast.FieldDeclaration:
					if e, ok := owner.Parent().Parent().(*ast.ExtensionDeclaration); ok {
						private = private || e.Name() == nil || strings.HasPrefix(e.Name().Lexeme(), "_")
					}
				default:
					return false
				}
				if private && !n.IsLate() && n.DeclaredFragment() != nil {
					if e, ok := n.DeclaredFragment().Element().(model.VariableElement); ok && !nonNullable(e.Type()) && !nullableUse[canonical(e)] {
						file.report(codeUseLateForPrivateFieldsAndVariables, n)
					}
				}
			}
			return true
		})
	}
}
