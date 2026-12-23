// Port of short/chunk.dart, selection.dart, marking_scheme.dart and nesting_level.dart.
package format

import "strings"

// Chunk is a run of non-breaking output text that may begin on a newline. Chunks are
// created by ChunkBuilder and fed into LineSplitter.
//
// When isBlock is set this is a BlockChunk: it has a list of nested child chunks that
// are formatted independently of the surrounding chunks, and its own text is the
// closing delimiter of the block.
type Chunk struct {
	text string

	// parts hold the text while it is being built from more than one piece.
	parts []byte

	// textLength is the length of the text in UTF-16 code units.
	textLength int

	// indent is the number of characters of indentation from the left edge of the block
	// that contains this chunk.
	indent int

	// nesting is the expression nesting level preceding this chunk.
	nesting *NestingLevel

	// rule controls when a split should occur before this chunk.
	rule *Rule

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

	isBlock bool

	// combinator is what this chunk is to a combinator rule; see chunkIsCombinator.
	combinator int

	// spans are the spans that contain this chunk.
	spans []*Span

	// selectionStart and selectionEnd are the offsets in the text at which the selection
	// starts and ends, or -1.
	selectionStart, selectionEnd int

	// argument is, for a block that is a collection literal in an argument list, the
	// chunk preceding this literal argument.
	argument *Chunk

	// children are the child chunks of a block.
	children []*Chunk

	// unsplitBlockLength is the unsplit length of the block contents, without this
	// chunk's own length. It is set once the block has ended.
	unsplitBlockLength int

	// formatted are the results of formatting the block at the columns tried so far.
	formatted []blockResult
}

// dummyChunk is Chunk.dummy, returned when there is no useful chunk to yield. It must
// not be modified.
var dummyChunk = &Chunk{text: "(dummy)", textLength: 7, rule: dummyRule, nesting: &NestingLevel{}, selectionStart: -1, selectionEnd: -1}

// length is the number of characters in this chunk when unsplit.
func (c *Chunk) length() int {
	if c.spaceWhenUnsplit {
		return 1 + c.textLength
	}
	return c.textLength
}

func (c *Chunk) isEmpty() bool { return len(c.text) == 0 && len(c.parts) == 0 }

// appendText appends text to the end of the chunk's text.
func (c *Chunk) appendText(text string) {
	if text == "" {
		return
	}
	c.textLength += Length16(text)
	if c.isEmpty() {
		c.text = text
		return
	}
	if len(c.parts) == 0 {
		c.parts = append(c.parts, c.text...)
		c.text = ""
	}
	c.parts = append(c.parts, text...)
}

func (c *Chunk) endsWith(suffix string) bool {
	if len(c.parts) != 0 {
		n := len(c.parts) - len(suffix)
		return n >= 0 && string(c.parts[n:]) == suffix
	}
	return strings.HasSuffix(c.text, suffix)
}

// endsWithIdentifierChar is whether the last character is an identifier character.
func (c *Chunk) endsWithIdentifierChar() bool {
	var last byte
	if n := len(c.parts); n != 0 {
		last = c.parts[n-1]
	} else if n := len(c.text); n != 0 {
		last = c.text[n-1]
	}
	return last >= 'a' && last <= 'z' || last >= 'A' && last <= 'Z' || last >= '0' && last <= '9' || last == '_'
}

func (c *Chunk) startSelectionFromEnd(fromEnd int) { c.selectionStart = c.textLength - fromEnd }
func (c *Chunk) endSelectionFromEnd(fromEnd int)   { c.selectionEnd = c.textLength - fromEnd }

// indentBlock is whether this chunk is a block whose children should be expression
// indented given the rule values of state.
func (c *Chunk) indentBlock(state *SolveState) bool {
	if c.argument == nil {
		return false
	}

	// There may be no rule if the block occurs inside a string interpolation.
	// In that case, it's not clear if anything will look particularly nice, but
	// expression nesting is probably marginally better.
	rule := c.argument.rule
	if rule == dummyRule {
		return true
	}

	return rule.isSplit(state.getValue(rule), c.argument)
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
	cost     int
	isMarked bool
}

// NestingLevel is a single level of expression nesting.
type NestingLevel struct {
	// parent is the nesting level surrounding this one, or nil for top level code in a
	// block.
	parent *NestingLevel

	// indent is the number of characters that this nesting level is indented relative to
	// the containing level.
	indent int

	// totalUsedIndent is the total indentation from this level and all of its parents,
	// after determining which nesting levels are used, when hasTotalUsedIndent is set.
	// This is only valid during line splitting.
	totalUsedIndent    int
	hasTotalUsedIndent bool

	isMarked bool
}

func (n *NestingLevel) isNested() bool { return n.parent != nil }

// nest creates a new deeper level of nesting indented spaces more characters.
func (n *NestingLevel) nest(spaces int) *NestingLevel {
	return &NestingLevel{parent: n, indent: spaces}
}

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

	totalIndent := 0
	if n.parent != nil {
		n.parent.refreshTotalUsedIndent()
		totalIndent += n.parent.totalUsedIndent
	}

	if n.isMarked {
		totalIndent += n.indent
	}

	n.totalUsedIndent, n.hasTotalUsedIndent = totalIndent, true
}
