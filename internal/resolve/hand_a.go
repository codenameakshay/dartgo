package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// ifElementOrStatement is IfElementOrStatementImpl: an IfElement or IfStatement.
type ifElementOrStatement interface {
	ast.Node
	Expression() ast.Expression
	CaseClause() *ast.CaseClause
}

// ifTrueOf and ifFalseOf are IfElementOrStatementImpl.ifTrue and ifFalse; nil when absent.
func ifTrueOf(n ifElementOrStatement) ast.Node {
	switch n := n.(type) {
	case *ast.IfElement:
		return n.ThenElement()
	case *ast.IfStatement:
		return n.ThenStatement()
	}
	return nil
}

func ifFalseOf(n ifElementOrStatement) ast.Node {
	switch n := n.(type) {
	case *ast.IfElement:
		if e := n.ElseElement(); e != nil {
			return e
		}
	case *ast.IfStatement:
		if s := n.ElseStatement(); s != nil {
			return s
		}
	}
	return nil
}

// orderedValues is the values of a Dart map that may be null.
func orderedValues[V any](m *OrderedMap[string, V]) []V {
	if m == nil {
		return nil
	}
	return m.Values()
}

// RecursiveAstVisitor.visitNode: a kind without its own visit method visits its children.
func (this *_assignedVariablesVisitorObj) VisitNode(n ast.Node) { n.VisitChildren(this.self) }
func (this *_assignedVariablesVisitorObj) VisitChildrenOnly()   {}
func (this *resolutionVisitorObj) VisitNode(n ast.Node)         { n.VisitChildren(this.self) }
func (this *resolutionVisitorObj) VisitChildrenOnly()           {}
func (this *elementBindingVisitorObj) VisitNode(n ast.Node)     { n.VisitChildren(this.self) }
func (this *elementBindingVisitorObj) VisitChildrenOnly()       {}

// toModelParameterKind maps the syntax parameter kind to the element model's.
func toModelParameterKind(k ast.ParameterKind) ParameterKind {
	switch k {
	case ast.ParameterKindRequired:
		return ParameterKind_REQUIRED
	case ast.ParameterKindPositional:
		return ParameterKind_POSITIONAL
	case ast.ParameterKindNamed:
		return ParameterKind_NAMED
	default:
		return ParameterKind_NAMED_REQUIRED
	}
}

// formalParameterFlags is FormalParameterImpl.isConst and isFinal.
func formalParameterFlags(p ast.FormalParameter) (isConst, isFinal bool) {
	if f, ok := p.(interface {
		IsConst() bool
		IsFinal() bool
	}); ok {
		return f.IsConst(), f.IsFinal()
	}
	return false, false
}

// visitChildrenExcept is visitChildrenWithHooks with a no-op hook for one
// child: every other child is visited in order.
func visitChildrenExcept(node ast.Node, visitor any, skip ast.Node) {
	ast.VisitChildrenExcept(node, visitor, skip)
}

// unlabeled is StatementImpl.unlabeled.
func unlabeled(s ast.Statement) ast.Statement {
	for {
		l, ok := s.(*ast.LabeledStatement)
		if !ok {
			return s
		}
		s = l.Statement()
	}
}

// patternContext is DartPatternImpl.patternContext.
func patternContext(pattern ast.DartPattern) ast.Node {
	for current := ast.Node(pattern); ; {
		parent := current.Parent()
		switch parent.(type) {
		case *ast.MapPatternEntry, *ast.PatternField, *ast.RestPatternElement:
			parent = parent.Parent()
		}
		switch parent.(type) {
		case *ast.ForEachPartsWithPattern, *ast.PatternVariableDeclaration, *ast.PatternAssignment, *ast.GuardedPattern:
			return parent
		case ast.DartPattern:
			current = parent
		default:
			return nil
		}
	}
}

// pvMap is a Dart Map<String, PatternVariableElementImpl>: insertion ordered.
type pvMap = *OrderedMap[string, PatternVariableElementImpl]

// pvRemove is Map.remove: the map without name, and the removed value.
func pvRemove(m pvMap, name string) (pvMap, PatternVariableElementImpl) {
	v, ok := m.Get(name), m.Has(name)
	if !ok {
		return m, nil
	}
	out := NewOrderedMap[string, PatternVariableElementImpl]()
	for _, k := range m.Keys() {
		if k != name {
			w := m.Get(k)
			out.Put(k, w)
		}
	}
	return out, v
}

// patternVariableBinder is the shared analyzer's VariableBinder
// (type_inference/variable_bindings.dart) for the resolver's pattern
// variables, with ordered maps. typeinfer.VariableBinder cannot be
// implemented outside its package (unexported methods).
type patternVariableBinder interface {
	Add(name string, variable PatternVariableElementImpl) bool
	CasePatternFinish(sharedCaseScopeKey any) pvMap
	CasePatternStart()
	Finish()
	JoinPatternVariables(components []PatternVariableElementImpl, inconsistency JoinedPatternVariableInconsistency, key any) PatternVariableElementImpl
	LogicalOrPatternFinish(node DartPatternImpl)
	LogicalOrPatternFinishLeft()
	LogicalOrPatternStart()
	SwitchStatementSharedCaseScopeEmpty(key any)
	SwitchStatementSharedCaseScopeFinish(key any) pvMap
	SwitchStatementSharedCaseScopeStart(key any)
}

type sharedCaseScopeVariable struct {
	allCases  bool
	variables []PatternVariableElementImpl
}

type sharedCaseScope struct {
	key       any
	isEmpty   bool
	hasLabel  bool
	names     []string
	variables map[string]*sharedCaseScopeVariable
}

