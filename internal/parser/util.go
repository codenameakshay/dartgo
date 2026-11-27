// Port of util.dart.

package parser

import (
	"errors"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func BoolFromToken(token *scanner.Token) bool { return token.IsA(scanner.KeywordTrue) }

func stripSeparators(source string) string { return strings.ReplaceAll(source, "_", "") }

// IntFromToken returns nil if the literal does not fit a Dart VM int.
func IntFromToken(token *scanner.Token, hasSeparators bool) *int64 {
	text := token.Lexeme()
	if hasSeparators {
		text = stripSeparators(text)
	}
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		bits, err := strconv.ParseUint(text[2:], 16, 64)
		if err != nil {
			return nil
		}
		value := int64(bits)
		return &value
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return nil
	}
	return &value
}

func DoubleFromToken(token *scanner.Token, hasSeparators bool) (float64, error) {
	text := token.Lexeme()
	if hasSeparators {
		text = stripSeparators(text)
	} else if strings.ContainsRune(text, '_') {
		return 0, strconv.ErrSyntax
	}
	value, err := strconv.ParseFloat(text, 64)
	if errors.Is(err, strconv.ErrRange) {
		return value, nil // Dart returns infinity for an overflowing double.
	}
	return value, err
}

func optional(value string, token *scanner.Token) bool {
	return (strEq(strp(value), token.StringValue()))
}

func beforeCloseBraceTokenFor(left *scanner.Token) *scanner.Token {
	var endToken *scanner.Token = left.EndToken
	if endToken == nil {
		return nil
	}
	var token *scanner.Token = left
	var next *scanner.Token = nonNull(token.Next)
	for next != endToken && next != next.Next {
		token = next
		next = nonNull(token.Next)
	}
	return token
}

func findPreviousNonZeroLengthToken(token *scanner.Token) *scanner.Token {
	for token.IsSynthetic() && token.Length() == 0 {
		var previous *scanner.Token = token.BeforeSynthetic()
		if previous == token {
			panic("token == token.beforeSynthetic")
		}
		if previous == nil {
			break
		}
		token = previous
	}
	return token
}

func findNonZeroLengthToken(token *scanner.Token) *scanner.Token {
	for token.IsSynthetic() && token.Length() == 0 && !token.IsEOF() {
		token = nonNull(token.Next)
	}
	return token
}

func isDigit(c int) bool {
	return c >= 48 && c <= 57
}

func isLetter(c int) bool {
	return c >= 65 && c <= 90 || c >= 97 && c <= 122
}

func isLetterOrDigit(c int) bool {
	return isLetter(c) || isDigit(c)
}

func isWhitespace(c int) bool {
	return c == 32 || c == 10 || c == 13 || c == 9
}

func isAnyOf(token *scanner.Token, values []*scanner.TokenType) bool {
	var type_ *scanner.TokenType = token.Type
	for _, tokenValue := range values {
		if tokenValue == type_ {
			return true
		}
	}
	return false
}

func lengthForToken(token *scanner.Token) int {
	return func() int {
		if token == nil {
			return diag.NoLength
		}
		return token.Length()
	}()
}

func lengthOfSpan(begin *scanner.Token, end *scanner.Token) int {
	if begin == nil {
		return lengthForToken(end)
	}
	if end == nil {
		return lengthForToken(begin)
	}
	return end.Offset + end.Length() - begin.Offset
}

func skipMetadata(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsIdentifier() {
		token = next
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypePeriod) {
			token = next
			next = nonNull(token.Next)
			if next.IsIdentifier() {
				token = next
				next = nonNull(token.Next)
			}
		}
		if next.IsA(scanner.TokenTypeLt) && !nonNull(next.EndGroup()).IsSynthetic() {
			token = nonNull(next.EndGroup())
			next = nonNull(token.Next)
		}
		if next.IsA(scanner.TokenTypePeriod) {
			token = next
			next = nonNull(token.Next)
			if next.IsIdentifier() {
				token = next
				next = nonNull(token.Next)
			}
		}
		if next.IsA(scanner.TokenTypeOpenParen) && !nonNull(next.EndGroup()).IsSynthetic() {
			token = nonNull(next.EndGroup())
			next = nonNull(token.Next)
		}
	}
	return token
}

func splitGtEq(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeEq, token.CharOffset()+1, nil)
			_c.Next = token.Next
			return _c
		}())
		return _c
	}()
}

func splitGtGt(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset()+1, nil)
			_c.Next = token.Next
			return _c
		}())
		return _c
	}()
}

func splitGtGtEq(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset()+1, nil)
			_c.SetNext(func() *scanner.Token {
				_c := scanner.NewToken(scanner.TokenTypeEq, token.CharOffset()+2, nil)
				_c.Next = token.Next
				return _c
			}())
			return _c
		}())
		return _c
	}()
}

func splitGtFromGtGtEq(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeGtEq, token.CharOffset()+1, nil)
			_c.Next = token.Next
			return _c
		}())
		return _c
	}()
}

func splitGtFromGtGtGt(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeGtGt, token.CharOffset()+1, nil)
			_c.Next = token.Next
			return _c
		}())
		return _c
	}()
}

func splitGtFromGtGtGtEq(token *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewToken(scanner.TokenTypeGt, token.CharOffset(), token.PrecedingComments())
		_c.SetNext(func() *scanner.Token {
			_c := scanner.NewToken(scanner.TokenTypeGtGtEq, token.CharOffset()+1, nil)
			_c.Next = token.Next
			return _c
		}())
		return _c
	}()
}

func syntheticGt(next *scanner.Token) *scanner.Token {
	return func() *scanner.Token {
		_c := scanner.NewSyntheticToken(scanner.TokenTypeGt, next.CharOffset())
		_c.Next = next
		return _c
	}()
}
