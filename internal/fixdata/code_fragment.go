package fixdata

import (
	"strconv"
	"strings"
	"unicode/utf16"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
)

// abortParse models an uncaught runtime exception (FormatException, RangeError)
// in Dart's TransformSetParser / CodeFragmentParser. _analyzeFixDataYaml catches
// any uncaught exception and reports zero diagnostics for the file.
type abortParse struct{}

type tokenKind int

const (
	tokAnd tokenKind = iota
	tokCloseSquareBracket
	tokEqual
	tokIdentifier
	tokInteger
	tokNotEqual
	tokOpenSquareBracket
	tokPeriod
	tokString
)

func (k tokenKind) displayName() string {
	switch k {
	case tokAnd:
		return "'&&'"
	case tokCloseSquareBracket:
		return "']'"
	case tokEqual:
		return "'=='"
	case tokIdentifier:
		return "an identifier"
	case tokInteger:
		return "an integer"
	case tokNotEqual:
		return "'!='"
	case tokOpenSquareBracket:
		return "'['"
	case tokPeriod:
		return "'.'"
	case tokString:
		return "a string"
	}
	return ""
}

type fragmentToken struct {
	offset int // UTF-16 code unit offset within content
	kind   tokenKind
	lexeme string
	length int // UTF-16 code unit length
}

// codeFragmentParser is a faithful port of Dart SDK 3.14.0's CodeFragmentParser
// (pkg/analysis_server/lib/src/services/correction/fix/data_driven/code_fragment_parser.dart).
type codeFragmentParser struct {
	reporter     *diag.Reporter
	scope        *variableScope
	delta        int
	tokens       []fragmentToken
	currentIndex int
}

func newCodeFragmentParser(reporter *diag.Reporter, scope *variableScope) *codeFragmentParser {
	if scope == nil {
		scope = emptyVariableScope
	}
	return &codeFragmentParser{
		reporter: reporter,
		scope:    scope,
	}
}

func (p *codeFragmentParser) currentToken() *fragmentToken {
	if p.currentIndex < len(p.tokens) {
		return &p.tokens[p.currentIndex]
	}
	return nil
}

func (p *codeFragmentParser) advance() {
	if p.currentIndex < len(p.tokens) {
		p.currentIndex++
	}
}

// parseAccessors parses `<accessor> ('.' <accessor>)*`.
// Returns ok=false only on scanner error or a non-'.' separator (matching Dart's
// nullable List<Accessor>?: inner _parseAccessor failures return a non-null
// partial/empty list so the variable still registers in VariableScope).
func (p *codeFragmentParser) parseAccessors(content string, delta int) bool {
	p.delta = delta
	tokens, ok := scanCodeFragment(content, delta, p.reporter)
	if !ok {
		return false
	}
	p.tokens = tokens
	p.currentIndex = 0
	if !p.parseAccessor() {
		return true
	}
	for p.currentIndex < len(p.tokens) {
		tok := p.currentToken()
		if tok == nil {
			return true
		}
		if tok.kind == tokPeriod {
			p.advance()
			if !p.parseAccessor() {
				return true
			}
		} else {
			p.reporter.Report(
				diag.WrongToken.WithArguments()(".", tok.kind.displayName()).
					AtOffset(tok.length, tok.offset+p.delta),
			)
			return false
		}
	}
	return true
}

// parseCondition parses `<logicalExpression>` and checks for trailing tokens.
func (p *codeFragmentParser) parseCondition(content string, delta int) bool {
	p.delta = delta
	tokens, ok := scanCodeFragment(content, delta, p.reporter)
	if !ok {
		return false
	}
	p.tokens = tokens
	p.currentIndex = 0
	exprOK := p.parseLogicalAndExpression()
	if p.currentIndex < len(p.tokens) {
		tok := p.tokens[p.currentIndex]
		p.reporter.Report(
			diag.UnexpectedTransformSetToken.WithArguments()(tok.kind.displayName()).
				AtOffset(tok.length, tok.offset+p.delta),
		)
		return false
	}
	return exprOK
}

