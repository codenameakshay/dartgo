package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerComparisons() {
	defineNode(codePreferContainsUseContains, func(c *context, n *ast.BinaryExpression) {
		value, op, ok := comparisonValue(n, true, isIndexOf)
		if !ok || value > 0 {
			return
		}
		var code *diagnostic.Code
		switch {
		case value == 0:
			if op == ">=" || op == "<" {
				code = codePreferContainsUseContains
			}
		case value == -1:
			switch op {
			case "==", "!=", "<=", ">":
				code = codePreferContainsUseContains
			case "<":
				code = codePreferContainsAlwaysFalse
			case ">=":
				code = codePreferContainsAlwaysTrue
			}
		default:
			switch op {
			case "==", "<=", "<":
				code = codePreferContainsAlwaysFalse
			case "!=", ">=", ">":
				code = codePreferContainsAlwaysTrue
			}
		}
		if code != nil {
			c.report(code, n)
		}
	})
	defineNode(codePreferIsEmptyUseIsEmpty, func(c *context, n *ast.BinaryExpression) {
		if n.InConstantContext() {
			return
		}
		if x := ancestor[ast.ConstructorInitializer](n); x != nil {
			if ctor, ok := x.Parent().(*ast.ConstructorDeclaration); !ok || ctor.ConstKeyword() != nil {
				return
			}
		}
		v, op, ok := comparisonValue(n, false, isLengthAccess)
		if !ok {
			return
		}
		// The zero case in the SDK uses the written operator, even when
		// the constant is on the left.
		if v == 0 {
			op = n.Operator().Lexeme()
		}
		var code *diagnostic.Code
		switch {
		case v == 0:
			switch op {
			case "==", "<=":
				code = codePreferIsEmptyUseIsEmpty
			case ">", "!=":
				code = codePreferIsEmptyUseIsNotEmpty
			case "<":
				code = codePreferIsEmptyAlwaysFalse
			case ">=":
				code = codePreferIsEmptyAlwaysTrue
			}
		case v == 1:
			switch op {
			case ">=":
				code = codePreferIsEmptyUseIsNotEmpty
			case "<":
				code = codePreferIsEmptyUseIsEmpty
			}
		case v < 0:
			switch op {
			case "==", "<=", "<":
				code = codePreferIsEmptyAlwaysFalse
			case "!=", ">=", ">":
				code = codePreferIsEmptyAlwaysTrue
			}
		}
		if code != nil {
			c.report(code, n)
		}
	})
}

func comparisonValue(n *ast.BinaryExpression, constants bool, check func(ast.Expression) bool) (int, string, bool) {
	op := n.Operator().Lexeme()
	switch op {
	case "==", "!=", ">", ">=", "<", "<=":
	default:
		return 0, "", false
	}
	if v := intValue(n.RightOperand(), constants); v != nil {
		return *v, op, check(n.LeftOperand())
	}
	v := intValue(n.LeftOperand(), constants)
	if v == nil || !check(n.RightOperand()) {
		return 0, "", false
	}
	switch op {
	case "<":
		op = ">"
	case "<=":
		op = ">="
	case ">":
		op = "<"
	case ">=":
		op = "<="
	}
	return *v, op, true
}

func uncased(e ast.Expression) ast.Expression {
	for e != nil {
		e = e.UnParenthesized()
		if a, ok := e.(*ast.AsExpression); ok {
			e = a.Expression()
		} else {
			break
		}
	}
	return e
}

func intValue(e ast.Expression, constants bool) *int {
	e = uncased(e)
	minus := false
	if p, ok := e.(*ast.PrefixExpression); ok && p.Operator().Type == scanner.TokenTypeMinus {
		minus = true
		e = p.Operand()
	}
	var value *int
	switch e := e.(type) {
	case *ast.IntegerLiteral:
		value = e.Value()
	case *ast.SimpleIdentifier:
		if constants && verify.ComputeConstantValue != nil {
			if result := verify.ComputeConstantValue(e); result != nil {
				if i, ok := result.Value().(interface{ ToIntValue() *int }); ok {
					value = i.ToIntValue()
				}
			}
		}
	}
	if value != nil && minus {
		v := -*value
		return &v
	}
	return value
}

func isIndexOf(e ast.Expression) bool {
	n, ok := uncased(e).(*ast.MethodInvocation)
	if !ok || n.MethodName().Name() != "indexOf" || n.Target() == nil {
		return false
	}
	if _, assigned := n.Parent().(*ast.AssignmentExpression); assigned {
		return false
	}
	t := n.Target().StaticType()
	if !implementsInterface(t, "Iterable", "dart.core") && !implementsInterface(t, "String", "dart.core") {
		return false
	}
	args := n.ArgumentList().Arguments()
	if args.Len() == 2 {
		expr, _ := args.At(1).(ast.Expression)
		v := intValue(expr, true)
		return v != nil && *v == 0
	}
	return true
}

func isLengthAccess(e ast.Expression) bool {
	var target ast.Expression
	var name string
	switch c := uncased(e).(type) {
	case *ast.PrefixedIdentifier:
		target, name = c.Prefix(), c.Identifier().Name()
	case *ast.PropertyAccess:
		target, name = c.Target(), c.PropertyName().Name()
	}
	if target == nil || name != "length" {
		return false
	}
	t, ok := target.StaticType().(model.InterfaceType)
	return ok && (t.IsDartCoreString() || implementsInterface(t, "Iterable", "dart.core") || implementsInterface(t, "Map", "dart.core"))
}
