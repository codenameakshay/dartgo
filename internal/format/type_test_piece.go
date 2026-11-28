// Port of piece/type_test.dart (file renamed: *_test.go is a Go test file).
package format

// Allow the expression to block split. Unlike most pieces that allow block
// splitting, the cost here isn't zero.
var typeTestPieceBlockSplitExpression = NewState(1, 1)

// TypeTestPiece is an `as` or `is` expression.
type TypeTestPiece struct {
	PieceBase
	Expression    Piece
	Operator      Piece
	Type          Piece
	CanBlockSplit bool
}

func NewTypeTestPiece(expression, operator, typ Piece, canBlockSplit bool) *TypeTestPiece {
	p := &TypeTestPiece{Expression: expression, Operator: operator, Type: typ, CanBlockSplit: canBlockSplit}
	p.Init(p)
	return p
}

var typeTestPieceStates = [...][]State{
	0: {StateSplit},
	1: {typeTestPieceBlockSplitExpression, StateSplit},
}

func (p *TypeTestPiece) AdditionalStates() []State {
	return typeTestPieceStates[b2i(p.CanBlockSplit)<<0]
}

func (p *TypeTestPiece) Format(writer *CodeWriter, state State) {
	if state == StateSplit {
		writer.PushIndent(IndentExpression)
	}

	writer.Format(p.Expression, false)
	writer.SplitIf(state == StateSplit, true, false)
	writer.Format(p.Operator, false)
	writer.Space()
	writer.Format(p.Type, false)

	if state == StateSplit {
		writer.PopIndent()
	}
}

func (p *TypeTestPiece) ForEachChild(callback func(Piece)) {
	callback(p.Expression)
	callback(p.Operator)
	callback(p.Type)
}

func (p *TypeTestPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case state == StateUnsplit:
		return ShapeOnlyInline
	case state == typeTestPieceBlockSplitExpression && child == p.Expression:
		return ShapeOnlyBlock
	}
	return ShapeAll
}
