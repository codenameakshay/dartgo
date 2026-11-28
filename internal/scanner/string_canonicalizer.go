// Port of the decoding half of string_canonicalizer.dart. Strings are not
// canonicalized: nothing observes identity of lexemes.

package scanner

import "strings"

const unicodeReplacementCharacter = 0xFFFD

// decodeString decodes data[start:end] like Dart's decodeString and returns the
// result with its length in UTF-16 code units. A string flagged ASCII is read
// as Latin-1 (String.fromCharCodes), anything else as malformed-tolerant UTF-8.
func decodeString(data string, start, end int, isAscii bool, keepBOM bool) (string, int) {
	s := data[start:end]
	if isAscii {
		for i := 0; i < len(s); i++ {
			if s[i] >= 0x80 {
				var b strings.Builder
				for j := 0; j < len(s); j++ {
					b.WriteRune(rune(s[j]))
				}
				return b.String(), len(s)
			}
		}
		return s, len(s)
	}
	return decodeUtf8Allowing(s, keepBOM)
}

func utf16Length(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// utf8DecodedLength is the UTF-16 length of utf8.decode(s, allowMalformed: true).
func utf8DecodedLength(s string, keepBOM bool) int {
	_, n := decodeUtf8Allowing(s, keepBOM)
	return n
}

// decodeUtf8Allowing follows Dart's Utf8Decoder(allowMalformed: true): one
// U+FFFD per maximal ill-formed subpart, and a leading BOM is dropped.
func decodeUtf8Allowing(s string, keepBOM bool) (string, int) {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return s, len(s)
	}
	var b strings.Builder
	b.Grow(len(s))
	n16 := 0
	i := 0
	if !keepBOM && len(s) >= 3 && s[0] == 0xEF && s[1] == 0xBB && s[2] == 0xBF {
		i = 3
	}
	for i < len(s) {
		c := s[i]
		if c < 0x80 {
			b.WriteByte(c)
			n16++
			i++
			continue
		}
		need := 0
		lo, hi := byte(0x80), byte(0xBF)
		switch {
		case c >= 0xC2 && c <= 0xDF:
			need = 1
		case c >= 0xE0 && c <= 0xEF:
			need = 2
			if c == 0xE0 {
				lo = 0xA0
			} else if c == 0xED {
				hi = 0x9F
			}
		case c >= 0xF0 && c <= 0xF4:
			need = 3
			if c == 0xF0 {
				lo = 0x90
			} else if c == 0xF4 {
				hi = 0x8F
			}
		default:
			b.WriteString("�")
			n16++
			i++
			continue
		}
		j := i + 1
		ok := true
		for k := 0; k < need; k++ {
			if j >= len(s) || s[j] < lo || s[j] > hi {
				ok = false
				break
			}
			lo, hi = 0x80, 0xBF
			j++
		}
		if !ok {
			b.WriteString("�")
			n16++
			i = j
			continue
		}
		b.WriteString(s[i:j])
		if need == 3 {
			n16 += 2
		} else {
			n16++
		}
		i = j
	}
	return b.String(), n16
}
