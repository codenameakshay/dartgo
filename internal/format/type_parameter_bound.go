// Port of piece/type_parameter_bound.dart.
package format

var (
	// Split inside the type arguments of the bound, but not at `extends`.
	typeParameterBoundPieceInsideBound = NewState(1, 1)

	// Split at `extends`.
	typeParameterBoundPieceBeforeExtends = NewState(2, 1)
)

// TypeParameterBoundPiece is a type parameter and its bound.
type TypeParameterBoundPiece struct {
	PieceBase
	TypeParameter Piece
	Bound         Piece
}

func NewTypeParameterBoundPiece(typeParameter, bound Piece) *TypeParameterBoundPiece {
	p := &TypeParameterBoundPiece{TypeParameter: typeParameter, Bound: bound}
	p.Init(p)
	return p
}

var typeParameterBoundPieceStates = []State{typeParameterBoundPieceInsideBound, typeParameterBoundPieceBeforeExtends}

func (p *TypeParameterBoundPiece) AdditionalStates() []State {
	return typeParameterBoundPieceStates
}

func (p *TypeParameterBoundPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch state {
	case StateUnsplit:
		return ShapeOnlyInline
	case typeParameterBoundPieceInsideBound:
		return ShapeAnyIf(child == p.Bound)
	case typeParameterBoundPieceBeforeExtends:
		return ShapeAll
	}
	panic("Unexpected state.")
}

func (p *TypeParameterBoundPiece) Format(writer *CodeWriter, state State) {
	if state == typeParameterBoundPieceBeforeExtends {
		writer.PushIndent(IndentExpression)
	}
	writer.Format(p.TypeParameter, false)
	writer.SplitIf(state == typeParameterBoundPieceBeforeExtends, true, false)
	writer.Format(p.Bound, false)
	if state == typeParameterBoundPieceBeforeExtends {
		writer.PopIndent()
	}
}

func (p *TypeParameterBoundPiece) ForEachChild(callback func(Piece)) {
	callback(p.TypeParameter)
	callback(p.Bound)
}
