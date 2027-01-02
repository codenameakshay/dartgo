package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func registerU9bCascades() {
	define(codeCascadeInvocations.Name, func(r *registry) {
		check := func(c *context, statements []ast.Statement) {
			var previous cascadeCandidate
			var first, last ast.Statement
			old := sdkver.Before(3, 13, 0)
			flush := func() {
				if first != nil {
					c.reportSpan(codeCascadeInvocations, first.Offset(), last.End())
					first = nil
				}
			}
			for _, s := range statements {
				next := candidateForCascade(s)
				critical := cascadeReferences(next.nodes, previous.element)
				if old {
					// Before Dart 3.13, critical node checks only applied when the previous statement was a variable declaration.
					critical = previous.critical && critical
				} else {
					critical = critical || cascadeReferences(previous.nodes, previous.element)
				}
				if next.element != nil && next.join && previous.receive && (next.section || previous.section) &&
					next.element == previous.element && !critical {
					if old {
						// Before Dart 3.13, each cascadable statement was reported separately.
						c.report(codeCascadeInvocations, s)
					} else if first == nil {
						first = s
					}
				} else {
					flush()
				}
				previous, last = next, s
			}
			flush()
		}
		on(r, func(c *context, n *ast.Block) { check(c, n.Statements().Slice()) })
		if !sdkver.Before(3, 13, 0) {
			// Before Dart 3.13, switch case/default bodies were not checked.
			on(r, func(c *context, n *ast.SwitchCase) { check(c, n.Statements().Slice()) })
			on(r, func(c *context, n *ast.SwitchDefault) { check(c, n.Statements().Slice()) })
			on(r, func(c *context, n *ast.SwitchPatternCase) { check(c, n.Statements().Slice()) })
		}
	})
}

type cascadeCandidate struct {
	element                          model.Element
	nodes                            []ast.Node
	join, receive, section, critical bool
}

func candidateForCascade(s ast.Statement) cascadeCandidate {
	if v, ok := s.(*ast.VariableDeclarationStatement); ok {
		list := v.Variables()
		if list.Variables().Len() == 1 {
			v := list.Variables().First()
			if _, awaits := v.Initializer().(*ast.AwaitExpression); !awaits && v.DeclaredFragment() != nil {
				if sdkver.Before(3, 13, 0) {
					return cascadeCandidate{element: v.DeclaredFragment().Element(), receive: true, critical: true}
				}
				var nodes []ast.Node
				if e := v.Initializer(); e != nil {
					nodes = []ast.Node{e}
				}
				return cascadeCandidate{element: v.DeclaredFragment().Element(), nodes: nodes, receive: !list.IsConst()}
			}
		}
		return cascadeCandidate{}
	}
	stmt, ok := s.(*ast.ExpressionStatement)
	if !ok {
		return cascadeCandidate{}
	}
	ref := func(e ast.Expression) model.Element {
		if e != nil {
			return expressionReference(e)
		}
		return nil
	}
	simple := func(e ast.Expression) bool { _, ok := e.(*ast.SimpleIdentifier); return ok }
	dot := func(e *ast.PropertyAccess) bool { return e.Operator().Lexeme() == "." }
	makeCandidate := func(target ast.Expression, can bool, nodes ...ast.Node) cascadeCandidate {
		return cascadeCandidate{ref(target), nodes, can, can, true, false}
	}
	switch e := stmt.Expression().UnParenthesized().(type) {
	case *ast.AssignmentExpression:
		lhs := e.LeftHandSide().UnParenthesized()
		nodes := []ast.Node{e.RightHandSide()}
		if simple(lhs) {
			return cascadeCandidate{element: ref(lhs), nodes: nodes, receive: e.Operator().Lexeme() != "??=", critical: true}
		}
		var target ast.Expression
		switch lhs := lhs.(type) {
		case *ast.PrefixedIdentifier:
			target = lhs.Prefix()
		case *ast.PropertyAccess:
			if dot(lhs) && simple(lhs.Target()) {
				target = lhs.Target()
			}
		}
		v, variable := ref(target).(model.VariableElement)
		return cascadeCandidate{ref(target), nodes, true, e.Operator().Lexeme() != "??=" && variable && !v.IsStatic(), true, false}
	case *ast.MethodInvocation:
		if m, ok := e.MethodName().Element().(model.ExecutableElement); ok && !m.IsStatic() && e.Operator() != nil && e.Operator().Lexeme() == "." {
			if sdkver.Before(3, 13, 0) {
				return makeCandidate(e.Target(), simple(e.Target()), e.ArgumentList())
			}
			return makeCandidate(e.Target(), simple(e.Target()), e.MethodName(), e.ArgumentList())
		}
	case *ast.CascadeExpression:
		var nodes []ast.Node
		for _, e := range e.CascadeSections().Slice() {
			nodes = append(nodes, e)
		}
		return makeCandidate(e.Target(), simple(e.Target()), nodes...)
	case *ast.PrefixedIdentifier:
		if sdkver.Before(3, 13, 0) {
			return makeCandidate(e.Prefix(), true)
		}
		return makeCandidate(e.Prefix(), true, e.Identifier())
	case *ast.PropertyAccess:
		if dot(e) {
			if sdkver.Before(3, 13, 0) {
				return makeCandidate(e.Target(), simple(e.Target()))
			}
			return makeCandidate(e.Target(), simple(e.Target()), e.PropertyName())
		}
	}
	return cascadeCandidate{}
}

func cascadeReferences(nodes []ast.Node, target model.Element) bool {
	variable, property := canonical(target).(model.PropertyInducingElement)
	old := sdkver.Before(3, 13, 0)
	critical := false
	for _, node := range nodes {
		ast.Walk(node, func(n ast.Node) bool {
			if e, ok := n.(ast.Expression); ok {
				ref := expressionReference(e)
				critical = critical || ref == target || !old && ref == canonical(target)
				if property && !old {
					if _, closure := e.(*ast.FunctionExpression); closure {
						critical = true
					}
					if f, ok := ref.(model.ExecutableElement); ok && f.EnclosingElement() == variable.EnclosingElement() {
						critical = true
					}
				}
			}
			return !critical
		})
	}
	return critical
}
