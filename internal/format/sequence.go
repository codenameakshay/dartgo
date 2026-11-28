// Port of piece/sequence.dart.
package format

// SequencePiece is a series of statements or members inside a block or
// declaration body or at the top level of a program.
type SequencePiece struct {
	PieceBase
	Elements []*SequenceElementPiece
}

func NewSequencePiece(elements []*SequenceElementPiece) *SequencePiece {
	p := &SequencePiece{Elements: elements}
	p.Init(p)
	return p
}

func (p *SequencePiece) Format(writer *CodeWriter, state State) {
	writer.PushIndent(IndentNone)

	for i, element := range p.Elements {
		writer.Format(element, true)

		if i < len(p.Elements)-1 {
			writer.PopIndent()
			writer.PushIndent(p.Elements[i+1].Indent)
			writer.Newline(element.BlankAfter, false)
		}
	}

	writer.PopIndent()
}

func (p *SequencePiece) ForEachChild(callback func(Piece)) {
	for _, element := range p.Elements {
		callback(element)
	}
}

func (p *SequencePiece) CalculateContainsHardNewline() bool { return len(p.Elements) > 1 }

// BlockPiece is a non-empty brace-delimited series of statements or members.
type BlockPiece struct {
	PieceBase
	LeftBracket  Piece
	Elements     *SequencePiece
	RightBracket Piece
}

func NewBlockPiece(leftBracket Piece, elements *SequencePiece, rightBracket Piece) *BlockPiece {
	p := &BlockPiece{LeftBracket: leftBracket, Elements: elements, RightBracket: rightBracket}
	p.Init(p)
	return p
}

func (p *BlockPiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.LeftBracket, false)
	writer.PushIndent(IndentBlock)
	writer.SetShapeMode(ShapeModeBlock)
	writer.Newline(false, false)
	writer.Format(p.Elements, false)
	writer.PopIndent()
	writer.Newline(false, false)
	writer.SetShapeMode(ShapeModeMerge)
	writer.Format(p.RightBracket, false)
}

func (p *BlockPiece) ForEachChild(callback func(Piece)) {
	callback(p.LeftBracket)
	callback(p.Elements)
	callback(p.RightBracket)
}

func (p *BlockPiece) CalculateContainsHardNewline() bool { return true }

// SequenceElementPiece is an element inside a SequencePiece.
type SequenceElementPiece struct {
	PieceBase
	Indent          Indent
	Piece           Piece
	HangingComments []Piece
	BlankAfter      bool
}

func NewSequenceElementPiece(indent Indent, piece Piece) *SequenceElementPiece {
	p := &SequenceElementPiece{Indent: indent, Piece: piece}
	p.Init(p)
	return p
}

func (p *SequenceElementPiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Piece, false)

	for _, comment := range p.HangingComments {
		writer.Space()
		writer.Format(comment, false)
	}
}

func (p *SequenceElementPiece) ForEachChild(callback func(Piece)) {
	callback(p.Piece)
	for _, comment := range p.HangingComments {
		callback(comment)
	}
}
