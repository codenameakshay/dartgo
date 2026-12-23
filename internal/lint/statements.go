package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerStatements() {
	define(codeControlFlowInFinally.Name, func(r *registry) {
		on(r, func(c *context, n *ast.BreakStatement) { controlInFinally(c, n, n.Target(), "break") })
		on(r, func(c *context, n *ast.ContinueStatement) { controlInFinally(c, n, n.Target(), "continue") })
		on(r, func(c *context, n *ast.ReturnStatement) { controlInFinally(c, n, nil, "return") })
	})
	defineNode(codeEmptyCatches, func(c *context, n *ast.CatchClause) {
		p := n.ExceptionParameter()
		if p != nil && underscores(p.Name().Lexeme()) {
			return
		}
		if b := n.Body(); b.Statements().IsEmpty() && b.RightBracket().PrecedingComments() == nil {
			c.report(codeEmptyCatches, b)
		}
	})
	defineNode(codeEmptyStatements, func(c *context, n *ast.EmptyStatement) {
		if parent, ok := n.Parent().(*ast.SwitchPatternCase); ok && parent.Statements().Last() == n {
			emptyCase := true
			for _, statement := range parent.Statements().Slice() {
				if _, ok := statement.(*ast.EmptyStatement); !ok {
					emptyCase = false
					break
				}
			}
			if emptyCase {
				return
			}
		}
		c.report(codeEmptyStatements, n)
	})
	define(codeCurlyBracesInFlowControlStructures.Name, func(r *registry) {
		on(r, func(c *context, n *ast.DoStatement) { requireBlock(c, n.Body(), "a do") })
		on(r, func(c *context, n *ast.ForStatement) { requireBlock(c, n.Body(), "a for") })
		on(r, func(c *context, n *ast.WhileStatement) { requireBlock(c, n.Body(), "a while") })
		on(r, func(c *context, n *ast.IfStatement) {
			if other := n.ElseStatement(); other != nil {
				requireBlock(c, n.ThenStatement(), "an if")
				if _, chained := other.(*ast.IfStatement); !chained {
					requireBlock(c, other, "an if")
				}
			} else if p, ok := n.Parent().(*ast.IfStatement); ok && p.ElseStatement() == n {
				requireBlock(c, n.ThenStatement(), "an if")
			} else if c.line(n.IfKeyword().Offset) != c.line(n.ThenStatement().End()) {
				requireBlock(c, n.ThenStatement(), "an if")
			}
		})
	})
	defineNode(codeAvoidSingleCascadeInExpressionStatements, func(c *context, n *ast.CascadeExpression) {
		if n.CascadeSections().Len() != 1 {
			return
		}
		if _, ok := n.Parent().(*ast.ExpressionStatement); !ok {
			return
		}
		operator := "."
		var token *scanner.Token
		switch section := n.CascadeSections().First().(type) {
		case *ast.PropertyAccess:
			token = section.Operator()
		case *ast.MethodInvocation:
			token = section.Operator()
		}
		if token != nil && token.Type == scanner.TokenTypePeriodPeriodPeriodQuestion {
			operator = "?."
		}
		c.report(codeAvoidSingleCascadeInExpressionStatements, n, operator)
	})
	defineNode(codeUseRethrowWhenPossible, func(c *context, n *ast.ThrowExpression) {
		if _, ok := n.Parent().(*ast.ExpressionStatement); !ok {
			return
		}
		e := elementOf(n.Expression().UnParenthesized())
		if e == nil {
			return
		}
		if clause := ancestor[*ast.CatchClause](n); clause != nil {
			if p := clause.ExceptionParameter(); p != nil && p.DeclaredFragment() != nil && e == p.DeclaredFragment().Element() {
				c.report(codeUseRethrowWhenPossible, n)
			}
		}
	})
	defineNode(codeUnnecessaryNullAwareAssignments, func(c *context, n *ast.AssignmentExpression) {
		if _, ok := n.WriteElement().(model.SetterElement); !ok &&
			n.Operator().Type == scanner.TokenTypeQuestionQuestionEq && nullLiteral(n.RightHandSide()) {
			c.report(codeUnnecessaryNullAwareAssignments, n)
		}
	})
}

func controlInFinally(c *context, n, target ast.Node, kind string) {
	t := ancestor[*ast.TryStatement](n)
	if t == nil || t.FinallyBlock() == nil {
		return
	}
	for p := n.Parent(); p != nil && p != t; p = p.Parent() {
		if p == t.FinallyBlock() {
			for q := target; q != nil; q = q.Parent() {
				if q == t {
					return
				}
			}
			c.report(codeControlFlowInFinally, n, kind)
			return
		}
		if target == nil {
			if _, fn := p.(ast.FunctionBody); fn {
				return
			}
		}
	}
}

func requireBlock(c *context, s ast.Statement, where string) {
	if _, ok := s.(*ast.Block); !ok {
		c.report(codeCurlyBracesInFlowControlStructures, s, where)
	}
}
