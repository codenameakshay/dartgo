// Port of piece/adjacent.dart.
package format

// AdjacentPiece just writes its child pieces one after the other.
type AdjacentPiece struct {
	PieceBase
	Pieces []Piece
}

func NewAdjacentPiece(pieces []Piece) *AdjacentPiece {
	p := &AdjacentPiece{Pieces: pieces}
	p.Init(p)
	return p
}

func (p *AdjacentPiece) Format(writer *CodeWriter, state State) {
	for _, piece := range p.Pieces {
		writer.Format(piece, false)
	}
}

func (p *AdjacentPiece) ForEachChild(callback func(Piece)) {
	for _, piece := range p.Pieces {
		callback(piece)
	}
}
