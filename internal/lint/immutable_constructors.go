package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/constant"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerImmutableConstructors() {
	define(codePreferConstConstructorsInImmutables.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if _, empty := n.Body().(*ast.EmptyFunctionBody); empty &&
				constInImmutable(n, n.DeclaredFragment(), n.Initializers().Slice(), false) {
				c.report(codePreferConstConstructorsInImmutables, n.FirstTokenAfterCommentAndMetadata())
			}
		})
		if sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, only extension type primary constructors (not class primary constructors)
			// were checked, reporting on the extension type's primary constructor type name.
			on(r, func(c *context, n *ast.ExtensionTypeDeclaration) {
				if p, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration); ok && p.ConstKeyword() == nil && n.DeclaredFragment() != nil {
					if e := n.DeclaredFragment().Element(); e != nil && e.Metadata().HasImmutable() {
						c.report(codePreferConstConstructorsInImmutables, p.TypeName())
					}
				}
			})
		} else {
			on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
				var initializers []ast.ConstructorInitializer
				if b := n.Body(); b != nil {
					if _, empty := b.Body().(*ast.EmptyFunctionBody); b.Body() != nil && !empty {
						return
					}
					initializers = b.Initializers().Slice()
				}
				if constInImmutable(n, n.DeclaredFragment(), initializers, true) {
					end := n.BeginToken().End()
					if name := n.ConstructorName(); name != nil {
						end = name.End()
					}
					c.reportSpan(codePreferConstConstructorsInImmutables, n.Offset(), end)
				}
			})
		}
	})
}

func constInImmutable(n ast.Node, f model.ConstructorFragment, initializers []ast.ConstructorInitializer, primary bool) bool {
	if f == nil {
		return false
	}
	e := f.Element().(model.ConstructorElement)
	owner, ok := e.EnclosingElement().(model.InterfaceElement)
	if !ok || e.IsConst() || len(owner.Mixins()) != 0 || !inheritsImmutable(owner) {
		return false
	}
	ext, isExt := owner.(model.ExtensionTypeElement)
	if isExt && primary {
		return true
	}
	if target := e.RedirectedConstructor(); e.IsFactory() && target != nil {
		return target.IsConst()
	}
	for _, i := range initializers {
		if s, ok := i.(*ast.SuperConstructorInvocation); ok {
			return s.Element() != nil && s.Element().IsConst() && constant.CanDeclareConst(n)
		}
	}
	for _, i := range initializers {
		if s, ok := i.(*ast.RedirectingConstructorInvocation); ok {
			return s.Element() != nil && s.Element().IsConst() && constant.CanDeclareConst(n)
		}
	}
	if isExt {
		return ext.PrimaryConstructor().IsConst() && constant.CanDeclareConst(n)
	}
	if s := owner.Supertype(); s != nil {
		if target := s.Element().(model.InterfaceElement).UnnamedConstructor(); target != nil {
			return target.IsConst() && constant.CanDeclareConst(n)
		}
	}
	return false
}

func inheritsImmutable(owner model.InterfaceElement) bool {
	seen := map[model.InterfaceElement]bool{}
	for owner != nil && !seen[owner] {
		if owner.Metadata().HasImmutable() {
			return true
		}
		seen[owner] = true
		s := owner.Supertype()
		if s == nil {
			break
		}
		owner, _ = s.Element().(model.InterfaceElement)
	}
	return false
}
