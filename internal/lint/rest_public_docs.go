package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerRestPublicDocs() {
	define(codePublicMemberApiDocs.Name, func(r *registry) {
		onPublicDocs(r, func(c *context, n *ast.ClassDeclaration) {
			if declarationElement(n.DeclaredFragment()) != nil {
				// Before Dart 3.12, empty class bodies (`class C();`) were skipped.
				if _, block := n.Body().(*ast.BlockClassBody); !block && sdkver.Before(3, 12, 0) {
					return
				}
				checkPublicTypeDocs(c, n, n.NamePart().TypeName(), n.Body().Members().Slice())
			}
		})
		onPublicDocs(r, func(c *context, n *ast.ClassTypeAlias) {
			checkPublicDoc(c, n, n.Name(), declarationElement(n.DeclaredFragment()))
		})
		onPublicDocs(r, func(c *context, n *ast.CompilationUnit) {
			var members []documentedMember
			for _, d := range n.Declarations().Slice() {
				if n, ok := d.(*ast.FunctionDeclaration); ok && !privateToken(n.Name()) && n.Name().Lexeme() != "main" {
					members = append(members, documentedMember{n, n.Name(), declarationElement(n.DeclaredFragment()), n.IsGetter(), n.IsSetter()})
				}
			}
			checkAccessorDocs(c, members)
		})
		onPublicDocs(r, func(c *context, n *ast.ConstructorDeclaration) {
			// Before Dart 3.12, `new` constructor syntax was not supported.
			if sdkver.Before(3, 12, 0) && n.TypeName() == nil && n.NewKeyword() != nil {
				return
			}
			parent := n.Parent().Parent()
			if _, enum := parent.(*ast.EnumDeclaration); enum || privateDocMember(n) || privateToken(n.Name()) || internalDocDeclaration(parent) {
				return
			}
			if cl, ok := parent.(*ast.ClassDeclaration); ok {
				if e, ok := declarationElement(cl.DeclaredFragment()).(model.ClassElement); ok &&
					(e.IsSealed() || e.IsAbstract() && (e.IsFinal() || e.IsInterface())) {
					return
				}
			}
			var at any = n.Name()
			switch {
			case n.Name() != nil:
			case n.TypeName() != nil:
				at = n.TypeName()
			case n.NewKeyword() != nil:
				at = n.NewKeyword()
			default:
				at = n.FactoryKeyword()
			}
			checkDoc(c, n, at, nil)
		})
		onPublicDocs(r, func(c *context, n *ast.EnumConstantDeclaration) {
			if !privateDocMember(n) {
				checkPublicDoc(c, n, n.Name(), declarationElement(n.DeclaredFragment()))
			}
		})
		onPublicDocs(r, func(c *context, n *ast.EnumDeclaration) {
			if name := n.NamePart().TypeName(); !privateToken(name) {
				checkDoc(c, n, name, nil)
				checkMethodDocs(c, n.Body().Members().Slice())
			}
		})
		onPublicDocs(r, func(c *context, n *ast.ExtensionDeclaration) {
			if n.Name() != nil {
				checkPublicTypeDocs(c, n, n.Name(), n.Body().Members().Slice())
			}
		})
		onPublicDocs(r, func(c *context, n *ast.ExtensionTypeDeclaration) {
			if declarationElement(n.DeclaredFragment()) != nil {
				checkPublicTypeDocs(c, n, n.NamePart().TypeName(), n.Body().Members().Slice())
			}
		})
		onPublicDocs(r, func(c *context, n *ast.FieldDeclaration) {
			if internalDocDeclaration(n) || privateDocMember(n) || !n.IsStatic() && extensionTypeMember(n) {
				return
			}
			checkVariableDocs(c, n.Fields())
		})
		onPublicDocs(r, func(c *context, n *ast.FunctionTypeAlias) {
			checkPublicDoc(c, n, n.Name(), declarationElement(n.DeclaredFragment()))
		})
		onPublicDocs(r, func(c *context, n *ast.GenericTypeAlias) {
			checkPublicDoc(c, n, n.Name(), declarationElement(n.DeclaredFragment()))
		})
		onPublicDocs(r, func(c *context, n *ast.MixinDeclaration) {
			checkPublicTypeDocs(c, n, n.Name(), n.Body().Members().Slice())
		})
		onPublicDocs(r, func(c *context, n *ast.PrimaryConstructorBody) {
			// Before Dart 3.12, primary constructors and bodies were not checked.
			if sdkver.Before(3, 12, 0) {
				return
			}
			if _, class := n.Parent().Parent().(*ast.ClassDeclaration); class && !privateDocMember(n) &&
				(sdkver.Before(3, 14, 0) || !effectivelyPrivateDocs(n.Parent().Parent())) {
				checkDoc(c, n, n.ThisKeyword(), nil)
			}
		})
		onPublicDocs(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			if sdkver.Before(3, 12, 0) {
				return
			}
			if sdkver.Before(3, 14, 0) {
				// Before Dart 3.14, primary constructors did not check @internal, declaring parameters, or effectively private classes.
				if n.Body() != nil || privateToken(n.TypeName()) {
					return
				}
				if ctor := n.ConstructorName(); ctor != nil && privateToken(ctor.Name()) {
					return
				}
				if _, class := n.Parent().(*ast.ClassDeclaration); !class {
					return
				}
				name := n.TypeName()
				if ctor := n.ConstructorName(); ctor != nil {
					name = ctor.Name()
				}
				c.report(codePublicMemberApiDocs, name)
				return
			}
			if _, class := n.Parent().(*ast.ClassDeclaration); !class || privateToken(n.TypeName()) || internalDocDeclaration(n.Parent()) {
				return
			}
			for _, p := range n.FormalParameters().Parameters().Slice() {
				if privateToken(p.Name()) || p.DeclaredFragment() == nil {
					continue
				}
				if e, ok := p.DeclaredFragment().Element().(model.FieldFormalParameterElement); ok && e.IsDeclaring() {
					if overriddenMember(e.Field()) == nil && p.DocumentationComment() == nil {
						c.report(codePublicMemberApiDocs, p.Name())
					}
				}
			}
			if n.Body() != nil || effectivelyPrivateDocs(n.Parent()) {
				return
			}
			name := n.TypeName()
			if ctor := n.ConstructorName(); ctor != nil {
				name = ctor.Name()
			}
			if !privateToken(name) {
				c.report(codePublicMemberApiDocs, name)
			}
		})
		onPublicDocs(r, func(c *context, n *ast.TopLevelVariableDeclaration) {
			checkVariableDocs(c, n.Variables())
		})
	})
}

