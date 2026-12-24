// Port of short/chunk_builder.dart and source_comment.dart.
package format

import "strings"

// ShortComment is a SourceComment of the short style, which also tracks the whitespace
// before the comment and the selection inside it.
type ShortComment struct {
	SourceComment

	// linesBefore is the number of newlines between the comment or token preceding this
	// comment and the beginning of this one.
	linesBefore int

	// selectionStart and selectionEnd are the offsets in the text at which the selection
	// starts and ends, or -1.
	selectionStart, selectionEnd int
}

// ChunkBuilder takes the incremental serialized output of SourceVisitor, the source
// text along with any comments and preserved whitespace, and produces a coherent tree
// of Chunks which can then be split into physical lines.
type ChunkBuilder struct {
	memory *shortMemory

	// id tells the builders apart, including those that use the same memory.
	id int32

	pageWidth int

	// parent is the builder for the code surrounding the block that this writer is for,
	// or nil if this is writing the top-level code.
	parent *ChunkBuilder

	// block is the block whose children this builds, or nil for the top-level code.
	block *BlockChunk

	source *SourceCode

	chunks []*Chunk

	// pendingNewlines is the number of newlines that should be written before the next
	// non-whitespace token: 0, 1, or 2.
	pendingNewlines int

	// pendingSpace is whether a non-breaking space should be written before the next text.
	pendingSpace bool

	// pendingNested is whether the next chunk should use expression nesting.
	pendingNested bool

	// pendingFlushLeft is whether the next chunk should be flush left.
	pendingFlushLeft bool

	// afterComment is whether the most recently written output was a comment.
	afterComment bool

	// rules is the nested stack of rules that are currently in use.
	rules []*Rule

	// hardSplitRules is the set of rules known to contain hard splits that will in turn
	// force these rules to harden.
	hardSplitRules []*Rule

	// lazyRules are the rules that are waiting until the next whitespace has been written
	// before they start.
	lazyRules []*Rule

	// openSpans is the nested stack of spans that are currently being written.
	openSpans []openSpan

	nesting NestingBuilder

	// blockArgumentNesting is the stack of nesting levels where block arguments may start.
	blockArgumentNesting []*NestingLevel

	// preventSplitNesting is the number of calls to preventSplit that have not been ended
	// by a call to endPreventSplit.
	preventSplitNesting int
}

// NewChunkBuilder creates the builder for the top-level code.
func NewChunkBuilder(memory *shortMemory, pageWidth, indent int, source *SourceCode) *ChunkBuilder {
	memory.rootNesting = memory.nesting.next()
	b := memory.newBuilder()
	b.pageWidth, b.source = pageWidth, source
	b.indent(indent)
	b.startBlockArgumentNesting()
	return b
}

// newBuilder returns an empty builder, which may have been used for another block.
func (m *shortMemory) newBuilder() *ChunkBuilder {
	b := &ChunkBuilder{}
	if n := len(m.builders); n != 0 {
		b = m.builders[n-1]
		m.builders = m.builders[:n-1]
		*b = ChunkBuilder{
			chunks:               b.chunks[:0],
			rules:                b.rules[:0],
			hardSplitRules:       b.hardSplitRules[:0],
			lazyRules:            b.lazyRules[:0],
			openSpans:            b.openSpans[:0],
			blockArgumentNesting: b.blockArgumentNesting[:0],
			nesting:              NestingBuilder{stack: b.nesting.stack[:0]},
		}
	}
	m.lastBuilderID++
	b.memory, b.id = m, m.lastBuilderID
	b.nesting.memory, b.nesting.nesting = m, m.rootNesting
	return b
}

// rule is the current innermost rule.
func (b *ChunkBuilder) rule() *Rule { return b.rules[len(b.rules)-1] }

func (b *ChunkBuilder) lastChunk() *Chunk { return b.chunks[len(b.chunks)-1] }

