// Port of front_end/piece_writer.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// PieceWriter builds TextPieces for Tokens and comments, attaching comments to
// the tokens before and after them.
type PieceWriter struct {
	source *SourceCode

	comments *CommentWriter

	// previousCode is the most recently created CodePiece, kept so hanging
	// comments can be attached to it.
	previousCode *CodePiece

	// pieces is the stack of pieces being built by calls to Build.
	pieces [][]Piece

	// currentCode is the last piece in the top list, if it's a CodePiece that
	// can have more code appended to it.
	currentCode *CodePiece

	pendingSpace bool

	visitor *AstNodeVisitor

	// passedSelectionStart and passedSelectionEnd record that the markers have been
	// placed in some piece, even if they lie between two tokens in the input.
	passedSelectionStart, passedSelectionEnd bool
	selectionEnd                             int // end of the selection without trailing whitespace; -1 until needed
}

func NewPieceWriter(source *SourceCode, comments *CommentWriter) *PieceWriter {
	return &PieceWriter{source: source, comments: comments, selectionEnd: -1}
}

// BindVisitor wires the PieceWriter to the AstNodeVisitor so it can visit nodes.
func (w *PieceWriter) BindVisitor(visitor *AstNodeVisitor) {
	w.visitor = visitor
}

// Token writes token to the piece currently being written. Does nothing if
// token is nil.
func (w *PieceWriter) Token(token *scanner.Token, spaceBefore, spaceAfter, soft bool) {
	if token == nil {
		return
	}
	if !w.visitor.Style.UseSoftOverflow() {
		soft = false
	}

	if spaceBefore {
		w.Space()
	}

	if token.PrecedingComments() != nil {
		w.beginCodeToken(token, soft)
	} else if code := w.currentCode; code != nil && code.IsSoft == soft {
		if w.pendingSpace {
			code.Append(" ", false)
			w.pendingSpace = false
		}

		w.write(&code.TextPiece, token.Lexeme(), token.Offset, false)
	} else {
		w.beginCodeToken(token, soft)
	}

	if spaceAfter {
		w.Space()
	}
}

// MultilineToken writes token, which may contain internal newlines.
func (w *PieceWriter) MultilineToken(token *scanner.Token, soft bool) {
	comments := w.comments.CommentsBefore(token)

	piece := NewCodePiece(w.splitComments(comments, token), w.visitor.Style.UseSoftOverflow() && soft)
	w.write(&piece.TextPiece, token.Lexeme(), token.Offset, true)

	w.previousCode = piece

	w.Add(piece)
}

// Visit visits node if not nil and writes the result.
func (w *PieceWriter) Visit(node ast.Node, spaceBefore, spaceAfter bool, context NodeContext) {
	if node == nil {
		return
	}

	if spaceBefore {
		w.Space()
	}
	w.visitor.VisitNode(node, context)
	if spaceAfter {
		w.Space()
	}
}

// Space appends a space before the previous code being written and the next.
func (w *PieceWriter) Space() {
	w.pendingSpace = true
}

// Modifier writes an optional modifier that precedes other code.
func (w *PieceWriter) Modifier(keyword *scanner.Token) {
	w.Token(keyword, false, true, false)
}

// Add adds piece to the current piece being built.
func (w *PieceWriter) Add(piece Piece) {
	w.flushSpace()
	top := len(w.pieces) - 1
	w.pieces[top] = append(w.pieces[top], piece)
	w.currentCode = nil
}

// Build creates and returns a new piece. All tokens and AST nodes written
// during buildCallback are collected into the returned piece.
func (w *PieceWriter) Build(buildCallback func(), metadata []*ast.Annotation, inlineMetadata bool) Piece {
	w.flushSpace()
	w.currentCode = nil

	var leadingPieces []Piece
	if len(metadata) != 0 {
		for _, annotation := range metadata {
			leadingPieces = append(leadingPieces, w.visitor.NodePiece(annotation, false, NodeContextNone))
		}

		leadingPieces = append(leadingPieces, w.TakeCommentsBefore(metadata[len(metadata)-1].EndToken().Next)...)
	}

	w.pieces = append(w.pieces, []Piece{})

	buildCallback()

	w.flushSpace()
	w.currentCode = nil

	builtPieces := w.pieces[len(w.pieces)-1]
	w.pieces = w.pieces[:len(w.pieces)-1]

	var builtPiece Piece
	if len(builtPieces) == 1 {
		builtPiece = builtPieces[0]
	} else {
		builtPiece = NewAdjacentPiece(builtPieces)
	}

	if len(leadingPieces) == 0 {
		return builtPiece
	} else if inlineMetadata {
		list := NewDelimitedListBuilder(w.visitor, NewListStyle(CommasNone, 1, true))

		for _, piece := range leadingPieces {
			list.Add(piece)
		}

		list.Add(builtPiece)
		return list.Build(false, true)
	} else {
		sequence := NewSequenceBuilder(w.visitor)
		for _, piece := range leadingPieces {
			sequence.Add(piece, IndentNone, true)
		}

		sequence.Add(builtPiece, IndentNone, true)
		return sequence.Build(true)
	}
}

