// Port of back_end/code_writer.dart.
package format

type Whitespace int

const (
	WhitespaceNone Whitespace = iota
	WhitespaceSpace
	WhitespaceNewline
	WhitespaceBlankLine
)

func (w Whitespace) Collapse(other Whitespace) Whitespace {
	if other > w {
		return other
	}
	return w
}

func (w Whitespace) HasNewline() bool { return w == WhitespaceNewline || w == WhitespaceBlankLine }

type Indent int

const (
	IndentNone Indent = iota
	IndentAssignment
	IndentBlock
	IndentCascade
	IndentControlFlowClause
	IndentExpression
	IndentGrouping
	IndentInfix
	IndentInitializer
	IndentInitializerWithOptionalParameter
)

var indentSpaces = [...]int{0, 4, 2, 2, 4, 4, 0, 4, 2, 3}

func (i Indent) Spaces() int { return indentSpaces[i] }

type ShapeMode int

const (
	ShapeModeMerge ShapeMode = iota
	ShapeModeBlock
	ShapeModeBeforeHeadline
	ShapeModeAfterHeadline
	ShapeModeOther
)

type formatState struct {
	piece Piece
	base  *PieceBase
	shape Shape
	mode  ShapeMode
}

type indentLevel struct {
	typ         Indent
	spaces      int
	collapsible int
}

type CodeWriter struct {
	pageWidth int
	cache     *SolutionCache
	solution  *Solution
	code      *GroupCode
	scratch   GroupCode

	pendingWhitespace Whitespace
	pendingIndent     int
	column            int
	softCharacters    int

	indentStack  []indentLevel
	pieceFormats []formatState

	foundExpandLine bool
	expandPieces    []Piece

	currentUnsolvedPieces []Piece
	currentLinePieces     []Piece
	lineEpoch             uint64
}

func NewCodeWriter(pageWidth, leadingIndent, subsequentIndent int, cache *SolutionCache, solution *Solution) *CodeWriter {
	return cache.acquireWriter(pageWidth, leadingIndent, subsequentIndent, solution)
}

func (c *SolutionCache) acquireWriter(pageWidth, leadingIndent, subsequentIndent int, solution *Solution) *CodeWriter {
	var w *CodeWriter
	if n := len(c.writers); n > 0 {
		w = c.writers[n-1]
		c.writers = c.writers[:n-1]
		*w = CodeWriter{
			indentStack:           w.indentStack[:0],
			pieceFormats:          w.pieceFormats[:0],
			currentUnsolvedPieces: w.currentUnsolvedPieces[:0],
			currentLinePieces:     w.currentLinePieces[:0],
			scratch:               GroupCode{children: w.scratch.children},
		}
	} else {
		w = &CodeWriter{
			indentStack:  make([]indentLevel, 0, 16),
			pieceFormats: make([]formatState, 0, 16),
		}
	}
	w.pageWidth = pageWidth
	w.lineEpoch = c.nextEpoch()
	w.cache = c
	w.solution = solution
	w.code = &w.scratch
	w.scratch.indent = leadingIndent
	w.scratch.children = w.scratch.children[:0]
	w.pendingIndent = leadingIndent
	w.column = leadingIndent
	w.indentStack = append(w.indentStack, indentLevel{IndentNone, leadingIndent, 0})
	if subsequentIndent > leadingIndent {
		w.indentStack = append(w.indentStack, indentLevel{IndentNone, subsequentIndent, 0})
	}
	return w
}

func (w *CodeWriter) Finish() (*GroupCode, []Piece) {
	w.finishLine()
	code := w.cache.allocGroupCode(w.scratch.indent)
	if n := len(w.scratch.children); n > 0 {
		code.children = w.cache.allocCodeItems(n)
		copy(code.children, w.scratch.children)
	}
	return code, w.expandPieces
}

func (w *CodeWriter) lastIndent() indentLevel { return w.indentStack[len(w.indentStack)-1] }

// Write is write(text, soft: soft).
func (w *CodeWriter) Write(text string, soft bool) {
	w.flushWhitespace()
	w.code.Write(text)
	n := Length16(text)
	w.column += n
	if soft {
		w.softCharacters += n
	} else {
		w.softCharacters = 0
	}
	if !w.foundExpandLine {
		for _, p := range w.currentUnsolvedPieces {
			w.addLinePiece(p)
		}
	}
}

