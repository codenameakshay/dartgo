package lint

import (
	"math"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
)

func init() {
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