// write writes text, the text for a single token, to the output.
//
// If mergeEmptySplits is set then any pending split information will be combined with a
// previously created split if no text has been written since. It is only unset when
// writing the contents of a multiline string.
func (b *ChunkBuilder) write(text string, mergeEmptySplits bool) {
	b.emitPendingWhitespace(false, mergeEmptySplits)
	b.writeText(text, nil)

	b.activateLazyRules()

	b.nesting.commitNesting()
	b.afterComment = false
}

// writeNewline writes one or two hard newlines, before the next token.
func (b *ChunkBuilder) writeNewline(isDouble, flushLeft, nest bool) {
	b.pendingNewlines = 1
	if isDouble {
		b.pendingNewlines = 2
	}
	b.pendingFlushLeft = flushLeft
	b.pendingNested = nest
}

// writeSpace writes a space before the subsequent non-whitespace text.
func (b *ChunkBuilder) writeSpace() { b.pendingSpace = true }

// split writes a split owned by the current innermost rule. If nest is false, it
// ignores any current expression nesting. If unsplit, it expands to a space if space is
// set.
func (b *ChunkBuilder) split(nest, space bool) *Chunk {
	// If we are not allowed to split at all, don't. Returning a dummy chunk is safe
	// since the rule that uses the chunk will itself get discarded because no chunk
	// references it.
	if b.preventSplitNesting > 0 {
		b.pendingNewlines = 0
		b.pendingNested = false

		if space {
			b.pendingSpace = true
		}
		return dummyChunk
	}

	// If a hard split after a comment is already pending, then prefer that over
	// a soft split.
	if b.pendingNewlines > 0 {
		return dummyChunk
	}

	return b.writeSplit(false, false, nest, space, true)
}

// writeComments outputs the comments and associated whitespace that appear before
// token, which is not written by this. linesBeforeToken is the number of lines between
// the last comment and the next token.
func (b *ChunkBuilder) writeComments(comments []*ShortComment, linesBeforeToken int, token string) {
	// Edge case: if we require a blank line, but there exists one between
	// some of the comments, or after the last one, then we don't need to
	// enforce one before the first comment.
	if b.pendingNewlines == 2 && comments[0].linesBefore < 2 {
		if linesBeforeToken > 1 {
			b.writeNewline(false, false, false)
		} else {
			for i := 1; i < len(comments); i++ {
				if comments[i].linesBefore > 1 {
					b.writeNewline(false, false, false)
					break
				}
			}
		}
	}

	// Edge case: if the comments are completely inline (i.e. just a series of
	// block comments with no newlines before, after, or between them), then
	// they will eat any pending newlines. Make sure that doesn't happen by
	// putting the pending whitespace before the first comment.
	if linesBeforeToken == 0 && b.pendingNewlines > comments[0].linesBefore {
		allInline := true
		for _, comment := range comments {
			if comment.Type != CommentTypeInlineBlock {
				allInline = false
				break
			}
		}
		if allInline {
			comments[0].linesBefore = b.pendingNewlines
		}
	}

	// Write each comment and the whitespace between them.
	for i, comment := range comments {
		// See if the comment should follow text on the current line.
		chunk := b.chunkForComment(comment, token)
		if chunk != nil {
			// The comment follows other text, so decide if it gets a space before
			// it.
			b.pendingSpace = b.needsSpaceBeforeComment(comment, chunk)
			if b.pendingSpace && chunk != b.lastChunk() {
				// We've already created a split after the comment, so if it doesn't
				// split, it should get a space.
				b.lastChunk().spaceWhenUnsplit = true
			}
		} else {
			// Split before the comment if it starts a line.
			if b.pendingNewlines == 0 {
				if comment.linesBefore > 0 && (b.afterComment || comment.Type != CommentTypeInlineBlock) {
					b.writeNewline(b.needsBlankLineBeforeComment(comment), comment.FlushLeft, true)
				} else if len(b.chunks) != 0 {
					b.pendingSpace = b.needsSpaceBeforeComment(comment, b.lastChunk())
				}
			} else {
				b.pendingFlushLeft = comment.FlushLeft
			}

			b.emitPendingWhitespace(b.needsBlankLineBeforeComment(comment), true)
		}

		b.writeText(comment.Text, chunk)

		if comment.selectionStart >= 0 {
			b.startSelectionFromEnd(Length16(comment.Text) - comment.selectionStart)
		}

		if comment.selectionEnd >= 0 {
			b.endSelectionFromEnd(Length16(comment.Text) - comment.selectionEnd)
		}

		// Make sure there is at least one newline after a line comment and allow
		// one or two after a block comment that has nothing after it.
		var linesAfter int
		if i < len(comments)-1 {
			linesAfter = comments[i+1].linesBefore
		} else {
			linesAfter = linesBeforeToken

			// Always force a newline after multi-line block comments. Prevents
			// mistakes like:
			//
			//     /**
			//      * Some doc comment.
			//      */ someFunction() { ... }
			if linesAfter == 0 && strings.Contains(comment.Text, "\n") {
				linesAfter = 1
			}
		}

		if linesAfter > 0 {
			b.writeNewline(b.pendingNewlines == 2 || linesAfter > 1, false, true)
		}
	}

	// If the comment has text following it (aside from a grouping character),
	// it needs a trailing space.
	b.pendingSpace = b.needsSpaceAfterComment(comments[len(comments)-1], token)
	b.afterComment = true
}

