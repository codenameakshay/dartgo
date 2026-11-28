// Port of piece/prefix.dart.
package format

// PrefixPiece is a piece for a prefix expression. It keeps the inner
// construct's indentation from merging with the surrounding context.
type PrefixPiece struct {
	PieceBase
	Content Piece
}

func NewPrefixPiece(content Piece) *PrefixPiece {
	p := &PrefixPiece{Content: content}
	p.Init(p)
	return p
}

func (p *PrefixPiece) Format(writer *CodeWriter, state State) {
	writer.PushIndent(IndentGrouping)
	writer.Format(p.Content, false)
	writer.PopIndent()
}

func (p *PrefixPiece) ForEachChild(callback func(Piece)) { callback(p.Content) }
