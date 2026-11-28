// Port of front_end/comment_writer.dart and comment_type.dart.
package format

import (
	"strings"
	"unicode"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

// CommentType is the kind of a comment (comment_type.dart).
type CommentType int

const (
	// CommentTypeDoc is a doc comment, either `///` or `/** */`.
	CommentTypeDoc CommentType = iota
	// CommentTypeLine is a `//` comment.
	CommentTypeLine
	// CommentTypeBlock is a `/* */` comment that is not inline.
	CommentTypeBlock
	// CommentTypeInlineBlock is a `/* */` comment that shares a line with code.
	CommentTypeInlineBlock
)

func (t CommentType) MayBeMultiline() bool { return t != CommentTypeLine }

// CommentWriter builds pieces from the comment tokens between meaningful
// tokens and tracks newlines between tokens and comments.
type CommentWriter struct {
	lineInfo *LineInfo

	// takenTokens are the tokens whose preceding comments have already been
	// taken by calls to TakeCommentsBefore.
	takenTokens map[*scanner.Token]struct{}
}

func NewCommentWriter(lineInfo *LineInfo) *CommentWriter {
	return &CommentWriter{lineInfo: lineInfo, takenTokens: map[*scanner.Token]struct{}{}}
}

// TakeCommentsBefore returns the comments that appear before token. The caller
// is required to write them.
func (w *CommentWriter) TakeCommentsBefore(token *scanner.Token) *CommentSequence {
	if _, ok := w.takenTokens[token]; ok {
		return CommentSequenceEmpty
	}
	w.takenTokens[token] = struct{}{}
	return w.commentsBefore(token)
}

// CommentsBefore returns the comments that appear before token.
func (w *CommentWriter) CommentsBefore(token *scanner.Token) *CommentSequence {
	if token.PrecedingComments() == nil {
		return CommentSequenceEmpty
	}

	if _, ok := w.takenTokens[token]; ok {
		return CommentSequenceEmpty
	}

	return w.commentsBefore(token)
}

func (w *CommentWriter) commentsBefore(token *scanner.Token) *CommentSequence {
	previousLine := w.endLine(token.Previous)
	tokenLine := w.startLine(token)

	if token.Previous.Type == scanner.TokenTypeScriptTag {
		previousLine = tokenLine
	}

	comments := &CommentSequence{linesBetween: []int{}, comments: []*SourceComment{}}
	for comment := token.PrecedingComments(); comment != nil; comment = comment.Next {
		commentLine := w.startLine(comment)

		text := trimDartWhitespace(comment.Lexeme())
		linesBefore := commentLine - previousLine
		flushLeft := w.startColumn(comment) == 1

		if strings.HasPrefix(text, "///") && !strings.HasPrefix(text, "////") {
			flushLeft = false

			if comment == token.PrecedingComments() {
				linesBefore = 2
			}
		}

		var typ CommentType
		if strings.HasPrefix(text, "///") && !strings.HasPrefix(text, "////") ||
			strings.HasPrefix(text, "/**") && text != "/**/" {
			typ = CommentTypeDoc
		} else if comment.Type == scanner.TokenTypeSingleLineComment {
			typ = CommentTypeLine
		} else if commentLine == previousLine || commentLine == tokenLine {
			typ = CommentTypeInlineBlock
		} else {
			typ = CommentTypeBlock
		}

		sourceComment := &SourceComment{
			Text:      text,
			Type:      typ,
			Offset:    comment.Offset,
			FlushLeft: flushLeft,
		}

		comments.add(linesBefore, sourceComment)

		previousLine = w.endLine(comment)
	}

	comments.setLinesBeforeNextToken(tokenLine - previousLine)
	return comments
}

// HasNewlineBetween is whether there are any newlines between from and to.
func (w *CommentWriter) HasNewlineBetween(from, to *scanner.Token) bool {
	return w.endLine(from) < w.startLine(to)
}

func (w *CommentWriter) startLine(token *scanner.Token) int {
	return w.lineInfo.GetLocation(token.Offset).LineNumber
}

func (w *CommentWriter) endLine(token *scanner.Token) int {
	return w.lineInfo.GetLocation(token.End()).LineNumber
}

func (w *CommentWriter) startColumn(token *scanner.Token) int {
	return w.lineInfo.GetLocation(token.Offset).ColumnNumber
}

// trimDartWhitespace is Dart's String.trim: Unicode whitespace plus U+FEFF.
func trimDartWhitespace(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF })
}

// SourceComment is a comment in the source, with a bit of information about
// the surrounding whitespace.
type SourceComment struct {
	// Text is the text of the comment, including `//`, `/*`, and `*/`.
	Text string

	Type CommentType

	// FlushLeft is whether this comment starts at column one in the source.
	FlushLeft bool

	// Offset is the UTF-16 offset in the original source of the comment start.
	Offset int
}

