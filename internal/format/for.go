// Port of piece/for.dart.
package format

// ForPiece is the `for (...)` part of a for statement or element.
type ForPiece struct {
	PieceBase
	ForKeyword Piece
	Parts      Piece
	Indent     bool
}

func NewForPiece(forKeyword, parts Piece, indent bool) *ForPiece {
	p := &ForPiece{ForKeyword: forKeyword, Parts: parts, Indent: indent}
	p.Init(p)
	return p
}

func (p *ForPiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.ForKeyword, false)
	writer.Space()
	if p.Indent {
		writer.PushCollapsibleIndent()
	}
	writer.Format(p.Parts, false)
	if p.Indent {
		writer.PopIndent()
	}
}

func (p *ForPiece) ForEachChild(callback func(Piece)) {
	callback(p.ForKeyword)
	callback(p.Parts)
}

// ForInPiece is the `<variable> in <expression>` part of a for-in loop. It is
// abstract: NewForInPiece returns the 3.8 or 3.7 variant.
type ForInPiece struct {
	PieceBase
	Variable Piece
	Sequence Piece
}

// NewForInPiece is the ForInPiece factory constructor.
func NewForInPiece(variable, sequence Piece, canBlockSplitSequence, is3Dot7 bool) Piece {
	if is3Dot7 {
		p := &forInPiece3Dot7{
			ForInPiece:            ForInPiece{Variable: variable, Sequence: sequence},
			canBlockSplitSequence: canBlockSplitSequence,
		}
		p.Init(p)
		return p
	}
	p := &forInPieceCurrent{ForInPiece{Variable: variable, Sequence: sequence}}
	p.Init(p)
	return p
}

func (p *ForInPiece) AdditionalStates() []State { return []State{StateSplit} }

func (p *ForInPiece) Format(writer *CodeWriter, state State) {
	if state == StateSplit {
		writer.PushIndent(IndentExpression)
	}

	writer.Format(p.Variable, false)
	writer.SplitIf(state == StateSplit, false, false)
	writer.Format(p.Sequence, false)

	if state == StateSplit {
		writer.PopIndent()
	}
}

func (p *ForInPiece) ForEachChild(callback func(Piece)) {
	callback(p.Variable)
	callback(p.Sequence)
}

// forInPieceCurrent is the ForInPiece subclass for 3.8 and later style (Dart's _ForInPiece).
type forInPieceCurrent struct {
	ForInPiece
}

func (p *forInPieceCurrent) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case state == StateUnsplit && child == p.Sequence:
		return ShapeInlineOrBlock
	case state == StateUnsplit:
		return ShapeOnlyInline
	}
	return ShapeAll
}

// forInPiece3Dot7 is the ForInPiece subclass for 3.7 style (Dart's _ForInPiece3Dot7).
type forInPiece3Dot7 struct {
	ForInPiece
	canBlockSplitSequence bool
}

func (p *forInPiece3Dot7) AllowedChildShapes(state State, child Piece) ShapeSet {
	if state == StateSplit {
		return ShapeAll
	}

	return ShapeAnyIf(child == p.Sequence && p.canBlockSplitSequence)
}
