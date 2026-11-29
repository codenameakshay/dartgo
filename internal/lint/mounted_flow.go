package lint

import (
	"reflect"
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/resolve"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/verify"
)

type mountState int

const (
	noMountEffect mountState = iota
	asyncGap
	mountedGuard
	unmountedGuard
)

type mountedTracker struct {
	ref     ast.Node
	mounted model.Element
	awaited map[ast.Node]mountState
	wrong   bool
}

func (m *mountedTracker) visit(n ast.Node) mountState {
	if n == nil || n == m.ref || reflect.ValueOf(n).IsNil() {
		return noMountEffect
	}
	switch n := n.(type) {
	case *ast.AwaitExpression:
		if state, ok := m.awaited[n]; ok {
			return state
		}
		if n.Expression() != m.ref {
			return asyncGap
		}
	case *ast.SimpleIdentifier:
		return m.identifier(n)
	case *ast.PrefixedIdentifier:
		return m.identifier(n.Identifier())
	case *ast.PropertyAccess:
		if m.visit(n.Target()) == asyncGap {
			return asyncGap
		}
		return m.identifier(n.PropertyName())
	case *ast.ParenthesizedExpression:
		return m.visit(n.Expression())
	case *ast.PrefixExpression:
		if n.Operator().Type == scanner.TokenTypeBang {
			return flipGuard(m.visit(n.Operand()))
		}
	case *ast.BinaryExpression:
		return m.binary(n)
	case *ast.Block:
		return m.block(n.Statements().Slice(), n.Parent())
	case *ast.IfStatement:
		return m.branch(n.Expression(), n.CaseClause(), n.ThenStatement(), n.ElseStatement())
	case *ast.IfElement:
		return m.branch(n.Expression(), n.CaseClause(), n.ThenElement(), n.ElseElement())
	case *ast.ConditionalExpression:
		return m.branch(n.Condition(), nil, n.ThenExpression(), n.ElseExpression())
	case *ast.CaseClause:
		return m.visit(n.GuardedPattern())
	case *ast.GuardedPattern:
		return m.visit(n.WhenClause())
	case *ast.WhenClause:
		return m.visit(n.Expression())
	case *ast.LabeledStatement:
		return m.visit(n.Statement())
	case *ast.ForStatement:
		return m.loop(n.ForLoopParts(), n.Body())
	case *ast.ForElement:
		return m.loop(n.ForLoopParts(), n.Body())
	case *ast.DoStatement:
		if m.ref == n.Condition() {
			return m.anyAsync(n.Body())
		}
		return m.anyAsync(n.Condition(), n.Body())
	case *ast.WhileStatement:
		if m.visit(n.Condition()) == asyncGap || m.visit(n.Body()) == asyncGap {
			return asyncGap
		}
	case *ast.TryStatement:
		if n.Body() == m.ref {
			return noMountEffect
		}
		for _, clause := range n.CatchClauses().Slice() {
			if clause == m.ref {
				return m.anyAsync(n.Body())
			}
		}
		if n.FinallyBlock() != m.ref {
			if s := m.visit(n.FinallyBlock()); s != noMountEffect {
				return s
			}
		}
		return m.anyAsync(append([]ast.Node{n.Body()}, asNodes(n.CatchClauses().Slice())...)...)
	case *ast.CatchClause:
		return m.anyAsync(n.Body())
	case *ast.SwitchStatement:
		return m.switchStatement(n)
	case *ast.SwitchCase:
		return m.latest(append([]ast.Node{n.Expression()}, asNodes(n.Statements().Slice())...), nil, true)
	case *ast.SwitchDefault:
		return m.latest(asNodes(n.Statements().Slice()), nil, true)
	case *ast.SwitchPatternCase:
		if n.GuardedPattern() != m.ref {
			s := m.block(n.Statements().Slice(), n.Parent())
			if s != noMountEffect {
				return s
			}
			for _, stmt := range n.Statements().Slice() {
				if stmt == m.ref {
					return noMountEffect
				}
			}
			return m.anyAsync(n.GuardedPattern().WhenClause())
		}
	case *ast.SwitchExpressionCase:
		if n.GuardedPattern() != m.ref {
			guard := n.GuardedPattern().WhenClause()
			if n.Expression() == m.ref {
				if state := m.visit(guard); state == mountedGuard || state == asyncGap {
					return state
				}
			} else {
				return m.anyAsync(guard, n.Expression())
			}
		}
	case *ast.AssignmentExpression:
		return m.latest([]ast.Node{n.LeftHandSide(), n.RightHandSide()}, n.RightHandSide(), false)
	case *ast.MethodInvocation:
		return m.anyAsync(append([]ast.Node{n.Target()}, asNodes(n.ArgumentList().Arguments().Slice())...)...)
	case *ast.FunctionExpressionInvocation:
		return m.anyAsync(append([]ast.Node{n.Function()}, asNodes(n.ArgumentList().Arguments().Slice())...)...)
	case *ast.InstanceCreationExpression:
		return m.anyAsync(asNodes(n.ArgumentList().Arguments().Slice())...)
	case *ast.ExtensionOverride:
		return m.anyAsync(asNodes(n.ArgumentList().Arguments().Slice())...)
	case *ast.AdjacentStrings, *ast.AsExpression, *ast.CascadeExpression, *ast.ExpressionStatement,
		*ast.IndexExpression, *ast.InterpolationExpression, *ast.IsExpression, *ast.ListLiteral,
		*ast.MapLiteralEntry, *ast.NamedArgument, *ast.NullAwareElement, *ast.PostfixExpression,
		*ast.RecordLiteral, *ast.RecordLiteralNamedField, *ast.SetOrMapLiteral, *ast.SpreadElement,
		*ast.StringInterpolation, *ast.SwitchExpression, *ast.VariableDeclaration,
		*ast.VariableDeclarationList, *ast.VariableDeclarationStatement, *ast.YieldStatement:
		var children []ast.Node
		for _, entity := range ast.SyntacticEntities(n) {
			if entity.Node != nil {
				children = append(children, entity.Node)
			}
		}
		return m.anyAsync(children...)
	}
	return noMountEffect
}