func onPublicDocs[N ast.Node](r *registry, visit func(*context, N)) {
	on(r, func(c *context, n N) {
		if pkg, ok := resolvedLintLibPackage(c); ok && !pkg.Basic {
			visit(c, n)
		}
	})
}

func declarationElement(f model.Fragment) model.Element {
	if f == nil {
		return nil
	}
	return f.Element()
}

func privateDocMember(n ast.Node) bool {
	if n.Parent() == nil {
		return false
	}
	switch d := n.Parent().Parent().(type) {
	case *ast.ClassDeclaration:
		return privateToken(d.NamePart().TypeName())
	case *ast.EnumDeclaration:
		return privateToken(d.NamePart().TypeName())
	case *ast.ExtensionDeclaration:
		return d.Name() == nil || privateToken(d.Name())
	case *ast.ExtensionTypeDeclaration:
		return privateToken(d.NamePart().TypeName())
	case *ast.MixinDeclaration:
		return privateToken(d.Name())
	}
	return false
}

func internalDocDeclaration(n ast.Node) bool {
	for ; n != nil; n = n.Parent() {
		var f model.Fragment
		switch d := n.(type) {
		case *ast.ClassDeclaration:
			f = d.DeclaredFragment()
		case *ast.ClassTypeAlias:
			f = d.DeclaredFragment()
		case *ast.EnumDeclaration:
			f = d.DeclaredFragment()
		case *ast.ExtensionDeclaration:
			f = d.DeclaredFragment()
		case *ast.ExtensionTypeDeclaration:
			f = d.DeclaredFragment()
		case *ast.FunctionDeclaration:
			f = d.DeclaredFragment()
		case *ast.FunctionTypeAlias:
			f = d.DeclaredFragment()
		case *ast.GenericTypeAlias:
			f = d.DeclaredFragment()
		case *ast.MixinDeclaration:
			f = d.DeclaredFragment()
		case ast.CompilationUnitMember:
			return false
		default:
			continue
		}
		e := declarationElement(f)
		return e != nil && e.Metadata().HasInternal()
	}
	return false
}