// indent creates a new indentation level spaces deeper than the current one.
func (b *ChunkBuilder) indent(spaces int) { b.nesting.indent(spaces) }

// unindent discards the most recent indentation level.
func (b *ChunkBuilder) unindent() { b.nesting.unindent() }

// startSpan starts a new span with cost. Each call needs a later call to endSpan.
func (b *ChunkBuilder) startSpan(cost int) {
	b.openSpans = append(b.openSpans, openSpan{len(b.chunks), cost})
}

// endSpan ends the innermost span.
func (b *ChunkBuilder) endSpan() {
	open := b.openSpans[len(b.openSpans)-1]
	b.openSpans = b.openSpans[:len(b.openSpans)-1]

	// A span that just covers a single chunk can't be split anyway.
	end := len(b.chunks)
	if open.start == end {
		return
	}

	// Add the span to every chunk that can split it.
	var span *Span
	for i := open.start; i < end; i++ {
		chunk := b.chunks[i]
		if !chunk.rule.isHardened {
			if span == nil {
				span = b.memory.spans.next()
				span.cost = int32(open.cost)
			}
			node := b.memory.spanNodes.next()
			node.span, node.next = span, chunk.spans
			chunk.spans = node
		}
	}
}

// startRule starts rule.
func (b *ChunkBuilder) startRule(rule *Rule) {
	// If there are any pending lazy rules, start them now so that the proper
	// stack ordering of rules is maintained.
	b.activateLazyRules()

	b.activateRule(rule)
}

func (b *ChunkBuilder) activateLazyRules() {
	for _, rule := range b.lazyRules {
		b.activateRule(rule)
	}
	b.lazyRules = b.lazyRules[:0]
}

func (b *ChunkBuilder) activateRule(rule *Rule) {
	// See if any of the rules that contain this one care if it splits.
	if rule.constraints == nil {
		rule.constraints = b.memory.constraints.take(len(b.rules))
	}
	for _, outer := range b.rules {
		if outer.ignoreInnerRules {
			continue
		}
		rule.constrainWhenSplit(outer)
	}
	b.rules = append(b.rules, rule)
}

// startLazyRule starts rule *after* the next whitespace (including comments) is written.
func (b *ChunkBuilder) startLazyRule(rule *Rule) { b.lazyRules = append(b.lazyRules, rule) }

