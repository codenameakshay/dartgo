package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/verify"
)

func registerU9bStatementRules() {
	defineNode(codeJoinReturnWithAssignment, func(c *context, n *ast.Block) {
		statements := n.Statements().Slice()
		i := len(statements) - 1
		if i < 1 {
			return
		}
		ret, ok := statements[i].(*ast.ReturnStatement)
		if !ok || ret.Expression() == nil {
			return
		}
		assignment := assignmentTarget(statements[i-1])
		if !sameAssignmentTarget(assignment, assignmentPlace{expr: ret.Expression()}) {
			return
		}
		if i == 1 || !sameAssignmentTarget(assignment, assignmentTarget(statements[i-2])) {
			c.report(codeJoinReturnWithAssignment, statements[i-1])
		}
	})
	define(codeUnnecessaryStatements.Name, func(r *registry) {
		var check func(*context, ast.Expression)
		check = func(c *context, e ast.Expression) {
			switch n := e.(type) {
			case nil, *ast.AsExpression, *ast.AssignmentExpression, *ast.AwaitExpression, *ast.CascadeExpression,
				*ast.FunctionExpressionInvocation, *ast.InstanceCreationExpression, *ast.MethodInvocation,
				*ast.PatternAssignment, *ast.PostfixExpression, *ast.RethrowExpression, *ast.ThrowExpression:
				return
			case *ast.BinaryExpression:
				switch n.Operator().Lexeme() {
				case "??", "||", "&&":
					check(c, n.RightOperand())
					return
				}
			case *ast.ConditionalExpression:
				check(c, n.ThenExpression())
				check(c, n.ElseExpression())
				return
			case *ast.PrefixExpression:
				if isIncrement(n.Operator().Lexeme()) {
					return
				}
			case *ast.SimpleIdentifier, *ast.PrefixedIdentifier, *ast.PropertyAccess:
				if getter, ok := expressionReference(e).(model.GetterElement); ok && getter.IsOriginDeclaration() {
					return
				}
			}
			c.report(codeUnnecessaryStatements, e)
		}
		on(r, func(c *context, n *ast.ExpressionStatement) {
			if _, body := n.Parent().(ast.FunctionBody); !body {
				check(c, n.Expression())
			}
		})
		on(r, func(c *context, n *ast.ForStatement) {
			if p, ok := n.ForLoopParts().(*ast.ForPartsWithExpression); ok {
				check(c, p.Initialization())
				for _, e := range p.Updaters().Slice() {
					check(c, e)
				}
			}
		})
		on(r, func(c *context, n *ast.CascadeExpression) {
			for _, section := range n.CascadeSections().Slice() {
				if p, ok := section.(*ast.PropertyAccess); ok {
					if _, fn := p.StaticType().(model.FunctionType); fn {
						c.report(codeUnnecessaryStatements, p)
					}
				}
			}
		})
	})
	defineNode(codeNoDefaultCases, func(c *context, n *ast.SwitchStatement) {
		t := n.Expression().StaticType()
		if _, ok := t.(model.InterfaceType); !ok {
			return
		}
		for _, member := range n.Members().Slice() {
			if d, ok := member.(*ast.SwitchDefault); ok {
				switch e := t.Element().(type) {
				case model.EnumElement:
					c.report(codeNoDefaultCases, d)
				case model.ClassElement:
					if enumLike(e) {
						c.report(codeNoDefaultCases, d)
					}
				}
				return
			}
		}
	})
	define(codePreferConstDeclarations.Name, func(r *registry) {
		check := func(c *context, n *ast.VariableDeclarationList) {
			if n.IsConst() || !n.IsFinal() || verify.ComputeConstantValue == nil {
				return
			}
			for _, v := range n.Variables().Slice() {
				e := v.Initializer()
				if e == nil {
					return
				}
				if _, typed := e.(ast.TypedLiteral); typed && e.BeginToken().Lexeme() != "const" {
					return
				}
				result := verify.ComputeConstantValue(e)
				if result == nil || result.Value() == nil || len(result.Diagnostics()) != 0 {
					return
				}
			}
			c.report(codePreferConstDeclarations, n)
		}
		on(r, func(c *context, n *ast.FieldDeclaration) {
			if n.IsStatic() {
				check(c, n.Fields())
			}
		})
		on(r, func(c *context, n *ast.TopLevelVariableDeclaration) { check(c, n.Variables()) })
		on(r, func(c *context, n *ast.VariableDeclarationStatement) { check(c, n.Variables()) })
	})
	define(codeSwitchOnType.Name, func(r *registry) {
		check := func(c *context, e ast.Expression) {
			if c.library.Element != nil && c.feature(features.FeaturePatterns) && switchUsesType(c, e) {
				c.report(codeSwitchOnType, e)
			}
		}
		on(r, func(c *context, n *ast.SwitchStatement) { check(c, n.Expression()) })
		on(r, func(c *context, n *ast.SwitchExpression) { check(c, n.Expression()) })
	})
	defineNode(codeUseToAndAsIfApplicable, func(c *context, n *ast.MethodDeclaration) {
		name, params := n.Name().Lexeme(), n.Parameters()
		if n.IsGetter() || params == nil || !params.Parameters().IsEmpty() || isVoidType(annotationType(n.ReturnType())) ||
			startsWithWord(name, "as") || startsWithWord(name, "to") || len(overriddenExecutables(n.DeclaredFragment())) != 0 {
			return
		}
		var e ast.Expression
		switch body := n.Body().(type) {
		case *ast.ExpressionFunctionBody:
			e = body.Expression()
		case *ast.BlockFunctionBody:
			if s := body.Block().Statements(); s.Len() == 1 {
				if ret, ok := s.First().(*ast.ReturnStatement); ok {
					e = ret.Expression()
				}
			}
		}
		if e != nil {
			if call, ok := e.UnParenthesized().(*ast.InstanceCreationExpression); ok && call.ArgumentList().Arguments().Len() == 1 {
				if _, self := call.ArgumentList().Arguments().First().(*ast.ThisExpression); self {
					c.report(codeUseToAndAsIfApplicable, n.Name())
				}
			}
		}
	})
	defineNode(codeTestTypesInEquals, func(c *context, n *ast.AsExpression) {
		m := ancestor[*ast.MethodDeclaration](n)
		id, ok := n.Expression().(*ast.SimpleIdentifier)
		if !ok || m == nil || !m.IsOperator() || m.Name().Lexeme() != "==" || m.Parameters() == nil || m.Parameters().Parameters().Len() != 1 {
			return
		}
		if p := m.Parameters().Parameters().First().Name(); p != nil && p.Lexeme() == id.Name() {
			c.report(codeTestTypesInEquals, n, "unknown")
		}
	})
}

