package lint

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

const commonMarkTags = "a abbr address area article aside audio b bdi bdo blockquote br button canvas caption cite code col colgroup data datalist dd del dfn div dl dt em fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 header hr i iframe img input ins kbd keygen label legend li link main map mark meta meter nav noscript object ol optgroup option output p param pre progress q s samp script section select small source span strong style sub sup table tbody td template textarea tfoot th thead time title tr track u ul var video wbr"

var markdownHTML = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`(?s)^(?:<[a-zA-Z][a-zA-Z\d.+-]+:[^\x00-\x20\x7f<>]*>|<!--(?:-?>|.*?-->)|<![a-zA-Z].*?!>|<\?.*?\?>|<\[(?i:CDATA).*\]>)`)
})
var htmlTag = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`(?s)^<(/?)([a-zA-Z][a-zA-Z0-9]*)(/?>|[\x20\r\n\t].*?>)`)
})
var recognizedTags = sync.OnceValue(func() map[string]bool { return namesSet(commonMarkTags) })
var unrecognizedHTML = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?s)^</?[a-zA-Z].*?>`) })

func registerDocHtml() {
	defineNode(codeUnintendedHtmlInDocComment, func(c *context, n *ast.Comment) {
		inCodeBlock := func(offset int) bool {
			for _, block := range n.CodeBlocks() {
				for _, line := range block.Lines {
					if line.Offset <= offset && offset <= line.Offset+line.Length {
						return true
					}
				}
			}
			return false
		}
		reportTags := func(s string, baseOffset int) {
			for i := 0; i < len(s); {
				consumed, bad := markdownToken(s, i)
				if bad {
					start := baseOffset + len(utf16.Encode([]rune(s[:i])))
					length := len(utf16.Encode([]rune(s[i : i+consumed])))
					c.reportSpan(codeUnintendedHtmlInDocComment, start, start+length)
				}
				i += consumed
			}
		}
		for _, token := range n.Tokens() {
			if sdkver.Before(3, 14, 0) {
				// Before Dart 3.14, multiline doc comment tokens were checked as a single string at offset + 3;
				// dartgo's doc comment builder starts code block lines after the optional space, so include it here.
				lex := token.Lexeme()
				prefix := 3
				if prefix < len(lex) && lex[prefix] == ' ' {
					prefix++
				}
				if !inCodeBlock(token.Offset + prefix) {
					reportTags(lex, token.Offset)
				}
				continue
			}
			lineOffset := token.Offset
			for _, s := range strings.Split(token.Lexeme(), "\n") {
				prefix := len(s) - len(strings.TrimLeft(s, " \t"))
				if strings.HasPrefix(token.Lexeme(), "///") {
					prefix += 3
				} else {
					prefix++
				}
				if prefix < len(s) && s[prefix] == ' ' {
					prefix++
				}
				if !inCodeBlock(lineOffset+prefix) && strings.Contains(s, "<") {
					reportTags(s, lineOffset)
				}
				lineOffset += len(utf16.Encode([]rune(s))) + 1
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
		if m := markdownHTML().FindString(rest); m != "" {
			return len(m), false
		}
		if m := htmlTag().FindStringSubmatch(rest); m != nil && recognizedTags()[strings.ToLower(m[2])] && (m[1] == "" || m[3] != "/>") {
			return len(m[0]), false
		}
		if m := unrecognizedHTML().FindString(rest); m != "" {
			return len(m), true
		}
	}
	return 1, false
}
