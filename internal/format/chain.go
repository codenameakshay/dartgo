// Port of piece/chain.dart.
package format

var (
	// ChainPieceBlockFormatTrailingCall allows newlines in the last (or
	// next-to-last) call but nowhere else.
	ChainPieceBlockFormatTrailingCall = NewState(1, 0)

	// ChainPieceSplitAfterProperties splits at each method call but leaves the
	// leading properties on the target's line.
	ChainPieceSplitAfterProperties = NewState(2, 1)
)

// ChainPiece is a dotted series of property accesses or method calls. Create
// it with NewChainPiece, which picks the 3.7 or later subclass.
type ChainPiece struct {
	PieceBase

	Target Piece
	Calls  []*ChainCall

	LeadingProperties int
	BlockCallIndex    int
	Indent            Indent
	IsCascade         bool
}

// NewChainPiece is the ChainPiece factory. Dart defaults: leadingProperties 0,
// blockCallIndex -1, indent Indent.expression.
func NewChainPiece(target Piece, calls []*ChainCall, cascade bool, leadingProperties, blockCallIndex int, indent Indent, allowSplitInTarget, hasSingleElementTarget, is3Dot7 bool) Piece {
	if is3Dot7 {
		p := &chainPiece3Dot7{
			ChainPiece:         newChainPieceBase(target, calls, cascade, leadingProperties, blockCallIndex, indent),
			AllowSplitInTarget: allowSplitInTarget,
		}
		p.Init(p)
		return p
	}
	p := &chainPieceDefault{
		ChainPiece:             newChainPieceBase(target, calls, cascade, leadingProperties, blockCallIndex, indent),
		HasSingleElementTarget: hasSingleElementTarget,
	}
	p.Init(p)
	return p
}

func newChainPieceBase(target Piece, calls []*ChainCall, cascade bool, leadingProperties, blockCallIndex int, indent Indent) ChainPiece {
	return ChainPiece{
		Target:            target,
		Calls:             calls,
		LeadingProperties: leadingProperties,
		BlockCallIndex:    blockCallIndex,
		Indent:            indent,
		IsCascade:         cascade,
	}
}

var chainPieceStates = [...][]State{
	0: {StateSplit},
	1: {ChainPieceBlockFormatTrailingCall, StateSplit},
	2: {ChainPieceSplitAfterProperties, StateSplit},
	3: {ChainPieceBlockFormatTrailingCall, ChainPieceSplitAfterProperties, StateSplit},
}

func (c *ChainPiece) AdditionalStates() []State {
	return chainPieceStates[b2i(c.BlockCallIndex != -1)<<0+b2i(c.LeadingProperties > 0)<<1]
}

func (c *ChainPiece) StateCost(state State) int {
	if state == StateSplit && c.IsCascade {
		return 0
	}
	return c.PieceBase.StateCost(state)
}

func (c *ChainPiece) Format(writer *CodeWriter, state State) {
	switch state {
	case StateUnsplit:
		writer.Format(c.Target, false)

		for i := 0; i < len(c.Calls); i++ {
			writer.Format(c.Calls[i].Call, false)
		}

	case ChainPieceSplitAfterProperties:
		writer.PushIndent(c.Indent)
		writer.SetShapeMode(ShapeModeBeforeHeadline)
		writer.Format(c.Target, false)

		for i := 0; i < c.LeadingProperties; i++ {
			writer.Format(c.Calls[i].Call, false)
		}

		writer.SetShapeMode(ShapeModeAfterHeadline)

		for i := c.LeadingProperties; i < len(c.Calls); i++ {
			writer.Newline(false, false)
			writer.Format(c.Calls[i].Call, i < len(c.Calls)-1)
		}

		writer.PopIndent()

	case ChainPieceBlockFormatTrailingCall:
		if c.IsCascade {
			writer.SetShapeMode(ShapeModeOther)
		}

		writer.Format(c.Target, false)

		for i := 0; i < len(c.Calls); i++ {
			writer.Format(c.Calls[i].Call, false)
		}

	case StateSplit:
		writer.PushIndent(c.Indent)
		writer.SetShapeMode(ShapeModeBeforeHeadline)
		writer.Format(c.Target, false)
		writer.SetShapeMode(ShapeModeAfterHeadline)

		for i := 0; i < len(c.Calls); i++ {
			writer.Newline(false, false)
			writer.Format(c.Calls[i].Call, i < len(c.Calls)-1)
		}

		writer.PopIndent()
	}
}

func (c *ChainPiece) ForEachChild(callback func(Piece)) {
	callback(c.Target)
	for _, call := range c.Calls {
		callback(call.Call)
	}
}

// chainPieceDefault is Dart's _ChainPiece (3.8 and later style).
type chainPieceDefault struct {
	ChainPiece

	HasSingleElementTarget bool
}

func (c *chainPieceDefault) StateCost(state State) int {
	if c.HasSingleElementTarget &&
		(state == ChainPieceSplitAfterProperties || state == StateSplit) {
		return 0
	}

	if !c.IsCascade &&
		c.LeadingProperties == len(c.Calls) &&
		state == StateSplit {
		return 2
	}

	return c.ChainPiece.StateCost(state)
}

func (c *chainPieceDefault) AllowedChildShapes(state State, child Piece) ShapeSet {
	if child == c.Target {
		switch state {
		case StateUnsplit, ChainPieceBlockFormatTrailingCall, ChainPieceSplitAfterProperties:
			return ShapeInlineOrBlock
		}
		return ShapeAll
	}

	switch state {
	case StateUnsplit:
		return ShapeOnlyInline

	case ChainPieceSplitAfterProperties:
		for i := 0; i < c.LeadingProperties; i++ {
			if c.Calls[i].Call == child {
				return ShapeOnlyInline
			}
		}

	case ChainPieceBlockFormatTrailingCall:
		return ShapeAnyIf(c.Calls[c.BlockCallIndex].Call == child)
	}

	return ShapeAll
}

// chainPiece3Dot7 is Dart's _ChainPiece3Dot7.
type chainPiece3Dot7 struct {
	ChainPiece

	AllowSplitInTarget bool
}

func (c *chainPiece3Dot7) AllowedChildShapes(state State, child Piece) ShapeSet {
	switch {
	case child == c.Target:
		return ShapeAnyIf(c.AllowSplitInTarget || state == StateSplit)

	case state == StateUnsplit:
		return ShapeOnlyInline

	case state == ChainPieceSplitAfterProperties:
		for i := 0; i < c.LeadingProperties; i++ {
			if c.Calls[i].Call == child {
				return ShapeOnlyInline
			}
		}

	case state == ChainPieceBlockFormatTrailingCall:
		return ShapeAnyIf(c.Calls[c.BlockCallIndex].Call == child)
	}

	return ShapeAll
}

// ChainCall is a method or getter call in a call chain, along with any postfix
// operations applied to it.
type ChainCall struct {
	Call Piece
	Type CallType
}

func NewChainCall(call Piece, typ CallType) *ChainCall { return &ChainCall{call, typ} }

func (c *ChainCall) CanSplit() bool {
	return c.Type == CallTypeSplittableCall || c.Type == CallTypeBlockFormatCall
}

// WrapPostfix applies a postfix operation to this call.
func (c *ChainCall) WrapPostfix(createPostfix func(target Piece) Piece) {
	c.Call = createPostfix(c.Call)
}

// CallType is what kind of "call" a dotted expression in a call chain is.
type CallType int

const (
	CallTypeProperty CallType = iota
	CallTypeUnsplittableCall
	CallTypeSplittableCall
	CallTypeBlockFormatCall
)