// endRule ends the innermost rule.
func (b *ChunkBuilder) endRule() {
	if len(b.lazyRules) != 0 {
		b.lazyRules = b.lazyRules[:len(b.lazyRules)-1]
	} else {
		b.rules = b.rules[:len(b.rules)-1]
	}
}

// forceRules pre-emptively forces all of the current rules to become hard splits.
func (b *ChunkBuilder) forceRules() { b.handleHardSplit() }

// nestExpression begins a new expression nesting level indent spaces deeper than the
// current one if it splits. If now is set, it commits the nesting change immediately
// instead of waiting until after the next chunk of text is written.
func (b *ChunkBuilder) nestExpression(indent int, now bool) {
	b.nesting.nest(indent)
	if now {
		b.nesting.commitNesting()
	}
}

// unnest discards the most recent level of expression nesting. If now is not set, it
// does not commit the nesting change until after the next chunk of text is written.
func (b *ChunkBuilder) unnest(now bool) {
	b.nesting.unnest()
	if now {
		b.nesting.commitNesting()
	}
}

// startSelectionFromEnd marks the selection starting point as occurring fromEnd
// characters to the left of the end of what's currently been written.
func (b *ChunkBuilder) startSelectionFromEnd(fromEnd int) {
	b.lastChunk().startSelectionFromEnd(fromEnd)
}

// endSelectionFromEnd marks the selection ending point as occurring fromEnd characters
// to the left of the end of what's currently been written.
func (b *ChunkBuilder) endSelectionFromEnd(fromEnd int) {
	// If the selection marker is right on a split, then put it before the
	// newline.
	if !b.lastChunk().isEmpty() {
		b.lastChunk().endSelectionFromEnd(fromEnd)
	} else {
		b.chunks[len(b.chunks)-2].endSelectionFromEnd(fromEnd)
	}
}

// startBlockArgumentNesting captures the current nesting level as marking where
// subsequent block arguments should start.
func (b *ChunkBuilder) startBlockArgumentNesting() {
	b.blockArgumentNesting = append(b.blockArgumentNesting, b.nesting.currentNesting())
}

// endBlockArgumentNesting releases the last nesting level captured by
// startBlockArgumentNesting.
func (b *ChunkBuilder) endBlockArgumentNesting() {
	b.blockArgumentNesting = b.blockArgumentNesting[:len(b.blockArgumentNesting)-1]
}

// startBlock starts a new block chunk and returns the ChunkBuilder for it.
func (b *ChunkBuilder) startBlock(argumentChunk *Chunk, indent, space bool) *ChunkBuilder {
	// Start a block chunk for the block. It will contain the chunks for the
	// contents of the block, and its own text will be the closing block
	// delimiter.
	chunk := b.newChunk(b.rule(), b.blockArgumentNesting[len(b.blockArgumentNesting)-1], space)
	chunk.block = b.memory.blocks.next()
	chunk.block.argument = argumentChunk

	builder := b.memory.newBuilder()
	builder.pageWidth, builder.parent, builder.block, builder.source = b.pageWidth, b, chunk.block, b.source
	builder.startBlockArgumentNesting()

	if indent {
		builder.indent(shortIndentBlock)
	}

	// Create a hard split for the contents. The rule on the parent BlockChunk
	// determines whether the body is split or not. This hard rule is only when
	// the block's contents are split.
	builder.startRule(b.memory.NewHardRule())
	builder.split(false, space)

	return builder
}

