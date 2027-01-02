package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/resolve"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func lookup(n ast.Node, name string) (getter, setter model.Element) {
	for ; n != nil; n = n.Parent() {
		if s := resolve.ScopeResolverVisitor_getNodeNameScope(n); s != nil {
			r := s.Lookup(name)
			return r.Getter(), r.Setter()
		}
	}
	return nil, nil
}

func registerScopes() {
	define(codeUnnecessaryThis.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorFieldInitializer) {
			if token := n.ThisKeyword(); token != nil {
				c.report(codeUnnecessaryThis, token)
			}
		})
		on(r, func(c *context, n *ast.ThisExpression) {
			var elem model.Element
			switch p := n.Parent().(type) {
			case *ast.PropertyAccess:
				if p.IsNullAware() {
					return
				}
				if a, ok := p.Parent().(*ast.AssignmentExpression); ok && a.LeftHandSide() == p {
					elem = a.WriteElement()
				}
				if elem == nil {
					elem = p.PropertyName().Element()
				}
			case *ast.MethodInvocation:
				if p.IsNullAware() {
					return
				}
				elem = p.MethodName().Element()
			}
			if elem == nil {
				return
			}
			elem = elem.BaseElement()
			match, other := lookup(n, elem.DisplayName())
			if _, setter := elem.(model.SetterElement); setter {
				match, other = other, match
			}
			if match != nil {
				if match == elem {
					c.report(codeUnnecessaryThis, n.ThisKeyword())
				}
			} else if other == nil {
				c.report(codeUnnecessaryThis, n.ThisKeyword())
			} else if _, ok := other.EnclosingElement().(model.ClassElement); ok {
				c.report(codeUnnecessaryThis, n.ThisKeyword())
			}
		})
	})
	define(codeAvoidTypesAsParameterNamesFormalParameter.Name, func(r *registry) {
		isTypeName := func(c *context, scope ast.Node, token *scanner.Token, method bool) bool {
			e, _ := lookup(scope, token.Lexeme())
			switch e.(type) {
			case model.ClassElement, model.ExtensionTypeElement, model.TypeAliasElement:
				return true
			case model.TypeParameterElement:
				return !method && !(token.Lexeme() == "_" && c.feature(features.FeatureWildcard_variables))
			}
			return false
		}
		on(r, func(c *context, n *ast.CatchClause) {
			if p := n.ExceptionParameter(); p != nil && isTypeName(c, n, p.Name(), false) {
				c.report(codeAvoidTypesAsParameterNamesFormalParameter, p, p.Name().Lexeme())
			}
		})
		on(r, func(c *context, n *ast.FormalParameterList) {
			for _, p := range n.Parameters().Slice() {
				if p.Name() == nil || p.DeclaredFragment() == nil {
					continue
				}
				if e, ok := p.DeclaredFragment().Element().(model.FormalParameterElement); ok && e.HasImplicitType() {
					if _, field := e.(model.FieldFormalParameterElement); !field && isTypeName(c, n, p.Name(), false) {
						c.report(codeAvoidTypesAsParameterNamesFormalParameter, p.Name(), p.Name().Lexeme())
					}
				}
			}
		})
		on(r, func(c *context, n *ast.TypeParameterList) {
			var scope ast.Node
			method := false
			for p := n.Parent(); p != nil; p = p.Parent() {
				switch p := p.(type) {
				case *ast.MethodDeclaration:
					scope, method = p.Parent(), true
				case *ast.ClassDeclaration, *ast.FunctionDeclaration, *ast.GenericFunctionType:
					scope = p.Parent()
				case *ast.FunctionExpression:
					if _, decl := p.Parent().(*ast.FunctionDeclaration); !decl {
						scope = p.Parent()
					}
				}
				if scope != nil {
					break
				}
			}
			if scope == nil {
				return
			}
			for _, p := range n.TypeParameters().Slice() {
				if p.DeclaredFragment() != nil && isTypeName(c, scope, p.Name(), method) {
					c.report(codeAvoidTypesAsParameterNamesTypeParameter, p.Name(), p.Name().Lexeme())
				}
			}
		})
	})
	define(codeAvoidShadowingTypeParameters.Name, func(r *registry) {
		check := func(c *context, node ast.Node, params *ast.TypeParameterList) {
			if params == nil {
				return
			}
			for p := node.Parent(); p != nil; p = p.Parent() {
				outer, kind := typeParametersOf(p)
				if outer == nil {
					continue
				}
				shadowed := map[string]bool{}
				for _, tp := range outer.TypeParameters().Slice() {
					shadowed[tp.Name().Lexeme()] = true
				}
				for _, tp := range params.TypeParameters().Slice() {
					name := tp.Name().Lexeme()
					if shadowed[name] && !(name == "_" && c.feature(features.FeatureWildcard_variables)) {
						c.report(codeAvoidShadowingTypeParameters, tp, name, kind)
					}
				}
			}
		}
		on(r, func(c *context, n *ast.FunctionDeclarationStatement) {
			check(c, n, n.FunctionDeclaration().FunctionExpression().TypeParameters())
		})
		if sdkver.Before(3, 13, 0) {
			// Before Dart 3.13, GenericTypeAlias checked its function type's type parameters directly.
			on(r, func(c *context, n *ast.GenericTypeAlias) {
				outer := n.TypeParameters()
				fn, ok := n.Type().(*ast.GenericFunctionType)
				if outer == nil || !ok || fn.TypeParameters() == nil {
					return
				}
				shadowed := map[string]bool{}
				for _, tp := range outer.TypeParameters().Slice() {
					shadowed[tp.Name().Lexeme()] = true
				}
				for _, tp := range fn.TypeParameters().TypeParameters().Slice() {
					name := tp.Name().Lexeme()
					if shadowed[name] && !(name == "_" && c.feature(features.FeatureWildcard_variables)) {
						c.report(codeAvoidShadowingTypeParameters, tp, name, "typedef")
					}
				}
			})
		} else {
			// Before Dart 3.13, function expressions, generic function types, and function-typed parameters were not checked.
			on(r, func(c *context, n *ast.FunctionExpression) {
				if _, decl := n.Parent().(*ast.FunctionDeclaration); !decl {
					check(c, n, n.TypeParameters())
				}
			})
			on(r, func(c *context, n *ast.GenericFunctionType) { check(c, n, n.TypeParameters()) })
			on(r, func(c *context, n *ast.RegularFormalParameter) {
				if s := n.FunctionTypedSuffix(); s != nil {
					check(c, n, s.TypeParameters())
				}
			})
		}
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if !n.IsStatic() {
				check(c, n, n.TypeParameters())
			}
		})
	})
}

