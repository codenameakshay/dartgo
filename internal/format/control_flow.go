// Port of piece/control_flow.dart.
package format

// ControlFlowPiece is an if statement or element, while statement, or for
// statement without a block body.
type ControlFlowPiece struct {
	PieceBase
	IsStatement bool
	Sections    []*Section
}

func NewControlFlowPiece(isStatement bool) *ControlFlowPiece {
	p := &ControlFlowPiece{IsStatement: isStatement}
	p.Init(p)
	return p
}

func (p *ControlFlowPiece) Add(header, statement Piece, isBlock bool) {
	p.Sections = append(p.Sections, &Section{header, statement, isBlock})
}

func (p *ControlFlowPiece) AdditionalStates() []State { return splitOnlyStates }

func (p *ControlFlowPiece) ApplyConstraints(state State, constrain Constrain) {
	if !p.IsStatement {
		for _, section := range p.Sections {
			if section.IsBlock {
				constrain.constrain(section.Statement, state)
			}
		}
	}
}

func (p *ControlFlowPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	return ShapeAnyIf(state == StateSplit)
}

func (p *ControlFlowPiece) ContainsNewline(state State) bool {
	if state == StateSplit {
		for _, section := range p.Sections {
			if !section.IsBlock {
				return true
			}
		}
	}

	return p.PieceBase.ContainsNewline(state)
}

func (p *ControlFlowPiece) Format(writer *CodeWriter, state State) {
	for i, section := range p.Sections {
		writer.Format(section.Header, false)

		if !section.IsBlock {
			writer.PushIndent(IndentBlock)
			writer.SplitIf(state == StateSplit, true, false)
		}

		writer.Format(section.Statement, false)

		if !section.IsBlock {
			writer.PopIndent()
		}

		if i < len(p.Sections)-1 {
			writer.SplitIf(state == StateSplit && !section.IsBlock, true, false)
		}
	}
}

func (p *ControlFlowPiece) ForEachChild(callback func(Piece)) {
	for _, section := range p.Sections {
		callback(section.Header)
		callback(section.Statement)
	}
}

// Section is a single branch in a chain of if-elses or body of a for or while.
type Section struct {
	Header    Piece
	Statement Piece
	IsBlock   bool
}
