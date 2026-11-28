// Port of front_end/expression_contents.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// ExpressionContents tracks the contents of a nested tree of argument lists
// and collection literals.
type ExpressionContents struct {
	stack []*expressionContents
}

func NewExpressionContents() *ExpressionContents {
	return &ExpressionContents{stack: []*expressionContents{newExpressionContents(contentsTypeOtherCall, 0)}}
}

// BeginCall begins tracking an argument list.
func (e *ExpressionContents) BeginCall(arguments []ast.Argument) {
	typ := contentsTypeOtherCall

	namedArguments := 0
	for _, argument := range arguments {
		if named, ok := argument.(*ast.NamedArgument); ok {
			typ = contentsTypeCallWithNamedArgument
			if !e.isTrivial(named.ArgumentExpression()) {
				namedArguments++
			}
		}
	}

	e.stack = append(e.stack, newExpressionContents(typ, namedArguments))
}

// EndCall ends the most recently begun call and returns true if its argument
// list should eagerly split.
func (e *ExpressionContents) EndCall(arguments []ast.Argument) bool {
	contents := e.end()

	return contents.totalNamedArguments() > 2 &&
		contents.namedArguments > 0 &&
		contents.nestedNamedArguments > 0
}

// BeginCollection begins tracking a collection literal and its contents.
func (e *ExpressionContents) BeginCollection(isNamed bool) {
	e.stack[len(e.stack)-1].collections++
	typ := contentsTypeCollection
	if isNamed {
		typ = contentsTypeNamedCollection
	}
	e.stack = append(e.stack, newExpressionContents(typ, 0))
}

// EndCollection ends the most recently begun collection literal and returns
// whether it should eagerly split. Only the element count is used, so it takes
// the length of Dart's `elements` list.
func (e *ExpressionContents) EndCollection(elementCount int) bool {
	contents := e.end()

	if contents.collections > 0 {
		return true
	}

	return elementCount > 1 &&
		contents.typ == contentsTypeNamedCollection &&
		contents.totalNamedArguments() > 0
}

func (e *ExpressionContents) end() *expressionContents {
	contents := e.stack[len(e.stack)-1]
	e.stack = e.stack[:len(e.stack)-1]

	parent := e.stack[len(e.stack)-1]
	parent.collections += contents.collections
	parent.nestedNamedArguments += contents.namedArguments + contents.nestedNamedArguments

	return contents
}

func (e *ExpressionContents) isTrivial(expression ast.Expression) bool {
	switch expression := expression.(type) {
	case *ast.NullLiteral:
		return true
	case *ast.BooleanLiteral:
		return true
	case *ast.IntegerLiteral:
		return true
	case *ast.DoubleLiteral:
		return true
	case *ast.PrefixExpression:
		if expression.Operator().Type == scanner.TokenTypeMinus && e.isTrivial(expression.Operand()) {
			return true
		}
		return false
	}
	return false
}

type expressionContents struct {
	typ                  contentsType
	collections          int
	namedArguments       int
	nestedNamedArguments int
}

func newExpressionContents(typ contentsType, namedArguments int) *expressionContents {
	return &expressionContents{typ: typ, namedArguments: namedArguments}
}

func (c *expressionContents) totalNamedArguments() int {
	return c.namedArguments + c.nestedNamedArguments
}

type contentsType int

const (
	contentsTypeCollection contentsType = iota
	contentsTypeNamedCollection
	contentsTypeCallWithNamedArgument
	contentsTypeOtherCall
)