// TokenPiece creates a separate piece for token, including any comments that
// should be attached to that token.
func (w *PieceWriter) TokenPiece(token *scanner.Token, discardedToken *scanner.Token, commaAfter, soft bool) Piece {
	tokenPiece := w.makeCodePiece(token, discardedToken, soft)

	if commaAfter {
		nextToken := token.Next
		if nextToken.Lexeme() == "," {
			return NewAdjacentPiece([]Piece{
				tokenPiece,
				w.makeCodePiece(nextToken, nil, soft),
			})
		}
	}

	return tokenPiece
}

// WithMetadata writes metadata followed by the code written by buildCallback.
func (w *PieceWriter) WithMetadata(metadata []*ast.Annotation, buildCallback func(), inlineMetadata bool) {
	if len(metadata) == 0 {
		buildCallback()
	} else {
		w.Add(w.Build(buildCallback, metadata, inlineMetadata))
	}
}

// CommentPiece creates a new Piece for comment and returns it.
func (w *PieceWriter) CommentPiece(comment *SourceComment, trailingWhitespace Whitespace) Piece {
	var piece Piece
	var text *TextPiece
	switch comment.Text {
	case "// dart format off":
		p := NewEnableFormattingCommentPiece(
			comment.Offset+Length16(comment.Text),
			trailingWhitespace,
			w.visitor.Style.UseSoftOverflow(),
			false,
		)
		piece, text = p, &p.TextPiece
	case "// dart format on":
		p := NewEnableFormattingCommentPiece(
			comment.Offset+Length16(comment.Text),
			trailingWhitespace,
			w.visitor.Style.UseSoftOverflow(),
			true,
		)
		piece, text = p, &p.TextPiece
	default:
		p := NewCommentPiece(trailingWhitespace, w.visitor.Style.UseSoftOverflow())
		piece, text = p, &p.TextPiece
	}

	w.write(text, comment.Text, comment.Offset, comment.Type.MayBeMultiline())
	return piece
}

// TakeCommentsBefore applies any hanging comments before token to the
// preceding CodePiece and takes and returns any remaining leading comments.
func (w *PieceWriter) TakeCommentsBefore(token *scanner.Token) []Piece {
	return w.splitComments(w.comments.TakeCommentsBefore(token), token)
}

// HoistLeadingComments takes any comments preceding firstToken and wraps them
// around the piece generated by buildCallback.
func (w *PieceWriter) HoistLeadingComments(firstToken *scanner.Token, buildCallback func() Piece) {
	leadingComments := w.TakeCommentsBefore(firstToken)

	piece := buildCallback()
	if len(leadingComments) != 0 {
		piece = NewLeadingCommentPiece(leadingComments, piece)
	}

	w.Add(piece)
}

func (w *PieceWriter) beginCodeToken(token *scanner.Token, soft bool) {
	w.flushSpace()
	code := w.makeCodePiece(token, nil, soft)
	top := len(w.pieces) - 1
	w.pieces[top] = append(w.pieces[top], code)
	w.currentCode = code
}

func (w *PieceWriter) flushSpace() {
	if !w.pendingSpace {
		return
	}

	top := len(w.pieces) - 1
	w.pieces[top] = append(w.pieces[top], NewSpacePiece())
	w.pendingSpace = false
}

