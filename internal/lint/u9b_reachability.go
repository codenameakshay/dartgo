package lint

import (
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bReachability() {
	define(codeUnreachableFromMain.Name, func(r *registry) {
		r.after = append(r.after, checkReachabilityFromMain)
	})
}

type reachabilityDecl struct {
	node    ast.Declaration
	element model.Element
	token   *scanner.Token
	file    int
}

func checkReachabilityFromMain(c *context) {
	var declarations []reachabilityDecl
	var pending []int
	for file, f := range c.library.Files {
		for _, node := range f.Unit.Declarations().Slice() {
			if fn, ok := node.(*ast.FunctionDeclaration); ok && fn.DeclaredFragment() != nil && (fn.Name().Lexeme() == "main" ||
				reachabilityAnnotation(fn, true)) {
				pending = append(pending, len(declarations))
			}
			declarations = appendReachabilityDeclarations(declarations, node, file, nil)
		}
	}
	if len(pending) == 0 {
		return
	}
	indices := make(map[model.Element]int, len(declarations))
	nodeIndices := make(map[ast.Declaration]int, len(declarations))
	for i, d := range declarations {
		indices[d.element.BaseElement()] = i
		if variable, ok := d.element.(model.PropertyInducingElement); ok {
			if getter := variable.Getter(); getter != nil {
				indices[getter.BaseElement()] = i
			}
			if setter := variable.Setter(); setter != nil {
				indices[setter.BaseElement()] = i
			}
		}
		nodeIndices[d.node] = i
	}
	used := make([]bool, len(declarations))
	use := func(e model.Element) {
		if i, ok := indices[e.BaseElement()]; ok && !used[i] {
			used[i] = true
			pending = append(pending, i)
		}
	}
	// add marks the top-level declaration around e, and e itself if it is a public member. It
	// does not mark a member because of something declared inside it, such as a parameter.
	add := func(e model.Element) {
		if e == nil {
			return
		}
		top, enclosing := e, e.EnclosingElement()
		for p := enclosing; p != nil; p = p.EnclosingElement() {
			if _, library := p.(model.LibraryElement); library {
				break
			}
			top = p
		}
		use(top)
		if enclosing == nil || e.IsPrivate() || enclosing.IsPrivate() {
			return
		}
		switch enclosing.(type) {
		case model.InterfaceElement, model.ExtensionElement:
			use(e)
		}
	}
	for len(pending) > 0 {
		i := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		used[i] = true
		reachabilityReferences(declarations[i].node, add)
	}
	for i, d := range declarations {
		if used[i] || d.element.IsPrivate() || d.element.Metadata().HasVisibleForTesting() ||
			reachabilityAnnotation(d.node, false) {
			continue
		}
		if !sdkver.Before(3, 13, 0) {
			// Before Dart 3.13, unused members inside an unused enclosing declaration were still reported.
			if parent := ancestor[ast.Declaration](d.node); parent != nil {
				if i, ok := nodeIndices[parent]; ok && !used[i] {
					continue
				}
			}
		}
		file := *c
		file.file = c.library.Files[d.file]
		name := d.element.DisplayName()
		if n, ok := d.node.(*ast.ConstructorDeclaration); ok {
			name = d.element.EnclosingElement().DisplayName() + ".new"
			if token := n.Name(); token != nil {
				name = d.element.EnclosingElement().DisplayName() + "." + token.Lexeme()
			}
		}
		if d.token == nil {
			file.report(codeUnreachableFromMain, d.node, name)
		} else {
			file.report(codeUnreachableFromMain, d.token, name)
		}
	}
}

func appendReachabilityDeclarations(out []reachabilityDecl, d ast.Declaration, file int, owner model.InterfaceElement) []reachabilityDecl {
	var fragment model.Fragment
	var token *scanner.Token
	var members []ast.ClassMember
	switch n := d.(type) {
	case *ast.TopLevelVariableDeclaration:
		for _, n := range n.Variables().Variables().Slice() {
			out = appendReachabilityDeclarations(out, n, file, nil)
		}
		return out
	case *ast.FieldDeclaration:
		for _, n := range n.Fields().Variables().Slice() {
			out = appendReachabilityDeclarations(out, n, file, owner)
		}
		return out
	case *ast.VariableDeclaration:
		fragment, token = n.DeclaredFragment(), n.Name()
		if fragment != nil && owner != nil {
			if f, ok := fragment.Element().(model.FieldElement); ok && reachabilityOverride(owner, f.Getter()) {
				return out
			}
		}
	case *ast.FunctionDeclaration:
		fragment, token = n.DeclaredFragment(), n.Name()
	case *ast.ClassTypeAlias:
		fragment, token = n.DeclaredFragment(), n.Name()
	case *ast.GenericTypeAlias:
		fragment, token = n.DeclaredFragment(), n.Name()
	case *ast.FunctionTypeAlias:
		fragment, token = n.DeclaredFragment(), n.Name()
	case *ast.ClassDeclaration:
		fragment, token = n.DeclaredFragment(), n.NamePart().TypeName()
		if body, ok := n.Body().(*ast.BlockClassBody); ok {
			members = body.Members().Slice()
		}
	case *ast.EnumDeclaration:
		fragment, token = n.DeclaredFragment(), n.NamePart().TypeName()
		members = n.Body().Members().Slice()
	case *ast.MixinDeclaration:
		fragment, token = n.DeclaredFragment(), n.Name()
		members = n.Body().Members().Slice()
	case *ast.ExtensionDeclaration:
		fragment, token = n.DeclaredFragment(), n.Name()
		members = n.Body().Members().Slice()
	case *ast.ExtensionTypeDeclaration:
		fragment, token = n.DeclaredFragment(), n.NamePart().TypeName()
		if body, ok := n.Body().(*ast.BlockClassBody); ok {
			members = body.Members().Slice()
		}
	case *ast.ConstructorDeclaration:
		if _, enum := owner.(model.EnumElement); enum {
			return out
		}
		fragment, token = n.DeclaredFragment(), n.Name()
		if token == nil {
			if name := n.TypeName(); name != nil {
				token = name.Token()
			} else {
				token = n.FirstTokenAfterCommentAndMetadata()
			}
		}
	case *ast.MethodDeclaration:
		fragment, token = n.DeclaredFragment(), n.Name()
		switch name := token.Lexeme(); name {
		case "setUp", "tearDown", "setUpClass", "tearDownClass":
			return out
		default:
			if strings.HasPrefix(name, "test_") || strings.HasPrefix(name, "solo_test_") {
				return out
			}
		}
		if fragment != nil && reachabilityOverride(owner, fragment.Element()) {
			return out
		}
	}
	if fragment == nil || fragment.Element() == nil {
		return out
	}
	e := fragment.Element()
	out = append(out, reachabilityDecl{d, e, token, file})
	if !e.IsPrivate() {
		class, _ := e.(model.InterfaceElement)
		if _, ext := d.(*ast.ExtensionTypeDeclaration); ext {
			class = nil
		}
		for _, member := range members {
			out = appendReachabilityDeclarations(out, member, file, class)
		}
	}
	return out
}

func reachabilityOverride(owner model.InterfaceElement, e model.Element) bool {
	if owner == nil || e == nil {
		return false
	}
	name := model.Name_forElement(e)
	return name != nil && len(owner.GetOverridden(name)) != 0
}

func reachabilityAnnotation(n ast.Declaration, entryPoint bool) bool {
	for _, a := range n.Metadata().Slice() {
		e := a.Element()
		if !entryPoint {
			if ctor, ok := e.(model.ConstructorElement); ok &&
				elementIs(ctor.EnclosingElement(), "Preview", "package:flutter/src/widget_previews/widget_previews.dart") {
				switch n := n.(type) {
				case *ast.ConstructorDeclaration, *ast.FunctionDeclaration:
					return true
				case *ast.MethodDeclaration:
					if n.IsStatic() {
						return true
					}
				}
			}
			continue
		}
		var t model.DartType
		switch e := e.(type) {
		case model.ConstructorElement:
			t = e.ReturnType()
		case model.GetterElement:
			t = e.ReturnType()
		}
		if isType(t, "Preview", "package:flutter/src/widget_previews/widget_previews.dart") {
			return true
		}
		if it, ok := t.(model.InterfaceType); ok && it.Element().DisplayName() == "pragma" && it.Element().Library().IsDartCore() {
			if annotation := a.ElementAnnotation(); annotation != nil {
				if value := annotation.ComputeConstantValue(); value != nil {
					if field := value.GetField("name"); field != nil {
						if name := field.ToStringValue(); name != nil && *name == "vm:entry-point" {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func reachabilityExternalType(n ast.TypeAnnotation) bool {
	for {
		outer, ok := n.Parent().(ast.TypeAnnotation)
		if !ok {
			break
		}
		n = outer
	}
	switch p := n.Parent().(type) {
	case *ast.MethodDeclaration:
		return p.ExternalKeyword() != nil && p.ReturnType() == n
	case *ast.VariableDeclarationList:
		switch d := p.Parent().(type) {
		case *ast.FieldDeclaration:
			return d.ExternalKeyword() != nil
		case *ast.TopLevelVariableDeclaration:
			return d.ExternalKeyword() != nil
		}
	}
	return false
}

func reachabilityReferences(root ast.Declaration, add func(model.Element)) {
	addType := func(t *ast.NamedType) {
		if t != nil {
			add(t.Element())
		}
	}
	implicitSuper := func(class *ast.ClassDeclaration) {
		if class != nil && class.DeclaredFragment() != nil {
			e := class.DeclaredFragment().Element().(model.ClassElement)
			if t := e.Supertype(); t != nil {
				if super, ok := t.Element().(model.InterfaceElement); ok {
					add(super.UnnamedConstructor())
				}
			}
		}
	}
	visit := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ClassDeclaration:
			if e := n.ExtendsClause(); e != nil {
				addType(e.Superclass())
			}
			if w := n.WithClause(); w != nil {
				for _, t := range w.MixinTypes().Slice() {
					addType(t)
				}
			}
			if i := n.ImplementsClause(); i != nil {
				for _, t := range i.Interfaces().Slice() {
					addType(t)
				}
			}
			body, block := n.Body().(*ast.BlockClassBody)
			if !block || !slices.ContainsFunc(body.Members().Slice(), func(member ast.ClassMember) bool {
				_, constructor := member.(*ast.ConstructorDeclaration)
				return constructor
			}) {
				implicitSuper(n)
			}
			if n.DeclaredFragment() != nil {
				for _, a := range n.Metadata().Slice() {
					if elementIs(a.Element(), "reflectiveTest", "package:test_reflective_loader/test_reflective_loader.dart") {
						add(n.DeclaredFragment().Element().(model.ClassElement).UnnamedConstructor())
					}
				}
			}
		case *ast.ConstructorDeclaration:
			if !slices.ContainsFunc(n.Initializers().Slice(), func(i ast.ConstructorInitializer) bool {
				_, super := i.(*ast.SuperConstructorInvocation)
				return super
			}) {
				implicitSuper(ancestor[*ast.ClassDeclaration](n))
			}
		case *ast.ExtensionTypeDeclaration:
			if i := n.ImplementsClause(); i != nil {
				for _, t := range i.Interfaces().Slice() {
					addType(t)
				}
			}
		case *ast.ConstructorName:
			if ancestor[*ast.ConstantPattern](n) == nil {
				add(n.Element())
			}
		case *ast.SuperConstructorInvocation:
			add(n.Element())
		case *ast.RedirectingConstructorInvocation:
			add(n.Element())
		case *ast.SimpleIdentifier:
			add(n.Element())
		case *ast.Annotation:
			add(n.Element())
		case *ast.MethodDeclaration:
			if !n.IsStatic() && n.Name().Lexeme() == "toJson" && n.DeclaredFragment() != nil {
				add(n.DeclaredFragment().Element())
			}
		case *ast.NamedType:
			switch n.Element().(type) {
			case model.TypeAliasElement, model.ExtensionTypeElement:
				addType(n)
			default:
				_, literal := n.Parent().(*ast.TypeLiteral)
				if (!sdkver.Before(3, 12, 0) && literal) || ancestor[*ast.TypeArgumentList](n) != nil ||
					reachabilityExternalType(n) {
					addType(n)
				}
			}
		case *ast.PatternField:
			add(n.Element())
		case *ast.BinaryExpression:
			if !sdkver.Before(3, 13, 0) {
				add(n.Element())
			}
		case *ast.IndexExpression:
			if !sdkver.Before(3, 13, 0) {
				add(n.Element())
			}
		case *ast.AssignmentExpression:
			add(n.ReadElement())
			add(n.WriteElement())
		case *ast.PrefixExpression:
			if !sdkver.Before(3, 13, 0) {
				add(n.Element())
			}
			add(n.ReadElement())
			add(n.WriteElement())
		case *ast.PostfixExpression:
			if !sdkver.Before(3, 13, 0) {
				add(n.Element())
			}
			add(n.ReadElement())
			add(n.WriteElement())
		}
		return true
	}
	if v, ok := root.(*ast.VariableDeclaration); ok {
		if list, ok := v.Parent().(*ast.VariableDeclarationList); ok && list.Type() != nil {
			ast.Walk(list.Type(), visit)
		}
	}
	ast.Walk(root, visit)
}
