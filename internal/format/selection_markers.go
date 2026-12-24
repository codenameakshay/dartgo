// The selection tracking that piece_writer.dart and short/source_visitor.dart share.
package format

// selectionMarkers finds the text that the selection markers of a source belong to.
type selectionMarkers struct {
	source *SourceCode

	// passedSelectionStart and passedSelectionEnd record that the markers have been
	// placed in some text, even if they lie between two tokens in the input.
	passedSelectionStart, passedSelectionEnd bool
	selectionEnd                             int // end of the selection without trailing whitespace; -1 until needed
}

func newSelectionMarkers(source *SourceCode) selectionMarkers {
	return selectionMarkers{source: source, selectionEnd: -1}
}

// within returns where the selection starts and ends in the text of length at offset, or
// -1. Each marker is returned once.
func (w *selectionMarkers) within(offset, length int) (start, end int) {
	if !w.source.HasSelection {
		return -1, -1
	}
	return w.findSelectionStartWithin(offset, length), w.findSelectionEndWithin(offset, length)
}

func (w *selectionMarkers) findSelectionStartWithin(position, length int) int {
	if w.passedSelectionStart {
		return -1
	}
	relativeStart := w.source.SelectionStart - position
	// Push a start in the whitespace before this text to the beginning of the text.
	relativeStart = max(relativeStart, 0)
	// A start right at the end of the token belongs to the next token, which moves it
	// past any whitespace in between.
	if relativeStart >= length {
		return -1
	}
	w.passedSelectionStart = true
	return relativeStart
}

func (w *selectionMarkers) findSelectionEndWithin(position, length int) int {
	if w.passedSelectionEnd {
		return -1
	}
	if w.selectionEnd < 0 {
		w.selectionEnd = w.findSelectionEnd()
	}
	relativeEnd := max(w.selectionEnd-position, 0)
	// Unlike the start, an end right at the end of this text is reached here, so it is
	// pulled tight to the text instead of pushed past the whitespace.
	if relativeEnd > length {
		return -1
	}
	// A selection entirely in whitespace between two tokens would end before it
	// starts: push the end to the next token where the start also goes.
	if relativeEnd == length && w.selectionEnd == w.source.SelectionStart {
		return -1
	}
	w.passedSelectionEnd = true
	return relativeEnd
}

// findSelectionEnd is the end of the selection with trailing whitespace removed.
func (w *selectionMarkers) findSelectionEnd() int {
	start := w.source.SelectionStart
	end := start + w.source.SelectionLength
	if end == Length16(w.source.Text) {
		return end
	}
	for end > start {
		c := w.source.Substring(end-1, end)
		if c != " " && c != "\t" && c != "\n" && c != "\r" {
			break
		}
		end--
	}
	return end
}
