// Port of piece/case.dart.
package format

var (
	// Split inside the body, which must be block shaped.
	caseExpressionPieceBlockSplitBody = NewState(1, 0)

	// Split after the `=>` before the body.
	caseExpressionPieceBeforeBody = NewState(2, 1)

	// Split before the `when` guard clause and after the `=>`.
	caseExpressionPieceBeforeWhenAndBody = NewState(3, 1)
)

// CaseExpressionPiece is a case pattern, guard, and body in a switch expression.
type CaseExpressionPiece struct {
	PieceBase
	Pattern Piece
	// Guard is nil when there is no `when` clause.
	Guard                Piece
	Arrow                Piece
	Body                 Piece
	CanBlockSplitPattern bool
	PatternIsLogicalOr   bool
	CanBlockSplitBody    bool
}

func NewCaseExpressionPiece(pattern, guard, arrow, body Piece, canBlockSplitPattern, patternIsLogicalOr, canBlockSplitBody bool) *CaseExpressionPiece {
	p := &CaseExpressionPiece{
		Pattern:              pattern,
		Guard:                guard,
		Arrow:                arrow,
		Body:                 body,
		CanBlockSplitPattern: canBlockSplitPattern,
		PatternIsLogicalOr:   patternIsLogicalOr,
		CanBlockSplitBody:    canBlockSplitBody,
	}
	p.Init(p)
	return p
}

var caseExpressionPieceStates = [...][]State{
	0: {caseExpressionPieceBeforeBody},
	1: {caseExpressionPieceBlockSplitBody, caseExpressionPieceBeforeBody},
	2: {caseExpressionPieceBeforeBody, caseExpressionPieceBeforeWhenAndBody},
	3: {caseExpressionPieceBlockSplitBody, caseExpressionPieceBeforeBody, caseExpressionPieceBeforeWhenAndBody},
}

func (p *CaseExpressionPiece) AdditionalStates() []State {
	return caseExpressionPieceStates[b2i(p.CanBlockSplitBody)<<0+b2i(p.Guard != nil)<<1]
}

func (p *CaseExpressionPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case child == p.Pattern && p.PatternIsLogicalOr:
		return ShapeAll
	case child == p.Arrow:
		return ShapeAll
	case state == caseExpressionPieceBlockSplitBody && child == p.Body:
		return ShapeOnlyBlock
	case state == caseExpressionPieceBeforeBody && child == p.Pattern:
		return ShapeAnyIf(p.Guard == nil)
	case state == caseExpressionPieceBeforeBody && child == p.Body:
		return ShapeAll
	case state == caseExpressionPieceBeforeWhenAndBody:
		return ShapeAll
	}
	return ShapeOnlyInline
}

func (p *CaseExpressionPiece) Format(writer *CodeWriter, state State) {
	indentPatternForGuard := !p.CanBlockSplitPattern &&
		!p.PatternIsLogicalOr &&
		state == caseExpressionPieceBeforeWhenAndBody

	if indentPatternForGuard {
		writer.PushIndent(IndentExpression)
	}

	writer.Format(p.Pattern, false)

	if indentPatternForGuard {
		writer.PopIndent()
	}

	if p.Guard != nil {
		writer.PushIndent(IndentExpression)
		writer.SplitIf(state == caseExpressionPieceBeforeWhenAndBody, true, false)
		writer.Format(p.Guard, false)
		writer.PopIndent()
	}

	writer.Space()
	writer.Format(p.Arrow, false)

	indentBody := state != StateUnsplit && state != caseExpressionPieceBlockSplitBody
	if indentBody {
		writer.PushIndent(IndentBlock)
	}

	writer.SplitIf(state == caseExpressionPieceBeforeBody || state == caseExpressionPieceBeforeWhenAndBody, true, false)
	writer.Format(p.Body, false)

	if indentBody {
		writer.PopIndent()
	}
}

func (p *CaseExpressionPiece) ForEachChild(callback func(Piece)) {
	callback(p.Pattern)
	if p.Guard != nil {
		callback(p.Guard)
	}
	callback(p.Arrow)
	callback(p.Body)
}
