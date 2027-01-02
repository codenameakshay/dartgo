package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerMembers() {
	define(codeAnnotateOverrides.Name, func(r *registry) {
		check := func(c *context, e model.Element, at *scanner.Token) {
			if e == nil || e.Metadata().HasOverride() {
				return
			}
			if f, ok := e.(model.FieldFormalParameterElement); ok && f.Field() != nil {
				e = f.Field()
			}
			if inherited := overriddenMember(e); inherited != nil && inherited.Name() != nil {
				c.report(codeAnnotateOverrides, at, *inherited.Name())
			}
		}
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if n.IsStatic() || augmented(n) || extensionTypeMember(n) {
				return
			}
			for _, f := range n.Fields().Variables().Slice() {
				if fr := f.DeclaredFragment(); fr != nil {
					check(c, fr.Element(), f.Name())
				}
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if fr := n.DeclaredFragment(); fr != nil && !n.IsStatic() && !augmented(n) && !extensionTypeMember(n) {
				check(c, fr.Element(), n.Name())
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			// Before Dart 3.12, primary constructors were not checked.
			if sdkver.Before(3, 12, 0) || augmented(n) {
				return
			}
			switch n.Parent().(type) {
			case *ast.ClassDeclaration, *ast.EnumDeclaration:
				for _, p := range n.FormalParameters().Parameters().Slice() {
					if p, ok := p.(*ast.RegularFormalParameter); ok && p.DeclaredFragment() != nil {
						if k := p.ConstFinalOrVarKeyword(); k != nil && (k.Keyword() == scanner.KeywordVar || k.Keyword() == scanner.KeywordFinal) {
							at := p.Name()
							if at == nil {
								at = k
							}
							check(c, p.DeclaredFragment().Element(), at)
						}
					}
				}
			}
		})
	})
	defineNode(codeHashAndEquals, func(c *context, n *ast.ClassDeclaration) {
		body, ok := n.Body().(*ast.BlockClassBody)
		if !ok {
			return
		}
		var eq, hash *scanner.Token
		for _, member := range body.Members().Slice() {
			switch m := member.(type) {
			case *ast.MethodDeclaration:
				if m.Name().Lexeme() == "==" && m.IsOperator() {
					eq = m.Name()
				} else if m.Name().Lexeme() == "hashCode" {
					hash = m.Name()
				}
			case *ast.FieldDeclaration:
				for _, f := range m.Fields().Variables().Slice() {
					if f.Name().Lexeme() == "hashCode" {
						hash = f.Name()
						break
					}
				}
			}
		}
		var elem model.InterfaceElement
		if fr := n.DeclaredFragment(); fr != nil {
			elem, _ = fr.Element().(model.InterfaceElement)
		}
		if eq == nil && hash != nil && (elem == nil || elem.GetMethod("==") == nil) {
			c.report(codeHashAndEquals, hash, "==", "hashCode")
		}
		if eq != nil && hash == nil && (elem == nil || (elem.GetField("hashCode") == nil && elem.GetMethod("hashCode") == nil)) {
			c.report(codeHashAndEquals, eq, "hashCode", "==")
		}
	})
	define(codeOverriddenFields.Name, func(r *registry) {
		check := func(c *context, e model.FieldElement, at *scanner.Token) {
			if owner, ok := e.EnclosingElement().(model.InterfaceElement); ok && at != nil {
				uri := owner.Library().Uri()
				if getter, ok := owner.GetInheritedConcreteMember(model.NewName(&uri, at.Lexeme())).(model.GetterElement); ok && getter.IsOriginVariable() {
					c.report(codeOverriddenFields, at, getter.EnclosingElement().DisplayName())
				}
			}
		}
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if augmented(n) || n.IsStatic() {
				return
			}
			for _, v := range n.Fields().Variables().Slice() {
				if fr := v.DeclaredFragment(); fr != nil {
					if field, ok := fr.Element().(model.FieldElement); ok {
						check(c, field, v.Name())
					}
				}
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorDeclaration) {
			// Before Dart 3.12, primary constructors were not checked.
			if sdkver.Before(3, 12, 0) {
				return
			}
			for _, p := range n.FormalParameters().Parameters().Slice() {
				if _, field := p.(*ast.FieldFormalParameter); field || p.DeclaredFragment() == nil {
					continue
				}
				if e, ok := p.DeclaredFragment().Element().(model.FieldFormalParameterElement); ok && e.Field() != nil {
					check(c, e.Field(), p.Name())
				}
			}
		})
	})
	define(codeAvoidReturningNullForVoidFromFunction.Name, func(r *registry) {
		on(r, func(c *context, n *ast.ExpressionFunctionBody) { returnsNullForVoid(c, n, n.Expression()) })
		on(r, func(c *context, n *ast.ReturnStatement) { returnsNullForVoid(c, n, n.Expression()) })
	})
	define(codeUnnecessaryNullableForFinalVariableDeclarations.Name, func(r *registry) {
		check := func(c *context, declared, value model.DartType, token *scanner.Token) {
			if _, dynamic := declared.(model.DynamicType); declared == nil || value == nil || dynamic || c.library.Element == nil {
				return
			}
			ts := c.library.Element.TypeSystem()
			if ts.IsNullable(declared) && ts.IsNonNullable(value) {
				c.report(codeUnnecessaryNullableForFinalVariableDeclarations, token)
			}
		}
		checkVar := func(c *context, v *ast.VariableDeclaration) {
			if !v.IsFinal() && !v.IsConst() || v.IsSynthetic() || v.Initializer() == nil || v.DeclaredFragment() == nil {
				return
			}
			if e, ok := v.DeclaredFragment().Element().(model.VariableElement); ok {
				check(c, e.Type(), v.Initializer().StaticType(), v.Name())
			}
		}
		on(r, func(c *context, n *ast.FieldDeclaration) {
			for _, v := range n.Fields().Variables().Slice() {
				if n.IsStatic() || strings.HasPrefix(v.Name().Lexeme(), "_") {
					checkVar(c, v)
				}
			}
		})
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) {
			for _, v := range n.Variables().Variables().Slice() {
				checkVar(c, v)
			}
		})
		on(r, func(c *context, n *ast.VariableDeclarationStatement) {
			for _, v := range n.Variables().Variables().Slice() {
				checkVar(c, v)
			}
		})
		on(r, func(c *context, n *ast.PatternVariableDeclaration) {
			if n.Keyword().Keyword() != scanner.KeywordFinal {
				return
			}
			checkPattern := func(pattern ast.Node) {
				if p, ok := pattern.(*ast.DeclaredVariablePattern); ok && p.DeclaredFragment() != nil {
					if v, ok := p.DeclaredFragment().Element().(model.VariableElement); ok {
						check(c, v.Type(), p.MatchedValueType(), p.Name())
					}
				}
			}
			switch p := n.Pattern().(type) {
			case *ast.RecordPattern:
				for _, f := range p.Fields().Slice() {
					checkPattern(f.Pattern())
				}
			case *ast.ListPattern:
				for _, f := range p.Elements().Slice() {
					checkPattern(f)
				}
			}
		})
	})
}

