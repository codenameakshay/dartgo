package lint

import (
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
)

const commonMarkTags = "a abbr address area article aside audio b bdi bdo blockquote br button canvas caption cite code col colgroup data datalist dd del dfn div dl dt em fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 header hr i iframe img input ins kbd keygen label legend li link main map mark meta meter nav noscript object ol optgroup option output p param pre progress q s samp script section select small source span strong style sub sup table tbody td template textarea tfoot th thead time title tr track u ul var video wbr"

var markdownHTML = regexp.MustCompile("(?is)^(?:<[a-z][a-z\\d.+-]+:[^\\x00-\\x20\\x7f<>]*>|<!--(?:-?>|.*?-->)|<![a-z].*?!>|<\\?.*?\\?>|<\\[CDATA.*\\]>)")
var recognizedHTML = regexp.MustCompile("(?is)^(?:<(?:" + strings.ReplaceAll(commonMarkTags, " ", "|") + ")(?:/?>|[\\x20\\r\\n\\t].*?>)|</(?:" + strings.ReplaceAll(commonMarkTags, " ", "|") + ")(?:>|[\\x20\\r\\n\\t].*?>))")
var unrecognizedHTML = regexp.MustCompile("(?is)^</?[a-z].*?>")

func init() {
	defineNode(codeUnintendedHtmlInDocComment, func(c *context, n *ast.Comment) {
		for _, token := range n.Tokens() {
			offset := token.Offset + 3
			inCode := false
			for _, block := range n.CodeBlocks() {
				for _, line := range block.Lines {
					if line.Offset <= offset && offset <= line.Offset+line.Length {
						inCode = true
						break
					}
				}
			}
			if inCode {
				continue
			}
			s := token.Lexeme()
			for i := 0; i < len(s); {
				consumed, bad := markdownToken(s, i)
				if bad {
					start := token.Offset + len(utf16.Encode([]rune(s[:i])))
					length := len(utf16.Encode([]rune(s[i : i+consumed])))
					c.reportSpan(codeUnintendedHtmlInDocComment, start, start+length)
				}
				i += consumed
			}
		}
	})
}

func markdownToken(s string, i int) (int, bool) {
	rest := s[i:]
	switch s[i] {
	case '\\':
		if len(rest) > 1 && rest[1] != '\n' && rest[1] != '\r' {
			return 2, false
		}
	case 96: // Markdown backtick.
		n := len(rest) - len(strings.TrimLeft(rest, string(rune(96))))
		if close := strings.Index(rest[n:], rest[:n]); close >= 0 {
			return n + close + n, false
		}
		return n, false
	case '[':
		if end := strings.IndexByte(rest, ']'); end >= 0 &&
			(i == 0 || s[i-1] != ']') && (end+1 == len(rest) || rest[end+1] != '(' && rest[end+1] != '[') {
			return end + 1, false
		}
	case '<':
		if m := markdownHTML.FindString(rest); m != "" {
			return len(m), false
		}
		if m := recognizedHTML.FindString(rest); m != "" {
			return len(m), false
		}
		if m := unrecognizedHTML.FindString(rest); m != "" {
			return len(m), true
		}
	}
	return 1, false
}