func asNodes[N ast.Node](values []N) []ast.Node {
	nodes := make([]ast.Node, len(values))
	for i, n := range values {
		nodes[i] = n
	}
	return nodes
}

func (m *mountedTracker) identifier(n *ast.SimpleIdentifier) mountState {
	if n.Name() == "mounted" {
		if e := n.Element(); e != nil && e.BaseElement() == m.mounted {
			return mountedGuard
		}
		m.wrong = true
	}
	return noMountEffect
}

func (m *mountedTracker) anyAsync(nodes ...ast.Node) mountState {
	for _, n := range nodes {
		if n == m.ref {
			break
		}
		if m.visit(n) == asyncGap {
			return asyncGap
		}
	}
	return noMountEffect
}

func (m *mountedTracker) latest(nodes []ast.Node, guard ast.Node, allGuard bool) mountState {
	if i := slices.Index(nodes, m.ref); i >= 0 {
		nodes = nodes[:i]
	}
	for _, node := range slices.Backward(nodes) {
		s := m.visit(node)
		if s == asyncGap || s != noMountEffect && (allGuard || node == guard) {
			return s
		}
	}
	return noMountEffect
}

func (m *mountedTracker) block(ss []ast.Statement, parent ast.Node) mountState {
	nodes := asNodes(ss)
	index := slices.Index(nodes, m.ref)
	state := m.latest(nodes, nil, true)
	if state == noMountEffect && index >= 0 {
		switch parent.(type) {
		case *ast.DoStatement, *ast.ForStatement, *ast.WhileStatement:
			if m.latest(nodes[index+1:], nil, true) == asyncGap {
				return asyncGap
			}
		}
	}
	return state
}

func (m *mountedTracker) loop(parts ast.ForLoopParts, body ast.Node) mountState {
	var nodes []ast.Node
	var condition ast.Node
	switch p := parts.(type) {
	case *ast.ForPartsWithDeclarations:
		condition = p.Condition()
		nodes = append(asNodes(p.Variables().Variables().Slice()), condition)
		nodes = append(nodes, asNodes(p.Updaters().Slice())...)
	case *ast.ForPartsWithExpression:
		condition = p.Condition()
		nodes = append([]ast.Node{p.Initialization(), condition}, asNodes(p.Updaters().Slice())...)
	case ast.ForEachParts:
		nodes = []ast.Node{p.Iterable()}
	default:
		return noMountEffect
	}
	if m.ref != body {
		condition = nil
	}
	return m.latest(append(nodes, body), condition, false)
}

func andMount(left, right mountState) mountState {
	if left == noMountEffect || left == asyncGap && right != noMountEffect || right == asyncGap {
		return right
	}
	return left
}

