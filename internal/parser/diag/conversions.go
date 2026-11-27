// Port of messages/conversions.dart.

package diag

import (
	"strings"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

func CodePointToUnicode(codePoint int) string {
	s := strings.ToUpper(strconvBase16(codePoint))
	for len(s) < 4 {
		s = "0" + s
	}
	return "U+" + s
}

func strconvBase16(n int) string {
	const digits = "0123456789abcdef"
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 16 {
		b = append([]byte{digits[n%16]}, b...)
	}
	return string(b)
}

func TokenToLexeme(token *scanner.Token) string { return token.Lexeme() }

func ValidateAndDemangleName(name string) string {
	if name == "" {
		panic("No name provided")
	}
	return demangleMixinApplicationName(name)
}

func ValidateCharacter(character string) string {
	if len(utf16.Encode([]rune(character))) < 0 || len([]rune(character)) != 1 {
		panic("Not a character '" + character + "'")
	}
	return character
}

func ValidateString(s string) string {
	if s == "" {
		panic("No string provided")
	}
	return s
}

func demangleMixinApplicationName(name string) string {
	parts := strings.Split(name, "&")
	if len(parts) < 2 || name == "&" {
		return name
	}
	demangled := parts[1]
	for i := 2; i < len(parts); i++ {
		sep := ", "
		if i == 2 {
			sep = " with "
		}
		demangled += sep + parts[i]
	}
	return demangled
}
