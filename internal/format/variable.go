// Port of piece/variable.dart.
package format

var (
	// Split between each variable in a multiple variable declaration.
	variablePieceBetweenVariables = NewState(1, 1)

	// Split after the type annotation and between each variable.
	variablePieceAfterType = NewState(2, 2)
)

// VariablePiece is a variable declaration, also used to split between a
// function or function type's return type and the rest of the function.
type VariablePiece struct {
	PieceBase
	Header    Piece
	Variables []Piece
	HasType   bool
	Is3Dot7   bool
}

func NewVariablePiece(header Piece, variables []Piece, hasType, is3Dot7 bool) *VariablePiece {
	p := &VariablePiece{Header: header, Variables: variables, HasType: hasType, Is3Dot7: is3Dot7}
	p.Init(p)
	return p
}

var variablePieceStates = [...][]State{
	0: {},
	1: {variablePieceBetweenVariables},
	2: {variablePieceAfterType},
	3: {variablePieceBetweenVariables, variablePieceAfterType},
}

func (p *VariablePiece) AdditionalStates() []State {
	return variablePieceStates[b2i(len(p.Variables) > 1)<<0+b2i(p.HasType)<<1]
}

func (p *VariablePiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if !p.Is3Dot7 && len(p.Variables) == 1 && !p.HasType {
		return ShapeAll
	}

	if child == p.Header {
		return ShapeAnyIf(state != StateUnsplit)
	}
	return ShapeAnyIf(len(p.Variables) == 1 || state != StateUnsplit)
}

func (p *VariablePiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Header, false)

	if state == variablePieceBetweenVariables {
		writer.PushIndent(IndentExpression)
	}

	writer.SplitIf(state == variablePieceAfterType, true, false)

	for i, variable := range p.Variables {
		if i > 0 {
			writer.SplitIf(state != StateUnsplit, true, false)
		}

		writer.Format(variable, false)
	}

	if state == variablePieceBetweenVariables {
		writer.PopIndent()
	}
}

func (p *VariablePiece) ForEachChild(callback func(Piece)) {
	callback(p.Header)
	for _, v := range p.Variables {
		callback(v)
	}
}
