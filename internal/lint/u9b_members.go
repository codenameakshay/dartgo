package lint

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerU9bMembers() {
	defineNode(codeAnnotateRedeclares, func(c *context, n *ast.MethodDeclaration) {
		if n.IsStatic() || ancestor[*ast.ExtensionTypeDeclaration](n) == nil || n.DeclaredFragment() == nil {
			return
		}
		e := n.DeclaredFragment().Element()
		if e.Metadata().HasRedeclare() || e.Name() == nil {
			return
		}
		if owner, ok := e.EnclosingElement().(model.InterfaceElement); ok &&
			owner.GetInheritedMember(model.NewName_forLibrary(e.Library(), *e.Name())) != nil {
			c.report(codeAnnotateRedeclares, n.Name(), e.DisplayName())
		}
	})
	defineNode(codeAvoidClassesWithOnlyStaticMembers, func(c *context, n *ast.ClassDeclaration) {
		if augmented(n) || n.DeclaredFragment() == nil {
			return
		}
		e := n.DeclaredFragment().Element().(model.ClassElement)
		if e.IsSealed() {
			return
		}
		for _, member := range e.InterfaceMembers().Values() {
			if owner, ok := member.EnclosingElement().(model.ClassElement); ok && !owner.IsDartCoreObject() {
				return
			}
		}
		for _, constructor := range e.Constructors() {
			if !constructor.IsDefaultConstructor() {
				return
			}
		}
		for _, method := range e.Methods() {
			if !method.IsStatic() {
				return
			}
		}
		if len(e.Methods()) > 0 || slices.ContainsFunc(e.Fields(), func(field model.FieldElement) bool { return !field.IsConst() }) {
			c.report(codeAvoidClassesWithOnlyStaticMembers, n.NamePart().TypeName())
		}
	})
	defineNode(codeAvoidEqualsAndHashCodeOnMutableClasses, func(c *context, n *ast.MethodDeclaration) {
		name := n.Name().Lexeme()
		if augmented(n) || name != "==" && (name != "hashCode" || !n.IsGetter()) {
			return
		}
		if class := ancestor[*ast.ClassDeclaration](n); class != nil && class.DeclaredFragment() != nil {
			e := class.DeclaredFragment().Element().(model.ClassElement)
			if !e.Metadata().HasImmutable() && !slices.ContainsFunc(e.AllSupertypes(), func(t model.InterfaceType) bool {
				return t.Element().Metadata().HasImmutable()
			}) {
				c.report(codeAvoidEqualsAndHashCodeOnMutableClasses, n.FirstTokenAfterCommentAndMetadata(), name)
			}
		}
	})
	define(codeAvoidFieldInitializersInConstClasses.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ConstructorFieldInitializer) {
			var constructor model.ConstructorElement
			switch p := n.Parent().(type) {
			case *ast.ConstructorDeclaration:
				if f := p.DeclaredFragment(); f != nil {
					constructor, _ = f.Element().(model.ConstructorElement)
				}
			case *ast.PrimaryConstructorBody:
				constructor = primaryBodyElement(p)
			}
			if constructor == nil || !constructor.IsConst() {
				return
			}
			if owner, ok := constructor.EnclosingElement().(model.ClassElement); ok && len(owner.Constructors()) == 1 &&
				!referencesConstructorParameter(n.Expression(), constructor) {
				c.report(codeAvoidFieldInitializersInConstClasses, n)
			}
		})
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if augmented(n) || n.IsStatic() || !n.Fields().IsFinal() {
				return
			}
			if class, ok := n.Parent().Parent().(*ast.ClassDeclaration); ok && class.DeclaredFragment() != nil &&
				slices.ContainsFunc(class.DeclaredFragment().Element().(model.ClassElement).Constructors(), model.ConstructorElement.IsConst) {
				for _, variable := range n.Fields().Variables().Slice() {
					if variable.Initializer() != nil {
						if p, ok := class.NamePart().(*ast.PrimaryConstructorDeclaration); ok && p.DeclaredFragment() != nil {
							if ctor, ok := p.DeclaredFragment().Element().(model.ConstructorElement); ok && referencesConstructorParameter(variable.Initializer(), ctor) {
								continue
							}
						}
						c.report(codeAvoidFieldInitializersInConstClasses, variable)
					}
				}
			}
		})
	})
	defineNode(codeAvoidImplementingValueTypes, func(c *context, n *ast.ClassDeclaration) {
		if clause := n.ImplementsClause(); clause != nil {
			for _, ref := range clause.Interfaces().Slice() {
				if t, ok := ref.Type().(model.InterfaceType); ok {
					e := t.Element().(model.InterfaceElement).GetInterfaceMember(model.NewName(nil, "=="))
					if e != nil {
						if owner := e.EnclosingElement(); owner != nil && owner.Library() != nil && !owner.Library().IsDartCore() {
							c.report(codeAvoidImplementingValueTypes, ref)
						}
					}
				}
			}
		}
	})
	defineNode(codeAvoidJsRoundedInts, func(c *context, n *ast.IntegerLiteral) {
		if n.Value() != nil && dartToInt(float64(*n.Value())) != *n.Value() {
			c.report(codeAvoidJsRoundedInts, n)
		}
	})
	defineNode(codeAvoidSettersWithoutGetters, func(c *context, n *ast.MethodDeclaration) {
		if !n.IsSetter() || n.DeclaredFragment() == nil {
			return
		}
		e := n.DeclaredFragment().Element()
		owner, ok := e.EnclosingElement().(model.InterfaceElement)
		if !ok || e.Name() == nil {
			return
		}
		switch owner.(type) {
		case model.ClassElement, model.EnumElement, model.ExtensionTypeElement:
		default:
			return
		}
		name := model.Name_forElement(e)
		if name != nil && len(owner.GetOverridden(name)) == 0 &&
			owner.GetGetter(*e.Name()) == nil && owner.GetInheritedConcreteMember(name.ForGetter()) == nil {
			c.report(codeAvoidSettersWithoutGetters, n.Name())
		}
	})
	defineNode(codeAvoidSlowAsyncIo, func(c *context, n *ast.MethodInvocation) {
		e, ok := n.MethodName().Element().(model.MethodElement)
		if !ok {
			return
		}
		owner, ok := e.EnclosingElement().(model.ClassElement)
		if !ok {
			return
		}
		name := n.MethodName().Name()
		if elementInNamedLibrary(owner, "File", "dart.io") && name == "lastModified" ||
			elementInNamedLibrary(owner, "FileSystemEntity", "dart.io") && slices.Contains(
				[]string{"exists", "isDirectory", "isFile", "isLink", "stat", "type"}, name) {
			c.report(codeAvoidSlowAsyncIo, n)
		}
	})
	define(codeImplicitReopen.Name, func(r *registry) {
		check := func(c *context, fr model.Fragment, name *scanner.Token) {
			if fr == nil {
				return
			}
			e, ok := fr.Element().(model.ClassElement)
			if !ok || e.Metadata().HasReopen() || e.IsSealed() || e.IsMixinClass() || e.Supertype() == nil {
				return
			}
			super, ok := e.Supertype().Element().(model.ClassElement)
			if !ok || super.Library() != e.Library() || e.Name() == nil || super.Name() == nil {
				return
			}
			reason := ""
			if e.IsBase() && super.IsFinal() {
				reason = "final"
			} else if super.IsInterface() && (e.IsBase() || !e.IsInterface() && !e.IsFinal()) {
				reason = "interface"
			}
			if reason != "" {
				c.report(codeImplicitReopen, name, "class", *e.Name(), *super.Name(), reason)
			}
		}
		on(r, func(c *context, n *ast.ClassDeclaration) { check(c, n.DeclaredFragment(), n.NamePart().TypeName()) })
		on(r, func(c *context, n *ast.ClassTypeAlias) { check(c, n.DeclaredFragment(), n.Name()) })
	})
	defineNode(codeInitializeInFieldDeclaration, func(c *context, n *ast.PrimaryConstructorBody) {
		e := primaryBodyElement(n)
		if e == nil {
			return
		}
		for _, initializer := range n.Initializers().Slice() {
			if i, ok := initializer.(*ast.ConstructorFieldInitializer); ok {
				if field, ok := i.FieldName().Element().(model.FieldElement); ok && !field.IsLate() &&
					field.EnclosingElement() == e.EnclosingElement() && referencesConstructorParameter(i.Expression(), e) {
					c.report(codeInitializeInFieldDeclaration, i.FieldName())
				}
			}
		}
	})
	define(codeSortConstructorsFirst.Name, func(r *registry) {
		onClassMembers(r, func(c *context, members []ast.ClassMember) {
			other := false
			for _, m := range members {
				switch n := m.(type) {
				case *ast.ConstructorDeclaration:
					if other {
						reportConstructorOrder(c, codeSortConstructorsFirst, n)
					}
				case *ast.PrimaryConstructorBody:
					if other {
						c.report(codeSortConstructorsFirst, n.ThisKeyword())
					}
				default:
					other = true
				}
			}
		})
	})
	define(codeSortUnnamedConstructorsFirst.Name, func(r *registry) {
		onClassMembers(r, func(c *context, members []ast.ClassMember) {
			named := false
			for _, m := range members {
				if n, ok := m.(*ast.ConstructorDeclaration); ok {
					if name := n.Name(); name != nil && name.Lexeme() != "new" {
						named = true
					} else if named {
						reportConstructorOrder(c, codeSortUnnamedConstructorsFirst, n)
					}
				}
			}
		})
	})
	defineNode(codeUnnecessaryTypeNameInConstructor, func(c *context, n *ast.ConstructorDeclaration) {
		if name := n.TypeName(); name != nil && c.feature(features.FeaturePrimary_constructors) {
			c.report(codeUnnecessaryTypeNameInConstructor, name)
		}
	})
	define(codeVarWithNoTypeAnnotation.Name, func(r *registry) {
		onParameters(r, func(c *context, p ast.FormalParameter) {
			if c.feature(features.FeaturePrimary_constructors) {
				return
			}
			switch n := p.(type) {
			case *ast.RegularFormalParameter:
				if n.FunctionTypedSuffix() != nil {
					return
				}
			case *ast.FieldFormalParameter:
			default:
				return
			}
			if t := p.ConstFinalOrVarKeyword(); p.Type() == nil && t != nil && t.Lexeme() == "var" {
				c.report(codeVarWithNoTypeAnnotation, t)
			}
		})
	})
}

