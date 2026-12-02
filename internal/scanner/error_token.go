// Port of error_token.dart.
//
// All ErrorToken subclasses are Tokens of class classError; errorData holds
// what the Dart subclasses carry.

package scanner

type errorKind uint8

const (
	errEncoding errorKind = iota
	errNonAsciiIdentifier
	errNonAsciiWhitespace
	errAsciiControlCharacter
	errUnsupportedOperator
	errUnterminatedString
	errUnterminatedToken
	errUnmatchedToken
)

type errorData struct {
	kind      errorKind
	code      *Code
	character int
	start     string
	endOffset int
	begin     *Token
	token     *Token
}

func (e *errorData) length(t *Token) int {
	if e.kind == errUnterminatedString {
		return e.endOffset - t.Offset
	}
	return 1
}

func newErrorToken(offset int, err *errorData) *Token {
	return &Token{Type: TokenTypeBadInput, Offset: offset, class: classError, rare: &tokenRare{err: err}}
}

func BuildUnexpectedCharacterToken(character int, charOffset int) *Token {
	if character < 0x1f {
		return NewAsciiControlCharacterToken(character, charOffset)
	}
	switch character {
	case unicodeReplacementCharacter:
		return NewEncodingErrorToken(charOffset)
	case 0x00A0, 0x1680, 0x180E,
		0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200A, 0x200B,
		0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return NewNonAsciiWhitespaceToken(character, charOffset)
	}
	return NewNonAsciiIdentifierToken(character, charOffset)
}

func NewEncodingErrorToken(charOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errEncoding, code: diagEncoding})
}

func NewNonAsciiIdentifierToken(character int, charOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errNonAsciiIdentifier, code: diagNonAsciiIdentifier, character: character})
}

func NewNonAsciiWhitespaceToken(character int, charOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errNonAsciiWhitespace, code: diagNonAsciiWhitespace, character: character})
}

func NewAsciiControlCharacterToken(character int, charOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errAsciiControlCharacter, code: diagAsciiControlCharacter, character: character})
}

func NewUnsupportedOperator(token *Token, charOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errUnsupportedOperator, code: diagUnsupportedOperator, token: token})
}

func NewUnterminatedString(start string, charOffset int, endOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errUnterminatedString, code: diagUnterminatedString, start: start, endOffset: endOffset})
}

func NewUnterminatedToken(code *Code, charOffset int, endOffset int) *Token {
	return newErrorToken(charOffset, &errorData{kind: errUnterminatedToken, code: code, endOffset: endOffset})
}

func NewUnmatchedToken(begin *Token) *Token {
	return newErrorToken(begin.CharOffset(), &errorData{kind: errUnmatchedToken, code: diagUnmatchedToken, begin: begin})
}

func (t *Token) IsNonAsciiIdentifierToken() bool {
	return t.class == classError && t.rare.err.kind == errNonAsciiIdentifier
}

// ErrorCode is Dart's ErrorToken.errorCode.
func (t *Token) ErrorCode() *Code { return t.rare.err.code }

// Character is Dart's ErrorToken.character; ok is false where Dart returns null.
func (t *Token) Character() (character int, ok bool) {
	switch t.rare.err.kind {
	case errNonAsciiIdentifier, errNonAsciiWhitespace, errAsciiControlCharacter:
		return t.rare.err.character, true
	}
	return 0, false
}

// Start is Dart's ErrorToken.start; ok is false where Dart returns null.
func (t *Token) Start() (start string, ok bool) {
	if t.rare.err.kind == errUnterminatedString {
		return t.rare.err.start, true
	}
	return "", false
}

// EndOffset is Dart's ErrorToken.endOffset; ok is false where Dart returns null.
func (t *Token) EndOffset() (endOffset int, ok bool) {
	switch t.rare.err.kind {
	case errUnterminatedString, errUnterminatedToken:
		return t.rare.err.endOffset, true
	}
	return 0, false
}

// Begin is Dart's ErrorToken.begin.
func (t *Token) Begin() *Token { return t.rare.err.begin }

// OperatorToken is the token of an UnsupportedOperator.
func (t *Token) OperatorToken() *Token { return t.rare.err.token }
