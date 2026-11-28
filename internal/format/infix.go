// Port of piece/infix.dart.
package format

// InfixPiece is a series of binary expressions at the same precedence, like
// `a + b + c`. It is abstract: NewInfixPiece returns the 3.8 or 3.7 variant.
type InfixPiece struct {
	PieceBase
	Operands []Piece
	Indent   Indent
}

// NewInfixPiece is the InfixPiece factory constructor.
func NewInfixPiece(operands []Piece, is3Dot7, conditional bool, indent Indent) Piece {
	if is3Dot7 {
		p := &infixPiece3Dot7{InfixPiece{Operands: operands, Indent: indent}}
		p.Init(p)
		return p
	}
	p := &infixPieceCurrent{InfixPiece: InfixPiece{Operands: operands, Indent: indent}, isConditional: conditional}
	p.Init(p)
	return p
}

// NewInfixPieceConditional is InfixPiece.conditional.
func NewInfixPieceConditional(operands []Piece, is3Dot7 bool) Piece {
	if is3Dot7 {
		p := &infixPiece3Dot7{InfixPiece{Operands: operands, Indent: IndentExpression}}
		p.Init(p)
		return p
	}
	p := &infixPieceCurrent{InfixPiece: InfixPiece{Operands: operands, Indent: IndentInfix}, isConditional: true}
	p.Init(p)
	return p
}

func (p *InfixPiece) AdditionalStates() []State { return []State{StateSplit} }

func (p *InfixPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	return ShapeAnyIf(state == StateSplit)
}

func (p *InfixPiece) ForEachChild(callback func(Piece)) {
	for _, o := range p.Operands {
		callback(o)
	}
}

func (p *InfixPiece) FixedStateForPageWidth(pageWidth int) *State {
	totalLength := 0

	for _, operand := range p.Operands {
		if operand.ContainsHardNewline() {
			s := StateSplit
			return &s
		}

		totalLength += operand.TotalCharacters()
		if totalLength > pageWidth {
			break
		}
	}

	if totalLength > pageWidth {
		s := StateSplit
		return &s
	}

	return nil
}

// infixPieceCurrent is the InfixPiece subclass for 3.8 and newer style
// (Dart's _InfixPiece).
type infixPieceCurrent struct {
	InfixPiece
	isConditional bool
}

func (p *infixPieceCurrent) Format(writer *CodeWriter, state State) {
	writer.PushIndent(p.Indent)

	if p.isConditional {
		writer.SetShapeMode(ShapeModeBeforeHeadline)
	}
	writer.Format(p.Operands[0], false)
	if p.isConditional {
		writer.SetShapeMode(ShapeModeAfterHeadline)
	}

	for i := 1; i < len(p.Operands); i++ {
		writer.SplitIf(state == StateSplit, false, false)

		if p.isConditional {
			writer.PushIndent(IndentBlock)
		}

		separate := state == StateSplit && i < len(p.Operands)-1
		writer.Format(p.Operands[i], separate)
		if p.isConditional {
			writer.PopIndent()
		}
	}

	writer.PopIndent()
}

// infixPiece3Dot7 is the InfixPiece subclass for 3.7 style (Dart's _InfixPiece3Dot7).
type infixPiece3Dot7 struct {
	InfixPiece
}

func (p *infixPiece3Dot7) Format(writer *CodeWriter, state State) {
	writer.PushIndent(p.Indent)

	for i := 0; i < len(p.Operands); i++ {
		separate := state == StateSplit && i > 0 && i < len(p.Operands)-1

		writer.Format(p.Operands[i], separate)
		if i < len(p.Operands)-1 {
			writer.SplitIf(state == StateSplit, false, false)
		}
	}

	writer.PopIndent()
}
