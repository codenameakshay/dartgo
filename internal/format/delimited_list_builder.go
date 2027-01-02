// Port of front_end/delimited_list_builder.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// DelimitedListBuilder incrementally builds a ListPiece, handling commas,
// comments, and newlines that may appear before, between, or after its
// contents.
type DelimitedListBuilder struct {
	visitor *AstNodeVisitor

	leftBracket Piece

	elements []*ListElementPiece

	blanksAfter map[*ListElementPiece]struct{}

	rightBracket Piece

	mustSplit bool

	style ListStyle

	leadingComments []Piece

	commentsBeforeComma *CommentSequence
}

// NewDelimitedListBuilder is DelimitedListBuilder(visitor, style). The Dart
// default style is ListStyle().
func NewDelimitedListBuilder(visitor *AstNodeVisitor, style ListStyle) *DelimitedListBuilder {
	return &DelimitedListBuilder{
		visitor:             visitor,
		blanksAfter:         map[*ListElementPiece]struct{}{},
		style:               style,
		commentsBeforeComma: CommentSequenceEmpty,
	}
}

// Build is build(forceSplit:, blockShaped:); blockShaped defaults to true.
func (b *DelimitedListBuilder) Build(forceSplit, blockShaped bool) Piece {
	if len(b.elements) == 0 {
		return b.visitor.Pieces.Build(func() {
			if b.leftBracket != nil {
				b.visitor.Pieces.Add(b.leftBracket)
			}
			if b.rightBracket != nil {
				b.visitor.Pieces.Add(b.rightBracket)
			}
		}, nil, false)
	}

	lastNonCommentElement := -1
	for i := len(b.elements) - 1; i >= 0; i-- {
		if !b.elements[i].IsComment() {
			lastNonCommentElement = i
			break
		}
	}

	piece := NewListPiece(
		b.leftBracket,
		b.elements,
		b.blanksAfter,
		b.rightBracket,
		b.style,
		lastNonCommentElement,
		blockShaped,
	)
	if b.mustSplit || forceSplit {
		piece.Pin(StateSplit)
	}
	return piece
}

// LeftBracket adds the opening bracket to the built list.
func (b *DelimitedListBuilder) LeftBracket(bracket *scanner.Token) {
	b.AddLeftBracket(b.visitor.TokenPiece(bracket, false, false))
}

// AddLeftBracket adds the opening bracket piece to the built list.
func (b *DelimitedListBuilder) AddLeftBracket(piece Piece) {
	b.leftBracket = piece
}

// RightBracket is rightBracket(bracket, delimiter:, semicolon:). delimiter and
// semicolon may be nil.
func (b *DelimitedListBuilder) RightBracket(bracket, delimiter, semicolon *scanner.Token) {
	commentsBefore := b.visitor.Comments.TakeCommentsBefore(bracket)

	if delimiter != nil {
		commentsBefore = b.visitor.Comments.TakeCommentsBefore(delimiter).Concatenate(commentsBefore)
	}

	if semicolon != nil {
		commentsBefore = b.visitor.Comments.TakeCommentsBefore(semicolon).Concatenate(commentsBefore)
	}

	b.addComments(commentsBefore, false)

	b.rightBracket = b.visitor.Pieces.Build(func() {
		b.visitor.Pieces.Token(delimiter, false, false, false)
		b.visitor.Pieces.Token(bracket, false, false, false)
	}, nil, false)
}

// Add adds piece to the built list. Assumes there is no comma after it.
func (b *DelimitedListBuilder) Add(piece Piece) {
	b.elements = append(b.elements, NewListElementPiece(b.leadingComments, piece))
	b.leadingComments = nil
	b.commentsBeforeComma = CommentSequenceEmpty
}

// AddAll adds all of pieces to the built list.
func (b *DelimitedListBuilder) AddAll(pieces []Piece) {
	for _, piece := range pieces {
		b.Add(piece)
	}
}

// AddInnerBuilder adds the contents of inner to this outer builder.
func (b *DelimitedListBuilder) AddInnerBuilder(inner *DelimitedListBuilder, forceSplit bool) {
	b.Add(inner.Build(forceSplit, true))

	b.commentsBeforeComma = inner.commentsBeforeComma
}

