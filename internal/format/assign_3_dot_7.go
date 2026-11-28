// Port of piece/assign_3_dot_7.dart.
package format

var (
	AssignPiece3Dot7BlockSplitLeft  = NewState(1, 1)
	AssignPiece3Dot7BlockSplitRight = NewState(2, 0)
	AssignPiece3Dot7AtOperator      = NewState(3, 1)
)

// AssignPiece3Dot7 is the 3.7 style of an assignment-like construct.
type AssignPiece3Dot7 struct {
	PieceBase

	// Left is nil when there is no left-hand side.
	Left     Piece
	Operator Piece
	Right    Piece

	CanBlockSplitLeft    bool
	CanBlockSplitRight   bool
	AvoidBlockSplitRight bool
}

// NewAssignPiece3Dot7 is AssignPiece3Dot7(operator, right, left:,
// canBlockSplitLeft:, canBlockSplitRight:, avoidBlockSplitRight:).
func NewAssignPiece3Dot7(operator, right, left Piece, canBlockSplitLeft, canBlockSplitRight, avoidBlockSplitRight bool) *AssignPiece3Dot7 {
	p := &AssignPiece3Dot7{
		Left:                 left,
		Operator:             operator,
		Right:                right,
		CanBlockSplitLeft:    canBlockSplitLeft,
		CanBlockSplitRight:   canBlockSplitRight,
		AvoidBlockSplitRight: avoidBlockSplitRight,
	}
	p.Init(p)
	return p
}

var assignPiece3Dot7States = [...][]State{
	0: {AssignPiece3Dot7AtOperator},
	1: {AssignPiece3Dot7BlockSplitLeft, AssignPiece3Dot7AtOperator},
	2: {AssignPiece3Dot7BlockSplitRight, AssignPiece3Dot7AtOperator},
	3: {AssignPiece3Dot7BlockSplitLeft, AssignPiece3Dot7BlockSplitRight, AssignPiece3Dot7AtOperator},
}

func (p *AssignPiece3Dot7) AdditionalStates() []State {
	return assignPiece3Dot7States[b2i(p.CanBlockSplitLeft)<<0+b2i(p.CanBlockSplitRight)<<1]
}

func (p *AssignPiece3Dot7) StateCost(state State) int {
	if state == AssignPiece3Dot7BlockSplitRight && p.AvoidBlockSplitRight {
		return 1
	}

	return p.PieceBase.StateCost(state)
}

func (p *AssignPiece3Dot7) ApplyConstraints(state State, constrain Constrain) {
	if state == AssignPiece3Dot7BlockSplitLeft {
		constrain.constrain(p.Left, StateSplit)
	}
}

func (p *AssignPiece3Dot7) AllowedChildShapes(state State, child Piece) ShapeSet {
	return ShapeAnyIf(state != StateUnsplit)
}

func (p *AssignPiece3Dot7) Format(writer *CodeWriter, state State) {
	if state == AssignPiece3Dot7AtOperator {
		writer.PushIndent(IndentExpression)
	}

	if p.Left != nil {
		writer.Format(p.Left, false)
	}

	writer.PushIndent(IndentExpression)
	writer.Format(p.Operator, false)
	writer.PopIndent()
	writer.SplitIf(state == AssignPiece3Dot7AtOperator, true, false)

	indentRight := state == AssignPiece3Dot7BlockSplitLeft && !p.CanBlockSplitRight
	if indentRight {
		writer.PushIndent(IndentExpression)
	}
	writer.Format(p.Right, false)
	if indentRight {
		writer.PopIndent()
	}

	if state == AssignPiece3Dot7AtOperator {
		writer.PopIndent()
	}
}

func (p *AssignPiece3Dot7) ForEachChild(callback func(Piece)) {
	if p.Left != nil {
		callback(p.Left)
	}
	callback(p.Operator)
	callback(p.Right)
}

func (p *AssignPiece3Dot7) FixedStateForPageWidth(pageWidth int) *State {
	if p.CanBlockSplitLeft || p.CanBlockSplitRight {
		return nil
	}

	atOperator := AssignPiece3Dot7AtOperator

	if p.Left != nil && p.Left.TotalCharacters() == 1 {
		return nil
	}

	totalLength := 0
	if p.Left != nil && !p.CanBlockSplitLeft {
		if p.Left.ContainsHardNewline() {
			return &atOperator
		}

		totalLength += p.Left.TotalCharacters()
	}

	totalLength += p.Operator.TotalCharacters()

	if !p.CanBlockSplitRight {
		if p.Right.ContainsHardNewline() {
			return &atOperator
		}
		totalLength += p.Right.TotalCharacters()
	}

	if totalLength > pageWidth {
		return &atOperator
	}

	return nil
}
