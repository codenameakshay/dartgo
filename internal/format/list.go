// Port of piece/list.dart.
package format

import "github.com/codenameakshay/dartgo/internal/sdkver"

// ListElementPieceAppendComma is ListElementPiece._appendComma.
var ListElementPieceAppendComma = NewState(1, 0)

// ListPiece is a non-empty splittable series of items.
type ListPiece struct {
	PieceBase

	// Before is the opening bracket before the elements, or nil.
	Before Piece
	// Elements is never empty.
	Elements []*ListElementPiece
	// BlanksAfter is a set of elements that keep a blank line after them.
	BlanksAfter map[*ListElementPiece]struct{}
	// After is the closing bracket after the elements, or nil.
	After Piece
	Style ListStyle

	LastNonCommentElement int
	IsBlockShaped         bool
}

// NewListPiece is ListPiece(before, elements, blanksAfter, after, style,
// lastNonCommentElement:, blockShaped:). Pass an untyped nil for a missing
// before/after.
func NewListPiece(before Piece, elements []*ListElementPiece, blanksAfter map[*ListElementPiece]struct{}, after Piece, style ListStyle, lastNonCommentElement int, blockShaped bool) *ListPiece {
	p := &ListPiece{
		Before:                before,
		Elements:              elements,
		BlanksAfter:           blanksAfter,
		After:                 after,
		Style:                 style,
		LastNonCommentElement: lastNonCommentElement,
		IsBlockShaped:         blockShaped,
	}
	p.Init(p)

	for i, element := range p.Elements {
		switch p.Style.Commas {
		case CommasAlwaysTrailing:
			element.Pin(ListElementPieceAppendComma)
		case CommasTrailing:
			if i < p.LastNonCommentElement {
				element.Pin(ListElementPieceAppendComma)
			}
		case CommasNonTrailing:
			if i < p.LastNonCommentElement {
				element.Pin(ListElementPieceAppendComma)
			} else {
				element.Pin(StateUnsplit)
			}
		case CommasNone:
			element.Pin(StateUnsplit)
		}
	}
	return p
}

// HasBlockElement is whether any element in this list can be block formatted.
func (p *ListPiece) HasBlockElement() bool {
	for _, element := range p.Elements {
		if element.AllowNewlinesWhenUnsplit {
			return true
		}
	}
	return false
}

func (p *ListPiece) AdditionalStates() []State { return splitOnlyStates }

func (p *ListPiece) ApplyConstraints(state State, constrain Constrain) {
	if p.Style.Commas == CommasTrailing && p.LastNonCommentElement != -1 {
		if state == StateSplit {
			constrain.constrain(p.Elements[p.LastNonCommentElement], ListElementPieceAppendComma)
		} else {
			constrain.constrain(p.Elements[p.LastNonCommentElement], StateUnsplit)
		}
	}
}

func (p *ListPiece) StateCost(state State) int {
	if state == StateSplit {
		return p.Style.SplitCost
	}
	return p.PieceBase.StateCost(state)
}

func (p *ListPiece) AllowedChildShapes(state State, child Piece) ShapeSet {
	if state == StateSplit {
		return ShapeAll
	}
	if child == p.Before {
		return ShapeAll
	}
	if child == p.After {
		return ShapeAll
	}

	e, ok := child.(*ListElementPiece)
	return ShapeAnyIf(ok && e.AllowNewlinesWhenUnsplit)
}

func (p *ListPiece) Format(writer *CodeWriter, state State) {
	if p.Before != nil {
		writer.Format(p.Before, false)

		if state != StateUnsplit {
			writer.PushIndent(IndentBlock)
		}

		if p.IsBlockShaped {
			writer.SetShapeMode(ShapeModeBlock)
		}

		writer.SplitIf(state == StateSplit, p.Style.SpaceWhenUnsplit && len(p.Elements) > 0, false)
	}

	for i, element := range p.Elements {
		if state == StateUnsplit && element.IndentWhenBlockFormatted {
			writer.PushIndent(IndentExpression)
		}

		separate := state == StateSplit &&
			(i > 0 || p.Before != nil) &&
			(i < len(p.Elements)-1 || p.After != nil)
		writer.Format(element, separate)

		if state == StateUnsplit && element.IndentWhenBlockFormatted {
			writer.PopIndent()
		}

		if i < len(p.Elements)-1 {
			_, blank := p.BlanksAfter[element]
			writer.SplitIf(state == StateSplit, element.Delimiter == "", blank)
		}
	}

	if p.After != nil {
		if state == StateSplit {
			writer.PopIndent()
		}

		writer.SplitIf(state == StateSplit, p.Style.SpaceWhenUnsplit && len(p.Elements) > 0, false)

		if p.IsBlockShaped {
			writer.SetShapeMode(ShapeModeMerge)
		}

		writer.Format(p.After, false)
	}
}

func (p *ListPiece) ForEachChild(callback func(Piece)) {
	if p.Before != nil {
		callback(p.Before)
	}
	for _, element := range p.Elements {
		callback(element)
	}
	if p.After != nil {
		callback(p.After)
	}
}