func flipGuard(s mountState) mountState {
	switch s {
	case mountedGuard:
		return unmountedGuard
	case unmountedGuard:
		return mountedGuard
	default:
		return s
	}
}

func (m *mountedTracker) binary(n *ast.BinaryExpression) mountState {
	a, b := n.LeftOperand(), n.RightOperand()
	op := n.Operator().Type
	if m.ref == a {
		return noMountEffect
	}
	left := m.visit(a)
	if m.ref == b {
		if left == asyncGap || left == mountedGuard && op == scanner.TokenTypeAmpersandAmpersand ||
			left == unmountedGuard && op == scanner.TokenTypeBarBar {
			return left
		}
		return noMountEffect
	}
	right := m.visit(b)
	switch op {
	case scanner.TokenTypeAmpersandAmpersand:
		return andMount(left, right)
	case scanner.TokenTypeBarBar:
		switch {
		case right == asyncGap || right == unmountedGuard:
			return right
		case left == asyncGap || left == unmountedGuard:
			return left
		case left == mountedGuard && right == mountedGuard:
			return mountedGuard
		}
	default:
		if left == asyncGap || right == asyncGap {
			return asyncGap
		}
		if op == scanner.TokenTypeEqEq || op == scanner.TokenTypeBangEq {
			guard, other := left, b
			if guard == noMountEffect {
				guard, other = right, a
			}
			if guard != noMountEffect && verify.ComputeConstantValue != nil {
				if r := verify.ComputeConstantValue(other); r != nil {
					if v, ok := r.Value().(interface{ ToBoolValue() *bool }); ok {
						if b := v.ToBoolValue(); b != nil {
							if *b == (op == scanner.TokenTypeEqEq) {
								return guard
							}
							return flipGuard(guard)
						}
					}
				}
			}
		}
	}
	return noMountEffect
}

func terminatesMountFlow(n ast.Node) bool {
	if n == nil || reflect.ValueOf(n).IsNil() {
		return false
	}
	switch n := n.(type) {
	case *ast.Block:
		ss := n.Statements().Slice()
		return len(ss) > 0 && terminatesMountFlow(ss[len(ss)-1])
	case *ast.ReturnStatement, *ast.BreakStatement, *ast.ContinueStatement:
		return true
	}
	return resolve.ExitDetector_exits(n)
}

func (m *mountedTracker) branch(cond ast.Expression, pattern *ast.CaseClause, yes, no ast.Node) mountState {
	if m.ref == cond {
		return noMountEffect
	}
	state := m.visit(cond)
	if pattern != nil && m.ref == pattern {
		if state == mountedGuard || state == asyncGap {
			return state
		}
		return noMountEffect
	}
	state = andMount(state, m.visit(pattern))
	if m.ref == yes || m.ref == no {
		if state == asyncGap {
			return state
		}
		if m.ref == yes && state == mountedGuard || m.ref == no && state == unmountedGuard {
			return mountedGuard
		}
		return noMountEffect
	}
	ys, ns := m.visit(yes), m.visit(no)
	ye, ne := terminatesMountFlow(yes), terminatesMountFlow(no)
	if ys == unmountedGuard && (ns == unmountedGuard || ne) || ns == unmountedGuard && ye {
		return unmountedGuard
	}
	if ys == asyncGap && !ye || ns == asyncGap && !ne || state == asyncGap {
		return asyncGap
	}
	if state == mountedGuard && ne || state == unmountedGuard && ye {
		return unmountedGuard
	}
	return noMountEffect
}

func (m *mountedTracker) switchStatement(n *ast.SwitchStatement) mountState {
	members := n.Members().Slice()
	asyncBefore := m.anyAsync(append([]ast.Node{n.Expression()}, asNodes(members)...)...)
	if ref, ok := m.ref.(ast.SwitchMember); ok {
		index := slices.Index(members, ref)
		fallThrough, allMounted := true, true
		for i := index; i >= 0; i-- {
			if p, ok := members[i].(*ast.SwitchPatternCase); ok {
				state := m.visit(p.GuardedPattern().WhenClause())
				if state == asyncGap {
					return state
				}
				if fallThrough {
					if i == index || p.Statements().IsEmpty() {
						allMounted = allMounted && state == mountedGuard
					} else {
						if allMounted {
							return mountedGuard
						}
						fallThrough = false
					}
				}
			}
		}
		if fallThrough && allMounted {
			return mountedGuard
		}
		return noMountEffect
	}
	return asyncBefore
}
