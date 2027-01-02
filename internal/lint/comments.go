package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerComments() {
	defineNode(codeDanglingLibraryDocComments, func(c *context, n *ast.CompilationUnit) {
		if first := n.Directives().FirstOrNull(); first != nil {
			switch first.(type) {
			case *ast.LibraryDirective, *ast.PartOfDirective:
				return
			}
			if doc := first.DocumentationComment(); doc != nil {
				c.report(codeDanglingLibraryDocComments, doc.BeginToken())
			}
			return
		}
		first := n.Declarations().FirstOrNull()
		if first == nil {
			for t := n.EndToken().PrecedingComments(); t != nil && t.IsCommentToken(); t = t.Next {
				if t.IsDocumentationCommentToken() {
					c.report(codeDanglingLibraryDocComments, t)
				}
			}
			return
		}
		doc := first.DocumentationComment()
		if doc == nil {
			return
		}
		for i, t := range doc.Tokens()[1:] {
			prior := doc.Tokens()[i]
			if c.line(t.Offset) > c.line(prior.End())+1 {
				c.report(codeDanglingLibraryDocComments, prior)
				return
			}
		}
		last := doc.EndToken()
		attachment := last.CommentParent()
		for next := last.Next; next != nil && next.IsCommentToken(); next = next.Next {
			if c.line(next.Offset) > c.line(last.End())+1 {
				c.report(codeDanglingLibraryDocComments, doc)
				return
			}
			last = next
		}
		if attachment != nil && c.line(attachment.Offset) > c.line(last.End())+1 {
			c.report(codeDanglingLibraryDocComments, doc)
		}
	})
	define(codeSlashForDocComments.Name, func(r *registry) {
		check := func(c *context, n ast.AnnotatedNode) {
			if doc := n.DocumentationComment(); doc != nil && len(doc.Tokens()) > 0 && strings.HasPrefix(doc.Tokens()[0].Lexeme(), "/**") {
				c.report(codeSlashForDocComments, doc)
			}
		}
		on(r, func(c *context, n *ast.CompilationUnit) {
			if first := n.Directives().FirstOrNull(); first != nil {
				check(c, first)
			}
		})
		on(r, func(c *context, n *ast.ClassDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.ClassTypeAlias) { check(c, n) })
		on(r, func(c *context, n *ast.ConstructorDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.EnumConstantDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.EnumDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.ExtensionDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.FieldDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.FunctionDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.FunctionDeclarationStatement) {
			if token := n.BeginToken().PrecedingComments(); token != nil && strings.HasPrefix(token.Lexeme(), "/**") {
				c.report(codeSlashForDocComments, token)
			}
		})
		on(r, func(c *context, n *ast.FunctionTypeAlias) { check(c, n) })
		on(r, func(c *context, n *ast.GenericTypeAlias) { check(c, n) })
		on(r, func(c *context, n *ast.MethodDeclaration) { check(c, n) })
		on(r, func(c *context, n *ast.MixinDeclaration) { check(c, n) })
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, primary constructor bodies were not checked.
			on(r, func(c *context, n *ast.PrimaryConstructorBody) { check(c, n) })
		}
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) { check(c, n) })
	})
	defineNode(codeLibraryAnnotations, func(c *context, n *ast.CompilationUnit) {
		first := n.Directives().FirstOrNull()
		check := func(node ast.AnnotatedNode) {
			for _, a := range node.Metadata().Slice() {
				e := a.ElementAnnotation()
				if e == nil {
					return
				}
				if kinds := model.ElementAnnotationTargetKinds_targetKinds(e); kinds != nil &&
					kinds.Len() == 1 && kinds.Has(model.TargetKind_library) && node == first {
					c.report(codeLibraryAnnotations, a)
				} else if constructor, ok := e.Element().(model.ConstructorElement); ok &&
					elementIs(constructor.EnclosingElement(), "pragma", "dart:core") {
					if value := e.ComputeConstantValue(); value != nil {
						if field := value.GetField("name"); field != nil {
							if name := field.ToStringValue(); name != nil && *name == "dart2js:late:trust" {
								c.report(codeLibraryAnnotations, a)
							}
						}
					}
				}
			}
		}
		for _, dir := range n.Directives().Slice() {
			switch dir.(type) {
			case *ast.PartOfDirective:
				return
			case *ast.LibraryDirective:
			default:
				check(dir)
			}
		}
		for _, decl := range n.Declarations().Slice() {
			check(decl)
		}
	})
}
