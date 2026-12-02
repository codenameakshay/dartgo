// Port of token_impl.dart.

package scanner

func newStringTokenImpl(class tokenClass, typ *TokenType, value string, length int, charOffset int, precedingComments *Token) *Token {
	t := &Token{Type: typ, Offset: charOffset, class: class, value: value, length: int32(length)}
	t.SetPrecedingComments(precedingComments)
	return t
}

// NewStringTokenImplFromString is StringTokenImpl.fromString.
func NewStringTokenImplFromString(typ *TokenType, value string, charOffset int, precedingComments *Token) *Token {
	return newStringTokenImpl(classString, typ, value, utf16Length(value), charOffset, precedingComments)
}

// NewStringTokenImplFromUtf8Bytes is StringTokenImpl.fromUtf8Bytes with data
// holding the source bytes as a string; allowLazy is always false here.
func NewStringTokenImplFromUtf8Bytes(typ *TokenType, data string, start, end int, asciiOnly bool, charOffset int, precedingComments *Token, keepBOM bool) *Token {
	value, length := decodeString(data, start, end, asciiOnly, keepBOM)
	return newStringTokenImpl(classString, typ, value, length, charOffset, precedingComments)
}

func NewCommentTokenImplFromUtf8Bytes(typ *TokenType, data string, start, end int, asciiOnly bool, charOffset int, keepBOM bool) *Token {
	value, length := decodeString(data, start, end, asciiOnly, keepBOM)
	return newStringTokenImpl(classComment, typ, value, length, charOffset, nil)
}

func NewDartDocTokenFromUtf8Bytes(typ *TokenType, data string, start, end int, asciiOnly bool, charOffset int, keepBOM bool) *Token {
	value, length := decodeString(data, start, end, asciiOnly, keepBOM)
	return newStringTokenImpl(classDartDoc, typ, value, length, charOffset, nil)
}

func NewLanguageVersionTokenImplFromUtf8Bytes(data string, start, end int, tokenStart int, major, minor int) *Token {
	value, length := decodeString(data, start, end, true, false)
	t := newStringTokenImpl(classLanguageVersion, TokenTypeSingleLineComment, value, length, tokenStart, nil)
	t.rare = &tokenRare{version: &languageVersion{major, minor}}
	return t
}