func (s *sharedCaseScope) getVariable(name string) *sharedCaseScopeVariable {
	if v := s.variables[name]; v != nil {
		return v
	}
	v := &sharedCaseScopeVariable{allCases: true}
	s.variables[name] = v
	s.names = append(s.names, name)
	return v
}

func (s *sharedCaseScope) addAll(newVariables pvMap) {
	if s.isEmpty {
		s.isEmpty = false
		for _, name := range newVariables.Keys() {
			v := newVariables.Get(name)
			s.getVariable(name).variables = append(s.getVariable(name).variables, v)
		}
		return
	}
	for _, name := range s.names {
		variable := s.variables[name]
		if v, ok := newVariables.Get(name), newVariables.Has(name); ok {
			variable.variables = append(variable.variables, v)
		} else {
			variable.allCases = false
		}
	}
	for _, name := range newVariables.Keys() {
		if s.variables[name] == nil {
			v := newVariables.Get(name)
			sv := s.getVariable(name)
			sv.allCases = false
			sv.variables = append(sv.variables, v)
		}
	}
}

type patternVariableBinderObj struct {
	self             patternVariableBinder
	errors           VariableBinderErrors[DartPatternImpl, PatternVariableElementImpl]
	variables        []pvMap
	sharedCaseScopes []*sharedCaseScope
}

func (b *patternVariableBinderObj) Add(name string, variable PatternVariableElementImpl) bool {
	last := b.variables[len(b.variables)-1]
	if existing, ok := last.Get(name), last.Has(name); ok {
		if b.errors != nil {
			b.errors.DuplicateVariablePattern(variable, name, existing)
		}
		return false
	}
	last.Put(name, variable)
	return true
}

func (b *patternVariableBinderObj) CasePatternFinish(sharedCaseScopeKey any) pvMap {
	variables := b.variables[len(b.variables)-1]
	b.variables = b.variables[:len(b.variables)-1]
	if sharedCaseScopeKey != nil {
		b.sharedCaseScopes[len(b.sharedCaseScopes)-1].addAll(variables)
	}
	return variables
}

func (b *patternVariableBinderObj) CasePatternStart() {
	b.variables = append(b.variables, NewOrderedMap[string, PatternVariableElementImpl]())
}

func (b *patternVariableBinderObj) Finish() {}

func (b *patternVariableBinderObj) LogicalOrPatternFinish(node DartPatternImpl) {
	right := b.variables[len(b.variables)-1]
	left := b.variables[len(b.variables)-2]
	b.variables = b.variables[:len(b.variables)-2]
	for _, name := range left.Keys() {
		leftVariable := left.Get(name)
		var rightVariable PatternVariableElementImpl
		right, rightVariable = pvRemove(right, name)
		if rightVariable != nil {
			b.self.Add(name, b.self.JoinPatternVariables([]PatternVariableElementImpl{leftVariable, rightVariable}, JoinedPatternVariableInconsistency_none, node))
		} else {
			if b.errors != nil {
				b.errors.LogicalOrPatternBranchMissingVariable(true, name, node, leftVariable)
			}
			b.self.Add(name, b.self.JoinPatternVariables([]PatternVariableElementImpl{leftVariable}, JoinedPatternVariableInconsistency_logicalOr, node))
		}
	}
	for _, name := range right.Keys() {
		rightVariable := right.Get(name)
		if b.errors != nil {
			b.errors.LogicalOrPatternBranchMissingVariable(false, name, node, rightVariable)
		}
		b.self.Add(name, b.self.JoinPatternVariables([]PatternVariableElementImpl{rightVariable}, JoinedPatternVariableInconsistency_logicalOr, node))
	}
}

func (b *patternVariableBinderObj) LogicalOrPatternFinishLeft() { b.CasePatternStart() }
func (b *patternVariableBinderObj) LogicalOrPatternStart()      { b.CasePatternStart() }

func (b *patternVariableBinderObj) SwitchStatementSharedCaseScopeEmpty(key any) {
	s := b.sharedCaseScopes[len(b.sharedCaseScopes)-1]
	s.hasLabel = true
	s.addAll(NewOrderedMap[string, PatternVariableElementImpl]())
}

func (b *patternVariableBinderObj) SwitchStatementSharedCaseScopeFinish(key any) pvMap {
	s := b.sharedCaseScopes[len(b.sharedCaseScopes)-1]
	b.sharedCaseScopes = b.sharedCaseScopes[:len(b.sharedCaseScopes)-1]
	result := NewOrderedMap[string, PatternVariableElementImpl]()
	for _, name := range s.names {
		sv := s.variables[name]
		if sv.allCases && len(sv.variables) == 1 {
			result.Put(name, sv.variables[0])
			continue
		}
		inconsistency := JoinedPatternVariableInconsistency_none
		if !sv.allCases {
			if s.hasLabel {
				inconsistency = JoinedPatternVariableInconsistency_sharedCaseHasLabel
			} else {
				inconsistency = JoinedPatternVariableInconsistency_sharedCaseAbsent
			}
		}
		result.Put(name, b.self.JoinPatternVariables(sv.variables, inconsistency, key))
	}
	return result
}

func (b *patternVariableBinderObj) SwitchStatementSharedCaseScopeStart(key any) {
	b.sharedCaseScopes = append(b.sharedCaseScopes, &sharedCaseScope{key: key, isEmpty: true, variables: map[string]*sharedCaseScopeVariable{}})
}

// convertVariables is a Dart map of pattern variables at another value type.
func convertVariables[W PromotableElementImpl](m pvMap) *OrderedMap[string, W] {
	out := NewOrderedMap[string, W]()
	for _, k := range m.Keys() {
		v := m.Get(k)
		out.Put(k, any(v).(W))
	}
	return out
}