// AddCommentsBefore writes any comments appearing before token to the list.
func (b *DelimitedListBuilder) AddCommentsBefore(token *scanner.Token) {
	commentsBeforeElement := b.visitor.Comments.TakeCommentsBefore(token)
	b.addComments(commentsBeforeElement, true)
}

// Visit adds element to the built list.
func (b *DelimitedListBuilder) Visit(element ast.Node) {
	b.AddCommentsBefore(FirstNonCommentToken(element))

	b.Add(b.visitor.NodePiece(element, false, NodeContextNone))

	nextToken := element.EndToken().Next
	if nextToken.Lexeme() == "," {
		b.commentsBeforeComma = b.visitor.Comments.TakeCommentsBefore(nextToken)
	}
}

// VisitAll visits a list of elements.
func (b *DelimitedListBuilder) VisitAll(elements []ast.Node, allowBlockArgument bool) {
	for i := 0; i < len(elements); i++ {
		b.Visit(elements[i])
	}

	if allowBlockArgument {
		b.setBlockArgument(elements)
	}
}

// LeftDelimiter inserts an inner left delimiter between two elements.
func (b *DelimitedListBuilder) LeftDelimiter(delimiter *scanner.Token) {
	b.commentsBeforeComma = b.commentsBeforeComma.Concatenate(
		b.visitor.Comments.TakeCommentsBefore(delimiter),
	)

	b.elements[len(b.elements)-1].SetDelimiter(delimiter.Lexeme())
}

func (b *DelimitedListBuilder) addComments(comments *CommentSequence, hasElementAfter bool) {
	if b.commentsBeforeComma.IsEmpty() &&
		comments.IsEmpty() &&
		comments.LinesBeforeNextToken() <= 1 {
		return
	}

	if b.commentsBeforeComma.RequiresNewline() || comments.RequiresNewline() {
		b.mustSplit = true
	}

	inlineComments, hangingComments, separateComments, leadingComments := b.splitCommaComments(comments, hasElementAfter)

	for i := 0; i < inlineComments.Len(); i++ {
		commentPiece := b.visitor.Pieces.CommentPiece(inlineComments.At(i), WhitespaceNone)
		b.elements[len(b.elements)-1].AddComment(commentPiece, true)
	}

	if !hangingComments.IsEmpty() {
		for i := 0; i < hangingComments.Len(); i++ {
			commentPiece := b.visitor.Pieces.CommentPiece(hangingComments.At(i), WhitespaceNone)
			b.elements[len(b.elements)-1].AddComment(commentPiece, false)
		}
	}

	wroteBlank := false
	// dart_style 3.1.6 and older preserved a blank line before separate comments
	// unconditionally instead of after them (#1644).
	if (sdkver.Before(3, 13, 0) || !hasElementAfter) &&
		len(b.elements) != 0 &&
		comments.LinesBeforeNextToken() > 1 {
		b.blanksAfter[b.elements[len(b.elements)-1]] = struct{}{}
		wroteBlank = true
	}

	for i := 0; i < separateComments.Len(); i++ {
		comment := separateComments.At(i)
		if separateComments.LinesBefore(i) > 1 && len(b.elements) != 0 {
			b.blanksAfter[b.elements[len(b.elements)-1]] = struct{}{}
			wroteBlank = true
		}

		commentPiece := b.visitor.Pieces.CommentPiece(comment, WhitespaceNone)
		b.elements = append(b.elements, NewListElementPieceComment(commentPiece))
	}

	if !wroteBlank &&
		!sdkver.Before(3, 13, 0) &&
		len(b.elements) != 0 &&
		comments.LinesBeforeNextToken() > 1 {
		b.blanksAfter[b.elements[len(b.elements)-1]] = struct{}{}
	}

	for i := 0; i < leadingComments.Len(); i++ {
		commentPiece := b.visitor.Pieces.CommentPiece(leadingComments.At(i), WhitespaceNone)
		b.leadingComments = append(b.leadingComments, commentPiece)
	}
}

