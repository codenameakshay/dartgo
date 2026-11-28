// Port of piece/leading_comment.dart.
package format

// LeadingCommentPiece is a series of leading comments preceding some other
// piece, hoisted out so a newline in the comments doesn't force the inner
// piece to split.
type LeadingCommentPiece struct {
	PieceBase
	Comments []Piece
	Piece    Piece
}

func NewLeadingCommentPiece(comments []Piece, piece Piece) *LeadingCommentPiece {
	p := &LeadingCommentPiece{Comments: comments, Piece: piece}
	p.Init(p)
	return p
}

func (p *LeadingCommentPiece) Format(writer *CodeWriter, state State) {
	writer.Newline(false, false)
	for _, comment := range p.Comments {
		writer.Format(comment, false)
	}

	writer.Format(p.Piece, false)
}

func (p *LeadingCommentPiece) ForEachChild(callback func(Piece)) {
	for _, c := range p.Comments {
		callback(c)
	}
	callback(p.Piece)
}