func isIncrement(operator string) bool { return operator == "++" || operator == "--" }

type assignmentPlace struct {
	expr  ast.Expression
	write model.Element
}

func sameAssignmentTarget(a, b assignmentPlace) bool {
	if a.expr == nil || b.expr == nil {
		return false
	}
	equal := func(left, right model.Element) bool {
		if a.write != nil {
			left = a.write
		}
		if b.write != nil {
			right = b.write
		}
		return canonical(left) == canonical(right)
	}
	switch left := a.expr.UnParenthesized().(type) {
	case *ast.SimpleIdentifier:
		right, ok := b.expr.UnParenthesized().(*ast.SimpleIdentifier)
		return ok && equal(left.Element(), right.Element())
	case *ast.PrefixedIdentifier:
		right, ok := b.expr.UnParenthesized().(*ast.PrefixedIdentifier)
		return ok && sameIdentifiers(left.Prefix(), right.Prefix(), nil) &&
			equal(left.Identifier().Element(), right.Identifier().Element())
	case *ast.PropertyAccess:
		right, ok := b.expr.UnParenthesized().(*ast.PropertyAccess)
		return ok && sameIdentifiers(left.Target(), right.Target(), nil) &&
			equal(left.PropertyName().Element(), right.PropertyName().Element())
	}
	return false
}

func assignmentTarget(statement ast.Statement) assignmentPlace {
	if stmt, ok := statement.(*ast.ExpressionStatement); ok {
		switch n := stmt.Expression().UnParenthesized().(type) {
		case *ast.AssignmentExpression:
			return assignmentPlace{n.LeftHandSide(), n.WriteElement()}
		case *ast.PrefixExpression:
			return assignmentPlace{n.Operand(), n.WriteElement()}
		case *ast.PostfixExpression:
			return assignmentPlace{n.Operand(), n.WriteElement()}
		}
	}
	return assignmentPlace{}
}

func startsWithWord(name, word string) bool {
	rest, ok := strings.CutPrefix(strings.TrimPrefix(name, "_"), word)
	return ok && rest != "" && rest[0] >= 'A' && rest[0] <= 'Z'
}

func switchUsesType(c *context, e ast.Expression) bool {
	var t model.DartType
	switch n := e.(type) {
	case *ast.StringInterpolation:
		for _, part := range n.Elements().Slice() {
			if expression, ok := part.(*ast.InterpolationExpression); ok && switchUsesType(c, expression.Expression()) {
				return true
			}
		}
	case *ast.ConditionalExpression:
		return switchUsesType(c, n.ThenExpression()) || switchUsesType(c, n.ElseExpression())
	case *ast.SwitchExpression:
		for _, arm := range n.Cases().Slice() {
			if switchUsesType(c, arm.Expression()) {
				return true
			}
		}
	case *ast.BinaryExpression:
		return n.Operator().Lexeme() == "+" && (switchUsesType(c, n.LeftOperand()) || switchUsesType(c, n.RightOperand()))
	case *ast.PrefixedIdentifier:
		t = n.Identifier().StaticType()
	case *ast.PropertyAccess:
		t = n.PropertyName().StaticType()
	case *ast.SimpleIdentifier, *ast.TypeLiteral:
		t = e.StaticType()
	case *ast.MethodInvocation:
		if method, ok := n.MethodName().Element().(model.MethodElement); ok && method.DisplayName() == "toString" && n.RealTarget() != nil {
			t = n.RealTarget().StaticType()
		}
	}
	return t != nil && !dynamicType(t) && c.library.Element.TypeSystem().IsAssignableTo(t, c.library.Element.TypeProvider().TypeType(), false)
}

func enumLike(e model.ClassElement) bool {
	if e.IsAbstract() {
		return false
	}
	for _, c := range e.Constructors() {
		if !c.IsPrivate() || c.IsFactory() {
			return false
		}
	}
	count := 0
	for _, f := range e.Fields() {
		if f.IsStatic() && f.IsConst() && f.Type().Equal(e.ThisType()) && f.ComputeConstantValue() != nil {
			count++
		}
	}
	if count < 2 {
		return false
	}
	for _, other := range e.Library().Classes() {
		for t := other.Supertype(); t != nil && !t.IsDartCoreObject(); t = t.Superclass() {
			if t.Equal(e.ThisType()) {
				return false
			}
		}
	}
	return true
}
