package lint

import (
	"reflect"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerPrivateApi() {
	defineNode(codeLibraryPrivateTypesInPublicApi, func(c *context, n *ast.CompilationUnit) {
		if f := n.DeclaredFragment(); f != nil && !privateAPIElement(f.Element()) {
			for _, d := range n.Declarations().Slice() {
				checkPublicAPI(c, d)
			}
		}
	})
}

func privateAPIToken(t *scanner.Token) bool {
	return t != nil && strings.HasPrefix(t.Lexeme(), "_")
}

func privateAPIElement(e model.Element) bool {
	return e != nil && e.Name() != nil && strings.HasPrefix(*e.Name(), "_")
}

func privateAPIConstructor(e model.ConstructorFragment) bool {
	if e == nil {
		return false
	}
	parent := e.Element().EnclosingElement()
	switch p := parent.(type) {
	case model.EnumElement:
		return true
	case model.ClassElement:
		return p.Metadata().HasInternal() || p.IsSealed() || p.IsAbstract() && (p.IsFinal() || p.IsInterface())
	default:
		return parent != nil && parent.Metadata().HasInternal()
	}
}

func checkPublicAPI(c *context, n ast.Node) {
	visit := func(x ast.Node) {
		if x != nil && !reflect.ValueOf(x).IsNil() {
			checkPublicAPI(c, x)
		}
	}
	varList := func(list *ast.VariableDeclarationList) {
		for _, v := range list.Variables().Slice() {
			if !privateAPIToken(v.Name()) {
				visit(list.Type())
				return
			}
		}
	}
	switch n := n.(type) {
	case *ast.ClassDeclaration:
		p := n.NamePart()
		if !privateAPIToken(p.TypeName()) {
			visit(p.TypeParameters())
			for _, member := range n.Body().Members().Slice() {
				visit(member)
			}
			if ctor, ok := p.(*ast.PrimaryConstructorDeclaration); ok {
				visit(ctor)
			}
		}
	case *ast.ClassTypeAlias:
		if !privateAPIToken(n.Name()) {
			// Before Dart 3.13, the superclass of a class type alias was also checked.
			if sdkver.Before(3, 13, 0) {
				visit(n.Superclass())
			}
			visit(n.TypeParameters())
		}
	case *ast.ConstructorDeclaration:
		if !privateAPIToken(n.Name()) && !privateAPIConstructor(n.DeclaredFragment()) {
			visit(n.Parameters())
		}
	case *ast.PrimaryConstructorDeclaration:
		p := n.ConstructorName()
		if (p == nil || !privateAPIToken(p.Name())) && !privateAPIConstructor(n.DeclaredFragment()) {
			visit(n.FormalParameters())
		}
	case *ast.EnumDeclaration:
		if !privateAPIToken(n.NamePart().TypeName()) {
			visit(n.NamePart().TypeParameters())
			for _, member := range n.Body().Members().Slice() {
				visit(member)
			}
		}
	case *ast.ExtensionDeclaration:
		if n.Name() != nil && !privateAPIToken(n.Name()) {
			visit(n.TypeParameters())
			if o := n.OnClause(); o != nil {
				visit(o.ExtendedType())
			}
			for _, member := range n.Body().Members().Slice() {
				visit(member)
			}
		}
	case *ast.ExtensionTypeDeclaration:
		p := n.NamePart()
		if !privateAPIToken(p.TypeName()) {
			visit(p.TypeParameters())
			if ctor, ok := p.(*ast.PrimaryConstructorDeclaration); ok {
				for _, param := range ctor.FormalParameters().Parameters().Slice() {
					if p, ok := param.(*ast.RegularFormalParameter); ok && p.Name() != nil && !privateAPIToken(p.Name()) {
						visit(p.Type())
					}
				}
			}
			for _, member := range n.Body().Members().Slice() {
				visit(member)
			}
		}
	case *ast.FieldDeclaration:
		if ancestor[*ast.ExtensionTypeDeclaration](n) == nil || n.IsStatic() {
			varList(n.Fields())
		}
	case *ast.TopLevelVariableDeclaration:
		varList(n.Variables())
	case *ast.FunctionDeclaration:
		if !privateAPIToken(n.Name()) {
			visit(n.ReturnType())
			visit(n.FunctionExpression().TypeParameters())
			visit(n.FunctionExpression().Parameters())
		}
	case *ast.MethodDeclaration:
		if !privateAPIToken(n.Name()) {
			visit(n.ReturnType())
			visit(n.TypeParameters())
			visit(n.Parameters())
		}
	case *ast.FunctionTypeAlias:
		if !privateAPIToken(n.Name()) {
			visit(n.ReturnType())
			visit(n.TypeParameters())
			visit(n.Parameters())
		}
	case *ast.GenericTypeAlias:
		if !privateAPIToken(n.Name()) {
			visit(n.TypeParameters())
			if fn, ok := n.Type().(*ast.GenericFunctionType); ok {
				visit(fn)
			}
		}
	case *ast.GenericFunctionType:
		visit(n.ReturnType())
		visit(n.TypeParameters())
		visit(n.Parameters())
	case *ast.MixinDeclaration:
		if !privateAPIToken(n.Name()) {
			if o := n.OnClause(); o != nil {
				for _, constraint := range o.SuperclassConstraints().Slice() {
					visit(constraint)
				}
			}
			visit(n.TypeParameters())
			for _, member := range n.Body().Members().Slice() {
				visit(member)
			}
		}
	case *ast.FormalParameterList:
		for _, p := range n.Parameters().Slice() {
			visit(p)
		}
	case ast.FormalParameter:
		if n.IsNamed() && privateAPIToken(n.Name()) {
			return
		}
		visit(n.Type())
		if p, ok := n.(*ast.RegularFormalParameter); ok {
			if suffix := p.FunctionTypedSuffix(); suffix != nil {
				visit(suffix.TypeParameters())
				visit(suffix.FormalParameters())
			}
		} else if f := n.DeclaredFragment(); n.Type() == nil && f != nil {
			if t, ok := f.Element().(model.FormalParameterElement).Type().(model.InterfaceType); ok && privateAPIElement(t.Element()) {
				c.report(codeLibraryPrivateTypesInPublicApi, n.Name())
			}
		}
	case *ast.NamedType:
		if privateAPIElement(n.Element()) {
			c.report(codeLibraryPrivateTypesInPublicApi, n.Name())
		}
		if args := n.TypeArguments(); args != nil {
			for _, arg := range args.Arguments().Slice() {
				visit(arg)
			}
		}
	case *ast.TypeParameterList:
		for _, t := range n.TypeParameters().Slice() {
			visit(t.Bound())
		}
	}
}
