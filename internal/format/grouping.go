// Port of piece/grouping.dart.
package format

// GroupingPiece is a nested expression that prevents its inner shape and
// indentation from propagating outwards.
type GroupingPiece struct {
	PieceBase
	Content Piece
}

func NewGroupingPiece(content Piece) *GroupingPiece {
	p := &GroupingPiece{Content: content}
	p.Init(p)
	return p
}

func (p *GroupingPiece) Format(writer *CodeWriter, state State) {
	writer.PushIndent(IndentGrouping)
	writer.SetShapeMode(ShapeModeOther)
	writer.Format(p.Content, false)
	writer.PopIndent()
}

func (p *GroupingPiece) ForEachChild(callback func(Piece)) { callback(p.Content) }
