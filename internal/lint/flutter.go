package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

const flutterFramework = "package:flutter/src/widgets/framework.dart"
const flutterContainer = "package:flutter/src/widgets/container.dart"

func widget(t model.DartType) bool {
	_, ok := t.(model.InterfaceType)
	return ok && implements(t, "Widget", flutterFramework)
}

func isType(t model.DartType, name, uri string) bool {
	it, ok := t.(model.InterfaceType)
	return ok && elementIs(it.Element(), name, uri)
}

func registerFlutter() {
	defineNode(codeAvoidUnnecessaryContainers, func(c *context, n *ast.InstanceCreationExpression) {
		a, ok := n.Parent().(*ast.NamedArgument)
		if !ok || a.Name().Lexeme() != "child" || !widget(n.StaticType()) {
			return
		}
		if list := ancestor[*ast.ArgumentList](a); list != nil && list.Arguments().Len() == 1 {
			if p := ancestor[*ast.InstanceCreationExpression](a); p != nil && isType(p.StaticType(), "Container", flutterContainer) {
				c.report(codeAvoidUnnecessaryContainers, p.ConstructorName())
			}
		}
	})
	defineNode(codeSizedBoxForWhitespace, func(c *context, n *ast.InstanceCreationExpression) {
		if !isType(n.StaticType(), "Container", flutterContainer) {
			return
		}
		child, height, width := false, false, false
		for _, a := range n.ArgumentList().Arguments().Slice() {
			arg, ok := a.(*ast.NamedArgument)
			if !ok {
				return
			}
			switch arg.Name().Lexeme() {
			case "child":
				child = true
			case "height":
				height = true
			case "width":
				width = true
			case "key":
			default:
				return
			}
		}
		if (child && (height || width)) || (height && width) {
			c.report(codeSizedBoxForWhitespace, n.ConstructorName())
		}
	})
	defineNode(codeSortChildPropertiesLast, func(c *context, n *ast.InstanceCreationExpression) {
		if !widget(n.StaticType()) {
			return
		}
		var child *ast.NamedArgument
		nonClosureAfter := false
		for _, a := range n.ArgumentList().Arguments().Slice() {
			arg, ok := a.(*ast.NamedArgument)
			if !ok {
				continue
			}
			e := arg.ArgumentExpression()
			t := e.StaticType()
			if name := arg.Name().Lexeme(); (name == "child" || name == "children") && widgetProperty(t) {
				if child != nil {
					return
				}
				child = arg
			} else if child != nil {
				if _, closure := e.(*ast.FunctionExpression); !closure {
					nonClosureAfter = true
				}
			}
		}
		if nonClosureAfter {
			c.report(codeSortChildPropertiesLast, child, child.Name().Lexeme())
		}
	})
	defineNode(codeNoLogicInCreateState, func(c *context, n *ast.MethodDeclaration) {
		if n.Name().Lexeme() != "createState" || n.Parent() == nil {
			return
		}
		class, ok := n.Parent().Parent().(*ast.ClassDeclaration)
		if !ok || class.DeclaredFragment() == nil {
			return
		}
		elem, ok := class.DeclaredFragment().Element().(model.InterfaceElement)
		if !ok || !implements(elem.ThisType(), "StatefulWidget", flutterFramework) {
			return
		}
		body := n.Body()
		var expression ast.Expression
		switch b := body.(type) {
		case *ast.BlockFunctionBody:
			if statements := b.Block().Statements(); statements.Len() == 1 {
				if ret, ok := statements.First().(*ast.ReturnStatement); ok {
					expression = ret.Expression()
				}
			}
		case *ast.ExpressionFunctionBody:
			expression = b.Expression()
		case *ast.EmptyFunctionBody:
			return
		}
		if invocation, ok := expression.(interface{ ArgumentList() *ast.ArgumentList }); ok {
			switch expression.(type) {
			case *ast.InstanceCreationExpression, *ast.DotShorthandConstructorInvocation:
				if invocation.ArgumentList().Arguments().IsEmpty() {
					return
				}
			}
		}
		if expression != nil {
			c.report(codeNoLogicInCreateState, expression)
		} else {
			c.report(codeNoLogicInCreateState, body)
		}
	})
	defineNode(codeUseFullHexValuesForFlutterColors, func(c *context, n *ast.InstanceCreationExpression) {
		e := n.ConstructorName().Element()
		if e == nil || e.Name() == nil || *e.Name() != "new" {
			return
		}
		owner := e.EnclosingElement()
		if owner.Name() == nil || *owner.Name() != "Color" || owner.Library().Name() == nil || *owner.Library().Name() != "dart.ui" {
			return
		}
		if a, ok := n.ArgumentList().Arguments().FirstOrNull().(*ast.IntegerLiteral); ok {
			text := strings.ToLower(strings.ReplaceAll(a.Literal().Lexeme(), "_", ""))
			if !strings.HasPrefix(text, "0x") || len(text) != 10 {
				c.report(codeUseFullHexValuesForFlutterColors, a)
			}
		}
	})
}

func widgetProperty(t model.DartType) bool {
	if widget(t) {
		return true
	}
	it, ok := t.(model.InterfaceType)
	if !ok || len(it.TypeArguments()) != 1 {
		return false
	}
	for _, name := range []string{"List", "Set", "Map"} {
		if implementsInterface(it, name, "dart.core") {
			return widgetProperty(it.TypeArguments()[0])
		}
	}
	for _, name := range []string{"LinkedHashMap", "LinkedHashSet"} {
		if implementsInterface(it, name, "dart.collection") {
			return widgetProperty(it.TypeArguments()[0])
		}
	}
	return false
}
