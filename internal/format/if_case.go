// Port of piece/if_case.dart.
package format

var (
	IfCasePieceBeforeWhen        = NewState(1, 1)
	IfCasePieceBeforeCase        = NewState(2, 1)
	IfCasePieceBeforeCaseAndWhen = NewState(3, 1)
)

// IfCasePiece is the contents inside the parentheses of an if-case.
type IfCasePiece struct {
	PieceBase

	Value   Piece
	Pattern Piece
	// Guard is nil when there is no `when` clause.
	Guard Piece

	CanBlockSplitPattern bool
}

// NewIfCasePiece is the IfCasePiece factory. Pass an untyped nil guard if none.
func NewIfCasePiece(value, pattern, guard Piece, canBlockSplitPattern, canBlockFormatPatternWithGuard bool) Piece {
	base := IfCasePiece{
		Value:                value,
		Pattern:              pattern,
		Guard:                guard,
		CanBlockSplitPattern: canBlockSplitPattern,
	}
	if canBlockFormatPatternWithGuard {
		p := &ifCasePieceBlockFormatWithGuard{IfCasePiece: base}
		p.Init(p)
		return p
	}
	p := &base
	p.Init(p)
	return p
}

func (p *IfCasePiece) AdditionalStates() []State {
	var states []State
	if p.Guard != nil {
		states = append(states, IfCasePieceBeforeWhen)
	}
	states = append(states, IfCasePieceBeforeCase)
	if p.Guard != nil {
		states = append(states, IfCasePieceBeforeCaseAndWhen)
	}
	return states
}

func (p *IfCasePiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case state == StateUnsplit && child == p.Pattern && p.CanBlockSplitPattern && p.Guard == nil:
		return ShapeInlineOrBlock
	case state == IfCasePieceBeforeWhen && child == p.Guard:
		return ShapeAll
	case state == IfCasePieceBeforeCase && child == p.Pattern && p.Guard == nil:
		return ShapeAll
	case state == IfCasePieceBeforeCase && child == p.Value:
		return ShapeAll
	case state == IfCasePieceBeforeCaseAndWhen:
		return ShapeAll
	}
	return ShapeOnlyInline
}

func (p *IfCasePiece) Format(writer *CodeWriter, state State) {
	if state != StateUnsplit {
		writer.PushIndent(IndentExpression)
	}

	writer.Format(p.Value, false)

	writer.SplitIf(state == IfCasePieceBeforeCase || state == IfCasePieceBeforeCaseAndWhen, true, false)

	if !p.CanBlockSplitPattern {
		writer.PushCollapsibleIndent()
	}

	writer.Format(p.Pattern, false)

	if !p.CanBlockSplitPattern {
		writer.PopIndent()
	}

	if p.Guard != nil {
		writer.SplitIf(state == IfCasePieceBeforeWhen || state == IfCasePieceBeforeCaseAndWhen, true, false)
		writer.Format(p.Guard, false)
	}

	if state != StateUnsplit {
		writer.PopIndent()
	}
}

func (p *IfCasePiece) ForEachChild(callback func(Piece)) {
	callback(p.Value)
	callback(p.Pattern)
	if p.Guard != nil {
		callback(p.Guard)
	}
}

// ifCasePieceBlockFormatWithGuard is Dart's _IfCasePieceBlockFormatWithGuard
// (language versions before 3.13).
type ifCasePieceBlockFormatWithGuard struct {
	IfCasePiece
}

func (p *ifCasePieceBlockFormatWithGuard) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case state == StateUnsplit && child == p.Pattern:
		return ShapeAnyIf(p.CanBlockSplitPattern)
	case state == IfCasePieceBeforeWhen && child == p.Guard:
		return ShapeAll
	case state == IfCasePieceBeforeCase && child != p.Guard:
		return ShapeAll
	case state == IfCasePieceBeforeCaseAndWhen:
		return ShapeAll
	}
	return ShapeOnlyInline
}
