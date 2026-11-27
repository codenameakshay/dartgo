// Port of recover.dart.

package scanner

func closeBraceFor(openBrace string) string {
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

func closeQuoteFor(openQuote string) string {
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