// RequiresNewline is whether this comment ends with a mandatory newline.
func (c *SourceComment) RequiresNewline() bool { return c.Type != CommentTypeInlineBlock }

// CommentSequence is a list of source code comments and the number of newlines
// between them, as well as before the first comment and after the last.
type CommentSequence struct {
	// linesBetween is always one element longer than comments.
	linesBetween []int
	comments     []*SourceComment
}

// CommentSequenceEmpty is the shared empty sequence. It must not be modified.
var CommentSequenceEmpty = &CommentSequence{linesBetween: []int{0}, comments: []*SourceComment{}}

// RequiresNewline is whether this sequence contains any comments that require
// a newline.
func (s *CommentSequence) RequiresNewline() bool {
	for _, comment := range s.comments {
		if comment.RequiresNewline() {
			return true
		}
	}
	return false
}

// LinesBefore is the number of newlines between the comment at commentIndex
// and the preceding comment or token.
func (s *CommentSequence) LinesBefore(commentIndex int) int { return s.linesBetween[commentIndex] }

// LinesAfter is the number of newlines between the comment at commentIndex
// and the following comment or token.
func (s *CommentSequence) LinesAfter(commentIndex int) int { return s.linesBetween[commentIndex+1] }

// IsHanging is whether the comment at commentIndex should be attached to the
// preceding token.
func (s *CommentSequence) IsHanging(commentIndex int) bool {
	if s.LinesBefore(commentIndex) != 0 {
		return false
	}

	typ := s.comments[commentIndex].Type
	return typ == CommentTypeInlineBlock || typ == CommentTypeLine
}

// IsLeading is whether the comment at commentIndex should be attached to the
// following token.
func (s *CommentSequence) IsLeading(commentIndex int) bool {
	if s.LinesAfter(commentIndex) > 0 {
		return false
	}

	return s.comments[commentIndex].Type == CommentTypeInlineBlock
}

// LinesBeforeNextToken is the number of newlines between the last comment and
// the next token.
func (s *CommentSequence) LinesBeforeNextToken() int {
	return s.linesBetween[len(s.linesBetween)-1]
}

// ContainsBlankLine is whether there are any blank lines before or after any
// of the comments in this sequence in the original source code.
func (s *CommentSequence) ContainsBlankLine() bool {
	for i := 0; i < s.Len(); i++ {
		if s.LinesBefore(i) > 1 {
			return true
		}
	}

	return s.LinesBeforeNextToken() > 1
}

// Len is the number of comments in the sequence.
func (s *CommentSequence) Len() int { return len(s.comments) }

// IsEmpty is whether the sequence has no comments.
func (s *CommentSequence) IsEmpty() bool { return len(s.comments) == 0 }

// At is the comment at index.
func (s *CommentSequence) At(index int) *SourceComment { return s.comments[index] }

func (s *CommentSequence) add(linesBefore int, comment *SourceComment) {
	s.linesBetween = append(s.linesBetween, linesBefore)
	s.comments = append(s.comments, comment)
}

func (s *CommentSequence) setLinesBeforeNextToken(linesAfter int) {
	s.linesBetween = append(s.linesBetween, linesAfter)
}

// Concatenate creates a new sequence that is s followed by other. Sums the
// trailing newline of the left sequence and the leading newline of the right.
func (s *CommentSequence) Concatenate(other *CommentSequence) *CommentSequence {
	if s.IsEmpty() {
		return other
	}
	if other.IsEmpty() {
		return s
	}

	var linesBetween []int
	for i := 0; i < len(s.linesBetween)-1; i++ {
		linesBetween = append(linesBetween, s.linesBetween[i])
	}
	linesBetween = append(linesBetween, s.linesBetween[len(s.linesBetween)-1]+other.linesBetween[0])
	for i := 1; i < len(other.linesBetween); i++ {
		linesBetween = append(linesBetween, other.linesBetween[i])
	}

	comments := make([]*SourceComment, 0, len(s.comments)+len(other.comments))
	comments = append(comments, s.comments...)
	comments = append(comments, other.comments...)

	return &CommentSequence{linesBetween: linesBetween, comments: comments}
}

// SplitAt splits this sequence into two subsequences where index is the number
// of comments in the first returned sequence. The newline count right at the
// split point goes to the first sequence and the second gets an initial count
// of zero.
func (s *CommentSequence) SplitAt(index int) (*CommentSequence, *CommentSequence) {
	if index == 0 {
		return CommentSequenceEmpty, s
	}
	if index == s.Len() {
		return s, CommentSequenceEmpty
	}

	first := &CommentSequence{
		linesBetween: append([]int(nil), s.linesBetween[0:index+1]...),
		comments:     append([]*SourceComment(nil), s.comments[0:index]...),
	}
	second := &CommentSequence{
		linesBetween: append([]int{0}, s.linesBetween[index+1:]...),
		comments:     append([]*SourceComment(nil), s.comments[index:]...),
	}
	return first, second
}