func onClassMembers(r *registry, check func(*context, []ast.ClassMember)) {
	on(r, func(c *context, n *ast.ClassDeclaration) { check(c, n.Body().Members().Slice()) })
	on(r, func(c *context, n *ast.EnumDeclaration) { check(c, n.Body().Members().Slice()) })
	on(r, func(c *context, n *ast.ExtensionTypeDeclaration) { check(c, n.Body().Members().Slice()) })
}

func reportConstructorOrder(c *context, code *diagnostic.Code, n *ast.ConstructorDeclaration) {
	start := n.NewKeyword()
	if name := n.TypeName(); name != nil {
		start = name.Token()
	}
	if start == nil {
		start = n.FactoryKeyword()
	}
	end := start
	if n.Name() != nil {
		end = n.Name()
	}
	if start != nil {
		c.reportSpan(code, start.Offset, end.End())
	}
}

func primaryBodyElement(n *ast.PrimaryConstructorBody) model.ConstructorElement {
	if d := n.Declaration(); d != nil && d.DeclaredFragment() != nil {
		e, _ := d.DeclaredFragment().Element().(model.ConstructorElement)
		return e
	}
	return nil
}

func referencesConstructorParameter(n ast.Node, ctor model.ConstructorElement) bool {
	found := false
	ast.Walk(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.SimpleIdentifier); ok {
			if p, ok := id.Element().(model.FormalParameterElement); ok && p.EnclosingElement() == ctor {
				found = true
			}
		}
		return !found
	})
	return found
}