func (p *codeFragmentParser) expect(validKinds ...tokenKind) *fragmentToken {
	validKindsDisplay := func() string {
		var b strings.Builder
		for i, k := range validKinds {
			if i > 0 {
				if i == len(validKinds)-1 {
					b.WriteString(" or ")
				} else {
					b.WriteString(", ")
				}
			}
			b.WriteString(k.displayName())
		}
		return b.String()
	}

	tok := p.currentToken()
	if tok == nil {
		offset, length := 0, 0
		if len(p.tokens) > 0 {
			last := p.tokens[len(p.tokens)-1]
			offset = last.offset
			length = last.length
		}
		p.reporter.Report(
			diag.MissingToken.WithArguments()(validKindsDisplay()).
				AtOffset(length, offset+p.delta),
		)
		return nil
	}
	for _, k := range validKinds {
		if tok.kind == k {
			return tok
		}
	}
	p.reporter.Report(
		diag.WrongToken.WithArguments()(validKindsDisplay(), tok.kind.displayName()).
			AtOffset(tok.length, tok.offset+p.delta),
	)
	return nil
}

func (p *codeFragmentParser) parseAccessor() bool {
	tok := p.expect(tokIdentifier)
	if tok == nil {
		return false
	}
	ident := tok.lexeme
	switch ident {
	case "arguments":
		p.advance()
		if p.expect(tokOpenSquareBracket) == nil {
			return false
		}
		p.advance()
		argTok := p.expect(tokIdentifier, tokInteger)
		if argTok == nil {
			return false
		}
		if argTok.kind == tokInteger {
			if _, err := strconv.ParseInt(argTok.lexeme, 10, 64); err != nil {
				panic(abortParse{})
			}
		}
		p.advance()
		if p.expect(tokCloseSquareBracket) == nil {
			return false
		}
		p.advance()
		return true
	case "typeArguments":
		p.advance()
		if p.expect(tokOpenSquareBracket) == nil {
			return false
		}
		p.advance()
		argTok := p.expect(tokInteger)
		if argTok == nil {
			return false
		}
		p.advance()
		if _, err := strconv.ParseInt(argTok.lexeme, 10, 64); err != nil {
			panic(abortParse{})
		}
		if p.expect(tokCloseSquareBracket) == nil {
			return false
		}
		p.advance()
		return true
	default:
		p.reporter.Report(
			diag.UnknownAccessor.WithArguments()(ident).
				AtOffset(tok.length, tok.offset+p.delta),
		)
		return false
	}
}

func (p *codeFragmentParser) parseLogicalAndExpression() bool {
	if !p.parseEqualityExpression() {
		return false
	}
	if p.currentIndex >= len(p.tokens) {
		return true
	}
	for tok := p.currentToken(); tok != nil && tok.kind == tokAnd; tok = p.currentToken() {
		p.advance()
		if !p.parseEqualityExpression() {
			return false
		}
		if p.currentIndex >= len(p.tokens) {
			return true
		}
	}
	return true
}

func (p *codeFragmentParser) parseEqualityExpression() bool {
	if !p.parsePrimaryExpression() {
		return false
	}
	if p.currentIndex >= len(p.tokens) {
		return true
	}
	tok := p.currentToken()
	if tok != nil && (tok.kind == tokEqual || tok.kind == tokNotEqual) {
		p.advance()
		if !p.parsePrimaryExpression() {
			return false
		}
	}
	return true
}

func (p *codeFragmentParser) parsePrimaryExpression() bool {
	tok := p.currentToken()
	if tok != nil {
		switch tok.kind {
		case tokIdentifier:
			p.advance()
			if !p.scope.lookup(tok.lexeme) {
				p.reporter.Report(
					diag.UndefinedVariable.WithArguments()(tok.lexeme).
						AtOffset(tok.length, tok.offset+p.delta),
				)
				return false
			}
			return true
		case tokString:
			p.advance()
			return true
		}
	}
	var offset, length int
	if tok == nil {
		if len(p.tokens) > 0 {
			last := p.tokens[len(p.tokens)-1]
			offset = last.offset + p.delta
			length = last.length
		} else {
			offset = p.delta
			length = 0
		}
	} else {
		offset = tok.offset + p.delta
		length = tok.length
	}
	p.reporter.Report(diag.ExpectedPrimary.AtOffset(length, offset))
	return false
}

