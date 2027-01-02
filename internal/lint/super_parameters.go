package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerSuperParameters() {
	define(codeUseSuperParametersSingle.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			// Before Dart 3.12, `new` constructor syntax was not supported.
			if sdkver.Before(3, 12, 0) && n.TypeName() == nil && n.NewKeyword() != nil {
				return
			}
			start := n.NewKeyword()
			if t := n.TypeName(); t != nil {
				start = t.Token()
			}
			if start == nil {
				start = n.FactoryKeyword()
			}
			if start == nil {
				return
			}
			end := start.End()
			if t := n.Name(); t != nil {
				if sdkver.Before(3, 12, 0) {
					// Before Dart 3.12, named constructors reported only the constructor name, not TypeName.name.
					start = t
				}
				end = t.End()
			}
			checkSuperParameters(c, n.Parameters(), n.Initializers().Slice(), n.Body(), start.Offset, end)
		})
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, primary constructors were not checked.
			on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
				if b := n.Body(); b != nil {
					end := n.BeginToken().End()
					if name := n.ConstructorName(); name != nil {
						end = name.End()
					}
					checkSuperParameters(c, n.FormalParameters(), b.Initializers().Slice(), b.Body(), n.Offset(), end)
				}
			})
		}
	})
}

func checkSuperParameters(c *context, list *ast.FormalParameterList, initializers []ast.ConstructorInitializer, body ast.FunctionBody, start, end int) {
	if !c.feature(features.FeatureSuper_parameters) {
		return
	}
	var invocation *ast.SuperConstructorInvocation
	for _, i := range initializers {
		if s, ok := i.(*ast.SuperConstructorInvocation); ok {
			invocation = s
		}
	}
	if invocation == nil || invocation.Element() == nil {
		return
	}
	referenced := map[model.Element]bool{}
	if body != nil {
		ast.Walk(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.SimpleIdentifier); ok {
				referenced[id.Element()] = true
			}
			return true
		})
	}
	params := list.Parameters().Slice()
	args := invocation.ArgumentList().Arguments().Slice()
	sys := c.library.Element.TypeSystem()
	names, valid := convertibleSuperPositionals(sys, params, args, referenced)
	if !valid {
		return
	}
	for _, p := range params {
		if _, field := p.(*ast.FieldFormalParameter); field || p.Name() == nil || p.DeclaredFragment() == nil || !p.IsNamed() {
			continue
		}
		e := p.DeclaredFragment().Element().(model.FormalParameterElement)
		if referenced[e] {
			continue
		}
		name := p.Name().Lexeme()
		var super model.FormalParameterElement
		for _, s := range invocation.Element().FormalParameters() {
			if s.IsNamed() && s.Name() != nil && *s.Name() == name {
				super = s
				break
			}
		}
		if super == nil || !sys.IsAssignableTo(super.Type(), e.Type(), false) {
			continue
		}
		for _, a := range args {
			if named, ok := a.(*ast.NamedArgument); ok && named.Name().Lexeme() == name {
				if id, ok := named.ArgumentExpression().(*ast.SimpleIdentifier); ok && id.Element() == e {
					names = append(names, name)
					break
				}
			}
		}
	}
	switch len(names) {
	case 0:
	case 1:
		c.reportSpan(codeUseSuperParametersSingle, start, end, names[0])
	default:
		for i := range names {
			names[i] = "'" + names[i] + "'"
		}
		last := len(names) - 1
		conjunction := " and "
		if last > 1 {
			conjunction = ", and "
		}
		c.reportSpan(codeUseSuperParametersMultiple, start, end, strings.Join(names[:last], ", ")+conjunction+names[last])
	}
}

func convertibleSuperPositionals(sys model.TypeSystem, params []ast.FormalParameter, args []ast.Argument, referenced map[model.Element]bool) ([]string, bool) {
	// Before Dart 3.13, non-convertible positional args aborted named parameter reporting too.
	bail := !sdkver.Before(3, 13, 0)
	for _, a := range args {
		switch a.(type) {
		case *ast.NamedArgument, *ast.SimpleIdentifier:
		default:
			return nil, bail
		}
	}
	seen := map[model.Element]bool{}
	var names []string
	last := 0
	for _, a := range args {
		id, ok := a.(*ast.SimpleIdentifier)
		if !ok {
			continue
		}
		e, ok := id.Element().(model.FormalParameterElement)
		if !ok || e.IsNamed() || seen[e] {
			return nil, false
		}
		seen[e] = true
		for i, p := range params {
			switch p.(type) {
			case *ast.FieldFormalParameter:
				return nil, bail
			case *ast.SuperFormalParameter:
				return nil, false
			}
			f := p.DeclaredFragment()
			if f == nil {
				return nil, false
			}
			if referenced[f.Element()] {
				return nil, bail
			}
			if f.Element() == e {
				if sdkver.Before(3, 13, 0) {
					if pe, ok := f.Element().(model.FormalParameterElement); ok && !sys.IsSubtypeOf(pe.Type(), e.Type()) {
						return nil, false
					}
				}
				if p.Name() == nil {
					return nil, false
				}
				if i < last {
					return nil, bail
				}
				last = i
				names = append(names, p.Name().Lexeme())
				break
			}
		}
	}
	return names, true
}
