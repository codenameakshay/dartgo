package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerInitializingFormals() {
	define(codePreferInitializingFormals.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if n.FactoryKeyword() == nil {
				checkInitializingFormals(c, n.DeclaredFragment(), n.Parameters(), n.Initializers().Slice(), n.Body())
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			if b := n.Body(); b != nil {
				checkInitializingFormals(c, n.DeclaredFragment(), n.FormalParameters(), b.Initializers().Slice(), b.Body())
			}
		})
	})
}

func checkInitializingFormals(c *context, ctor model.ConstructorFragment, params *ast.FormalParameterList, initializers []ast.ConstructorInitializer, body ast.FunctionBody) {
	if ctor == nil || params == nil {
		return
	}
	eligible := map[model.Element]bool{}
	for _, p := range params.Parameters().Slice() {
		if f := p.DeclaredFragment(); f != nil {
			if _, regular := p.(*ast.RegularFormalParameter); regular {
				eligible[f.Element()] = true
			}
		}
	}
	if len(eligible) == 0 {
		return
	}
	references := map[model.Element]int{}
	count := func(n ast.Node) bool {
		if id, ok := n.(*ast.SimpleIdentifier); ok && eligible[id.Element()] {
			references[id.Element()]++
		}
		return true
	}
	for _, i := range initializers {
		ast.Walk(i, count)
	}
	if body != nil {
		ast.Walk(body, count)
	}
	type candidate struct {
		field model.FieldElement
		node  ast.Node
	}
	var candidates []candidate
	writes := map[model.FieldElement]int{}
	check := func(n ast.Node, field, arg model.Element) {
		f, ok := field.(model.FieldElement)
		if !ok || f.IsStatic() || !f.IsOriginDeclaration() ||
			f.EnclosingElement() != ctor.Element().EnclosingElement() || !eligible[arg] || references[arg] > 1 {
			return
		}
		p := arg.(model.FormalParameterElement)
		if f.Name() == nil || p.Name() == nil || !c.library.Element.TypeSystem().IsSubtypeOf(p.Type(), f.Type()) {
			return
		}
		fn, pn := *f.Name(), *p.Name()
		if f.IsPrivate() {
			if !c.feature(features.FeaturePrivate_named_parameters) || p.IsPositional() || (fn != pn && fn != "_"+pn) {
				return
			}
		} else if fn != pn {
			return
		}
		writes[f]++
		candidates = append(candidates, candidate{f, n})
	}
	for _, i := range initializers {
		if i, ok := i.(*ast.ConstructorFieldInitializer); ok {
			if id, ok := i.Expression().(*ast.SimpleIdentifier); ok {
				check(i, i.FieldName().Element(), id.Element())
			}
		}
	}
	if b, ok := body.(*ast.BlockFunctionBody); ok {
		for _, statement := range b.Block().Statements().Slice() {
			if s, ok := statement.(*ast.ExpressionStatement); ok {
				if a, ok := s.Expression().(*ast.AssignmentExpression); ok {
					if prop, ok := a.LeftHandSide().(*ast.PropertyAccess); ok {
						if _, ok := prop.Target().(*ast.ThisExpression); ok {
							check(a, canonical(a.WriteElement()), canonical(elementOf(a.RightHandSide().UnParenthesized())))
						}
					}
				}
			}
		}
	}
	for _, v := range candidates {
		if writes[v.field] == 1 {
			c.report(codePreferInitializingFormals, v.node, *v.field.Name())
		}
	}
}
