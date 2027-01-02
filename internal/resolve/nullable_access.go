package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// propertyAccessOn returns the property access whose target is receiver, or nil.
func propertyAccessOn(receiver ast.Expression) ast.Node {
	if receiver == nil {
		return nil
	}
	switch p := receiver.Parent().(type) {
	case *ast.PropertyAccess:
		if p.Target() == receiver {
			return p
		}
	case *ast.PrefixedIdentifier:
		if ast.Node(p.Prefix()) == ast.Node(receiver) {
			return p
		}
	}
	return nil
}

// nullableAccessParent returns the node that decides the text of the error for access, a
// property access on a nullable receiver. Since Dart 3.14, whose tree does not link the access
// yet while its receiver is resolved, that is the expression around it: in `a.b.c + 1` the
// error says "operator 'c'", and in `-a.b.c` it says "method 'c'".
func nullableAccessParent(access ast.Node) ast.Node {
	if sdkver.Before(3, 14, 0) {
		return access
	}
	parent := access.Parent()
	if cascade, ok := parent.(*ast.CascadeExpression); ok && ast.Node(cascade.Target()) == access {
		parent = cascade.CascadeSections().First()
		if _, ok := parent.(*ast.MethodInvocation); ok {
			return parent
		}
	}
	switch p := parent.(type) {
	case *ast.BinaryExpression:
		switch p.Operator().Type {
		case scanner.TokenTypeAmpersandAmpersand, scanner.TokenTypeBarBar, scanner.TokenTypeQuestionQuestion:
			return access
		}
		return p
	case *ast.PrefixExpression:
		if t := p.Operator().Type; t == scanner.TokenTypeMinus || t == scanner.TokenTypeTilde {
			return p
		}
	case *ast.IndexExpression:
		return p
	case *ast.AssignmentExpression:
		t := p.Operator().Type
		if ast.Node(p.LeftHandSide()) != access && t != scanner.TokenTypeEq && t != scanner.TokenTypeQuestionQuestionEq {
			return p
		}
	}
	return access
}
