package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerExpressions() {
	defineNode(codeImplicitCallTearoffs, func(c *context, n *ast.ImplicitCallReference) {
		c.report(codeImplicitCallTearoffs, n)
	})
	defineNode(codeUnnecessaryNew, func(c *context, n *ast.InstanceCreationExpression) {
		if k := n.Keyword(); k != nil && k.Keyword() == scanner.KeywordNew {
			c.report(codeUnnecessaryNew, k)
		}
	})
	defineNode(codeUnnecessaryNullInIfNullOperators, func(c *context, n *ast.BinaryExpression) {
		if n.Operator().Type != scanner.TokenTypeQuestionQuestion {
			return
		}
		if nullLiteral(n.RightOperand()) {
			c.report(codeUnnecessaryNullInIfNullOperators, n.RightOperand())
		} else if nullLiteral(n.LeftOperand()) {
			c.report(codeUnnecessaryNullInIfNullOperators, n.LeftOperand())
		}
	})
	defineNode(codePreferAdjacentStringConcatenation, func(c *context, n *ast.BinaryExpression) {
		if n.Operator().Type == scanner.TokenTypePlus {
			_, left := n.LeftOperand().(ast.StringLiteral)
			_, right := n.RightOperand().(ast.StringLiteral)
			if left && right {
				c.report(codePreferAdjacentStringConcatenation, n.Operator())
			}
		}
	})
	defineNode(codePreferIsNotOperator, func(c *context, n *ast.IsExpression) {
		if n.NotOperator() == nil {
			if p, ok := n.Parent().(*ast.ParenthesizedExpression); ok {
				if prefix, ok := p.Parent().(*ast.PrefixExpression); ok && prefix.Operator().Type == scanner.TokenTypeBang {
					c.report(codePreferIsNotOperator, prefix)
				}
			}
		}
	})
	defineNode(codeUnnecessaryStringInterpolations, func(c *context, n *ast.StringInterpolation) {
		if _, ok := n.Parent().(*ast.AdjacentStrings); ok || n.Elements().Len() != 3 {
			return
		}
		a, oka := n.Elements().At(0).(*ast.InterpolationString)
		m, okm := n.Elements().At(1).(*ast.InterpolationExpression)
		b, okb := n.Elements().At(2).(*ast.InterpolationString)
		if oka && okm && okb && a.Value() == "" && b.Value() == "" {
			t := m.Expression().StaticType()
			if t != nil && t.IsDartCoreString() && t.NullabilitySuffix() != model.NullabilitySuffix_question {
				c.report(codeUnnecessaryStringInterpolations, n)
			}
		}
	})
	defineNode(codeUnnecessaryToListInSpreads, func(c *context, n *ast.SpreadElement) {
		if e, ok := n.Expression().(*ast.MethodInvocation); ok && e.MethodName().Name() == "toList" {
			if t := e.Target(); t != nil && implementsInterface(t.StaticType(), "Iterable", "dart.core") {
				c.report(codeUnnecessaryToListInSpreads, e.MethodName())
			}
		}
	})
	defineNode(codeAwaitOnlyFutures, func(c *context, n *ast.AwaitExpression) {
		if _, ok := n.Expression().(*ast.NullLiteral); ok || c.library.Element == nil {
			return
		}
		t := n.Expression().StaticType()
		if _, ok := t.(model.DynamicType); ok || t == nil {
			return
		}
		ts := c.library.Element.TypeSystem()
		promoted := ts.PromoteToNonNull(t)
		if _, ok := promoted.(model.InvalidType); ok || promoted.IsDartAsyncFutureOr() {
			return
		}
		if _, ok := promoted.Element().(model.ExtensionTypeElement); ok ||
			ts.IsAssignableTo(promoted, c.library.Element.TypeProvider().FutureDynamicType(), false) {
			return
		}
		c.report(codeAwaitOnlyFutures, n.AwaitKeyword(), promoted)
	})
	defineNode(codeAvoidPrint, func(c *context, n *ast.MethodInvocation) {
		// Before Dart 3.13, print in comment references was also reported.
		if !sdkver.Before(3, 13, 0) && ancestor[*ast.CommentReference](n) != nil {
			return
		}
		id := n.MethodName()
		if corePrint(id.Element()) && !debugOnly(n) {
			c.report(codeAvoidPrint, id)
		}
		for _, a := range n.ArgumentList().Arguments().Slice() {
			if id, ok := a.(*ast.SimpleIdentifier); ok && corePrint(id.Element()) {
				c.report(codeAvoidPrint, id)
			}
		}
	})
}

func corePrint(e model.Element) bool {
	_, topLevel := e.(model.TopLevelFunctionElement)
	return topLevel && elementIs(e, "print", "dart:core")
}

func debugOnly(node ast.Node) bool {
	for n := node; n != nil; n = n.Parent() {
		switch p := n.Parent().(type) {
		case ast.FunctionBody:
			return false
		case *ast.IfStatement:
			if n == p.ThenStatement() {
				if id, ok := p.Expression().(*ast.SimpleIdentifier); ok &&
					elementIs(id.Element(), "kDebugMode", "package:flutter/src/foundation/constants.dart") {
					return true
				}
			}
		}
	}
	return false
}
