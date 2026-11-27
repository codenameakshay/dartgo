// Port of utf8_bytes_scanner.dart.

package scanner

// Utf8BytesScanner scans UTF-8 encoded bytes and creates tokens that point to
// substrings. The bytes are held as a string so that tokens can slice them.
type Utf8BytesScanner struct {
	AbstractScanner

	bytes               string
	bytesLengthMinusOne int

	// byteOffset points to the offset of the last byte returned by Advance.
	//
	// After CurrentAsUnicode, byteOffset points to the last byte that is part of
	// the (unicode or ASCII) character. That way, Advance can always increase
	// the byte offset by 1.
	byteOffset int

	// scanSlack is the number of bytes of the current unicode character
	// before the last one: ScanOffset must return the index where the current
	// character starts. For example, if bytes 7,8,9 encode one character,
	// byteOffset is 9 (after CurrentAsUnicode) and scanSlack is 2.
	scanSlack int

	// scanSlackOffset is the byteOffset for which scanSlack is valid.
	scanSlackOffset int

	// utf8Slack is the difference between the number of bytes and the number of
	// corresponding string characters, up to the current byteOffset.
	utf8Slack int

	lastUnicodeOffset int

	// stringOffsetSlackOffset remembers the byte offset of the last character
	// decoded with nextCodePoint that used two code units in UTF-16. For
	// example, '\u{1d11e}' uses 4 bytes in UTF-8 and two code units in UTF-16;
	// utf8Slack is then 2, and after nextCodePoint byteOffset points to the last
	// of the 4 bytes. StringOffset should return the offset of the first one,
	// which is one position more left than utf8Slack.
	stringOffsetSlackOffset int
}

func NewUtf8BytesScanner(bytes string, configuration *ScannerConfiguration, includeComments bool, languageVersionChanged LanguageVersionChanged, allowLazyStrings bool) *Utf8BytesScanner {
	s := &Utf8BytesScanner{
		AbstractScanner:         newAbstractScanner(configuration, includeComments, languageVersionChanged, len(bytes), allowLazyStrings),
		bytes:                   bytes,
		bytesLengthMinusOne:     len(bytes) - 1,
		byteOffset:              -1,
		scanSlackOffset:         -1,
		lastUnicodeOffset:       -1,
		stringOffsetSlackOffset: -2,
	}
	// Skip a leading BOM.
	if s.containsBomAt(0) {
		s.byteOffset += 3
		s.utf8Slack += 3
	}
	return s
}

func (s *Utf8BytesScanner) CreateRecoveryOptionScanner() *Utf8BytesScanner {
	return &Utf8BytesScanner{
		AbstractScanner:         newRecoveryOptionAbstractScanner(&s.AbstractScanner),
		bytes:                   s.bytes,
		bytesLengthMinusOne:     s.bytesLengthMinusOne,
		byteOffset:              s.byteOffset,
		scanSlack:               s.scanSlack,
		scanSlackOffset:         s.scanSlackOffset,
		utf8Slack:               s.utf8Slack,
		lastUnicodeOffset:       -1,
		stringOffsetSlackOffset: -2,
	}
}

func (s *Utf8BytesScanner) containsBomAt(offset int) bool {
	return offset+2 < len(s.bytes) &&
		s.bytes[offset] == 0xEF &&
		s.bytes[offset+1] == 0xBB &&
		s.bytes[offset+2] == 0xBF
}

// ScanOffset returns the byte offset of the first byte that belongs to the
// current character.
func (s *Utf8BytesScanner) ScanOffset() int {
	if s.byteOffset == s.scanSlackOffset {
		return s.byteOffset - s.scanSlack
	}
	return s.byteOffset
}

func (s *Utf8BytesScanner) Advance() int {
	// Always increment so byteOffset goes past the end.
	s.byteOffset++
	if s.byteOffset > s.bytesLengthMinusOne {
		return C_EOF
	}
	return int(s.bytes[s.byteOffset])
}

// Current returns the latest response from Advance, or $EOF if Advance has not
// been called yet.
func (s *Utf8BytesScanner) Current() int {
	if s.byteOffset < 0 || s.byteOffset > s.bytesLengthMinusOne {
		return C_EOF
	}
	return int(s.bytes[s.byteOffset])
}

func (s *Utf8BytesScanner) PassIdentifierCharAllowDollar() int {
	for {
		next := s.Advance()
		if next == C_EOF || !isIdentifierCharAllowDollarTableLookup(next) {
			return next
		}
	}
}

// ScanUntilLineEnd scans until line end (or eof). It returns true if the
// skipped data is ASCII only.
func (s *Utf8BytesScanner) ScanUntilLineEnd() bool {
	nonAsciiCount := 0
	for {
		next := s.Advance()
		if C_LF == next || C_CR == next || C_EOF == next {
			return nonAsciiCount&128 == 0
		}
		nonAsciiCount |= next
	}
}

// SkipSpaces skips past spaces and returns the latest character that is not a
// space.
func (s *Utf8BytesScanner) SkipSpaces() int {
	next := s.Advance()
	for next == C_SPACE {
		next = s.Advance()
	}
	return next
}