// endBlock ends this ChunkBuilder, which must have been created by startBlock, and
// returns the builder for the surrounding block.
//
// It forces the chunk that owns the block to split if it can tell that the block
// contents will always split. If forceSplit is set, the block always splits.
func (b *ChunkBuilder) endBlock(forceSplit bool) *ChunkBuilder {
	b.divideChunks()

	// If the last chunk ends with a comment that wants a newline after it,
	// then force the block contents to split.
	forceSplit = forceSplit || b.pendingNested

	// If we don't already know if the block is going to split, see if it
	// contains any hard splits or is longer than a page.
	length := 0
	for _, chunk := range b.chunks {
		length += chunk.length() + chunk.unsplitBlockLength()

		// If there are any hardened splits in the chunks (aside from ones
		// using the initial hard rule created by startBlock which are for
		// the top level elements in the block), then force the block to split.
		if length > b.pageWidth || chunk.rule.isHardened && chunk.rule != b.rules[0] {
			forceSplit = true
		}
	}

	// The builder and its list are used for other blocks.
	b.block.children = append(b.memory.chunkLists.take(len(b.chunks)), b.chunks...)
	b.block.unsplitLength = length

	// If there is a hard newline within the block, force the surrounding rule
	// for it so that we apply that constraint.
	parent := b.parent
	if forceSplit {
		parent.forceRules()
	}
	b.memory.builders = append(b.memory.builders, b)
	return parent
}

// end finishes writing and returns the final output and updated selection, if any.
func (b *ChunkBuilder) end(lineEnding string) *SourceCode {
	b.divideChunks()

	writer := NewLineWriter(b.memory, b.pageWidth, lineEnding)
	writer.writeLines(b.chunks, b.source.IsCompilationUnit)

	text := writer.buffer.String()
	output := NewSourceCode(text, b.source.IsCompilationUnit)
	output.URI = b.source.URI
	if b.source.HasSelection {
		// If we haven't hit the beginning and/or end of the selection yet, they
		// must be at the very end of the code.
		selectionStart, selectionEnd := writer.selectionStart, writer.selectionEnd
		length := Length16(text)
		if selectionStart == noSelection {
			selectionStart = length
		}
		if selectionEnd == noSelection {
			selectionEnd = length
		}
		// The constructor of the Dart class checks this. Moved comments can swap the ends.
		if selectionStart < 0 || selectionEnd < selectionStart || selectionEnd > length {
			panic("Invalid argument(s): the selection must be within text")
		}
		output.WithSelection(selectionStart, selectionEnd-selectionStart)
	}
	return output
}

func (b *ChunkBuilder) preventSplit()    { b.preventSplitNesting++ }
func (b *ChunkBuilder) endPreventSplit() { b.preventSplitNesting-- }

// emitPendingWhitespace writes the current pending whitespace to the output, if any.
func (b *ChunkBuilder) emitPendingWhitespace(isDouble, mergeEmptySplits bool) {
	if b.pendingNewlines == 0 {
		return
	}

	if b.pendingNewlines == 2 {
		isDouble = true
	}
	b.writeSplit(true, isDouble, b.pendingNested, false, mergeEmptySplits)
}

// chunkForComment returns the existing chunk to append comment to if it should be moved
// before a split, or nil.
func (b *ChunkBuilder) chunkForComment(comment *ShortComment, token string) *Chunk {
	// Not if there is nothing before it.
	if len(b.chunks) == 0 {
		return nil
	}

	// Don't move a comment to a preceding line.
	if comment.linesBefore != 0 {
		return nil
	}

	// Multi-line comments are always pushed to the next line.
	if comment.Type == CommentTypeDoc || comment.Type == CommentTypeBlock {
		return nil
	}

	chunk := b.lastChunk()

	// We may have started a split for a new chunk but not written any text yet.
	// In that case, the comment may get written to the previous chunk. Keep a
	// generic method comment before '(' with the '(', so don't move it before
	// the split.
	if chunk.isEmpty() && len(b.chunks) > 1 && (!isGenericMethodComment(comment) || token != "(") {
		chunk = b.chunks[len(b.chunks)-2]
	}

	// A block comment following a comma probably refers to the following item.
	if b.memory.endsWith(chunk, ",") && comment.Type == CommentTypeInlineBlock {
		return nil
	}

	// If the text before the split is an open grouping character, it looks
	// better to keep it with the elements than with the bracket itself.
	if b.memory.endsWith(chunk, "(") || b.memory.endsWith(chunk, "[") || b.memory.endsWith(chunk, "{") && !b.memory.endsWith(chunk, "${") {
		return nil
	}

	return chunk
}

