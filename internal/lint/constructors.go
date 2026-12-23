package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerConstructors() {
	define(codeUnnecessaryConstructorName.Name, func(r *registry) {
		check := func(c *context, name *scanner.Token) {
			if name != nil && name.Lexeme() == "new" {
				c.report(codeUnnecessaryConstructorName, name)
			}
		}
		on(r, func(c *context, n *ast.InstanceCreationExpression) {
			if name := n.ConstructorName().Name(); name != nil {
				check(c, name.Token())
			}
		})
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			name := n.Name()
			if name == nil || name.Lexeme() != "new" || duplicateUnnamedConstructor(n.DeclaredFragment()) {
				return
			}
			if ext := ancestor[*ast.ExtensionTypeDeclaration](n); ext != nil {
				if p, ok := ext.NamePart().(*ast.PrimaryConstructorDeclaration); ok && p.ConstructorName() == nil {
					return
				}
			}
			check(c, name)
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			if name := n.ConstructorName(); name != nil && !duplicateUnnamedConstructor(n.DeclaredFragment()) {
				check(c, name.Name())
			}
		})
	})
	define(codeUseKeyInWidgetConstructors.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ClassDeclaration) {
			if fr := n.DeclaredFragment(); fr != nil {
				if e, ok := fr.Element().(model.ClassElement); ok && e.IsPublic() &&
					!e.Metadata().HasVisibleForTesting() && extendsWidget(e) {
					for _, ctor := range e.Constructors() {
						if ctor.IsOriginDeclaration() {
							return
						}
					}
					if !superLacksKey(e) {
						c.report(codeUseKeyInWidgetConstructors, n.NamePart().TypeName())
					}
				}
			}
		})
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if augmented(n) || n.DeclaredFragment() == nil {
				return
			}
			var at any
			switch {
			case n.Name() != nil:
				at = n.Name()
			case n.TypeName() != nil:
				at = n.TypeName()
			case n.NewKeyword() != nil:
				at = n.NewKeyword()
			default:
				at = n.FactoryKeyword()
			}
			checkWidgetConstructor(c, n.DeclaredFragment().Element(), n.Parameters(), n.Initializers().Slice(), at)
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			if augmented(n) || n.DeclaredFragment() == nil {
				return
			}
			at := n.TypeName()
			if name := n.ConstructorName(); name != nil {
				at = name.Name()
			}
			var initializers []ast.ConstructorInitializer
			if b := n.Body(); b != nil {
				initializers = b.Initializers().Slice()
			}
			checkWidgetConstructor(c, n.DeclaredFragment().Element(), n.FormalParameters(), initializers, at)
		})
	})
}

func duplicateUnnamedConstructor(f model.ConstructorFragmentImpl) bool {
	if f == nil {
		return false
	}
	if owner, ok := f.Element().EnclosingElement().(model.InterfaceElement); ok {
		count := 0
		for _, ctor := range owner.Constructors() {
			if name := ctor.Name(); name != nil && *name == "new" {
				count++
			}
		}
		return count > 1
	}
	return false
}

func extendsWidget(e model.InterfaceElement) bool {
	seen := map[model.InterfaceElement]bool{}
	for e != nil && !seen[e] {
		if elementIs(e, "Widget", flutterFramework) {
			return true
		}
		seen[e] = true
		if t := e.Supertype(); t != nil {
			e, _ = t.Element().(model.InterfaceElement)
		} else {
			break
		}
	}
	return false
}

func checkWidgetConstructor(c *context, elem model.Element, params *ast.FormalParameterList, initializers []ast.ConstructorInitializer, at any) {
	e, ok := elem.(model.ConstructorElement)
	if !ok || e.IsPrivate() || e.IsFactory() || e.Metadata().HasVisibleForTesting() {
		return
	}
	owner, ok := e.EnclosingElement().(model.ClassElement)
	if !ok || owner.IsPrivate() || owner.Metadata().HasVisibleForTesting() ||
		elementIs(owner, "Widget", flutterFramework) || !extendsWidget(owner) {
		return
	}
	for _, p := range params.Parameters().Slice() {
		if p.DeclaredFragment() != nil {
			if e, ok := p.DeclaredFragment().Element().(model.SuperFormalParameterElement); ok && e.Name() != nil && *e.Name() == "key" {
				return
			}
		}
	}
	explicit := false
	for _, i := range initializers {
		var target model.ConstructorElement
		var args *ast.ArgumentList
		switch i := i.(type) {
		case *ast.SuperConstructorInvocation:
			target, args = i.Element(), i.ArgumentList()
		case *ast.RedirectingConstructorInvocation:
			target, args = i.Element(), i.ArgumentList()
		default:
			continue
		}
		explicit = true
		if target == nil {
			continue
		}
		key := false
		for _, p := range target.FormalParameters() {
			if p.Name() != nil && *p.Name() == "key" && implementsInterface(p.Type(), "Key", "") {
				key = true
				break
			}
		}
		if !key {
			return
		}
		for _, arg := range args.Arguments().Slice() {
			if p := ast.ArgumentCorrespondingParameter(arg); p != nil && p.Name() != nil && *p.Name() == "key" {
				return
			}
		}
	}
	if !explicit && superLacksKey(owner) {
		return
	}
	c.report(codeUseKeyInWidgetConstructors, at)
}

func superLacksKey(e model.ClassElement) bool {
	if super := e.Supertype(); super != nil {
		if owner, ok := super.Element().(model.ClassElement); ok {
			ctor := owner.UnnamedConstructor()
			if ctor == nil {
				return false
			}
			for _, p := range ctor.FormalParameters() {
				if p.Name() != nil && *p.Name() == "key" && implementsInterface(p.Type(), "Key", "") {
					return false
				}
			}
			return true
		}
	}
	return false
}
