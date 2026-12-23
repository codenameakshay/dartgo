package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerRestDeclarations() {
	define(codeAvoidPrivateTypedefFunctions.Name, func(r *registry) {
		on(r, func(c *context, n *ast.FunctionTypeAlias) { checkPrivateTypedef(c, n.Name()) })
		on(r, func(c *context, n *ast.GenericTypeAlias) {
			if n.TypeParameters() != nil {
				return
			}
			switch n.Type().(type) {
			case *ast.NamedType, *ast.RecordTypeAnnotation:
				return
			}
			checkPrivateTypedef(c, n.Name())
		})
	})
	defineNode(codeOneMemberAbstracts, func(c *context, n *ast.ClassDeclaration) {
		if n.AbstractKeyword() == nil || n.ExtendsClause() != nil || n.AugmentKeyword() != nil || n.DeclaredFragment() == nil {
			return
		}
		e, ok := n.DeclaredFragment().Element().(model.ClassElement)
		if !ok || len(e.Interfaces()) != 0 || len(e.Mixins()) != 0 || len(e.Fields()) != 0 {
			return
		}
		methods := e.Methods()
		if len(methods) == 1 && methods[0].IsAbstract() && methods[0].Name() != nil {
			c.report(codeOneMemberAbstracts, n.NamePart().TypeName(), *methods[0].Name())
		}
	})
}

func checkPrivateTypedef(c *context, name *scanner.Token) {
	if !privateToken(name) {
		return
	}
	count := 0
	for _, f := range c.library.Files {
		f.Unit.Accept(lintWalk(func(n ast.Node) bool {
			if t, ok := n.(*ast.NamedType); ok && t.Name().Lexeme() == name.Lexeme() {
				count++
			}
			return count <= 1
		}))
		if count > 1 {
			return
		}
	}
	c.report(codeAvoidPrivateTypedefFunctions, name)
}
