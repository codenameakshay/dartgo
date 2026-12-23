package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func registerU9bParens() {
	defineNode(codeUnnecessaryParenthesis, func(c *context, n *ast.ParenthesizedExpression) {
		if removableParens(c, n) {
			c.report(codeUnnecessaryParenthesis, n)
		}
	})
}

func removableParens(c *context, n *ast.ParenthesizedExpression) bool {
	e, parent := n.Expression(), n.Parent()
	_, record := e.(*ast.RecordLiteral)
	switch p := parent.(type) {
	case *ast.ConstantPattern, *ast.SpreadElement:
		return false
	case *ast.VariableDeclaration:
		if f := p.DeclaredFragment(); f != nil && !record {
			if v, ok := f.Element().(model.VariableElement); ok {
				if _, r := v.Type().(model.RecordType); r {
					return false
				}
			}
		}
	case *ast.ArgumentList:
		if param := ast.ArgumentCorrespondingParameter(n); param != nil && !record {
			if _, r := param.Type().(model.RecordType); r {
				return false
			}
		}
		if p.Arguments().Len() == 1 {
			return true
		}
	case *ast.NamedArgument:
		if param := ast.ArgumentCorrespondingParameter(p); param != nil && !record {
			if _, r := param.Type().(model.RecordType); r {
				return false
			}
		}
	case *ast.ParenthesizedExpression, *ast.InterpolationExpression:
		return true
	case *ast.IfStatement:
		if p.Expression() == n {
			return true
		}
	case *ast.IfElement:
		if p.Expression() == n {
			return true
		}
	case *ast.WhileStatement:
		if p.Condition() == n {
			return true
		}
	case *ast.DoStatement:
		if p.Condition() == n {
			return true
		}
	case *ast.SwitchStatement:
		if p.Expression() == n {
			return true
		}
	case *ast.SwitchExpression:
		if p.Expression() == n {
			return true
		}
	}
	oneToken := false
	switch e.(type) {
	case *ast.ConditionalExpression, *ast.TypeLiteral:
		return false
	case *ast.SimpleIdentifier, ast.StringLiteral, *ast.IntegerLiteral, *ast.DoubleLiteral, *ast.NullLiteral, *ast.BooleanLiteral:
		oneToken = true
	}
	if oneToken || nullAwareChain(e) {
		switch p := parent.(type) {
		case *ast.PropertyAccess:
			name := p.PropertyName().Name()
			if name == "hashCode" || name == "runtimeType" || nullableExtensionMember(c, p.PropertyName().Element()) {
				return false
			}
		case *ast.MethodInvocation:
			name := p.MethodName().Name()
			if name == "noSuchMethod" || name == "toString" || nullableExtensionMember(c, p.MethodName().Element()) {
				return false
			}
		case *ast.PostfixExpression:
			if p.Operator().Lexeme() == "!" {
				return false
			}
		default:
			if idx, ok := e.(*ast.IndexExpression); ok && idx.IsNullAware() {
				switch p := parent.(type) {
				case *ast.ConditionalExpression:
					if p.ThenExpression() == n {
						return false
					}
				case *ast.MapLiteralEntry:
					if p.Key() == n {
						return false
					}
				}
			}
		}
		return true
	}
	if _, tearoff := e.(*ast.ConstructorReference); tearoff {
		if call, ok := parent.(*ast.FunctionExpressionInvocation); !ok || call.TypeArguments() == nil {
			return true
		}
	}
	if _, cascade := e.(*ast.CascadeExpression); cascade {
		return false
	}
	for p := parent; p != nil; p = p.Parent() {
		if _, cascade := p.(*ast.CascadeExpression); cascade {
			return false
		}
		if _, statement := p.(ast.Statement); statement {
			break
		}
	}
	for p := parent; p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.ConstructorFieldInitializer:
			if containsClosure(n) {
				return false
			}
		case ast.FunctionBody, *ast.MethodInvocation:
			goto afterInitializer
		}
	}
afterInitializer:
	if b, ok := e.(*ast.BinaryExpression); ok && (b.Operator().Lexeme() == "==" || b.Operator().Lexeme() == "!=") {
		switch parent.(type) {
		case *ast.AssignmentExpression, *ast.VariableDeclaration, *ast.ReturnStatement, *ast.YieldStatement, *ast.ConstructorFieldInitializer:
			return false
		}
	}
	if _, stmt := parent.(*ast.ExpressionStatement); stmt {
		if _, switchExpr := e.(*ast.SwitchExpression); switchExpr {
			return false
		}
	}
	if directWhitespace(e) {
		switch parent.(type) {
		case *ast.AssignmentExpression, *ast.ConstructorFieldInitializer, *ast.ExpressionFunctionBody, *ast.RecordLiteral,
			*ast.ReturnStatement, *ast.VariableDeclaration, *ast.YieldStatement, *ast.ArgumentList, *ast.NamedArgument:
		default:
			return false
		}
	}
	var target ast.Expression
	switch p := parent.(type) {
	case *ast.BinaryExpression, *ast.ConditionalExpression, *ast.CascadeExpression, *ast.AsExpression, *ast.IsExpression:
		return false
	case *ast.FunctionExpressionInvocation:
		if _, prefixed := e.(*ast.PrefixedIdentifier); !prefixed {
			return false
		}
	case *ast.MethodInvocation:
		target = p.Target()
	case *ast.PropertyAccess:
		target = p.Target()
	}
	if target == n {
		if _, prefix := parent.Parent().(*ast.PrefixExpression); prefix && directWhitespace(e) {
			return false
		}
		switch e.(type) {
		case *ast.PostfixExpression, *ast.PrefixExpression:
			return false
		}
	}
	if _, expr := parent.(ast.Expression); expr {
		if _, literal := e.(*ast.SetOrMapLiteral); literal {
			if s := ancestor[*ast.ExpressionStatement](n); s != nil && s.BeginToken() == n.BeginToken() {
				return false
			}
		}
	}
	return true
}

func nullableExtensionMember(c *context, e model.Element) bool {
	if e == nil || c.library.Element == nil {
		return false
	}
	owner, ok := e.EnclosingElement().(model.ExtensionElement)
	return ok && c.library.Element.TypeSystem().IsNullable(owner.ExtendedType())
}

func containsClosure(n ast.Node) bool {
	found := false
	ast.Walk(n, func(n ast.Node) bool {
		if _, f := n.(*ast.FunctionExpression); f {
			found = true
		}
		return !found
	})
	return found
}

func directWhitespace(e ast.Expression) bool {
	switch e := e.(type) {
	case *ast.AsExpression, *ast.AssignmentExpression, *ast.AwaitExpression, *ast.BinaryExpression,
		*ast.FunctionExpression, *ast.IsExpression, *ast.SwitchExpression:
		return true
	case *ast.InstanceCreationExpression:
		return e.Keyword() != nil
	case ast.TypedLiteral:
		return e.ConstKeyword() != nil
	case *ast.MethodInvocation:
		return directWhitespace(e.Target())
	case *ast.PropertyAccess:
		return directWhitespace(e.Target())
	}
	return false
}

func nullAwareChain(e ast.Expression) bool {
	switch e := e.(type) {
	case *ast.PropertyAccess:
		return e.IsNullAware() || nullAwareChain(e.Target())
	case *ast.MethodInvocation:
		return e.IsNullAware() || nullAwareChain(e.Target())
	case *ast.IndexExpression:
		return e.IsNullAware() || nullAwareChain(e.Target())
	}
	return false
}