func extensionTypeMember(n ast.Node) bool {
	if p := n.Parent(); p != nil {
		_, ok := p.Parent().(*ast.ExtensionTypeDeclaration)
		return ok
	}
	return false
}

func overriddenMember(e model.Element) model.ExecutableElement {
	if f, ok := e.(model.FieldElement); ok {
		e = f.Getter()
	}
	if e == nil {
		return nil
	}
	if member, ok := e.(model.ExecutableElement); ok {
		if owner, ok := member.EnclosingElement().(model.InterfaceElement); ok {
			if name := model.Name_forElement(member); name != nil {
				return owner.GetInheritedMember(name)
			}
		}
	}
	return nil
}

func returnsNullForVoid(c *context, n ast.Node, value ast.Expression) {
	if _, ok := value.(*ast.NullLiteral); !ok {
		return
	}
	report := func(f model.ExecutableFragmentImpl, body ast.FunctionBody, code *diagnostic.Code) {
		if f == nil {
			return
		}
		e, ok := f.Element().(model.ExecutableElement)
		if !ok {
			return
		}
		typ := e.ReturnType()
		if body.IsAsynchronous() {
			if t, ok := typ.(model.InterfaceType); ok && t.IsDartAsyncFuture() && len(t.TypeArguments()) != 0 {
				typ = t.TypeArguments()[0]
			} else {
				return
			}
		}
		if _, void := typ.(model.VoidType); void {
			c.report(code, n)
		}
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p := p.(type) {
		case *ast.FunctionExpression:
			report(p.DeclaredFragment(), p.Body(), codeAvoidReturningNullForVoidFromFunction)
			return
		case *ast.MethodDeclaration:
			report(p.DeclaredFragment(), p.Body(), codeAvoidReturningNullForVoidFromMethod)
			return
		}
	}
}
