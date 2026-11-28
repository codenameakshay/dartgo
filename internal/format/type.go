// Port of piece/type.dart.
package format

// TypeBodyType is what kind of body is used for the type.
type TypeBodyType int

const (
	TypeBodyTypeBlock TypeBodyType = iota
	TypeBodyTypeList
	TypeBodyTypeSemicolon
)

// TypePiece is a type declaration with a body containing members.
type TypePiece struct {
	PieceBase

	Header   Piece
	Body     Piece
	BodyType TypeBodyType
}

// NewTypePiece is TypePiece(header, body, bodyType:).
func NewTypePiece(header, body Piece, bodyType TypeBodyType) *TypePiece {
	p := &TypePiece{Header: header, Body: body, BodyType: bodyType}
	p.Init(p)
	return p
}

func (p *TypePiece) AdditionalStates() []State {
	if p.BodyType == TypeBodyTypeList {
		return splitOnlyStates
	}
	return nil
}

func (p *TypePiece) ApplyConstraints(state State, constrain Constrain) {
	if state == StateSplit {
		constrain.constrain(p.Body, StateSplit)
	}
}

func (p *TypePiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if child == p.Body {
		return ShapeAll
	}

	return ShapeAnyIf(p.BodyType != TypeBodyTypeList || state == StateSplit)
}

func (p *TypePiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Header, false)
	if p.BodyType != TypeBodyTypeSemicolon {
		writer.Space()
	}
	writer.Format(p.Body, false)
}

func (p *TypePiece) ForEachChild(callback func(Piece)) {
	callback(p.Header)
	callback(p.Body)
}

var (
	PrimaryTypePieceBeforeClauses  = NewState(1, 1)
	PrimaryTypePieceInlineClauses  = NewState(2, 1)
	PrimaryTypePieceBetweenClauses = NewState(3, 1)
)

// PrimaryTypePiece is a type with a primary constructor (or extension type
// representation type) in the header.
type PrimaryTypePiece struct {
	PieceBase

	Header     Piece
	Parameters Piece
	Clauses    []Piece
	Body       Piece
	BodyType   TypeBodyType
}

// NewPrimaryTypePiece is PrimaryTypePiece(header, parameters, clauses, body, bodyType).
func NewPrimaryTypePiece(header, parameters Piece, clauses []Piece, body Piece, bodyType TypeBodyType) *PrimaryTypePiece {
	p := &PrimaryTypePiece{Header: header, Parameters: parameters, Clauses: clauses, Body: body, BodyType: bodyType}
	p.Init(p)
	return p
}

var primaryTypePieceStates = [...][]State{
	0: {PrimaryTypePieceBetweenClauses, StateSplit},
	1: {PrimaryTypePieceBeforeClauses, PrimaryTypePieceInlineClauses, PrimaryTypePieceBetweenClauses, StateSplit},
}

func (p *PrimaryTypePiece) AdditionalStates() []State {
	return primaryTypePieceStates[b2i(len(p.Clauses) > 0)<<0]
}

func (p *PrimaryTypePiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if child == p.Header {
		return ShapeAll
	}

	switch state {
	case StateUnsplit:
		if child != p.Body {
			return ShapeOnlyInline
		}

	case PrimaryTypePieceBeforeClauses:
		if child == p.Parameters {
			return ShapeOnlyInline
		}

	case PrimaryTypePieceInlineClauses:
		if child == p.Parameters {
			return ShapeOnlyBlock
		}
		for _, clause := range p.Clauses {
			if clause == child {
				return ShapeOnlyInline
			}
		}

	case PrimaryTypePieceBetweenClauses:
		if child == p.Parameters {
			return ShapeOnlyBlock
		}
	}

	return ShapeAll
}

func (p *PrimaryTypePiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Header, false)
	writer.Format(p.Parameters, false)

	indent := state == PrimaryTypePieceBeforeClauses ||
		state == PrimaryTypePieceBetweenClauses && len(p.Clauses) > 1 ||
		state == StateSplit
	if indent {
		writer.PushIndent(IndentInfix)
	}

	for _, clause := range p.Clauses {
		writer.SplitIf(state == PrimaryTypePieceBeforeClauses ||
			state == PrimaryTypePieceBetweenClauses && clause != p.Clauses[0] ||
			state == StateSplit, true, false)
		writer.Format(clause, false)
	}

	if indent {
		writer.PopIndent()
	}

	if p.BodyType != TypeBodyTypeSemicolon {
		writer.Space()
	}
	writer.Format(p.Body, false)
}

func (p *PrimaryTypePiece) ForEachChild(callback func(Piece)) {
	callback(p.Header)
	callback(p.Parameters)
	for _, clause := range p.Clauses {
		callback(clause)
	}
	callback(p.Body)
}