func checkDoc(c *context, n ast.Declaration, at any, e model.Element) bool {
	internal := internalDocDeclaration(n)
	if v, ok := e.(model.TopLevelVariableElement); ok {
		internal = v.Metadata().HasInternal()
	}
	if internal || n.DocumentationComment() != nil || overriddenMember(e) != nil {
		return false
	}
	switch at := at.(type) {
	case *scanner.Token:
		if at != nil {
			c.reportSpan(codePublicMemberApiDocs, at.Offset, at.End())
		}
	case ast.Node:
		c.reportSpan(codePublicMemberApiDocs, at.Offset(), at.End())
	}
	return true
}

func checkPublicDoc(c *context, n ast.Declaration, name *scanner.Token, e model.Element) {
	if !privateToken(name) {
		checkDoc(c, n, name, e)
	}
}

func checkVariableDocs(c *context, list *ast.VariableDeclarationList) {
	for _, v := range list.Variables().Slice() {
		checkPublicDoc(c, v, v.Name(), declarationElement(v.DeclaredFragment()))
	}
}

func checkPublicTypeDocs(c *context, n ast.Declaration, name *scanner.Token, members []ast.ClassMember) {
	if !privateToken(name) && !internalDocDeclaration(n) {
		checkDoc(c, n, name, nil)
		checkMethodDocs(c, members)
	}
}

type documentedMember struct {
	node           ast.Declaration
	name           *scanner.Token
	element        model.Element
	getter, setter bool
}

func checkMethodDocs(c *context, declarations []ast.ClassMember) {
	var members []documentedMember
	for _, d := range declarations {
		if n, ok := d.(*ast.MethodDeclaration); ok && !privateToken(n.Name()) {
			members = append(members, documentedMember{n, n.Name(), declarationElement(n.DeclaredFragment()), n.IsGetter(), n.IsSetter()})
		}
	}
	checkAccessorDocs(c, members)
}

func checkAccessorDocs(c *context, members []documentedMember) {
	getters := map[string]ast.Declaration{}
	for _, m := range members {
		if m.getter {
			getters[m.name.Lexeme()] = m.node
		}
	}
	missing := map[string]bool{}
	for _, m := range members {
		if m.getter && getters[m.name.Lexeme()] == m.node && checkDoc(c, m.node, m.name, m.element) {
			missing[m.name.Lexeme()] = true
		}
	}
	for _, m := range members {
		if m.setter && missing[m.name.Lexeme()] || !m.getter && !m.setter {
			checkDoc(c, m.node, m.name, m.element)
		}
	}
}

func effectivelyPrivateDocs(n ast.Node) bool {
	cl, ok := n.(*ast.ClassDeclaration)
	if !ok {
		return false
	}
	e, ok := declarationElement(cl.DeclaredFragment()).(model.ClassElement)
	return ok && (e.IsPrivate() || e.IsSealed() || e.IsAbstract() && (e.IsFinal() || e.IsInterface()))
}
