package parser

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type unescapeErrors struct {
	message        *diag.Message
	location       *scanner.Token
	offset, length int
}

func (l *unescapeErrors) HandleUnescapeError(message *diag.Message, location *scanner.Token, offset, length int) {
	*l = unescapeErrors{message, location, offset, length}
}

func TestUnescapeDartStringLiterals(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`"\x4a\u00E9\u{1f600}\t"`, "Jé😀\t"},
		{`'\ud83d\ude00'`, "😀"},
		{`'\ud800'`, "\xed\xa0\x80"},
		{`r"\n"`, `\n`},
		{"r''' \t\r\nline\r\n\\n'''", "line\n\\n"},
		{"\"\"\" \t\r\nline\rline\"\"\"", "line\nline"},
		{"'literal\r'", "literal\r"},
	} {
		var errs unescapeErrors
		if got := UnescapeString(tc.source, nil, &errs); got != tc.want || errs.message != nil {
			t.Errorf("%q: got %q (diagnostic %v), want %q", tc.source, got, errs.message, tc.want)
		}
	}
}

func TestUnescapeInterpolationPartsAndErrorSpan(t *testing.T) {
	var errs unescapeErrors
	token := scanner.NewSyntheticStringToken(scanner.TokenTypeString, `😀\xG0`, 10, 0)
	if got := UnescapeFirstStringPart(`"one\n`, QuoteDouble, token, &errs); got != "one\n" {
		t.Errorf("first interpolation part: %q", got)
	}
	if got := UnescapeLastStringPart(`two\t`, QuoteDouble, token, true, &errs); got != "two\t" {
		t.Errorf("last interpolation part with synthetic quote: %q", got)
	}
	if got := Unescape(token.Lexeme(), QuoteDouble, token, &errs); got != token.Lexeme() {
		t.Errorf("invalid escape changed the string: %q", got)
	}
	if want := (unescapeErrors{diag.InvalidHexEscape, token, 3, 2}); errs != want {
		t.Errorf("invalid escape span: got %+v, want %+v", errs, want)
	}
}
