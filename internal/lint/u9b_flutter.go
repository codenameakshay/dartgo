package lint

import (
	"math"
	"strings"
	"unicode"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bFlutter() {
	defineNode(codeDiagnosticDescribeAllProperties, func(c *context, n *ast.ClassDeclaration) {
		if n.DeclaredFragment() == nil {
			return
		}
		owner := n.DeclaredFragment().Element().(model.ClassElement)
		body, ok := n.Body().(*ast.BlockClassBody)
		if !ok || !implementsInterface(owner.ThisType(), "Diagnosticable", "") {
			return
		}
		var properties []*scanner.Token
		add := func(e model.Element, t model.DartType, token *scanner.Token) {
			if token == nil || e.IsPrivate() || widgetProperty(t) {
				return
			}
			if name := model.Name_forElement(e); name != nil && len(owner.GetOverridden(name.ForGetter())) > 0 {
				return
			}
			properties = append(properties, token)
		}
		// Before Dart 3.12, primary constructors were not checked.
		if p, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration); ok && !sdkver.Before(3, 12, 0) {
			for _, a := range p.FormalParameters().Parameters().Slice() {
				if f := a.DeclaredFragment(); f != nil {
					if e, ok := f.Element().(model.FieldFormalParameterElement); ok && e.IsDeclaring() && e.Field() != nil {
						add(e.Field(), e.Field().Type(), a.Name())
					}
				}
			}
		}
		var debug []*ast.MethodDeclaration
		for _, m := range body.Members().Slice() {
			switch m := m.(type) {
			case *ast.MethodDeclaration:
				if name := m.Name().Lexeme(); name == "debugFillProperties" || name == "debugDescribeChildren" {
					debug = append(debug, m)
				}
				if m.IsGetter() && !m.IsStatic() && m.DeclaredFragment() != nil {
					add(m.DeclaredFragment().Element(), executableReturnType(m.DeclaredFragment()), m.Name())
				}
			case *ast.FieldDeclaration:
				if m.IsStatic() {
					continue
				}
				for _, v := range m.Fields().Variables().Slice() {
					if f := v.DeclaredFragment(); f != nil {
						e := f.Element().(model.VariableElement)
						add(e, e.Type(), v.Name())
					}
				}
			}
		}
		described := map[string]bool{}
		for _, m := range debug {
			ast.Walk(m.Body(), func(n ast.Node) bool {
				if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() != "" {
					name := id.Name()
					described[name] = true
					if rest, ok := strings.CutPrefix(name, "debug"); ok && rest != "" {
						r := []rune(rest)
						r[0] = unicode.ToLower(r[0])
						described[string(r)] = true
					} else {
						r := []rune(name)
						r[0] = unicode.ToUpper(r[0])
						described["debug"+string(r)] = true
					}
				}
				return true
			})
		}
		for _, name := range properties {
			if !described[name.Lexeme()] {
				c.report(codeDiagnosticDescribeAllProperties, name)
			}
		}
	})
	defineNode(codeSizedBoxShrinkExpand, func(c *context, n *ast.InstanceCreationExpression) {
		if n.ConstructorName().Name() != nil || !isType(n.StaticType(), "SizedBox", "package:flutter/src/widgets/basic.dart") {
			return
		}
		width, height := math.NaN(), math.NaN()
		for _, a := range n.ArgumentList().Arguments().Slice() {
			named, ok := a.(*ast.NamedArgument)
			if !ok {
				return
			}
			switch named.Name().Lexeme() {
			case "height":
				height = boxDimension(named.ArgumentExpression())
			case "width":
				width = boxDimension(named.ArgumentExpression())
			}
		}
		if width == 0 && height == 0 {
			c.report(codeSizedBoxShrinkExpand, n.ConstructorName(), "shrink")
		} else if math.IsInf(width, 1) && math.IsInf(height, 1) {
			c.report(codeSizedBoxShrinkExpand, n.ConstructorName(), "expand")
		}
	})
	box := func(code *diagnostic.Code, property string) {
		defineNode(code, func(c *context, n *ast.InstanceCreationExpression) {
			if !isType(n.StaticType(), "Container", flutterContainer) {
				return
			}
			var child, hasProperty bool
			for _, arg := range n.ArgumentList().Arguments().Slice() {
				a, ok := arg.(*ast.NamedArgument)
				if !ok {
					return
				}
				switch a.Name().Lexeme() {
				case "key":
				case "child":
					child = true
				case property:
					t := a.ArgumentExpression().StaticType()
					if property == "color" && t != nil && t.NullabilitySuffix() == model.NullabilitySuffix_question {
						return
					}
					hasProperty = true
				default:
					return
				}
			}
			if child && hasProperty {
				c.report(code, n.ConstructorName())
			}
		})
	}
	box(codeUseColoredBox, "color")
	box(codeUseDecoratedBox, "decoration")
	defineNode(codeEmptyContainerBodies, func(c *context, n *ast.BlockClassBody) {
		a, b := n.LeftBracket(), n.RightBracket()
		if !c.feature(features.FeaturePrimary_constructors) || a.Next != b || b.PrecedingComments() != nil {
			return
		}
		kind := "container"
		switch n.Parent().(type) {
		case *ast.ClassDeclaration:
			kind = "class"
		case *ast.MixinDeclaration:
			kind = "mixin"
		case *ast.ExtensionDeclaration:
			kind = "extension"
		case *ast.ExtensionTypeDeclaration:
			kind = "extension type"
		}
		c.reportSpan(codeEmptyContainerBodies, a.Offset, b.End(), kind)
	})
}

func boxDimension(e ast.Expression) float64 {
	switch n := e.(type) {
	case *ast.IntegerLiteral:
		if n.Value() != nil {
			return float64(*n.Value())
		}
	case *ast.DoubleLiteral:
		return n.Value()
	case *ast.PrefixedIdentifier:
		if n.Prefix().Name() == "double" && n.Identifier().Name() == "infinity" {
			return math.Inf(1)
		}
	}
	return math.NaN()
}
