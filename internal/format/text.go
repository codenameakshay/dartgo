// Port of piece/text.dart.
package format

// TextPiece is the shared base of CodePiece and CommentPiece. It is not a
// Piece by itself: the subclasses supply Format and ForEachChild.
type TextPiece struct {
	PieceBase
	Lines     []string
	firstLine [1]string
	IsSoft    bool

	// selStart and selEnd are the UTF-16 offsets from the beginning of the text where
	// the selection starts and ends, or -1 when it does not do so within this piece.
	selStart, selEnd int
}

func (t *TextPiece) initText(soft bool) {
	t.Lines = t.firstLine[:1]
	t.IsSoft = soft
	t.selStart = -1
	t.selEnd = -1
}

// appendSelection is Append that notes where selection markers (offsets into text, or
// -1) fall.
func (t *TextPiece) appendSelection(text string, multiline bool, selStart, selEnd int) {
	if selStart >= 0 {
		t.selStart = t.adjustSelection(selStart)
	}
	if selEnd >= 0 {
		t.selEnd = t.adjustSelection(selEnd)
	}
	t.Append(text, multiline)
}

func (t *TextPiece) adjustSelection(offset int) int {
	for _, line := range t.Lines {
		offset += Length16(line)
	}
	return offset
}

func (t *TextPiece) formatSelection(writer *CodeWriter) {
	if t.selStart >= 0 {
		writer.StartSelection(t.selStart)
	}
	if t.selEnd >= 0 {
		writer.EndSelection(t.selEnd)
	}
}

// Append is append(text, multiline: multiline).
func (t *TextPiece) Append(text string, multiline bool) {
	if !multiline {
		if t.Lines[len(t.Lines)-1] == "" {
			t.Lines[len(t.Lines)-1] = text
		} else {
			t.Lines[len(t.Lines)-1] += text
		}
		return
	}
	start := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c != '\n' && c != '\r' {
			continue
		}
		if part := text[start:i]; part != "" {
			if t.Lines[len(t.Lines)-1] == "" {
				t.Lines[len(t.Lines)-1] = part
			} else {
				t.Lines[len(t.Lines)-1] += part
			}
		}
		if c == '\r' && i+1 < len(text) && text[i+1] == '\n' {
			i++
		}
		t.Lines = append(t.Lines, "")
		start = i + 1
	}
	if part := text[start:]; part != "" {
		if t.Lines[len(t.Lines)-1] == "" {
			t.Lines[len(t.Lines)-1] = part
		} else {
			t.Lines[len(t.Lines)-1] += part
		}
	}
}

func (t *TextPiece) formatLines(writer *CodeWriter, soft bool) {
	if len(t.Lines) > 1 {
		writer.SetShapeMode(ShapeModeBeforeHeadline)
	}

	writer.Write(t.Lines[0], soft)

	if len(t.Lines) > 1 {
		writer.SetShapeMode(ShapeModeAfterHeadline)
	}

	for i := 1; i < len(t.Lines); i++ {
		writer.Newline(false, true)
		writer.Write(t.Lines[i], soft)
	}
}

func (t *TextPiece) CalculateContainsHardNewline() bool { return len(t.Lines) > 1 }

func (t *TextPiece) CalculateTotalCharacters() int {
	if t.IsSoft {
		return 0
	}

	total := 0
	for _, line := range t.Lines {
		total += Length16(line)
	}
	return total
}

// CodePiece is the TextPiece for non-comment source code that may have
// comments attached to it.
type CodePiece struct {
	TextPiece
	LeadingComments []Piece
	HangingComments []Piece
}

func NewCodePiece(leadingComments []Piece, soft bool) *CodePiece {
	p := &CodePiece{LeadingComments: leadingComments}
	p.initText(soft)
	p.Init(p)
	return p
}

func (p *CodePiece) AddHangingComment(comment Piece) {
	p.HangingComments = append(p.HangingComments, comment)
}

func (p *CodePiece) Format(writer *CodeWriter, state State) {
	p.formatSelection(writer)

	if len(p.LeadingComments) > 0 {
		writer.Newline(false, false)

		for _, comment := range p.LeadingComments {
			writer.Format(comment, false)
		}
	}

	p.formatLines(writer, p.IsSoft)

	for _, comment := range p.HangingComments {
		writer.Space()
		writer.Format(comment, false)
	}
}

func (p *CodePiece) ForEachChild(callback func(Piece)) {
	for _, c := range p.LeadingComments {
		callback(c)
	}
	for _, c := range p.HangingComments {
		callback(c)
	}
}

// CommentPiece is a TextPiece for a source code comment and the whitespace
// after it, if any.
type CommentPiece struct {
	TextPiece
	TrailingWhitespace Whitespace
}

func NewCommentPiece(trailingWhitespace Whitespace, soft bool) *CommentPiece {
	p := &CommentPiece{TrailingWhitespace: trailingWhitespace}
	p.initText(soft)
	p.Init(p)
	return p
}

func (p *CommentPiece) Format(writer *CodeWriter, state State) {
	p.formatSelection(writer)
	p.formatLines(writer, true)
	writer.Whitespace(p.TrailingWhitespace, false)
}

func (p *CommentPiece) CalculateContainsHardNewline() bool {
	return p.TrailingWhitespace.HasNewline() || p.TextPiece.CalculateContainsHardNewline()
}

func (p *CommentPiece) ForEachChild(callback func(Piece)) {}

// EnableFormattingCommentPiece is the piece for the special
// `// dart format off` and `// dart format on` comments.
type EnableFormattingCommentPiece struct {
	CommentPiece
	Enabled      bool
	SourceOffset int
}

func NewEnableFormattingCommentPiece(sourceOffset int, trailingWhitespace Whitespace, soft bool, enable bool) *EnableFormattingCommentPiece {
	p := &EnableFormattingCommentPiece{
		CommentPiece: CommentPiece{TrailingWhitespace: trailingWhitespace},
		Enabled:      enable,
		SourceOffset: sourceOffset,
	}
	p.initText(soft)
	p.Init(p)
	return p
}

func (p *EnableFormattingCommentPiece) Format(writer *CodeWriter, state State) {
	p.CommentPiece.Format(writer, state)
	writer.SetFormattingEnabled(p.Enabled, p.SourceOffset)
}

// SpacePiece writes a single space.
type SpacePiece struct{ PieceBase }

func NewSpacePiece() *SpacePiece {
	p := &SpacePiece{}
	p.Init(p)
	return p
}

func (p *SpacePiece) ForEachChild(callback func(Piece))      {}
func (p *SpacePiece) Format(writer *CodeWriter, state State) { writer.Space() }
func (p *SpacePiece) CalculateContainsHardNewline() bool     { return false }
func (p *SpacePiece) CalculateTotalCharacters() int          { return 1 }

// NewlinePiece writes a single newline.
type NewlinePiece struct{ PieceBase }

func NewNewlinePiece() *NewlinePiece {
	p := &NewlinePiece{}
	p.Init(p)
	return p
}

func (p *NewlinePiece) ForEachChild(callback func(Piece))      {}
func (p *NewlinePiece) Format(writer *CodeWriter, state State) { writer.Newline(false, false) }
func (p *NewlinePiece) CalculateContainsHardNewline() bool     { return true }
func (p *NewlinePiece) CalculateTotalCharacters() int          { return 0 }
