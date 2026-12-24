package lint

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func registerStringEscapes() {
	define(codeUnnecessaryStringEscapes.Name, func(r *registry) {
		on(r, func(c *context, n *ast.SimpleStringLiteral) {
			if !n.IsRaw() {
				checkStringEscapes(c, n.Literal(), n.IsSingleQuoted(), n.IsMultiline(), true, true)
			}
		})
		on(r, func(c *context, n *ast.StringInterpolation) {
			elements := n.Elements()
			for i, e := range elements.Slice() {
				if s, ok := e.(*ast.InterpolationString); ok {
					checkStringEscapes(c, s.Contents(), n.IsSingleQuoted(), n.IsMultiline(), i == 0, i == elements.Len()-1)
				}
			}
		})
	})
}

func checkStringEscapes(c *context, token *scanner.Token, single, multiline, first, last bool) {
	quote := '"'
	if single {
		quote = '\''
	}
	width := 1
	if multiline {
		width = 3
	}
	start, end := 0, 0
	if first {
		start = width
	}
	if last {
		end = width
	}
	// Scanner offsets are UTF-16; only ASCII content can delimit an escape.
	var units []rune
	for _, r := range token.Lexeme() {
		units = append(units, r)
		if r > 0xffff {
			units = append(units, 0)
		}
	}
	if len(units) < start+end {
		return
	}
	limit := len(units) - end
	quotes := 0
	var escapedQuotes []int
	reportQuoteRun := func() {
		if multiline && quotes < 3 {
			for _, at := range escapedQuotes {
				if !last || at+2 != limit {
					c.reportSpan(codeUnnecessaryStringEscapes, token.Offset+at, token.Offset+at+1)
				}
			}
		}
		quotes, escapedQuotes = 0, escapedQuotes[:0]
	}
	for i := start; i < limit; i++ {
		r := units[i]
		escaped := r == '\\' && i+1 < limit
		at := i
		if escaped {
			i++
			r = units[i]
			if r != quote && !strings.ContainsRune("$\\nrfbtvxu", r) {
				c.reportSpan(codeUnnecessaryStringEscapes, token.Offset+at, token.Offset+at+1)
			}
		}
		if r == quote {
			quotes++
			if escaped {
				escapedQuotes = append(escapedQuotes, at)
			}
		} else {
			reportQuoteRun()
		}
	}
	reportQuoteRun()
}
