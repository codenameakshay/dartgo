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
		stringOffsetSlackOffset: -1,
	}
	// The byte scanner skips the file BOM. String scanner input, such as
	// a doc reference, is already decoded; a BOM there is source text.
	if !s.splitSurrogates && s.containsBomAt(0) {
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
		stringOffsetSlackOffset: -1,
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
		nonAsciiCount |= next
		if C_LF == next || C_CR == next || C_EOF == next {
			return nonAsciiCount&128 == 0
		}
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
// startOffset with the byte nextByte. Malformed input yields U+FFFD.
func (s *Utf8BytesScanner) nextCodePoint(startOffset int, nextByte int) int {
	var expectedHighBytes int
	switch {
	case nextByte < 0xC2:
		expectedHighBytes = 1 // Bad code unit.
	case nextByte < 0xE0:
		expectedHighBytes = 2
	case nextByte < 0xF0:
		expectedHighBytes = 3
	case nextByte < 0xF5:
		expectedHighBytes = 4
	default:
		expectedHighBytes = 1 // Bad code unit.
	}
	numBytes := 0
	for i := 0; i < expectedHighBytes; i++ {
		next := s.byteOffset + i
		if next > s.bytesLengthMinusOne {
			break
		}
		if s.bytes[next] < 0x80 {
			break
		}
		numBytes++
	}
	end := startOffset + numBytes
	s.byteOffset = end - 1
	if expectedHighBytes == 1 || numBytes != expectedHighBytes {
		return unicodeReplacementCharacter
	}
	runes := decodeMalformedUtf8(s.bytes[startOffset:end])
	units := 0
	for _, r := range runes {
		units++
		if r >= 0x10000 {
			units++
		}
	}
	if units == 0 {
		// The Dart decoder discards a leading BOM.
		runes = []rune{0xFEFF}
		units = 1
	}
	switch units {
	case 1:
		s.utf8Slack += numBytes - 1
		s.scanSlack = numBytes - 1
		s.scanSlackOffset = s.byteOffset
		return int(runes[0])
	case 2:
		s.utf8Slack += numBytes - 2
		s.scanSlack = numBytes - 1
		s.scanSlackOffset = s.byteOffset
		s.stringOffsetSlackOffset = s.byteOffset
		if len(runes) == 1 {
			return int(runes[0])
		}
		return unicodeReplacementCharacter
	}
	return unicodeReplacementCharacter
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
	s.utf8Slack += (end - startScanOffset) - utf8DecodedLength(s.bytes[startScanOffset:end], s.splitSurrogates)
}

func (s *Utf8BytesScanner) StringOffset() int {
	if s.stringOffsetSlackOffset == s.byteOffset {
		return s.byteOffset - s.utf8Slack - 1
	}
	return s.byteOffset - s.utf8Slack
}

func (s *Utf8BytesScanner) allocStringToken(class tokenClass, typ *TokenType, start, end int, asciiOnly bool, charOffset int, precedingComments *Token, keepBOM bool) *Token {
	value, length := decodeString(s.bytes, start, end, asciiOnly, keepBOM)
	t := s.allocToken()
	t.Type = typ
	t.Offset = charOffset
	t.class = class
	t.value = value
	t.length = int32(length)
	t.SetPrecedingComments(precedingComments)
	return t
}

func (s *Utf8BytesScanner) CreateSubstringToken(typ *TokenType, start int, asciiOnly bool, extraOffset int, allowLazy bool) *Token {
	return s.allocStringToken(classString, typ, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart, s.comments, s.splitSurrogates)
}

func (s *Utf8BytesScanner) CreateSyntheticSubstringToken(typ *TokenType, start int, asciiOnly bool, syntheticChars string) *Token {
	value, length := decodeString(s.bytes, start, s.byteOffset, asciiOnly, s.splitSurrogates)
	return NewSyntheticStringToken(typ, value+syntheticChars, s.tokenStart, length)
}

func (s *Utf8BytesScanner) CreateCommentToken(typ *TokenType, start int, asciiOnly bool, extraOffset int) *Token {
	return s.allocStringToken(classComment, typ, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart, nil, s.splitSurrogates)
}

func (s *Utf8BytesScanner) CreateDartDocToken(typ *TokenType, start int, asciiOnly bool, extraOffset int) *Token {
	return s.allocStringToken(classDartDoc, typ, start, s.byteOffset+extraOffset, asciiOnly, s.tokenStart, nil, s.splitSurrogates)
}

func (s *Utf8BytesScanner) CreateLanguageVersionToken(start int, major, minor int) *Token {
	return NewLanguageVersionTokenImplFromUtf8Bytes(s.bytes, start, s.byteOffset, s.tokenStart, major, minor)
}

// AtEndOfFile returns true once Advance has been out of bounds.
func (s *Utf8BytesScanner) AtEndOfFile() bool { return s.byteOffset > s.bytesLengthMinusOne }
