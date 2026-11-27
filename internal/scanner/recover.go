// Port of recover.dart.

package scanner

func CloseBraceFor(openBrace string) string {
	switch openBrace {
	case "(":
		return ")"
	case "[":
		return "]"
	case "{":
		return "}"
	case "<":
		return ">"
	case "${":
		return "}"
	}
	panic("closeBraceFor: " + openBrace)
}

func CloseQuoteFor(openQuote string) string {
	switch openQuote {
	case `"`, `r"`:
		return `"`
	case "'", "r'":
		return "'"
	case `"""`, `r"""`:
		return `"""`
	case "'''", "r'''":
		return "'''"
	}
	panic("closeQuoteFor: " + openQuote)
}
