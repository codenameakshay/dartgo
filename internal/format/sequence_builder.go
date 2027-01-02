// Port of front_end/sequence_builder.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// SequenceBuilder incrementally builds a SequencePiece, including handling
// comments and newlines that may appear before, between, or after its
// contents.
type SequenceBuilder struct {
	visitor *AstNodeVisitor

	leftBracket  Piece
	elements     []*SequenceElementPiece
	rightBracket Piece

	allowBlank bool
}

func NewSequenceBuilder(visitor *AstNodeVisitor) *SequenceBuilder {
	return &SequenceBuilder{visitor: visitor}
}

func (b *SequenceBuilder) Build(forceSplit bool) Piece {
	if b.leftBracket == nil &&
		len(b.elements) == 1 &&
		len(b.elements[0].HangingComments) == 0 &&
		b.rightBracket == nil {
		return b.elements[0].Piece
	}

	if len(b.elements) == 0 {
		return b.visitor.Pieces.Build(func() {
			if b.leftBracket != nil {
				b.visitor.Pieces.Add(b.leftBracket)
			}

			if forceSplit || b.leftBracket == nil {
				b.visitor.Pieces.Add(NewNewlinePiece())
			}

			if b.rightBracket != nil {
				b.visitor.Pieces.Add(b.rightBracket)
			}
		}, nil, false)
	}

	b.elements[len(b.elements)-1].BlankAfter = false

	sequence := NewSequencePiece(b.elements)
	if b.leftBracket != nil && b.rightBracket != nil {
		return NewBlockPiece(b.leftBracket, sequence, b.rightBracket)
	}

	return sequence
}

// LeftBracket adds the opening bracket to the built sequence.
func (b *SequenceBuilder) LeftBracket(bracket *scanner.Token, soft bool) {
	b.leftBracket = b.visitor.TokenPiece(bracket, false, soft)
}

// RightBracket adds the closing bracket to the built sequence along with any
// comments that precede it.
func (b *SequenceBuilder) RightBracket(bracket *scanner.Token) {
	b.AddCommentsBefore(bracket, IndentNone, false)
	b.rightBracket = b.visitor.TokenPiece(bracket, false, false)
}

// Add adds piece to this sequence.
func (b *SequenceBuilder) Add(piece Piece, indent Indent, allowBlankAfter bool) {
	b.elements = append(b.elements, NewSequenceElementPiece(indent, piece))

	b.allowBlank = allowBlankAfter
}

// Visit visits node and adds the resulting Piece to this sequence, handling
// any comments or blank lines that appear before it.
func (b *SequenceBuilder) Visit(node ast.Node, indent Indent, blankBefore bool) {
	token := FirstNonCommentToken(node)

	wroteBlank := b.AddCommentsBefore(token, indent, blankBefore)

	if blankBefore && !wroteBlank {
		b.AddBlank()
	}

	b.Add(b.visitor.NodePiece(node, false, NodeContextNone), indent, true)
}

// AddBlank appends a blank line before the next piece in the sequence.
func (b *SequenceBuilder) AddBlank() {
	if len(b.elements) == 0 {
		return
	}
	if !b.allowBlank {
		return
	}
	b.elements[len(b.elements)-1].BlankAfter = true
}

// AddCommentsBefore writes any comments appearing before token to the
// sequence. Returns true if processing the comments ended up writing any
// blank lines.
func (b *SequenceBuilder) AddCommentsBefore(token *scanner.Token, indent Indent, blankBefore bool) bool {
	wroteBlank := false
	comments := b.visitor.Comments.TakeCommentsBefore(token)

	// dart_style 3.1.6 and older cleared blankAfter on the previous element
	// when comments contained a blank line (#1644).
	if sdkver.Before(3, 13, 0) {
		if comments.ContainsBlankLine() && len(b.elements) != 0 {
			b.elements[len(b.elements)-1].BlankAfter = false
		}
	} else if blankBefore && !comments.ContainsBlankLine() {
		b.AddBlank()
		wroteBlank = true
	}

	for i := 0; i < comments.Len(); i++ {
		comment := b.visitor.Pieces.CommentPiece(comments.At(i), WhitespaceNone)

		if len(b.elements) != 0 && comments.IsHanging(i) {
			last := b.elements[len(b.elements)-1]
			last.HangingComments = append(last.HangingComments, comment)
		} else {
			if comments.LinesBefore(i) > 1 {
				b.allowBlank = true
				b.AddBlank()
				wroteBlank = true
			}

			b.elements = append(b.elements, NewSequenceElementPiece(indent, comment))
		}
	}

	if comments.LinesBeforeNextToken() > 1 {
		if comments.Len() != 0 {
			b.allowBlank = true
		}

		b.AddBlank()
		wroteBlank = true
	}

	return wroteBlank
}