func (w *PieceWriter) makeCodePiece(token *scanner.Token, discardedToken *scanner.Token, soft bool) *CodePiece {
	comments := w.comments.CommentsBefore(token)

	if discardedToken != nil {
		comments = w.comments.CommentsBefore(discardedToken).Concatenate(comments)
	}

	piece := NewCodePiece(w.splitComments(comments, token), w.visitor.Style.UseSoftOverflow() && soft)
	w.write(&piece.TextPiece, token.Lexeme(), token.Offset, false)

	w.previousCode = piece
	return piece
}

func (w *PieceWriter) splitComments(comments *CommentSequence, token *scanner.Token) []Piece {
	if comments.IsEmpty() {
		return nil
	}

	var leadingComments []Piece
	afterHanging := false
	for i := 0; i < comments.Len(); i++ {
		comment := comments.At(i)

		var trailingWhitespace Whitespace
		switch {
		case comment.RequiresNewline():
			trailingWhitespace = WhitespaceNewline
		default:
			switch token.Lexeme() {
			case "]", "}", ",", ";":
				trailingWhitespace = WhitespaceNone
			default:
				trailingWhitespace = WhitespaceSpace
			}
		}

		piece := w.CommentPiece(comment, trailingWhitespace)

		if !afterHanging && comments.IsHanging(i) {
			w.previousCode.AddHangingComment(piece)
		} else {
			leadingComments = append(leadingComments, piece)

			afterHanging = true
		}
	}

	return leadingComments
}

// write appends text, which starts at offset in the original source, to piece and
// notes any selection markers inside it.
func (w *PieceWriter) write(piece *TextPiece, text string, offset int, multiline bool) {
	if !w.source.HasSelection {
		piece.Append(text, multiline)
		return
	}
	length := Length16(text)
	piece.appendSelection(text, multiline, w.findSelectionStartWithin(offset, length), w.findSelectionEndWithin(offset, length))
}

func (w *PieceWriter) findSelectionStartWithin(position, length int) int {
	if w.passedSelectionStart {
		return -1
	}
	relativeStart := w.source.SelectionStart - position
	// Push a start in the whitespace before this text to the beginning of the text.
	relativeStart = max(relativeStart, 0)
	// A start right at the end of the token belongs to the next token, which moves it
	// past any whitespace in between.
	if relativeStart >= length {
		return -1
	}
	w.passedSelectionStart = true
	return relativeStart
}

func (w *PieceWriter) findSelectionEndWithin(position, length int) int {
	if w.passedSelectionEnd {
		return -1
	}
	if w.selectionEnd < 0 {
		w.selectionEnd = w.findSelectionEnd()
	}
	relativeEnd := max(w.selectionEnd-position, 0)
	// Unlike the start, an end right at the end of this text is reached here, so it is
	// pulled tight to the text instead of pushed past the whitespace.
	if relativeEnd > length {
		return -1
	}
	// A selection entirely in whitespace between two tokens would end before it
	// starts: push the end to the next token where the start also goes.
	if relativeEnd == length && w.selectionEnd == w.source.SelectionStart {
		return -1
	}
	w.passedSelectionEnd = true
	return relativeEnd
}

// findSelectionEnd is the end of the selection with trailing whitespace removed.
func (w *PieceWriter) findSelectionEnd() int {
	start := w.source.SelectionStart
	end := start + w.source.SelectionLength
	if end == Length16(w.source.Text) {
		return end
	}
	for end > start {
		c := w.source.Substring(end-1, end)
		if c != " " && c != "\t" && c != "\n" && c != "\r" {
			break
		}
		end--
	}
	return end
}

// Finish finishes writing and returns the final formatted output.
func (w *PieceWriter) Finish(style *FormattingStyle, source *SourceCode, rootPiece Piece) *SourceCode {
	cache := NewSolutionCache(style)
	solver := NewSolver(cache, style.PageWidth, style.LeadingIndent, style.LeadingIndent)

	if style.PinStateByPageWidthBeforeSolving() {
		w.pinPiecesByPageWidth(rootPiece, style.PageWidth-style.LeadingIndent)
	}

	solution := solver.Format(rootPiece, nil)
	return solution.Code().Build(source, style.LineEnding)
}

func (w *PieceWriter) pinPiecesByPageWidth(rootPiece Piece, pageWidth int) {
	var traverse func(piece Piece)
	traverse = func(piece Piece) {
		if state := piece.FixedStateForPageWidth(pageWidth); state != nil {
			piece.Pin(*state)
		}

		piece.ForEachChild(traverse)
	}

	traverse(rootPiece)
}
