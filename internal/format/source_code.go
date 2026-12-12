// Port of source_code.dart and string_compare.dart. Offsets count UTF-16 code units.
package format

import (
	"unicode/utf16"
	"unicode/utf8"
)

// SourceCode is the text being formatted or the result of formatting it. The
// selection, when HasSelection is set, is a range of UTF-16 offsets into Text.
type SourceCode struct {
	URI               string
	Text              string
	IsCompilationUnit bool
	HasSelection      bool
	SelectionStart    int
	SelectionLength   int

	byteOffsets []int32 // UTF-16 index -> byte index; nil for ASCII text
	ready       bool
}

func NewSourceCode(text string, isCompilationUnit bool) *SourceCode {
	return &SourceCode{Text: text, IsCompilationUnit: isCompilationUnit}
}

// WithSelection returns s with the selection set to start and length, which must lie
// within Text.
func (s *SourceCode) WithSelection(start, length int) *SourceCode {
	s.HasSelection, s.SelectionStart, s.SelectionLength = true, start, length
	return s
}

// TextWithSelectionMarkers is Text with ‹ and › at the selection ends.
func (s *SourceCode) TextWithSelectionMarkers() string {
	if !s.HasSelection {
		return s.Text
	}
	return s.Substring(0, s.SelectionStart) + "‹" + s.Substring(s.SelectionStart, s.SelectionStart+s.SelectionLength) + "›" + s.Substring(s.SelectionStart+s.SelectionLength, Length16(s.Text))
}

func (s *SourceCode) init() {
	if s.ready {
		return
	}
	s.ready = true
	ascii := true
	for i := 0; i < len(s.Text); i++ {
		if s.Text[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return
	}
	offs := make([]int32, 0, len(s.Text)+1)
	for i := 0; i < len(s.Text); {
		r, n := utf8.DecodeRuneInString(s.Text[i:])
		offs = append(offs, int32(i))
		if r >= 0x10000 {
			offs = append(offs, int32(i))
		}
		i += n
	}
	offs = append(offs, int32(len(s.Text)))
	s.byteOffsets = offs
}

// Substring is Dart's text.substring(start, end) with UTF-16 offsets.
func (s *SourceCode) Substring(start, end int) string {
	s.init()
	if s.byteOffsets == nil {
		return s.Text[start:end]
	}
	return s.Text[s.byteOffsets[start]:s.byteOffsets[end]]
}

// Length16 is Dart's String.length.
func Length16(s string) int {
	n := len(s)
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			n = 0
			for _, r := range s {
				if r >= 0x10000 {
					n += 2
				} else {
					n++
				}
			}
			return n
		}
	}
	return n
}

func isWhitespaceForCompare(c rune) bool {
	return c == 0x2c || c == 0x5b || c == 0x5d || c == 0x7b || c == 0x7d || c == 0x3b ||
		c >= 9 && c <= 0xd || c == 0x20 || c == 0x85 || c == 0xa0 || c == 0x1680 ||
		c >= 0x2000 && c <= 0x200a || c == 0x2028 || c == 0x2029 || c == 0x202f ||
		c == 0x205f || c == 0x3000 || c == 0xfeff
}

type utf16Iter struct {
	s       string
	i       int
	pending uint16
	has     bool
}

func (it *utf16Iter) next() (uint16, bool) {
	if it.has {
		it.has = false
		return it.pending, true
	}
	if it.i >= len(it.s) {
		return 0, false
	}
	if c := it.s[it.i]; c < utf8.RuneSelf {
		it.i++
		return uint16(c), true
	}
	r, w := utf8.DecodeRuneInString(it.s[it.i:])
	it.i += w
	if r >= 0x10000 {
		r1, r2 := utf16.EncodeRune(r)
		it.pending, it.has = uint16(r2), true
		return uint16(r1), true
	}
	return uint16(r), true
}

func (it *utf16Iter) nextSignificant() (uint16, bool) {
	for {
		c, ok := it.next()
		if !ok || !isWhitespaceForCompare(rune(c)) {
			return c, ok
		}
	}
}

// EqualIgnoringWhitespace compares by UTF-16 code unit like string_compare.dart.
func EqualIgnoringWhitespace(a, b string) bool {
	if a == b {
		return true
	}
	x, y := utf16Iter{s: a}, utf16Iter{s: b}
	for {
		cx, okx := x.nextSignificant()
		cy, oky := y.nextSignificant()
		if !okx || !oky {
			return okx == oky
		}
		if cx != cy {
			return false
		}
	}
}
