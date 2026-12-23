// Port of short/chunk.dart, selection.dart, marking_scheme.dart and nesting_level.dart.
package format

import "math"

// Chunk is a run of non-breaking output text that may begin on a newline. Chunks are
// created by ChunkBuilder and fed into LineSplitter.
//
// A chunk with a block is a BlockChunk: it has a list of nested child chunks that are
// formatted independently of the surrounding chunks, and its own text is the closing
// delimiter of the block.
type Chunk struct {
	// nesting is the expression nesting level preceding this chunk.
	nesting *NestingLevel

	// rule controls when a split should occur before this chunk.
	rule *Rule

	// spans are the spans that contain this chunk.
	spans *spanNode

	// block is not nil when this is a BlockChunk.
	block *BlockChunk

	// textStart and textEnd are where the text is in shortMemory.text.
	textStart, textEnd int32

	// textLength is the length of the text in UTF-16 code units.
	textLength int32

	// indent is the number of characters of indentation from the left edge of the block
	// that contains this chunk.
	indent int32

	// selectionStart and selectionEnd are the offsets in the text at which the selection
	// starts and ends, or noSelection. The start of a selection in a comment that was moved
	// to the previous chunk is negative: it is relative to the empty chunk after it.
	selectionStart, selectionEnd int32

	// combinator is what this chunk is to a combinator rule; see chunkIsCombinator.
	combinator int32

	// isDouble is whether an extra blank line should be output before this chunk if it
	// splits.
	isDouble bool

	// flushLeft is whether the line beginning with this chunk is always at column zero.
	flushLeft bool

	// spaceWhenUnsplit is whether this chunk prepends an extra space if it does not split.
	spaceWhenUnsplit bool

	// canDivide is whether this chunk marks the end of a range of chunks that can be line
	// split independently of the following chunks.
	canDivide bool
}

// BlockChunk is what a chunk has when it is a block.
type BlockChunk struct {
	// argument is, for a block that is a collection literal in an argument list, the
	// chunk preceding this literal argument.
	argument *Chunk

	// children are the child chunks.
	children []*Chunk

	// unsplitLength is the unsplit length of the contents, without the length of the
	// chunk itself. It is set once the block has ended.
	unsplitLength int

	// formatted are the results of formatting the block at the columns tried so far.
	formatted []blockResult
}

// noSelection means that a selection does not start or end in a chunk or in the output.
const noSelection = math.MinInt32

// dummyChunk is Chunk.dummy, returned when there is no useful chunk to yield. It must
// not be modified.
var dummyChunk = &Chunk{rule: dummyRule, nesting: &NestingLevel{}, selectionStart: noSelection, selectionEnd: noSelection}

// length is the number of characters in this chunk when unsplit.
func (c *Chunk) length() int {
	if c.spaceWhenUnsplit {
		return 1 + int(c.textLength)
	}
	return int(c.textLength)
}

// unsplitBlockLength is the unsplit length of this chunk's block contents.
func (c *Chunk) unsplitBlockLength() int {
	if c.block == nil {
		return 0
	}
	return c.block.unsplitLength
}

func (c *Chunk) isEmpty() bool { return c.textStart == c.textEnd }

func (c *Chunk) startSelectionFromEnd(fromEnd int) { c.selectionStart = c.textLength - int32(fromEnd) }
func (c *Chunk) endSelectionFromEnd(fromEnd int)   { c.selectionEnd = c.textLength - int32(fromEnd) }

// indentBlock is whether this chunk is a block whose children should be expression
// indented given the rule values of state.
func (c *Chunk) indentBlock(state *SolveState) bool {
	if c.block == nil || c.block.argument == nil {
		return false
	}

	// There may be no rule if the block occurs inside a string interpolation.
	// In that case, it's not clear if anything will look particularly nice, but
	// expression nesting is probably marginally better.
	rule := c.block.argument.rule
	if rule == dummyRule {
		return true
	}

	return rule.isSplit(state.getValue(rule), c.block.argument)
}

// openSpan is a Span that has been started but has not yet been completed.
type openSpan struct {
	// start is the index of the first chunk contained in this span.
	start int

	// cost is the cost applied when the span is split across multiple lines.
	cost int
}

// Span delimits a range of chunks that must end up on the same line to avoid an
// additional cost. It is a pointer so that the cost is not paid twice when several
// chunks split the same span.
type Span struct {
	cost     int32
	isMarked bool
}

// spanNode is an element of the list of spans of a chunk.
type spanNode struct {
	span *Span
	next *spanNode
}

// NestingLevel is a single level of expression nesting.
type NestingLevel struct {
	// parent is the nesting level surrounding this one, or nil for top level code in a
	// block.
	parent *NestingLevel

	// indent is the number of characters that this nesting level is indented relative to
	// the containing level.
	indent int32

	// totalUsedIndent is the total indentation from this level and all of its parents,
	// after determining which nesting levels are used, when hasTotalUsedIndent is set.
	// This is only valid during line splitting.
	totalUsedIndent    int32
	hasTotalUsedIndent bool

	isMarked bool
}

func (n *NestingLevel) isNested() bool { return n.parent != nil }

// clearTotalUsedIndent clears the previously calculated total indent of this level.
func (n *NestingLevel) clearTotalUsedIndent() {
	for ; n != nil; n = n.parent {
		n.hasTotalUsedIndent = false
	}
}

// refreshTotalUsedIndent calculates the total indentation from this nesting level and
// all of its parents assuming only marked levels are in use.
func (n *NestingLevel) refreshTotalUsedIndent() {
	if n.hasTotalUsedIndent {
		return
	}

	totalIndent := int32(0)
	if n.parent != nil {
		n.parent.refreshTotalUsedIndent()
		totalIndent += n.parent.totalUsedIndent
	}

	if n.isMarked {
		totalIndent += n.indent
	}

	n.totalUsedIndent, n.hasTotalUsedIndent = totalIndent, true
}
