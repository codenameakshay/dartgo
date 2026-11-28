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

func (p *VariablePiece) AdditionalStates() []State {
	var states []State
	if len(p.Variables) > 1 {
		states = append(states, variablePieceBetweenVariables)
	}
	if p.HasType {
		states = append(states, variablePieceAfterType)
	}
	return states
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

	writer.SplitIf(state == variablePieceAfterType, false, false)

	for i, variable := range p.Variables {
		if i > 0 {
			writer.SplitIf(state != StateUnsplit, false, false)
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