// splitCommaComments returns the (inline, hanging, separate, leading) comment
// sequences.
func (b *DelimitedListBuilder) splitCommaComments(commentsBeforeElement *CommentSequence, hasElementAfter bool) (inline, hanging, separate, leading *CommentSequence) {
	if !hasElementAfter {
		b.commentsBeforeComma = b.commentsBeforeComma.Concatenate(commentsBeforeElement)
		commentsBeforeElement = CommentSequenceEmpty
	}

	if !commentsBeforeElement.IsEmpty() &&
		commentsBeforeElement.At(0).Type == CommentTypeLine &&
		commentsBeforeElement.LinesBefore(0) == 0 {
		hangingFirst, remaining := commentsBeforeElement.SplitAt(1)
		b.commentsBeforeComma = b.commentsBeforeComma.Concatenate(hangingFirst)
		commentsBeforeElement = remaining
	}

	inlineCommentCount := 0
	if len(b.elements) != 0 {
		for inlineCommentCount < b.commentsBeforeComma.Len() {
			if !b.commentsBeforeComma.IsHanging(inlineCommentCount) ||
				b.commentsBeforeComma.At(inlineCommentCount).Type != CommentTypeInlineBlock {
				break
			}

			inlineCommentCount++
		}
	}

	inlineComments, remainingCommentsBeforeComma := b.commentsBeforeComma.SplitAt(inlineCommentCount)

	hangingCommentCount := 0
	if len(b.elements) != 0 {
		for hangingCommentCount < remainingCommentsBeforeComma.Len() {
			if !remainingCommentsBeforeComma.IsHanging(hangingCommentCount) {
				break
			}

			hangingCommentCount++
		}
	}

	hangingComments, separateCommentsBeforeComma := remainingCommentsBeforeComma.SplitAt(hangingCommentCount)

	leadingCommentCount := 0
	if hasElementAfter && !commentsBeforeElement.IsEmpty() {
		for leadingCommentCount < commentsBeforeElement.Len() {
			commentIndex := commentsBeforeElement.Len() - leadingCommentCount - 1
			if !commentsBeforeElement.IsLeading(commentIndex) {
				break
			}

			leadingCommentCount++
		}
	}

	separateCommentsAfterComma, leadingComments := commentsBeforeElement.SplitAt(commentsBeforeElement.Len() - leadingCommentCount)

	separateComments := separateCommentsBeforeComma.Concatenate(separateCommentsAfterComma)

	return inlineComments, hangingComments, separateComments, leadingComments
}

func (b *DelimitedListBuilder) setBlockArgument(arguments []ast.Node) {
	candidateIndex := b.candidateBlockArgument(arguments)
	if candidateIndex == -1 {
		return
	}

	if _, ok := arguments[candidateIndex].(*ast.NamedArgument); ok {
		return
	}

	if candidateIndex < len(arguments)-2 {
		return
	}

	if _, named := arguments[0].(*ast.NamedArgument); candidateIndex == 1 &&
		BlockFormatTypeAstNode(arguments[1]) == BlockFormatFunction &&
		!named {
		firstArgumentFormatType := BlockFormatTypeAstNode(arguments[0])
		if firstArgumentFormatType == BlockFormatUnindentedAdjacentStrings ||
			firstArgumentFormatType == BlockFormatIndentedAdjacentStrings {
			b.elements[0].AllowNewlinesWhenUnsplit = true
			if firstArgumentFormatType == BlockFormatUnindentedAdjacentStrings {
				b.elements[0].IndentWhenBlockFormatted = true
			}

			b.elements[1].AllowNewlinesWhenUnsplit = true
			return
		}
	}

	b.elements[candidateIndex].AllowNewlinesWhenUnsplit = true
}

func (b *DelimitedListBuilder) candidateBlockArgument(arguments []ast.Node) int {
	functionIndex := -1
	collectionIndex := -1

	for i := 0; i < len(arguments); i++ {
		switch BlockFormatTypeAstNode(arguments[i]) {
		case BlockFormatFunction:
			if functionIndex >= 0 {
				functionIndex = -2
			} else {
				functionIndex = i
			}

		case BlockFormatCollection:
			if collectionIndex >= 0 {
				collectionIndex = -2
			} else {
				collectionIndex = i
			}

		case BlockFormatInvocation,
			BlockFormatIndentedAdjacentStrings,
			BlockFormatUnindentedAdjacentStrings,
			BlockFormatNone:
		}
	}

	if functionIndex >= 0 {
		return functionIndex
	}
	if collectionIndex >= 0 {
		return collectionIndex
	}

	return -1
}

func nodeListToNodes[E ast.Node](nodes []E) []ast.Node {
	result := make([]ast.Node, len(nodes))
	for i, n := range nodes {
		result[i] = n
	}
	return result
}