// isGenericMethodComment is whether comment appears to be a magic generic method
// comment, which gets spaced a little differently to look more like real syntax.
func isGenericMethodComment(comment *ShortComment) bool {
	return strings.HasPrefix(comment.Text, "/*<") || strings.HasPrefix(comment.Text, "/*=")
}

// needsSpaceBeforeComment is whether a space should be output between the end of the
// current output and the subsequent comment which is about to be written.
func (b *ChunkBuilder) needsSpaceBeforeComment(comment *ShortComment, chunk *Chunk) bool {
	// Not at the beginning of a line.
	if chunk.isEmpty() {
		return false
	}

	// Always put a space before line comments.
	if comment.Type == CommentTypeLine {
		return true
	}

	// Magic generic method comments like "Foo/*<T>*/" don't get spaces.
	if isGenericMethodComment(comment) && b.memory.endsWithIdentifierChar(chunk) {
		return false
	}

	// Block comments do not get a space if following a grouping character.
	return !b.memory.endsWith(chunk, "(") && !b.memory.endsWith(chunk, "[") && !b.memory.endsWith(chunk, "{")
}

// needsSpaceAfterComment is whether a space should be output after the last comment
// which was just written and the token that will be written.
func (b *ChunkBuilder) needsSpaceAfterComment(comment *ShortComment, token string) bool {
	// Not at the beginning of a line.
	if b.lastChunk().isEmpty() {
		return false
	}

	if b.pendingNewlines > 0 {
		return false
	}

	// Magic generic method comments like "Foo/*<T>*/" don't get spaces.
	if isGenericMethodComment(comment) && token == "(" {
		return false
	}

	// Otherwise, it gets a space if the following token is not a delimiter or
	// the empty string, for EOF.
	switch token {
	case ")", "]", "}", ",", ";", "":
		return false
	}
	return true
}

func (b *ChunkBuilder) needsBlankLineBeforeComment(comment *ShortComment) bool {
	// Only if the source code has a blank line.
	if comment.linesBefore < 2 {
		return false
	}

	// Don't allow blank lines at the beginning of a block.
	if len(b.chunks) == 0 {
		return false
	}

	// Don't allow blank lines at the beginning of a child block.
	last := b.lastChunk()
	return !b.memory.endsWith(last, "{") && !b.memory.endsWith(last, "[")
}

// writeSplit starts a new chunk with the given split information and returns it.
func (b *ChunkBuilder) writeSplit(isHard, isDouble, nest, space, mergeEmptySplits bool) *Chunk {
	var chunk *Chunk
	// If we've already just created a split (i.e. we have a new chunk but it's
	// still empty) then update that split with the new information. This avoids
	// duplicate splits when line comments occur in places where SourceVisitor
	// also inserts splits.
	if mergeEmptySplits && len(b.chunks) != 0 && b.lastChunk().isEmpty() {
		chunk = b.lastChunk()

		// Don't allow a blank newline at the top of a block.
		if isDouble && len(b.chunks) > 1 && b.memory.endsWith(b.chunks[len(b.chunks)-2], "{") {
			isDouble = false
		}

		// Must split before it so that there is a newline after the line comment.
		chunk.rule.harden()

		// Don't discard an already known blank newline, but do potentially add one.
		chunk.flushLeft = b.pendingFlushLeft
		if isDouble {
			chunk.isDouble = true
		}
	} else {
		var nesting *NestingLevel
		if nest {
			nesting = b.nesting.nesting
		} else {
			nesting = b.memory.rootNesting
		}
		chunk = b.startChunk(nesting, isHard, isDouble, space)
	}

	if chunk.rule.isHardened {
		b.handleHardSplit()
	}

	b.pendingNewlines = 0
	b.pendingNested = false
	return chunk
}

