package lint

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
)

var docCommentStart = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^///+` + dartRegexpSpace + `*$`) })

func registerU9bCommentRefs() {
	defineNode(codeCommentReferences, func(c *context, n *ast.Comment) {
		links := map[string]bool{}
		for _, t := range n.Tokens() {
			if t.IsSynthetic() {
				continue
			}
			s := t.Lexeme()
			for pos := 0; pos < len(s); {
				left := strings.IndexByte(s[pos:], '[')
				if left < 0 {
					break
				}
				left += pos
				right := strings.IndexByte(s[left:], ']')
				if right < 0 {
					break
				}
				right += left
				ref := s[left+1 : right]
				if pos == 0 && right+1 < len(s) && s[right+1] == ':' &&
					docCommentStart().MatchString(s[:left]) {
					links[ref] = true
				}
				switch ref {
				case "this", "null", "true", "false":
					start := t.Offset + len(utf16.Encode([]rune(s[:left+1])))
					c.reportSpan(codeCommentReferences, start, start+len(ref))
				}
				pos = right + 1
			}
		}
		for _, ref := range n.References().Slice() {
			if ref.IsSynthetic() {
				continue
			}
			switch e := ref.Expression().(type) {
			case ast.Identifier:
				if elementOf(e) == nil && !links[e.Name()] {
					c.report(codeCommentReferences, e)
				}
			case *ast.PropertyAccess:
				if p, ok := e.Target().(*ast.PrefixedIdentifier); ok && e.PropertyName().Element() == nil &&
					!links[p.Name()+"."+e.PropertyName().Name()] {
					c.report(codeCommentReferences, e)
				}
			}
		}
	})
}
