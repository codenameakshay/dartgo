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
	if want := (unescapeErrors{diag.InvalidHexEscape, token, 2, 2}); errs != want {
		t.Errorf("invalid escape span: got %+v, want %+v", errs, want)
	}
}

func TestUnescapeErrorOffsetsIncludeQuotePrefix(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		part         int
		offset       int
	}{
		{"single", `'\xG0'`, 0, 1},
		{"triple", `'''\xG0'''`, 0, 3},
		{"multiline prefix", "''' \r\n\\xG0'''", 0, 6},
		{"first", `"😀\xG0`, 1, 3},
		{"middle", `😀\xG0`, 2, 2},
		{"last", `😀\xG0"`, 3, 2},
		{"trailing backslash", `"abc\`, 1, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var errs unescapeErrors
			token := scanner.NewSyntheticStringToken(scanner.TokenTypeString, tc.source, 10, 0)
			switch tc.part {
			case 0:
				UnescapeString(tc.source, token, &errs)
			case 1:
				UnescapeFirstStringPart(tc.source, QuoteDouble, token, &errs)
			case 2:
				UnescapeMiddleStringPart(tc.source, QuoteDouble, token, &errs)
			case 3:
				UnescapeLastStringPart(tc.source, QuoteDouble, token, false, &errs)
			}
			if errs.message == nil || errs.location != token || errs.offset != tc.offset {
				t.Fatalf("got %+v, want error at token-relative offset %d", errs, tc.offset)
			}
		})
	}
}