func typeParametersOf(p ast.Node) (*ast.TypeParameterList, string) {
	switch p := p.(type) {
	case *ast.ClassDeclaration:
		return p.NamePart().TypeParameters(), "class"
	case *ast.EnumDeclaration:
		return p.NamePart().TypeParameters(), "enum"
	case *ast.ExtensionDeclaration:
		return p.TypeParameters(), "extension"
	case *ast.ExtensionTypeDeclaration:
		return p.NamePart().TypeParameters(), "extension type"
	case *ast.MethodDeclaration:
		return p.TypeParameters(), "method"
	case *ast.MixinDeclaration:
		return p.TypeParameters(), "mixin"
	case *ast.FunctionDeclaration:
		return p.FunctionExpression().TypeParameters(), "function"
	}
	if !sdkver.Before(3, 13, 0) {
		switch p := p.(type) {
		case *ast.RegularFormalParameter:
			if s := p.FunctionTypedSuffix(); s != nil {
				return s.TypeParameters(), "parameter"
			}
		case *ast.GenericFunctionType:
			return p.TypeParameters(), "function"
		case *ast.GenericTypeAlias:
			return p.TypeParameters(), "typedef"
		case *ast.FunctionExpression:
			return p.TypeParameters(), "function"
		}
	}
	return nil, ""
}

func lintRenameShadows(declaration ast.Node, element model.Element, name string) bool {
	if declaration == nil || element == nil || name == "" {
		return false
	}
	var body ast.Node = ancestor[ast.FunctionBody](declaration)
	if body == nil {
		body = ancestor[*ast.CompilationUnit](declaration)
	}
	if body == nil {
		return false
	}
	found := false
	ast.Walk(body, func(n ast.Node) bool {
		if found {
			return false
		}
		ref, ok := n.(interface{ Element() model.Element })
		if !ok || ref.Element() != element {
			return true
		}
		if g, s := lookup(n, name); g != nil || s != nil {
			found = true
			return false
		}
		if _, prefix := n.(*ast.ImportPrefixReference); prefix {
			return true
		}
		for p := n.Parent(); p != nil; p = p.Parent() {
			var e model.Element
			switch p := p.(type) {
			case *ast.ClassDeclaration:
				e = declarationElement(p.DeclaredFragment())
			case *ast.MixinDeclaration:
				e = declarationElement(p.DeclaredFragment())
			case *ast.EnumDeclaration:
				e = declarationElement(p.DeclaredFragment())
			case *ast.ExtensionTypeDeclaration:
				e = declarationElement(p.DeclaredFragment())
			}
			if e, ok := e.(model.InterfaceElement); ok {
				t, ok := e.ThisType().(model.InterfaceType)
				if !ok {
					break
				}
				found = t.LookUpGetter(name, e.Library(), false, false, false) != nil || t.LookUpSetter(name, e.Library(), false, false, false) != nil || t.LookUpMethod(name, e.Library(), false, false, false) != nil
				break
			}
		}
		return true
	})
	return found
}
