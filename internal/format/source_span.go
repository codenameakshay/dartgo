// Port of what dart_style uses of package:source_span: SourceSpan.message for one span
// of a file, without color. Text and offsets are in UTF-16 code units.
package format

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

// spanMessage is SourceSpan.message for the text from start to end in source.
func spanMessage(source []uint16, uri string, start, end int, message string) string {
	lineStarts := []int{0}
	for i, c := range source {
		if c == '\n' || c == '\r' && (i+1 == len(source) || source[i+1] != '\n') {
			lineStarts = append(lineStarts, i+1)
		}
	}
	location := func(offset int) spanLocation {
		line, found := slices.BinarySearch(lineStarts, offset)
		if !found {
			line--
		}
		return spanLocation{line, offset - lineStarts[line]}
	}
	span := contextSpan{start: location(start), end: location(end), text: source[start:end]}

	// The context is the full lines that the span is on.
	contextEnd := len(source)
	if last := span.end.line == len(lineStarts)-1; span.end.column == 0 && span.end.line != 0 && start != end {
		// The span covers the previous newline, so do not include the line after it.
		contextEnd = end
	} else if !last {
		contextEnd = lineStarts[span.end.line+1]
	}
	span.context = source[lineStarts[span.start.line]:contextEnd]

	var b strings.Builder
	fmt.Fprintf(&b, "line %d, column %d", span.start.line+1, span.start.column+1)
	if uri != "" {
		fmt.Fprintf(&b, " of %s", uri)
	}
	fmt.Fprintf(&b, ": %s\n", message)
	newSpanHighlighter(span.normalize()).highlight(&b)
	return b.String()
}

// spanLocation is a 0-based line and column.
type spanLocation struct{ line, column int }

// contextSpan is a SourceSpanWithContext.
type contextSpan struct {
	start, end    spanLocation
	text, context []uint16
}

func (s contextSpan) isMultiline() bool { return s.start.line != s.end.line }

// normalize makes the span easier to highlight, like the constructor of _Highlight.
func (s contextSpan) normalize() contextSpan {
	// _normalizeContext: make sure that the context contains the text at the column.
	if s.lineStart() < 0 {
		s = contextSpan{
			end:     spanLocation{countUnits(s.text, '\n'), lastLineLength(s.text)},
			text:    s.text,
			context: s.text,
		}
	}

	// _normalizeNewlines: replace Windows-style newlines.
	if hasCRLF(s.text) {
		s.text, s.context = withoutCRLF(s.text), withoutCRLF(s.context)
	}

	// _normalizeTrailingNewline: remove a trailing newline from the context.
	if hasSuffixUnits(s.context, "\n") && !hasSuffixUnits(s.text, "\n\n") {
		context := s.context[:len(s.context)-1]
		if hasSuffixUnits(s.text, "\n") && s.lineStart()+s.start.column+len(s.text) == len(s.context) {
			s.text = s.text[:len(s.text)-1]
			if len(s.text) == 0 {
				s.end = s.start
			} else {
				s.end = spanLocation{s.end.line - 1, lastLineLength(context)}
			}
		}
		s.context = context
	}

	// _normalizeEndOfLine: end at the end of a line instead of the start of the next.
	if s.end.column == 0 && s.isMultiline() {
		s.text = s.text[:len(s.text)-1]
		s.end = spanLocation{s.end.line - 1, len(s.text) - lastIndexUnit(s.text, '\n') - 1}
		if hasSuffixUnits(s.context, "\n") {
			s.context = s.context[:len(s.context)-1]
		}
	}
	return s
}

// lineStart is findLineStart: where the line with the text starts in the context, or -1.
func (s contextSpan) lineStart() int {
	column := s.start.column
	// If the text is empty, find the first line that has at least column characters.
	if len(s.text) == 0 {
		beginningOfLine := 0
		for {
			index := slices.Index(s.context[beginningOfLine:], '\n')
			if index < 0 {
				if len(s.context)-beginningOfLine >= column {
					return beginningOfLine
				}
				return -1
			}
			if index >= column {
				return beginningOfLine
			}
			beginningOfLine += index + 1
		}
	}

	for index := 0; index+len(s.text) <= len(s.context); index++ {
		if !slices.Equal(s.context[index:index+len(s.text)], s.text) {
			continue
		}
		// Look before index in case the text starts with a newline.
		if lineStart := lastIndexUnit(s.context[:index], '\n') + 1; index-lineStart == column {
			return lineStart
		}
	}
	return -1
}

// lastLineLength is the length of the last line in text, whether or not it ends in a
// newline.
func lastLineLength(text []uint16) int {
	if hasSuffixUnits(text, "\n") {
		text = text[:len(text)-1]
	}
	return len(text) - lastIndexUnit(text, '\n') - 1
}

func lastIndexUnit(text []uint16, unit uint16) int {
	for i := len(text) - 1; i >= 0; i-- {
		if text[i] == unit {
			return i
		}
	}
	return -1
}

func countUnits(text []uint16, unit uint16) int {
	count := 0
	for _, c := range text {
		if c == unit {
			count++
		}
	}
	return count
}

