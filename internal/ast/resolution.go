package ast

import (
	"fmt"

	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// SetOrMapKind is the analyzer's _SetOrMapKind; the zero value is unresolved.
type SetOrMapKind int

const (
	SetOrMapKindUnresolved SetOrMapKind = iota
	SetOrMapKindMap
	SetOrMapKindSet
)

func (n *SetOrMapLiteral) IsMap() bool { return n.resolvedKind == SetOrMapKindMap }
func (n *SetOrMapLiteral) IsSet() bool { return n.resolvedKind == SetOrMapKindSet }

func (n *SetOrMapLiteral) BecomeMap() {
	if n.resolvedKind == SetOrMapKindSet {
		panic("ast: set literal cannot become a map")
	}
	n.resolvedKind = SetOrMapKindMap
}

func (n *SetOrMapLiteral) BecomeSet() {
	if n.resolvedKind == SetOrMapKindMap {
		panic("ast: map literal cannot become a set")
	}
	n.resolvedKind = SetOrMapKindSet
}

func (n *SetOrMapLiteral) BecomeUnresolved() { n.resolvedKind = SetOrMapKindUnresolved }

// LocalVariableInfo is the set of local variables and parameters that are
// potentially mutated within the scope of their declarations, in insertion order.
type LocalVariableInfo struct {
	mutated *model.OrderedSet[model.VariableElement]
}

func (i *LocalVariableInfo) AddPotentiallyMutated(v model.VariableElement) {
	if i.mutated == nil {
		i.mutated = model.NewOrderedSet[model.VariableElement]()
	}
	i.mutated.Add(v)
}

func (i *LocalVariableInfo) IsPotentiallyMutatedInScope(v model.VariableElement) bool {
	return i.mutated != nil && i.mutated.Has(v)
}

func (i *LocalVariableInfo) PotentiallyMutatedInScope() []model.VariableElement {
	if i.mutated == nil {
		return nil
	}
	return i.mutated.Items()
}

// CompoundAssignmentExpression is a node that reads and writes a location.
type CompoundAssignmentExpression interface {
	Expression
	ReadElement() model.Element
	SetReadElement(model.Element)
	WriteElement() model.Element
	SetWriteElement(model.Element)
	ReadType() model.TypeImpl
	SetReadType(model.TypeImpl)
	WriteType() model.TypeImpl
	SetWriteType(model.TypeImpl)
}

var (
	_ CompoundAssignmentExpression = (*AssignmentExpression)(nil)
	_ CompoundAssignmentExpression = (*PostfixExpression)(nil)
	_ CompoundAssignmentExpression = (*PrefixExpression)(nil)
)

// SwitchStatementCaseGroup is a run of switch members ending in one with statements.
type SwitchStatementCaseGroup struct {
	Members   []SwitchMember
	HasLabels bool
	// Variables joined across Members, available in Statements.
	Variables *model.OrderedMap[string, model.PromotableElementImpl]
}

func (g *SwitchStatementCaseGroup) Statements() *NodeList[Statement] {
	return g.Members[len(g.Members)-1].Statements()
}

// MemberGroups is SwitchStatementImpl.memberGroups, computed on first use.
func (n *SwitchStatement) MemberGroups() []*SwitchStatementCaseGroup {
	if n.memberGroups != nil {
		return n.memberGroups
	}
	groups := []*SwitchStatementCaseGroup{}
	var members []SwitchMember
	hasLabels := false
	for _, m := range n.members.elems {
		members = append(members, m)
		hasLabels = hasLabels || m.Labels().IsNotEmpty()
		if m.Statements().IsNotEmpty() {
			groups = append(groups, &SwitchStatementCaseGroup{Members: members, HasLabels: hasLabels})
			members = nil
			hasLabels = false
		}
	}
	if len(members) > 0 {
		groups = append(groups, &SwitchStatementCaseGroup{Members: members, HasLabels: hasLabels})
	}
	n.memberGroups = groups
	return groups
}

func (n *ArgumentList) CorrespondingStaticParameters() []model.InternalFormalParameterElement {
	return n.correspondingStaticParameters
}

func (n *ArgumentList) SetCorrespondingStaticParameters(parameters []model.InternalFormalParameterElement) {
	if parameters != nil && len(parameters) != n.arguments.Len() {
		panic(fmt.Sprintf("Expected %d parameters, not %d", n.arguments.Len(), len(parameters)))
	}
	n.correspondingStaticParameters = parameters
}

func (n *ArgumentList) staticParameterFor(argument Node) model.InternalFormalParameterElement {
	ps := n.correspondingStaticParameters
	if ps == nil || len(ps) != n.arguments.Len() {
		return nil
	}
	i := n.arguments.IndexOf(argument)
	if i < 0 {
		return nil
	}
	return ps[i]
}

func firstFormalParameter(e any) model.InternalFormalParameterElement {
	x, ok := e.(model.ExecutableElement)
	if !ok {
		return nil
	}
	ps := x.FormalParameters()
	if len(ps) == 0 {
		return nil
	}
	return ps[0].(model.InternalFormalParameterElement)
}

// CorrespondingParameter is ExpressionImpl.correspondingParameter.
func CorrespondingParameter(e Expression) model.InternalFormalParameterElement {
	switch p := e.Parent().(type) {
	case *ArgumentList:
		return p.staticParameterFor(e)
	case *IndexExpression:
		if Node(p.index) != Node(e) {
			return nil
		}
		var element any = p.element
		if c, ok := p.Parent().(CompoundAssignmentExpression); ok {
			if w := c.WriteElement(); w != nil {
				element = w
			} else {
				element = c.ReadElement()
			}
		}
		if _, ok := element.(model.InternalExecutableElement); !ok {
			return nil
		}
		return firstFormalParameter(element)
	case *BinaryExpression:
		if Node(p.rightOperand) != Node(e) || p.staticInvokeType == nil {
			return nil
		}
		ps := p.staticInvokeType.FormalParameters()
		if len(ps) == 0 {
			return nil
		}
		return ps[0].(model.InternalFormalParameterElement)
	case *AssignmentExpression:
		if Node(p.rightHandSide) != Node(e) {
			return nil
		}
		var element any = p.writeElement
		if p.operator.Type != scanner.TokenTypeEq && p.operator.Type != scanner.TokenTypeQuestionQuestionEq {
			element = p.element
		}
		x, ok := element.(model.ExecutableElement)
		if !ok {
			return nil
		}
		ps := x.FormalParameters()
		if len(ps) == 0 {
			return nil
		}
		if p.operator.Type == scanner.TokenTypeEq || p.operator.Type == scanner.TokenTypeQuestionQuestionEq {
			if _, ok := p.leftHandSide.(*IndexExpression); ok {
				if len(ps) == 2 {
					return ps[1].(model.InternalFormalParameterElement)
				}
				return nil
			}
		}
		if p.operator.Type == scanner.TokenTypeEq || p.operator.Type == scanner.TokenTypeQuestionQuestionEq {
			if _, setter := element.(model.SetterElement); !setter {
				return nil
			}
		}
		return ps[0].(model.InternalFormalParameterElement)
	case *PrefixExpression:
		if p.element == nil {
			return nil
		}
		return firstFormalParameter(p.element)
	case *PostfixExpression:
		if p.element == nil {
			return nil
		}
		return firstFormalParameter(p.element)
	}
	return nil
}

// ReplaceWith is AstNodeImpl.replaceWith: it puts replacement where n is in its parent.
func ReplaceWith(n, replacement Node) {
	if n == replacement {
		return
	}
	parent := n.Parent()
	if parent == nil {
		panic("The node is not a child of another node.")
	}
	parent.ReplaceChild(n, replacement)
}

// Element is PrefixedIdentifierImpl.element: the element of the identifier after the period.
func (n *PrefixedIdentifier) Element() model.Element { return n.identifier.Element() }

// handAnnotation_element is AnnotationImpl.element: the element set by
// resolution, else the name's element when there is no constructor name.
func handAnnotation_element(n *Annotation) model.Element {
	if n.element != nil {
		return n.element
	}
	if n.constructorName == nil {
		switch name := n.name.(type) {
		case *SimpleIdentifier:
			return name.Element()
		case *PrefixedIdentifier:
			return name.Element()
		}
	}
	return nil
}
