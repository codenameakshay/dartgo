// Port of source_code.dart and string_compare.dart. Offsets count UTF-16 code units.
package format

import (
	"unicode/utf16"
	"unicode/utf8"
)

// SourceCode is the text being formatted. Selections are not supported.
type SourceCode struct {
	URI               string
	Text              string
	IsCompilationUnit bool

	byteOffsets []int32 // UTF-16 index -> byte index; nil for ASCII text
	ready       bool
}

func NewSourceCode(text string, isCompilationUnit bool) *SourceCode {
	return &SourceCode{Text: text, IsCompilationUnit: isCompilationUnit}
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

// EqualIgnoringWhitespace compares by UTF-16 code unit like string_compare.dart.
func EqualIgnoringWhitespace(a, b string) bool {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	i, j := 0, 0
	for {
		for i < len(x) && isWhitespaceForCompare(rune(x[i])) {
			i++
		}
		for j < len(y) && isWhitespaceForCompare(rune(y[j])) {
			j++
		}
		if i >= len(x) || j >= len(y) {
			return (i >= len(x)) == (j >= len(y))
		}
		if x[i] != y[j] {
			return false
		}
		i++
		j++
	}
}