// hasSuffixUnits is whether text ends with suffix, which must be ASCII.
func hasSuffixUnits(text []uint16, suffix string) bool {
	if len(text) < len(suffix) {
		return false
	}
	for i, c := range text[len(text)-len(suffix):] {
		if c != uint16(suffix[i]) {
			return false
		}
	}
	return true
}

func hasCRLF(text []uint16) bool {
	for i := 1; i < len(text); i++ {
		if text[i-1] == '\r' && text[i] == '\n' {
			return true
		}
	}
	return false
}

func withoutCRLF(text []uint16) []uint16 {
	out := make([]uint16, 0, len(text))
	for i, c := range text {
		if c != '\r' || i+1 == len(text) || text[i+1] != '\n' {
			out = append(out, c)
		}
	}
	return out
}

// spanHighlighter is a Highlighter for one span.
type spanHighlighter struct {
	span contextSpan

	// lines are the lines of the context, and firstLine is the number of the first one.
	lines     [][]uint16
	firstLine int

	// padding is the number of characters before the bar in the sidebar.
	padding int

	// inColumn is whether the column for multiline spans has the span.
	inColumn bool
}

func newSpanHighlighter(span contextSpan) *spanHighlighter {
	h := &spanHighlighter{span: span}
	h.firstLine = span.start.line - countUnits(span.context[:span.lineStart()], '\n')
	rest := span.context
	for {
		i := slices.Index(rest, '\n')
		if i < 0 {
			break
		}
		h.lines = append(h.lines, rest[:i])
		rest = rest[i+1:]
	}
	h.lines = append(h.lines, rest)
	h.padding = 1 + len(strconv.Itoa(h.firstLine+len(h.lines)))
	return h
}

// highlight writes the lines with the span marked.
func (h *spanHighlighter) highlight(b *strings.Builder) {
	h.writeSidebar(b, "", "╷")
	b.WriteByte('\n')

	for i, line := range h.lines {
		number := h.firstLine + i
		isStart, isEnd := number == h.span.start.line, number == h.span.end.line

		// If a highlight covers the entire first line other than initial
		// whitespace, don't bother pointing out exactly where it begins.
		if h.span.isMultiline() && isStart && isOnlyWhitespace(line[:h.span.start.column]) {
			h.inColumn = true
		}

		h.writeSidebar(b, strconv.Itoa(number+1), "│")
		b.WriteByte(' ')
		if h.span.isMultiline() {
			switch {
			case !h.inColumn:
				b.WriteByte(' ')
			case isStart:
				b.WriteString("┌")
			case isEnd && h.span.end.column == len(line):
				b.WriteString("└")
			default:
				b.WriteString("│")
			}
			b.WriteByte(' ')
		}
		b.WriteString(expandTabs(line))
		b.WriteByte('\n')

		h.writeIndicator(b, line, isStart, isEnd)
	}

	h.writeSidebar(b, "", "╵")
}

const spacesPerTab = 4

// writeIndicator writes where the span starts, ends, or both below line.
func (h *spanHighlighter) writeIndicator(b *strings.Builder, line []uint16, isStart, isEnd bool) {
	start, end := h.span.start.column, h.span.end.column
	switch {
	case !h.span.isMultiline():
		if !isStart {
			return
		}
		// Account for any tabs that were converted to spaces.
		tabsBefore, tabsInside := countUnits(line[:start], '\t'), countUnits(line[start:end], '\t')
		start += tabsBefore * (spacesPerTab - 1)
		end += (tabsBefore + tabsInside) * (spacesPerTab - 1)
		h.writeSidebar(b, "", "│")
		b.WriteString(" " + strings.Repeat(" ", start) + strings.Repeat("^", max(end-start, 1)) + "\n")
	case isStart:
		if h.inColumn {
			return
		}
		h.inColumn = true
		h.writeSidebar(b, "", "│")
		b.WriteString(" ┌")
		writeArrow(b, start, line[:start])
	case isEnd:
		h.inColumn = false
		if end == len(line) {
			return
		}
		h.writeSidebar(b, "", "│")
		b.WriteString(" └")
		column := max(end-1, 0)
		writeArrow(b, column, line[:column+1])
	}
}

// writeArrow writes an arrow pointing to column. before is the text whose tabs move it.
func writeArrow(b *strings.Builder, column int, before []uint16) {
	b.WriteString(strings.Repeat("─", 1+column+countUnits(before, '\t')*(spacesPerTab-1)) + "^\n")
}

// writeSidebar writes text and end, the character after the line numbers.
func (h *spanHighlighter) writeSidebar(b *strings.Builder, text, end string) {
	b.WriteString(text + strings.Repeat(" ", h.padding-len(text)) + end)
}

func isOnlyWhitespace(text []uint16) bool {
	for _, c := range text {
		if c != ' ' && c != '\t' {
			return false
		}
	}
	return true
}

func expandTabs(text []uint16) string {
	return strings.ReplaceAll(string(utf16.Decode(text)), "\t", strings.Repeat(" ", spacesPerTab))
}