func (s *Utf8BytesScanner) Peek() int {
	next := s.byteOffset + 1
	if next > s.bytesLengthMinusOne {
		return C_EOF
	}
	return int(s.bytes[next])
}

// nextCodePoint returns the unicode code point starting at the byte offset
// startOffset with the byte nextByte.
func (s *Utf8BytesScanner) nextCodePoint(startOffset int, nextByte int) int {
	codePoint := s.decodeUtf8CodePoint(nextByte)
	extraBytesRead := s.byteOffset - startOffset

	if codePoint < 0x10000 {
		s.utf8Slack += extraBytesRead
		s.scanSlack = extraBytesRead
		s.scanSlackOffset = s.byteOffset
		return codePoint
	}

	// UTF-16 string has a surrogate pair (i.e. 2 "characters").
	s.utf8Slack += extraBytesRead - 1
	s.scanSlack = extraBytesRead
	s.scanSlackOffset = s.byteOffset
	s.stringOffsetSlackOffset = s.byteOffset
	return codePoint
}

// decodeUtf8CodePoint decodes a single code point, following
// https://encoding.spec.whatwg.org/#utf-8-decoder
func (s *Utf8BytesScanner) decodeUtf8CodePoint(byt int) int {
	codePoint := 0
	bytesNeeded := 0
	lowerBoundary := 0x80
	upperBoundary := 0xBF

	if byt >= 0x00 && byt <= 0x7F {
		return byt // 3.1
	} else if byt >= 0xC2 && byt <= 0xDF {
		// 3.2.
		bytesNeeded = 1
		codePoint = byt & 0x1F
	} else if byt >= 0xE0 && byt <= 0xEF {
		// 3.3.
		if byt == 0xE0 {
			lowerBoundary = 0xA0
		} else if byt == 0xED {
			upperBoundary = 0x9F
		}
		bytesNeeded = 2
		codePoint = byt & 0xF
	} else if byt >= 0xF0 && byt <= 0xF4 {
		// 3.4.
		if byt == 0xF0 {
			lowerBoundary = 0x90
		}
		if byt == 0xF4 {
			upperBoundary = 0x8F
		}
		bytesNeeded = 3
		codePoint = byt & 0x7
	} else {
		// 3.5
		return unicodeReplacementCharacter
	}

	bytesSeen := 0

	for {
		if s.byteOffset >= s.bytesLengthMinusOne {
			// 1
			return unicodeReplacementCharacter
		}

		byt = s.Advance()

		// 9
		if byt < lowerBoundary || byt > upperBoundary {
			s.byteOffset--
			return unicodeReplacementCharacter
		}

		// 10-16
		lowerBoundary = 0x80
		upperBoundary = 0xBF
		codePoint = (codePoint << 6) | (byt & 0x3F)
		bytesSeen++
		if bytesSeen != bytesNeeded {
			continue
		}
		return codePoint
	}
}

func (s *Utf8BytesScanner) CurrentAsUnicode(next int) int {
	if next < 128 {
		return next
	}
	// Check if CurrentAsUnicode was already invoked.
	if s.byteOffset == s.lastUnicodeOffset {
		return next
	}
	res := s.nextCodePoint(s.byteOffset, next)
	s.lastUnicodeOffset = s.byteOffset
	return res
}

func (s *Utf8BytesScanner) HandleUnicode(startScanOffset int) {
	end := s.byteOffset
	s.utf8Slack += (end - startScanOffset) - utf8DecodedLength(s.bytes[startScanOffset:end])
}

func (s *Utf8BytesScanner) StringOffset() int {
	if s.stringOffsetSlackOffset == s.byteOffset {
		return s.byteOffset - s.utf8Slack - 1
	}
	return s.byteOffset - s.utf8Slack
}

func (s *Utf8BytesScanner) CreateSubstringToken(typ *TokenType, start int, asciiOnly bool, extraOffset int, allowLazy bool) *Token {
	return NewStringTokenImplFromUtf8Bytes(typ, s.bytes, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart, s.comments)
}

func (s *Utf8BytesScanner) CreateSyntheticSubstringToken(typ *TokenType, start int, asciiOnly bool, syntheticChars string) *Token {
	value, length := decodeString(s.bytes, start, s.byteOffset, asciiOnly)
	return NewSyntheticStringToken(typ, value+syntheticChars, s.tokenStart, length)
}

func (s *Utf8BytesScanner) CreateCommentToken(typ *TokenType, start int, asciiOnly bool, extraOffset int) *Token {
	return NewCommentTokenImplFromUtf8Bytes(typ, s.bytes, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart)
}

func (s *Utf8BytesScanner) CreateDartDocToken(typ *TokenType, start int, asciiOnly bool, extraOffset int) *Token {
	return NewDartDocTokenFromUtf8Bytes(typ, s.bytes, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart)
}

func (s *Utf8BytesScanner) CreateLanguageVersionToken(start int, major, minor int) *Token {
	return NewLanguageVersionTokenImplFromUtf8Bytes(s.bytes, start, s.byteOffset, s.tokenStart, major, minor)
}

// AtEndOfFile returns true once Advance has been out of bounds.
func (s *Utf8BytesScanner) AtEndOfFile() bool { return s.byteOffset > s.bytesLengthMinusOne }
