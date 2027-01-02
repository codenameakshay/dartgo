package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bLambdas() {
	defineNode(codeUnnecessaryLambdas, func(c *context, n *ast.FunctionExpression) {
		if n.DeclaredFragment() == nil || n.Parameters() == nil || n.Body().Keyword() != nil || c.library.Element == nil {
			return
		}
		e := n.DeclaredFragment().Element().(model.ExecutableElement)
		if e.Name() != nil {
			return
		}
		params := n.Parameters().Parameters().Slice()
		expr := singleBodyExpression(n.Body())
		if expr == nil {
			expr = oneStatementExpression(n.Body())
		}
		ts := c.library.Element.TypeSystem()
		if ctor, ok := expr.(*ast.InstanceCreationExpression); ok {
			if _, arrow := n.Body().(*ast.ExpressionFunctionBody); !arrow || !c.feature(features.FeatureConstructor_tearoffs) || ctor.IsConst() || deferredType(ctor.ConstructorName().Type()) {
				return
			}
			if k := ctor.ConstructorName().Element(); k != nil && ts.IsAssignableTo(k.Type(), e.Type(), false) {
				args := ctor.ArgumentList().Arguments().Slice()
				if len(args) != len(params) {
					return
				}
				for i, arg := range args {
					if id, ok := arg.(*ast.SimpleIdentifier); !ok || params[i].Name() == nil || id.Name() != params[i].Name().Lexeme() {
						return
					}
				}
				c.report(codeUnnecessaryLambdas, n)
			}
			return
		}
		call, ok := expr.(ast.InvocationExpression)
		if !ok || !forwardsArguments(params, call.ArgumentList().Arguments().Slice()) {
			return
		}
		t := call.StaticInvokeType()
		if !sdkver.Before(3, 12, 0) {
			// Before Dart 3.12, parameter assignability between the lambda and invoked callable was not checked.
			if t == nil || !ts.IsAssignableTo(t, e.Type(), false) && !lambdaCompatibleTypes(ts, t, e.Type()) {
				return
			}
		}
		parameterElements := map[model.Element]bool{}
		for _, p := range params {
			if f := p.DeclaredFragment(); f != nil {
				parameterElements[f.Element()] = true
			}
		}
		switch call := call.(type) {
		case *ast.FunctionExpressionInvocation:
			if !lambdaDeferred(call.Function()) && stableLambdaTarget(call.Function(), parameterElements) {
				c.report(codeUnnecessaryLambdas, n)
			}
		case *ast.MethodInvocation:
			if lambdaDeferred(call.Target()) || nullAwareChain(call) || !stableLambdaTarget(call.Target(), parameterElements) ||
				!stableLambdaElement(call.MethodName().Element()) || call.TypeArguments() != nil {
				return
			}
			var expected model.DartType
			switch p := n.Parent().(type) {
			case *ast.NamedArgument:
				expected = p.ArgumentExpression().StaticType()
			case *ast.VariableDeclaration:
				if f := p.DeclaredFragment(); f != nil {
					expected = f.Element().(model.VariableElement).Type()
				}
			}
			if expected == nil || t != nil && ts.IsSubtypeOf(t, expected) {
				c.report(codeUnnecessaryLambdas, n)
			}
		}
	})
}

func lambdaDeferred(e ast.Expression) bool {
	if p, ok := e.(*ast.PrefixedIdentifier); ok {
		e = p.Prefix()
	}
	if p, ok := elementOf(e).(model.PrefixElement); ok {
		for _, lib := range p.Imports() {
			if prefix := lib.Prefix(); prefix != nil && prefix.IsDeferred() {
				return true
			}
		}
	}
	return false
}

func stableLambdaElement(e model.Element) bool {
	if p, ok := e.(model.PropertyAccessorElement); ok {
		if !p.IsOriginVariable() {
			return false
		}
		e = p.Variable()
	}
	if v, ok := e.(model.VariableElement); ok {
		return v.IsFinal() && !v.IsLate()
	}
	return true
}

func stableLambdaTarget(e ast.Expression, params map[model.Element]bool) bool {
	if e == nil {
		return true
	}
	switch e := e.UnParenthesized().(type) {
	case *ast.FunctionExpression:
		var found bool
		ast.Walk(e, func(n ast.Node) bool {
			if id, ok := n.(*ast.SimpleIdentifier); ok && params[id.Element()] {
				found = true
			}
			return !found
		})
		return !found
	case *ast.PrefixedIdentifier:
		return stableLambdaTarget(e.Prefix(), params) && stableLambdaTarget(e.Identifier(), params)
	case *ast.PropertyAccess:
		return stableLambdaTarget(e.Target(), params) && stableLambdaTarget(e.PropertyName(), params)
	case *ast.SimpleIdentifier:
		return !params[e.Element()] && stableLambdaElement(e.Element())
	}
	return false
}

func lambdaCompatibleTypes(ts model.TypeSystem, invocation model.DartType, wrapper model.FunctionType) bool {
	t, ok := invocation.(model.FunctionType)
	if !ok {
		return true
	}
	var invCount, wrapCount int
	var invOptionals, wrapOptionals []model.FormalParameterElement
	for _, p := range t.FormalParameters() {
		if p.IsRequiredPositional() {
			invCount++
		}
		if p.IsOptionalPositional() {
			invOptionals = append(invOptionals, p)
		}
	}
	for _, p := range wrapper.FormalParameters() {
		if p.IsRequiredPositional() {
			wrapCount++
		}
		if p.IsOptionalPositional() {
			wrapOptionals = append(wrapOptionals, p)
		}
	}
	if invCount != wrapCount {
		return false
	}
	for i := range min(len(invOptionals), len(wrapOptionals)) {
		if !ts.IsAssignableTo(wrapOptionals[i].Type(), invOptionals[i].Type(), false) {
			return false
		}
	}
	for _, p := range t.FormalParameters() {
		if !p.IsNamed() {
			continue
		}
		var match model.FormalParameterElement
		for _, q := range wrapper.FormalParameters() {
			if q.IsNamed() && equalOptionalString(p.Name(), q.Name()) {
				match = q
				break
			}
		}
		if match == nil {
			if p.IsRequired() {
				return false
			}
		} else if p.IsRequired() != match.IsRequired() || !ts.IsAssignableTo(p.Type(), match.Type(), false) {
			return false
		}
	}
	return true
}