func (w *CodeWriter) addLinePiece(p Piece) {
	b := p.base()
	if b.lineEpoch != w.lineEpoch {
		b.lineEpoch = w.lineEpoch
		w.currentLinePieces = append(w.currentLinePieces, p)
	}
}

func (w *CodeWriter) PushIndent(indent Indent) {
	if w.cache.Style.Is3Dot7() {
		w.pushIndent3Dot7(indent, false)
		return
	}
	parent := w.lastIndent()
	offset := indent.Spaces()
	switch {
	case parent.typ == IndentAssignment && indent == IndentInfix:
		offset = 0
	case parent.typ == IndentControlFlowClause && (indent == IndentExpression || indent == IndentInfix):
		offset = 0
	}
	w.indentStack = append(w.indentStack, indentLevel{indent, parent.spaces + offset, 0})
}

func (w *CodeWriter) PushCollapsibleIndent() {
	if w.cache.Style.Is3Dot7() {
		w.pushIndent3Dot7(IndentExpression, true)
	} else {
		w.PushIndent(IndentControlFlowClause)
	}
}

func (w *CodeWriter) pushIndent3Dot7(indent Indent, canCollapse bool) {
	last := w.lastIndent()
	parentIndent, parentCollapse := last.spaces, last.collapsible
	switch {
	case parentCollapse == indent.Spaces():
		w.indentStack = append(w.indentStack, indentLevel{IndentNone, parentIndent, 0})
	case canCollapse:
		w.indentStack = append(w.indentStack, indentLevel{IndentNone, parentIndent + indent.Spaces(), indent.Spaces()})
	default:
		w.indentStack = append(w.indentStack, indentLevel{IndentNone, parentIndent + indent.Spaces(), 0})
	}
}

func (w *CodeWriter) PopIndent() { w.indentStack = w.indentStack[:len(w.indentStack)-1] }

// SplitIf is splitIf(condition, space: space, blank: blank).
func (w *CodeWriter) SplitIf(condition, space, blank bool) {
	if condition {
		w.Newline(blank, false)
	} else if space {
		w.Space()
	}
}

func (w *CodeWriter) Space() { w.Whitespace(WhitespaceSpace, false) }

// Newline is newline(blank: blank, flushLeft: flushLeft).
func (w *CodeWriter) Newline(blank, flushLeft bool) {
	ws := WhitespaceNewline
	if blank {
		ws = WhitespaceBlankLine
	}
	w.Whitespace(ws, flushLeft)
}

func (w *CodeWriter) Whitespace(ws Whitespace, flushLeft bool) {
	if ws == WhitespaceNewline || ws == WhitespaceBlankLine {
		w.applyNewlineToShape(&w.pieceFormats[len(w.pieceFormats)-1], ShapeOther)
		if flushLeft {
			w.pendingIndent = 0
		} else {
			w.pendingIndent = w.lastIndent().spaces
		}
	}
	w.pendingWhitespace = w.pendingWhitespace.Collapse(ws)
}

func (w *CodeWriter) SetShapeMode(mode ShapeMode) { w.pieceFormats[len(w.pieceFormats)-1].mode = mode }

// Format is format(piece, separate: separate).
func (w *CodeWriter) Format(piece Piece, separate bool) {
	if separate {
		w.formatSeparate(piece)
	} else {
		w.formatInline(piece)
	}
}

func (w *CodeWriter) formatSeparate(piece Piece) {
	solution := w.cache.Find(piece, w.solution, w.pageWidth, w.pendingIndent, w.lastIndent().spaces)
	w.pendingIndent = 0
	w.flushWhitespace()
	w.solution.MergeSubtree(solution)
	w.code.Group(solution.code)
}

