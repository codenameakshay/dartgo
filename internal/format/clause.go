// Port of piece/clause.dart.
package format

// State where we split between the clauses but not before the first one.
var clausePieceBetweenClauses = NewState(1, 1)

// ClausePiece is a list of "clauses" where each clause starts with a keyword
// and has a comma-separated list of items under it.
type ClausePiece struct {
	PieceBase
	Header             Piece
	Clauses            []Piece
	AllowLeadingClause bool
}

func NewClausePiece(header Piece, clauses []Piece, allowLeadingClause bool) *ClausePiece {
	p := &ClausePiece{
		Header:             header,
		Clauses:            clauses,
		AllowLeadingClause: allowLeadingClause && len(clauses) > 1,
	}
	p.Init(p)
	return p
}

var clausePieceStates = [...][]State{
	0: {StateSplit},
	1: {clausePieceBetweenClauses, StateSplit},
}

func (p *ClausePiece) AdditionalStates() []State {
	return clausePieceStates[b2i(p.AllowLeadingClause)<<0]
}

func (p *ClausePiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if child == p.Header {
		return ShapeAnyIf(state == StateSplit)
	} else if p.AllowLeadingClause && child == p.Clauses[0] {
		return ShapeAnyIf(state == StateSplit)
	}
	return ShapeAnyIf(state != StateUnsplit)
}

func (p *ClausePiece) Format(writer *CodeWriter, state State) {
	writer.Format(p.Header, false)

	writer.PushIndent(IndentExpression)

	for _, clause := range p.Clauses {
		if p.AllowLeadingClause && clause == p.Clauses[0] {
			writer.SplitIf(state == StateSplit, true, false)
			writer.Format(clause, false)
		} else {
			writer.SplitIf(state != StateUnsplit, true, false)
			writer.Format(clause, false)
		}
	}

	writer.PopIndent()
}

func (p *ClausePiece) ForEachChild(callback func(Piece)) {
	callback(p.Header)
	for _, c := range p.Clauses {
		callback(c)
	}
}