func (p *ListPiece) FixedStateForPageWidth(pageWidth int) *State {
	split := StateSplit
	// dart_style 3.1.6 and older used the old eager splitting calculation (#1809).
	if sdkver.Before(3, 13, 0) {
		totalLength := 0
		if p.Before != nil {
			if p.Before.ContainsHardNewline() {
				return &split
			}
			totalLength += p.Before.TotalCharacters()
		}

		for _, element := range p.Elements {
			if element.AllowNewlinesWhenUnsplit {
				continue
			}
			if element.ContainsHardNewline() {
				return &split
			}
			totalLength += element.TotalCharacters()
			if totalLength > pageWidth {
				break
			}
		}

		if p.After != nil {
			totalLength += p.After.TotalCharacters()
		}

		if totalLength >= pageWidth {
			return &split
		}
		return nil
	}

	surroundingLength := 0
	if p.Before != nil {
		if p.Before.ContainsHardNewline() {
			return &split
		}
		surroundingLength += p.Before.TotalCharacters()
	}

	if p.After != nil {
		surroundingLength += p.After.TotalCharacters()
	}

	currentLineLength := surroundingLength
	first := true
	for _, element := range p.Elements {
		if element.AllowNewlinesWhenUnsplit {
			currentLineLength = surroundingLength
			continue
		}

		if element.ContainsHardNewline() {
			return &split
		}

		currentLineLength += element.TotalCharacters()

		if !first {
			currentLineLength += 2
		}
		first = false

		if currentLineLength > pageWidth {
			return &split
		}
	}

	return nil
}

// ListElementPiece is an element in a ListPiece.
type ListElementPiece struct {
	PieceBase

	LeadingComments []Piece
	// Content is nil for a comment-only element.
	Content Piece

	AllowNewlinesWhenUnsplit bool
	IndentWhenBlockFormatted bool

	Delimiter string

	HangingComments         []Piece
	CommentsBeforeDelimiter int
}

// NewListElementPiece is ListElementPiece(leadingComments, element).
func NewListElementPiece(leadingComments []Piece, element Piece) *ListElementPiece {
	p := &ListElementPiece{
		LeadingComments: append([]Piece(nil), leadingComments...),
		Content:         element,
	}
	p.Init(p)
	return p
}

// NewListElementPieceComment is ListElementPiece.comment(comment).
func NewListElementPieceComment(comment Piece) *ListElementPiece {
	p := &ListElementPiece{HangingComments: []Piece{comment}}
	p.Init(p)
	return p
}

func (p *ListElementPiece) IsComment() bool { return p.Content == nil }

func (p *ListElementPiece) AddComment(comment Piece, beforeDelimiter bool) {
	p.HangingComments = append(p.HangingComments, comment)
	if beforeDelimiter {
		p.CommentsBeforeDelimiter++
	}
}

func (p *ListElementPiece) SetDelimiter(delimiter string) { p.Delimiter = delimiter }

func (p *ListElementPiece) Format(writer *CodeWriter, state State) {
	for _, comment := range p.LeadingComments {
		writer.Format(comment, false)
		writer.Space()
	}

	if p.Content != nil {
		writer.Format(p.Content, false)

		for i := 0; i < p.CommentsBeforeDelimiter; i++ {
			writer.Space()
			writer.Format(p.HangingComments[i], false)
		}

		if state == ListElementPieceAppendComma {
			writer.Write(",", true)
		}

		if p.Delimiter != "" {
			writer.Space()
			writer.Write(p.Delimiter, false)
		}
	}

	for i := p.CommentsBeforeDelimiter; i < len(p.HangingComments); i++ {
		if i > 0 || p.Content != nil {
			writer.Space()
		}
		writer.Format(p.HangingComments[i], false)
	}
}

func (p *ListElementPiece) ForEachChild(callback func(Piece)) {
	for _, c := range p.LeadingComments {
		callback(c)
	}
	if p.Content != nil {
		callback(p.Content)
	}
	for _, c := range p.HangingComments {
		callback(c)
	}
}

// PreventSplit does not pin: this piece's state only decides whether a comma
// is written.
func (p *ListElementPiece) PreventSplit() {}

func (p *ListElementPiece) DebugName() string { return "ListElem" }

// Commas is where commas should be added in a ListPiece.
type Commas int

const (
	CommasAlwaysTrailing Commas = iota
	CommasTrailing
	CommasNonTrailing
	CommasNone
)

// BlockFormat is what kind of block formatting can be applied to an element.
type BlockFormat int

const (
	BlockFormatFunction BlockFormat = iota
	BlockFormatCollection
	BlockFormatInvocation
	BlockFormatIndentedAdjacentStrings
	BlockFormatUnindentedAdjacentStrings
	BlockFormatNone
)

// ListStyle is how a "list" appears syntactically and is formatted. Dart
// defaults: Commas trailing, SplitCost 1 (Cost.normal), SpaceWhenUnsplit false.
type ListStyle struct {
	Commas           Commas
	SplitCost        int
	SpaceWhenUnsplit bool
}

// NewListStyle is ListStyle(commas:, splitCost:, spaceWhenUnsplit:).
func NewListStyle(commas Commas, splitCost int, spaceWhenUnsplit bool) ListStyle {
	return ListStyle{commas, splitCost, spaceWhenUnsplit}
}