func (w *CodeWriter) formatInline(piece Piece) {
	base := piece.base()
	state, bound := w.solution.lookup(base)
	isUnsolved := !bound && len(piece.AdditionalStates()) > 0
	if isUnsolved && !w.cache.Style.PinStateByPageWidthBeforeSolving() {
		if w.solution.TryBindByPageWidth(piece, w.pageWidth-w.indentStack[0].spaces) {
			isUnsolved = false
			state, bound = w.solution.lookup(base)
		}
	}
	if !bound {
		state = StateUnsplit
	}
	if isUnsolved {
		w.currentUnsolvedPieces = append(w.currentUnsolvedPieces, piece)
	}

	w.pieceFormats = append(w.pieceFormats, formatState{piece: piece, base: base, shape: ShapeInline, mode: ShapeModeMerge})
	piece.Format(w, state)
	child := w.pieceFormats[len(w.pieceFormats)-1]
	w.pieceFormats = w.pieceFormats[:len(w.pieceFormats)-1]

	if isUnsolved {
		w.currentUnsolvedPieces = w.currentUnsolvedPieces[:len(w.currentUnsolvedPieces)-1]
	}

	if len(w.pieceFormats) > 0 {
		parent := &w.pieceFormats[len(w.pieceFormats)-1]
		parentState, ok := w.solution.lookup(parent.base)
		if !ok {
			parentState = StateUnsplit
		}
		allowed := parent.piece.AllowedChildShapes(parentState, child.piece)
		var invalid bool
		if w.cache.Style.Is3Dot7() {
			invalid = child.shape != ShapeInline && allowed.Length() == 1 && allowed.Contains(ShapeInline)
		} else {
			invalid = !allowed.Contains(child.shape)
		}
		if invalid {
			w.solution.Invalidate(parent.piece)
		}
		if child.shape != ShapeInline {
			w.applyNewlineToShape(parent, child.shape)
		}
	}
}

// StartSelection sets the selection start to be start code units into the output.
func (w *CodeWriter) StartSelection(start int) {
	w.flushWhitespace()
	w.code.StartSelection(start)
}

// EndSelection sets the selection end to be end code units into the output.
func (w *CodeWriter) EndSelection(end int) {
	w.flushWhitespace()
	w.code.EndSelection(end)
}

func (w *CodeWriter) SetFormattingEnabled(enabled bool, sourceOffset int) {
	w.code.SetFormattingEnabled(enabled, sourceOffset)
}

func (w *CodeWriter) flushWhitespace() {
	switch w.pendingWhitespace {
	case WhitespaceNewline, WhitespaceBlankLine:
		w.finishLine()
		w.column = w.pendingIndent
		w.softCharacters = 0
		w.code.Newline(w.pendingWhitespace == WhitespaceBlankLine, w.column)
	case WhitespaceSpace:
		w.code.Write(" ")
		w.column++
		w.softCharacters++
	}
	w.pendingWhitespace = WhitespaceNone
}

func (w *CodeWriter) finishLine() {
	if w.column > w.pageWidth {
		overflow := w.column - w.pageWidth
		if w.cache.Style.UseSoftOverflow() && w.softCharacters > 0 {
			if w.softCharacters >= overflow {
				overflow = 1
			} else {
				overflow = overflow - w.softCharacters + 1
			}
		}
		w.solution.AddOverflow(overflow)
	}

	if w.foundExpandLine {
		return
	}
	if len(w.currentLinePieces) > 0 && (w.column > w.pageWidth || !w.solution.IsValid()) {
		if len(w.expandPieces) == 0 {
			w.expandPieces = w.cache.allocExpandPieces(w.currentLinePieces)
		} else {
			w.expandPieces = append(w.expandPieces, w.currentLinePieces...)
		}
		w.foundExpandLine = true
	} else {
		w.currentLinePieces = w.currentLinePieces[:0]
		w.lineEpoch = w.cache.nextEpoch()
	}
}

func (w *CodeWriter) applyNewlineToShape(state *formatState, shape Shape) {
	switch state.mode {
	case ShapeModeMerge:
		state.shape = state.shape.Merge(shape)
	case ShapeModeBlock:
		state.shape = ShapeBlock
	case ShapeModeBeforeHeadline:
		state.shape = ShapeOther
	case ShapeModeAfterHeadline:
		if state.shape == ShapeInline {
			state.shape = ShapeHeadline
		}
	case ShapeModeOther:
		state.shape = ShapeOther
	}
}
