// Port of piece/assign.dart.
package format

var (
	// Allow the right-hand side to block split.
	assignPieceBlockOrHeadlineSplitRight = NewState(1, 0)

	// Force the left-hand side to block split and allow the right-hand side to split.
	assignPieceBlockSplitLeft = NewState(2, 1)
)

const (
	assignPieceInlineOrOther    ShapeSet = 1<<ShapeInline | 1<<ShapeOther
	assignPieceBlockOrHeadlines ShapeSet = 1<<ShapeBlock | 1<<ShapeHeadline
)

// AssignPiece is an assignment-like construct: assignment, named arguments,
// map entries, record fields and expression function bodies.
type AssignPiece struct {
	PieceBase
	Left       Piece
	Right      Piece
	AvoidSplit bool
}

func NewAssignPiece(left, right Piece, avoidSplit bool) *AssignPiece {
	p := &AssignPiece{Left: left, Right: right, AvoidSplit: avoidSplit}
	p.Init(p)
	return p
}

var assignPieceStates = []State{assignPieceBlockOrHeadlineSplitRight, assignPieceBlockSplitLeft, StateSplit}

func (p *AssignPiece) AdditionalStates() []State {
	return assignPieceStates
}

func (p *AssignPiece) StateCost(state State) int {
	if state == StateSplit {
		if p.AvoidSplit {
			return 1
		}
		return 0
	}
	return p.PieceBase.StateCost(state)
}

func (p *AssignPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case state == StateUnsplit:
		return ShapeOnlyInline
	case state == assignPieceBlockSplitLeft && child == p.Left:
		return ShapeOnlyBlock
	case state == assignPieceBlockSplitLeft && child == p.Right:
		return assignPieceInlineOrOther
	case state == assignPieceBlockOrHeadlineSplitRight && child == p.Right:
		return assignPieceBlockOrHeadlines
	}
	return ShapeAll
}

func (p *AssignPiece) Format(writer *CodeWriter, state State) {
	if state == StateSplit {
		writer.PushIndent(IndentExpression)

		writer.SetShapeMode(ShapeModeBeforeHeadline)
		writer.Format(p.Left, false)
		writer.SetShapeMode(ShapeModeAfterHeadline)

		writer.Newline(false, false)
		writer.PopIndent()
		writer.PushIndent(IndentAssignment)
		writer.Format(p.Right, false)
		writer.PopIndent()
	} else {
		writer.Format(p.Left, false)
		writer.Space()
		writer.Format(p.Right, false)
	}
}

func (p *AssignPiece) ForEachChild(callback func(Piece)) {
	callback(p.Left)
	callback(p.Right)
}
