package verify

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Hand port of unicode_text_verifier.dart: offsets are UTF-16 code units, as the
// analyzer's.

type UnicodeTextVerifier = *unicodeTextVerifier

type unicodeTextVerifier struct{ reporter DiagnosticReporter }

func NewUnicodeTextVerifier(diagnosticReporter DiagnosticReporter) UnicodeTextVerifier {
	return &unicodeTextVerifier{diagnosticReporter}
}

// isTextDirectionCodeUnit is U+202A..U+202E or U+2066..U+2069.
func isTextDirectionCodeUnit(c uint16) bool {
	return 0x202a <= c && c <= 0x202e || 0x2066 <= c && c <= 0x2069
}

func (v *unicodeTextVerifier) Verify(unit *ast.CompilationUnit, source string) {
	if !strings.ContainsFunc(source, func(r rune) bool { return r <= 0xffff && isTextDirectionCodeUnit(uint16(r)) }) {
		return
	}
	for offset, c := range utf16.Encode([]rune(source)) {
		if !isTextDirectionCodeUnit(c) {
			continue
		}
		code := diagnosticTextDirectionInComment
		switch nodeNodeCovering(unit, 0, offset).(type) {
		case *ast.SimpleStringLiteral, *ast.InterpolationString:
			code = diagnosticTextDirectionInLiteral
		}
		v.reporter.Report(code.WithArguments()(strings.ToUpper(strconv.FormatInt(int64(c), 16))).AtOffset(1, offset))
	}
}

var (
	diagnosticTextDirectionInComment = TextDirectionCodePointInComment
	diagnosticTextDirectionInLiteral = TextDirectionCodePointInLiteral
)
