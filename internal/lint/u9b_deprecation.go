package lint

import (
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerU9bDeprecation() {
	defineNode(codeDeprecatedMemberUseFromSamePackageWithMessage, func(c *context, _ *ast.CompilationUnit) {
		verify.VisitSamePackageDeprecations(c.library, c.file, func(at any, name string, msg *string) {
			if msg == nil {
				c.report(codeDeprecatedMemberUseFromSamePackageWithoutMessage, at, name)
			} else {
				c.report(codeDeprecatedMemberUseFromSamePackageWithMessage, at, name, *msg)
			}
		})
	})
	define(codeDeprecatedConsistencyConstructor.Name, func(r *registry) {
		onConstructors(r, func(c *context, n ast.Node, f model.ConstructorFragmentImpl, _ *ast.FormalParameterList, _ []ast.ConstructorInitializer) {
			if f == nil {
				return
			}
			e := f.Element()
			if owner := e.EnclosingElement(); owner == nil || !owner.Metadata().HasDeprecated() || e.Metadata().HasDeprecated() {
				return
			}
			var start, end *scanner.Token
			switch n := n.(type) {
			case *ast.ConstructorDeclaration:
				if name := n.TypeName(); name != nil {
					start = name.BeginToken()
				}
				if start == nil {
					start = n.NewKeyword()
				}
				if start == nil {
					start = n.FactoryKeyword()
				}
				end = n.Name()
			case *ast.PrimaryConstructorDeclaration:
				start = n.BeginToken()
				if name := n.ConstructorName(); name != nil {
					end = name.EndToken()
				}
			}
			if start != nil {
				if end == nil {
					end = start
				}
				c.reportSpan(codeDeprecatedConsistencyConstructor, start.Offset, end.End())
			}
		})
		on(r, func(c *context, n *ast.FieldFormalParameter) {
			if f := n.DeclaredFragment(); f != nil {
				if p, ok := f.Element().(model.FieldFormalParameterElement); ok && p.Field() != nil && !p.Field().IsPrivate() {
					field := p.Field()
					switch dep, param := field.Metadata().HasDeprecated(), p.Metadata().HasDeprecated(); {
					case dep && !param:
						c.report(codeDeprecatedConsistencyParameter, n)
					case !dep && param:
						fragment := field.FirstFragment()
						if offset, name := fragment.NameOffset(), fragment.Name(); offset != nil && name != nil {
							c.reportSpan(codeDeprecatedConsistencyField, *offset, *offset+len(utf16.Encode([]rune(*name))))
						}
					}
				}
			}
		})
	})
}
