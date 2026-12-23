package lint

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerOverrides() {
	defineNode(codeUnnecessaryOverrides, func(c *context, n *ast.MethodDeclaration) {
		if n.IsStatic() || n.DocumentationComment() != nil || n.Name().Lexeme() == "noSuchMethod" || n.DeclaredFragment() == nil {
			return
		}
		e, ok := n.DeclaredFragment().Element().(model.ExecutableElement)
		if !ok {
			return
		}
		owner, ok := e.EnclosingElement().(model.InterfaceElement)
		if !ok {
			return
		}
		t := owner.ThisType().(model.InterfaceType)
		name, lib := n.Name().Lexeme(), e.Library()
		var inherited model.ExecutableElement
		switch {
		case n.IsGetter():
			inherited = t.LookUpGetter(name, lib, true, true, false)
		case n.IsSetter():
			inherited = t.LookUpSetter(name, lib, true, true, false)
		default:
			inherited = t.LookUpMethod(name, lib, true, true, false)
		}
		if inherited == nil || !preservesDeclaration(e, inherited) {
			return
		}
		if target := forwardedSuperTarget(n, name); target != nil {
			if s, ok := target.UnParenthesized().(*ast.SuperExpression); ok && s.BeginToken().PrecedingComments() == nil {
				c.report(codeUnnecessaryOverrides, n.Name())
			}
		}
	})
}

func preservesDeclaration(e, inherited model.ExecutableElement) bool {
	metadata, inheritedMetadata := e.Metadata(), inherited.Metadata()
	for _, a := range metadata.Annotations() {
		if !a.IsOverride() && !(a.IsProtected() && inheritedMetadata.HasProtected()) {
			return false
		}
	}
	if inheritedMetadata.HasProtected() && !metadata.HasProtected() || !e.ReturnType().Equal(inherited.ReturnType()) {
		return false
	}
	return slices.EqualFunc(e.FormalParameters(), inherited.FormalParameters(), func(a, b model.FormalParameterElement) bool {
		return a.Type().Equal(b.Type()) && equalOptionalString(a.Name(), b.Name()) &&
			a.IsCovariant() == b.IsCovariant() && a.IsRequired() == b.IsRequired() &&
			a.IsOptionalPositional() == b.IsOptionalPositional() && a.IsNamed() == b.IsNamed() &&
			equalOptionalString(a.DefaultValueCode(), b.DefaultValueCode())
	})
}

func equalOptionalString(a, b *string) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func forwardedSuperTarget(n *ast.MethodDeclaration, name string) ast.Expression {
	var expr ast.Expression
	switch b := n.Body().(type) {
	case *ast.ExpressionFunctionBody:
		expr = b.Expression()
	case *ast.BlockFunctionBody:
		ss := b.Block().Statements()
		if ss.Len() != 1 {
			return nil
		}
		switch s := ss.At(0).(type) {
		case *ast.ExpressionStatement:
			expr = s.Expression()
		case *ast.ReturnStatement:
			if s.BeginToken().PrecedingComments() == nil {
				expr = s.Expression()
			}
		}
	}
	if expr == nil {
		return nil
	}
	var params []ast.FormalParameter
	if l := n.Parameters(); l != nil {
		params = l.Parameters().Slice()
	}
	usesParam := func(e ast.Expression, i int) bool {
		return i < len(params) && params[i].DeclaredFragment() != nil &&
			expressionReference(e) == params[i].DeclaredFragment().Element()
	}
	switch e := expr.UnParenthesized().(type) {
	case *ast.PropertyAccess:
		if n.IsGetter() && e.PropertyName().Name() == name {
			return e.Target()
		}
	case *ast.AssignmentExpression:
		if n.IsSetter() && len(params) == 1 && usesParam(e.RightHandSide(), 0) {
			if left, ok := e.LeftHandSide().UnParenthesized().(*ast.PropertyAccess); ok &&
				e.WriteElement() != nil && e.WriteElement().Name() != nil && *e.WriteElement().Name() == name {
				return left.Target()
			}
		}
	case *ast.BinaryExpression:
		if n.OperatorKeyword() != nil && e.Operator().Type == n.Name().Type && len(params) == 1 && usesParam(e.RightOperand(), 0) {
			return e.LeftOperand()
		}
	case *ast.PrefixExpression:
		if n.OperatorKeyword() != nil && e.Operator().Type == n.Name().Type && len(params) == 0 {
			return e.Operand()
		}
	case *ast.MethodInvocation:
		if n.Parameters() != nil && !n.IsSetter() && n.OperatorKeyword() == nil && e.MethodName().Name() == name &&
			forwardsArguments(params, e.ArgumentList().Arguments().Slice()) {
			return e.Target()
		}
	}
	return nil
}

func expressionReference(e ast.Expression) model.Element {
	e = e.UnParenthesized()
	if p, ok := e.(*ast.PropertyAccess); ok {
		return p.PropertyName().Element()
	}
	return elementOf(e)
}

func forwardsArguments(params []ast.FormalParameter, args []ast.Argument) bool {
	named := map[string]model.Element{}
	var positional []model.Element
	for _, p := range params {
		if p.Name() == nil {
			continue
		}
		var elem model.Element
		if f := p.DeclaredFragment(); f != nil {
			elem = f.Element()
		}
		if p.IsNamed() {
			named[p.Name().Lexeme()] = elem
		} else {
			positional = append(positional, elem)
		}
	}
	for _, a := range args {
		e := expressionReference(a.ArgumentExpression())
		if e == nil {
			return false
		}
		if n, ok := a.(*ast.NamedArgument); ok {
			name := n.Name().Lexeme()
			if named[name] != e {
				return false
			}
			delete(named, name)
		} else {
			if len(positional) == 0 || positional[0] != e {
				return false
			}
			positional = positional[1:]
		}
	}
	return len(named) == 0 && len(positional) == 0
}
