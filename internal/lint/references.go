package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerReferences() {
	define(codeRecursiveGetters.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if n.FunctionExpression().Parameters() == nil {
				recursiveGetter(c, n.FunctionExpression(), n.DeclaredFragment())
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if n.Parameters() == nil {
				recursiveGetter(c, n.Body(), n.DeclaredFragment())
			}
		})
	})
	define(codeUnnecessaryUnderscores.Name, func(r *registry) {
		on(r, func(c *context, n *ast.VariableDeclaration) {
			name := n.Name().Lexeme()
			if len(name) < 2 || !underscores(name) || !c.feature(features.FeatureWildcard_variables) {
				return
			}
			var e model.Element
			if f := n.DeclaredFragment(); f != nil {
				e = f.Element()
			}
			switch e.(type) {
			case model.FieldElement, model.TopLevelVariableElement:
				return
			}
			if !referencesIn(ancestor[ast.FunctionBody](n), nil)[e] {
				c.report(codeUnnecessaryUnderscores, n.Name())
			}
		})
		on(r, func(c *context, n *ast.FormalParameterList) {
			if !c.feature(features.FeatureWildcard_variables) {
				return
			}
			var candidates []ast.FormalParameter
			for _, p := range n.Parameters().Slice() {
				if p.Name() == nil || p.DeclaredFragment() == nil {
					continue
				}
				e := p.DeclaredFragment().Element()
				// Before Dart 3.12, primary-constructor declaring parameters were not excluded.
				if f, ok := e.(model.FieldFormalParameterElement); ok && f.IsDeclaring() && !sdkver.Before(3, 12, 0) {
					continue
				}
				if name := e.Name(); name != nil && len(*name) > 1 && underscores(*name) {
					candidates = append(candidates, p)
				}
			}
			if len(candidates) == 0 {
				return
			}
			owner := n.Parent()
			if f, ok := owner.(*ast.FunctionExpression); ok {
				owner = f.Parent()
			}
			var body ast.FunctionBody
			var doc *ast.Comment
			switch f := owner.(type) {
			case *ast.FunctionDeclaration:
				body, doc = f.FunctionExpression().Body(), f.DocumentationComment()
			case *ast.MethodDeclaration:
				body, doc = f.Body(), f.DocumentationComment()
			case *ast.ConstructorDeclaration:
				body, doc = f.Body(), f.DocumentationComment()
			case *ast.PrimaryConstructorDeclaration:
				if !sdkver.Before(3, 12, 0) {
					if p := f.Body(); p != nil {
						body, doc = p.Body(), p.DocumentationComment()
					}
				}
			}
			references := referencesIn(body, doc)
			for _, p := range candidates {
				if !references[p.DeclaredFragment().Element()] {
					c.report(codeUnnecessaryUnderscores, p.Name())
				}
			}
		})
	})
}

func recursiveGetter(c *context, root ast.Node, declared model.ExecutableFragmentImpl) {
	if declared == nil || declared.Element() == nil {
		return
	}
	e := declared.Element()
	ast.Walk(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ListLiteral:
			return !n.IsConst()
		case *ast.SetOrMapLiteral:
			return !n.IsConst()
		case *ast.SimpleIdentifier:
			if n.Element() == e {
				switch p := n.Parent().(type) {
				case *ast.PrefixedIdentifier:
					return false
				case *ast.PropertyAccess:
					if _, ok := p.Target().(*ast.ThisExpression); !ok {
						return false
					}
				}
				c.report(codeRecursiveGetters, n, n.Name())
			}
		}
		return true
	})
}

func referencesIn(body ast.FunctionBody, doc *ast.Comment) map[model.Element]bool {
	refs := map[model.Element]bool{}
	if body == nil {
		return refs
	}
	visit := func(n ast.Node) bool {
		if id, ok := n.(*ast.SimpleIdentifier); ok && id.Element() != nil {
			refs[id.Element()] = true
		}
		return true
	}
	ast.Walk(body, visit)
	if doc != nil {
		ast.Walk(doc, visit)
	}
	return refs
}