// scanCodeFragment ports _CodeFragmentScanner.scan(), operating on UTF-16 code units.
func scanCodeFragment(content string, delta int, reporter *diag.Reporter) ([]fragmentToken, bool) {
	u16 := encodeUTF16(content)
	length := len(u16)

	peekAt := func(offset int) int {
		if offset > length {
			return -1
		}
		// Match Dart's `if (offset > length) return -1; return content.codeUnitAt(offset);`
		// which throws RangeError when offset == length.
		if offset == length {
			panic(abortParse{})
		}
		return int(u16[offset])
	}

	skipWhitespace := func(offset int) int {
		for offset < length {
			c := u16[offset]
			if c != ' ' && c != '\n' && c != '\r' {
				return offset
			}
			offset++
		}
		return offset
	}

	reportInvalidChar := func(offset int) ([]fragmentToken, bool) {
		ch := string(utf16.Decode(u16[offset : offset+1]))
		reporter.Report(
			diag.InvalidCharacter.WithArguments()(ch).
				AtOffset(1, offset+delta),
		)
		return nil, false
	}

	offset := skipWhitespace(0)
	var tokens []fragmentToken
	for offset < length {
		c := u16[offset]
		switch {
		case c == ']':
			tokens = append(tokens, fragmentToken{offset, tokCloseSquareBracket, "]", 1})
			offset++
		case c == '[':
			tokens = append(tokens, fragmentToken{offset, tokOpenSquareBracket, "[", 1})
			offset++
		case c == '.':
			tokens = append(tokens, fragmentToken{offset, tokPeriod, ".", 1})
			offset++
		case c == '&':
			if peekAt(offset+1) != '&' {
				return reportInvalidChar(offset)
			}
			tokens = append(tokens, fragmentToken{offset, tokAnd, "&&", 2})
			offset += 2
		case c == '!':
			if peekAt(offset+1) != '=' {
				return reportInvalidChar(offset)
			}
			tokens = append(tokens, fragmentToken{offset, tokNotEqual, "!=", 2})
			offset += 2
		case c == '=':
			if peekAt(offset+1) != '=' {
				return reportInvalidChar(offset)
			}
			tokens = append(tokens, fragmentToken{offset, tokEqual, "==", 2})
			offset += 2
		case c == '\'':
			start := offset
			offset++
			for offset < length && u16[offset] != '\'' {
				offset++
			}
			offset++
			if offset > length {
				// Matches Dart's content.substring(start, length+1) throwing RangeError.
				panic(abortParse{})
			}
			tokens = append(tokens, fragmentToken{start, tokString, decodeUTF16(u16[start:offset]), offset - start})
		case isASCIILetter(c):
			start := offset
			offset++
			for offset < length && isASCIILetter(u16[offset]) {
				offset++
			}
			tokens = append(tokens, fragmentToken{start, tokIdentifier, decodeUTF16(u16[start:offset]), offset - start})
		case isASCIIDigit(c):
			start := offset
			offset++
			for offset < length && isASCIIDigit(u16[offset]) {
				offset++
			}
			tokens = append(tokens, fragmentToken{start, tokInteger, decodeUTF16(u16[start:offset]), offset - start})
		default:
			return reportInvalidChar(offset)
		}
		offset = skipWhitespace(offset)
	}
	return tokens, true
}

func isASCIILetter(c uint16) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func isASCIIDigit(c uint16) bool {
	return c >= '0' && c <= '9'
}

func encodeUTF16(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for _, r := range s {
		if r < 0x10000 {
			out = append(out, uint16(r))
		} else {
			out = utf16.AppendRune(out, r)
		}
	}
	return out
}

func decodeUTF16(u []uint16) string {
	return string(utf16.Decode(u))
}
