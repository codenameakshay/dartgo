// Port of _fe_analyzer_shared/parser/quote.dart.
package parser

import (
	"strings"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Encode valid surrogate pairs as UTF-8 and preserve lone UTF-16 surrogates
// in their three-byte WTF-8 form so no Dart string value is lost.
func stringFromCodeUnits(units []uint16) string {
	var b strings.Builder
	b.Grow(len(units))
	for i := 0; i < len(units); i++ {
		u := rune(units[i])
		if 0xD800 <= u && u <= 0xDBFF && i+1 < len(units) {
			if r := utf16.DecodeRune(u, rune(units[i+1])); r != '\uFFFD' {
				b.WriteRune(r)
				i++
				continue
			}
		}
		if 0xD800 <= u && u <= 0xDFFF {
			b.WriteByte(0xE0 | byte(u>>12))
			b.WriteByte(0x80 | byte((u>>6)&0x3F))
			b.WriteByte(0x80 | byte(u&0x3F))
		} else {
			b.WriteRune(u)
		}
	}
	return b.String()
}

func codeUnits(value string) []uint16 { return utf16.Encode([]rune(value)) }

type Quote int

const (
	QuoteSingle Quote = iota
	QuoteDouble
	QuoteMultiLineSingle
	QuoteMultiLineDouble
	QuoteRawSingle
	QuoteRawDouble
	QuoteRawMultiLineSingle
	QuoteRawMultiLineDouble
)

func AnalyzeQuote(first string) Quote {
	switch {
	case strings.HasPrefix(first, `"""`):
		return QuoteMultiLineDouble
	case strings.HasPrefix(first, `r"""`):
		return QuoteRawMultiLineDouble
	case strings.HasPrefix(first, `'''`):
		return QuoteMultiLineSingle
	case strings.HasPrefix(first, `r'''`):
		return QuoteRawMultiLineSingle
	case strings.HasPrefix(first, `"`):
		return QuoteDouble
	case strings.HasPrefix(first, `r"`):
		return QuoteRawDouble
	case strings.HasPrefix(first, `'`):
		return QuoteSingle
	case strings.HasPrefix(first, `r'`):
		return QuoteRawSingle
	default:
		panic("unsupported quote prefix: " + first)
	}
}

func lengthOfOptionalWhitespacePrefix(first string, start int) int {
	units := codeUnits(first)
	for i := start; i < len(units); i++ {
		code := int(units[i])
		if code == scanner.C_BACKSLASH {
			i++
			if i < len(units) {
				code = int(units[i])
			} else {
				break
			}
		}
		if code == scanner.C_TAB || code == scanner.C_SPACE {
			continue
		}
		if code == scanner.C_CR {
			if i+1 < len(units) && units[i+1] == scanner.C_LF {
				i++
			}
			return i + 1
		}
		if code == scanner.C_LF {
			return i + 1
		}
		break
	}
	return start
}

func FirstQuoteLength(first string, quote Quote) int {
	switch quote {
	case QuoteSingle, QuoteDouble:
		return 1
	case QuoteMultiLineSingle, QuoteMultiLineDouble:
		return lengthOfOptionalWhitespacePrefix(first, 3)
	case QuoteRawSingle, QuoteRawDouble:
		return 2
	case QuoteRawMultiLineSingle, QuoteRawMultiLineDouble:
		return lengthOfOptionalWhitespacePrefix(first, 4)
	default:
		panic("unknown quote kind")
	}
}

func LastQuoteLength(quote Quote) int {
	switch quote {
	case QuoteSingle, QuoteDouble, QuoteRawSingle, QuoteRawDouble:
		return 1
	case QuoteMultiLineSingle, QuoteMultiLineDouble, QuoteRawMultiLineSingle, QuoteRawMultiLineDouble:
		return 3
	default:
		panic("unknown quote kind")
	}
}

func UnescapeFirstStringPart(first string, quote Quote, location *scanner.Token, listener UnescapeErrorListener) string {
	units := codeUnits(first)
	start := FirstQuoteLength(first, quote)
	return Unescape(stringFromCodeUnits(units[start:]), quote, location, listener, start)
}

func UnescapeLastStringPart(last string, quote Quote, location *scanner.Token, isLastQuoteSynthetic bool, listener UnescapeErrorListener) string {
	units := codeUnits(last)
	end := len(units) - LastQuoteLength(quote)
	if isLastQuoteSynthetic {
		end = len(units)
	}
	if end < 0 {
		end = 0
	}
	return Unescape(stringFromCodeUnits(units[:end]), quote, location, listener, 0)
}

func UnescapeString(value string, location *scanner.Token, listener UnescapeErrorListener) string {
	quote := AnalyzeQuote(value)
	units := codeUnits(value)
	start := FirstQuoteLength(value, quote)
	end := len(units) - LastQuoteLength(quote)
	if start > end {
		return ""
	}
	return Unescape(stringFromCodeUnits(units[start:end]), quote, location, listener, start)
}

func Unescape(value string, quote Quote, location *scanner.Token, listener UnescapeErrorListener, stringStartOffsets ...int) string {
	stringStartOffset := 0
	if len(stringStartOffsets) > 0 {
		stringStartOffset = stringStartOffsets[0]
	}
	raw := quote >= QuoteRawSingle
	multiline := LastQuoteLength(quote) == 3
	if (raw || !strings.ContainsRune(value, '\\')) && (!multiline || !strings.ContainsRune(value, '\r')) {
		return value
	}
	units := codeUnits(value)
	result := make([]uint16, 0, len(units))
	for i := 0; i < len(units); i++ {
		code := int(units[i])
		if code == scanner.C_CR {
			if i+1 < len(units) && units[i+1] == scanner.C_LF {
				i++
			}
			code = scanner.C_LF
		} else if !raw && code == scanner.C_BACKSLASH {
			if i+1 == len(units) {
				listener.HandleUnescapeError(diag.InvalidEscapeStarted, location, i+stringStartOffset, 1)
				return stringFromCodeUnits(units)
			}
			i++
			code = int(units[i])
			switch code {
			case scanner.C_n:
				code = scanner.C_LF
			case scanner.C_r:
				code = scanner.C_CR
			case scanner.C_f:
				code = scanner.C_FF
			case scanner.C_b:
				code = scanner.C_BS
			case scanner.C_t:
				code = scanner.C_TAB
			case scanner.C_v:
				code = scanner.C_VTAB
			case scanner.C_x:
				begin := i
				if len(units) <= i+2 {
					listener.HandleUnescapeError(diag.InvalidHexEscape, location, begin+stringStartOffset-1, len(units)+1-begin)
					return stringFromCodeUnits(units)
				}
				code = 0
				for j := 0; j < 2; j++ {
					i++
					digit := int(units[i])
					if !scanner.IsHexDigit(digit) {
						listener.HandleUnescapeError(diag.InvalidHexEscape, location, begin+stringStartOffset-1, i+1-begin)
						return stringFromCodeUnits(units)
					}
					code = code<<4 | scanner.HexDigitValue(digit)
				}
			case scanner.C_u:
				begin := i
				if i+1 == len(units) {
					listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUStarted, location, begin+stringStartOffset-1, len(units)+1-begin)
					return stringFromCodeUnits(units)
				}
				if units[i+1] == scanner.C_OPEN_CURLY_BRACKET {
					i++
					code = 0
					foundEnd := false
					for j := 0; j < 7; j++ {
						i++
						if i == len(units) {
							listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUBracket, location, begin+stringStartOffset-1, i+1-begin)
							return stringFromCodeUnits(units)
						}
						digit := int(units[i])
						if j != 0 && digit == scanner.C_CLOSE_CURLY_BRACKET {
							foundEnd = true
							break
						}
						if j == 6 {
							break
						}
						if !scanner.IsHexDigit(digit) {
							listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUBracket, location, begin+stringStartOffset-1, i+2-begin)
							return stringFromCodeUnits(units)
						}
						code = code<<4 | scanner.HexDigitValue(digit)
					}
					if !foundEnd {
						listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUBracket, location, begin+stringStartOffset-1, i+1-begin)
					}
				} else {
					if len(units) <= i+4 {
						listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUNoBracket, location, begin+stringStartOffset-1, len(units)+1-begin)
						return stringFromCodeUnits(units)
					}
					code = 0
					for j := 0; j < 4; j++ {
						i++
						digit := int(units[i])
						if !scanner.IsHexDigit(digit) {
							listener.HandleUnescapeError(diag.InvalidUnicodeEscapeUNoBracket, location, begin+stringStartOffset-1, i+1-begin)
							return stringFromCodeUnits(units)
						}
						code = code<<4 | scanner.HexDigitValue(digit)
					}
				}
				if code > 0x10FFFF {
					listener.HandleUnescapeError(diag.InvalidCodePoint, location, begin+stringStartOffset-1, i+1-begin)
					return stringFromCodeUnits(units)
				}
			}
		}
		if code <= 0xFFFF {
			result = append(result, uint16(code))
		} else {
			high, low := utf16.EncodeRune(rune(code))
			result = append(result, uint16(high), uint16(low))
		}
	}
	return stringFromCodeUnits(result)
}

func UnescapeMiddleStringPart(middle string, quote Quote, location *scanner.Token, listener UnescapeErrorListener) string {
	return Unescape(middle, quote, location, listener, 0)
}