// writeText writes text to either chunk or, if that is nil, to the current chunk.
func (b *ChunkBuilder) writeText(text string, chunk *Chunk) {
	if chunk == nil {
		if len(b.chunks) == 0 {
			b.startChunk(b.memory.rootNesting, true, false, false)
		}

		chunk = b.lastChunk()
	}

	if b.pendingSpace && !chunk.isEmpty() {
		b.memory.appendText(chunk, " ")
	}
	b.pendingSpace = false

	b.memory.appendText(chunk, text)
}

func (b *ChunkBuilder) startChunk(nesting *NestingLevel, isHard, isDouble, space bool) *Chunk {
	var rule *Rule
	if isHard {
		rule = b.memory.NewHardRule()
	} else {
		rule = b.rule()
	}

	chunk := b.newChunk(rule, nesting, space)
	chunk.isDouble = isDouble
	return chunk
}

// newChunk adds an empty chunk.
func (b *ChunkBuilder) newChunk(rule *Rule, nesting *NestingLevel, space bool) *Chunk {
	chunk := b.memory.chunks.next()
	chunk.rule = rule
	chunk.indent = int32(b.nesting.indentation())
	chunk.nesting = nesting
	chunk.spaceWhenUnsplit = space
	chunk.flushLeft = b.pendingFlushLeft
	chunk.canDivide = true
	chunk.selectionStart, chunk.selectionEnd = noSelection, noSelection
	b.chunks = append(b.chunks, chunk)

	b.pendingFlushLeft = false
	return chunk
}

// divideChunks pre-processes the chunks after they are done being written by the
// visitor but before they are run through the line splitter.
//
// Marks ranges of chunks that can be line split independently to keep the batches we
// send to LineSplitter small.
func (b *ChunkBuilder) divideChunks() {
	// Harden all of the rules that we know get forced by containing hard
	// splits, along with all of the other rules they constrain.
	b.hardenRules()

	for i, chunk := range b.chunks {
		// Don't divide at the first chunk, before a soft rule, in the middle of expression
		// nesting, or between the ending delimiter of a block and its beginning.
		if i == 0 || !chunk.rule.isHardened || chunk.nesting.isNested() || chunk.block != nil {
			chunk.canDivide = false
		}
	}
}

// handleHardSplit hardens the active rules when a hard split occurs within them.
func (b *ChunkBuilder) handleHardSplit() {
	if len(b.rules) == 0 {
		return
	}

	// If the current rule doesn't care, it will "eat" the hard split and no
	// others will care either.
	rule := b.rule()
	if rule.ignoreInnerRules {
		return
	}

	// Start with the innermost rule. This will traverse the other rules it
	// constrains.
	if rule.hardSplitIn != b.id {
		rule.hardSplitIn = b.id
		b.hardSplitRules = append(b.hardSplitRules, rule)
	}
}

// hardenRules replaces all of the previously hardened rules with hard splits, along
// with every rule that those constrain to also split.
//
// This should only be called after all chunks have been written.
func (b *ChunkBuilder) hardenRules() {
	if len(b.hardSplitRules) == 0 {
		return
	}

	for _, rule := range b.hardSplitRules {
		hardenConstraints(rule)
	}

	// Discard spans in hardened chunks since we know for certain they will
	// split anyway.
	for _, chunk := range b.chunks {
		if chunk.rule.isHardened {
			chunk.spans = nil
		}
	}
}

// hardenConstraints hardens rule and follows its constraints, recursively.
func hardenConstraints(rule *Rule) {
	rule.harden()

	for i := range rule.constraints {
		c := &rule.constraints[i]
		if c.other == rule {
			continue
		}

		if !c.other.isHardened && c.constrain(rule.fullySplitValue()) == c.other.fullySplitValue() {
			hardenConstraints(c.other)
		}
	}
}
