package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

// InGetterContext reports whether the index expression is read.
func (n *IndexExpression) InGetterContext() bool {
	if a, ok := n.Parent().(*AssignmentExpression); ok {
		if a.LeftHandSide() == Expression(n) && a.Operator().Type == scanner.TokenTypeEq {
			return false
		}
	}
	return true
}

// InSetterContext reports whether the index expression is written.
func (n *IndexExpression) InSetterContext() bool {
	switch p := n.Parent().(type) {
	case *PrefixExpression:
		return p.Operator().Type.IsIncrementOperator()
	case *PostfixExpression:
		return p.Operator().Type.IsIncrementOperator()
	case *AssignmentExpression:
		return p.LeftHandSide() == Expression(n)
	}
	return false
}

// identifierUsage skips a prefixed identifier or property access that has n as
// its name; isTarget is set when n is the prefix or target instead.
func (n *SimpleIdentifier) identifierUsage() (parent, target Node, isTarget bool) {
	parent, target = n.Parent(), n
	switch p := parent.(type) {
	case *PrefixedIdentifier:
		if p.Prefix() == n {
			return nil, nil, true
		}
		parent, target = p.Parent(), p
	case *PropertyAccess:
		if p.Target() == Expression(n) {
			return nil, nil, true
		}
		parent, target = p.Parent(), p
	}
	return parent, target, false
}

// InGetterContext reports whether the identifier is read.
func (n *SimpleIdentifier) InGetterContext() bool {
	parent, target, isTarget := n.identifierUsage()
	if isTarget {
		return true
	}
	switch p := parent.(type) {
	case *Label:
		return false
	case *AssignmentExpression:
		if p.LeftHandSide() == target && p.Operator().Type == scanner.TokenTypeEq {
			return false
		}
	case *ConstructorFieldInitializer:
		if p.FieldName() == target {
			return false
		}
	case *ForEachPartsWithIdentifier:
		if p.Identifier() == target {
			return false
		}
	}
	return true
}

// InSetterContext reports whether the identifier is written.
func (n *SimpleIdentifier) InSetterContext() bool {
	parent, target, isTarget := n.identifierUsage()
	if isTarget {
		return false
	}
	switch p := parent.(type) {
	case *PrefixExpression:
		return p.Operator().Type.IsIncrementOperator()
	case *PostfixExpression:
		return p.Operator().Type.IsIncrementOperator()
	case *AssignmentExpression:
		return p.LeftHandSide() == target
	case *ForEachPartsWithIdentifier:
		return p.Identifier() == target
	}
	return false
}
