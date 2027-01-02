package lint

import (
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Dart 3.12 and older reported both missing and extra trailing newlines under this single code.
var codeEolAtEndOfFile = &diagnostic.Code{Name: "eol_at_end_of_file", UniqueName: "eol_at_end_of_file", Problem: "Missing a newline at the end of the file.", Correction: "Try adding a newline at the end of the file.", Type: diagnostic.TypeLint, NumParameters: 0, HasPublishedDocs: false}

// Dart RegExp uses ECMAScript whitespace, not Go's ASCII-only \s.
const dartRegexpSpace = `[\p{Zs}\t\n\v\f\r\x{2028}\x{2029}\x{FEFF}]`

var todoComment = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?i)^//+` + dartRegexpSpace + `*TODO\b`) })
var flutterTodoComment = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^//` + dartRegexpSpace + `*TODO\([a-zA-Z0-9][-a-zA-Z0-9.]*\): `)
})
var lineBreak = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\r\n|\r|\n`) })

func registerU9bText() {
	defineNode(codeMissingCodeBlockLanguageInDocComment, func(c *context, n *ast.Comment) {
		for _, b := range n.CodeBlocks() {
			if b.Type == ast.CodeBlockFenced && b.InfoString == nil && len(b.Lines) > 0 {
				line := b.Lines[0]
				c.reportSpan(codeMissingCodeBlockLanguageInDocComment, line.Offset, line.Offset+line.Length)
			}
		}
	})
	defineNode(codeLinesLongerThan80Chars, checkLongLines)
	defineNode(codeEolAtEndOfFileMissing, func(c *context, n *ast.CompilationUnit) {
		text := c.file.Content
		if text == "" {
			return
		}
		offset := func() int {
			trimmed := strings.TrimRightFunc(text, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) })
			return len(utf16.Encode([]rune(trimmed)))
		}
		switch {
		case strings.HasSuffix(text, "\n\n"), strings.HasSuffix(text, "\r\r"), strings.HasSuffix(text, "\r\n\r\n"):
			start := offset()
			code := codeEolAtEndOfFileTooMany
			if sdkver.Before(3, 13, 0) {
				code = codeEolAtEndOfFile
			}
			c.reportSpan(code, start, start+1)
		case !strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\r"):
			start := offset()
			code := codeEolAtEndOfFileMissing
			if sdkver.Before(3, 13, 0) {
				code = codeEolAtEndOfFile
			}
			c.reportSpan(code, start, start+1)
		}
	})
	defineNode(codeFlutterStyleTodos, func(c *context, n *ast.CompilationUnit) {
		for t := n.BeginToken(); t != nil; t = t.Next {
			for p := t.PrecedingComments(); p != nil && p.IsCommentToken(); p = p.Next {
				if s := p.Lexeme(); todoComment().MatchString(s) && !flutterTodoComment().MatchString(s) {
					c.report(codeFlutterStyleTodos, p)
				}
			}
			if t.Next == t {
				break
			}
		}
	})
	define(codeAvoidEscapingInnerQuotes.Name, func(r *registry) {
		check := func(c *context, at ast.Node, text string, single bool) {
			a, b := "'", "\""
			if !single {
				a, b = b, a
			}
			if strings.Contains(text, a) && !strings.Contains(text, b) {
				c.report(codeAvoidEscapingInnerQuotes, at, a, b)
			}
		}
		on(r, func(c *context, n *ast.SimpleStringLiteral) {
			if !n.IsRaw() && !n.IsMultiline() {
				check(c, n, n.Value(), n.IsSingleQuoted())
			}
		})
		on(r, func(c *context, n *ast.StringInterpolation) {
			if !n.IsRaw() && !n.IsMultiline() {
				var text strings.Builder
				for _, e := range n.Elements().Slice() {
					if s, ok := e.(*ast.InterpolationString); ok {
						text.WriteString(s.Value())
					}
				}
				check(c, n, text.String(), n.IsSingleQuoted())
			}
		})
	})
	define(codeLeadingNewlinesInMultilineStrings.Name, func(r *registry) {
		check := func(c *context, at ast.Node, lexeme string, raw bool) {
			i := 3
			if raw {
				i++
			}
			if c.line(at.Offset()) != c.line(at.End()) &&
				(len(lexeme) <= i || lexeme[i] != '\n' && lexeme[i] != '\r') {
				c.report(codeLeadingNewlinesInMultilineStrings, at)
			}
		}
		on(r, func(c *context, n *ast.SimpleStringLiteral) {
			if n.IsMultiline() {
				check(c, n, n.Literal().Lexeme(), n.IsRaw())
			}
		})
		on(r, func(c *context, n *ast.StringInterpolation) {
			if first, ok := n.Elements().FirstOrNull().(*ast.InterpolationString); ok && n.IsMultiline() {
				check(c, n, first.Contents().Lexeme(), n.IsRaw())
			}
		})
	})
	defineNode(codeUnnecessaryRawStrings, func(c *context, n *ast.SimpleStringLiteral) {
		if n.IsRaw() && !strings.ContainsAny(n.Literal().Lexeme(), "\\$") {
			c.report(codeUnnecessaryRawStrings, n)
		}
	})
	defineNode(codeUseRawStrings, func(c *context, n *ast.SimpleStringLiteral) {
		if n.IsRaw() {
			return
		}
		s := n.Literal().Lexeme()
		quotes := 1
		if n.IsMultiline() {
			quotes = 3
		}
		if len(s) < 2*quotes {
			return
		}
		s = s[quotes : len(s)-quotes]
		escape := false
		for i := 0; i+1 < len(s); i++ {
			if s[i] == '\\' {
				i++
				if s[i] != '\\' && s[i] != '$' {
					return
				}
				escape = true
			}
		}
		if escape {
			c.report(codeUseRawStrings, n)
		}
	})
	defineQuotes(codePreferSingleQuotes, true)
	defineQuotes(codePreferDoubleQuotes, false)
	defineNode(codeMissingWhitespaceBetweenAdjacentStrings, func(c *context, n *ast.AdjacentStrings) {
		if args, ok := n.Parent().(*ast.ArgumentList); ok {
			switch p := args.Parent().(type) {
			case *ast.InstanceCreationExpression:
				if ctor := p.ConstructorName().Element(); ctor != nil {
					if name := ctor.EnclosingElement().Name(); name != nil && *name == "RegExp" {
						return
					}
				}
			case *ast.MethodInvocation:
				name := p.MethodName().Name()
				if p.RealTarget() == nil && (name == "RegExp" || name == "matches") {
					return
				}
			}
		}
		const space = " \n\r\t"
		parts := n.Strings().Slice()
		for i := 0; i+1 < len(parts); i++ {
			a := stringParts(parts[i])
			b := stringParts(parts[i+1])
			if len(a) == 0 || len(b) == 0 {
				continue
			}
			last, first := a[len(a)-1], b[0]
			_, aInterpolation := parts[i].(*ast.StringInterpolation)
			_, bInterpolation := parts[i+1].(*ast.StringInterpolation)
			if (aInterpolation && last == "") || (bInterpolation && first == "") ||
				strings.HasSuffix(last, " ") || len(last) > 0 && strings.ContainsRune(space, rune(last[len(last)-1])) ||
				len(first) > 0 && strings.ContainsRune(space, rune(first[0])) {
				continue
			}
			for _, s := range a {
				if strings.ContainsAny(s, space) {
					c.report(codeMissingWhitespaceBetweenAdjacentStrings, parts[i])
					break
				}
			}
		}
	})
	define(codeNoAdjacentStringsInList.Name, func(r *registry) {
		on(r, func(c *context, n *ast.AdjacentStrings) {
			switch p := n.Parent().(type) {
			case *ast.ListLiteral, *ast.ForElement:
			case *ast.SetOrMapLiteral:
				if p.IsMap() {
					return
				}
			case *ast.IfElement:
				value := p.ElseElement()
				if value == nil {
					value = p.ThenElement()
				}
				if value != n {
					return
				}
			default:
				return
			}
			c.report(codeNoAdjacentStringsInList, n)
		})
		on(r, func(c *context, n *ast.SwitchPatternCase) {
			if list, ok := n.GuardedPattern().Pattern().UnParenthesized().(*ast.ListPattern); ok {
				for _, element := range list.Elements().Slice() {
					if p, ok := element.(*ast.ConstantPattern); ok {
						if strings, ok := p.Expression().UnParenthesized().(*ast.AdjacentStrings); ok {
							c.report(codeNoAdjacentStringsInList, strings)
						}
					}
				}
			}
		})
	})
}

func checkLongLines(c *context, n *ast.CompilationUnit) {
	starts := n.LineInfo().LineStarts
	var long []int
	text := utf16.Encode([]rune(c.file.Content))
	endOf := func(i int) int {
		if i+1 == len(starts) {
			return n.End()
		}
		end := starts[i+1] - 1
		if end > starts[i] && end < len(text) && text[end] == '\n' && text[end-1] == '\r' {
			end--
		}
		return end
	}
	for i, start := range starts {
		if endOf(i)-start > 80 {
			long = append(long, i)
		}
	}
	if len(long) == 0 {
		return
	}
	allowed := map[int]bool{}
	pathLike := func(s string) bool { return strings.ContainsAny(s, "/\\") }
	for t := n.BeginToken(); t != nil; t = t.Next {
		for p := t.PrecedingComments(); p != nil && p.IsCommentToken(); p = p.Next {
			line, s := c.line(p.Offset), p.Lexeme()
			switch {
			case strings.HasPrefix(s, "///"):
				allowed[line] = allowed[line] || pathLike(s[3:])
			case strings.HasPrefix(s, "//"):
				allowed[line] = allowed[line] || pathLike(s[2:]) || strings.HasPrefix(strings.TrimSpace(s[2:]), "ignore:")
			case strings.HasPrefix(s, "/*") && strings.HasSuffix(s, "*/"):
				for i, part := range lineBreak().Split(s[2:len(s)-2], -1) {
					allowed[line+i] = allowed[line+i] || pathLike(part)
				}
			}
		}
		if t.Next == t {
			break
		}
	}
	ast.Walk(n, func(node ast.Node) bool {
		var multiline, path bool
		switch s := node.(type) {
		case *ast.SimpleStringLiteral:
			multiline, path = s.IsMultiline(), pathLike(s.Value())
		case *ast.StringInterpolation:
			multiline = s.IsMultiline()
			for _, part := range s.Elements().Slice() {
				if literal, ok := part.(*ast.InterpolationString); ok && pathLike(literal.Value()) {
					path = true
					break
				}
			}
		default:
			return true
		}
		if line := c.line(node.Offset()); multiline {
			for end := c.line(node.End()); line <= end; line++ {
				allowed[line] = true
			}
		} else if path {
			allowed[line] = true
		}
		return false
	})
	for _, i := range long {
		if !allowed[i+1] {
			c.reportSpan(codeLinesLongerThan80Chars, starts[i]+80, endOf(i))
		}
	}
}

func defineQuotes(code *diagnostic.Code, single bool) {
	quote := `"`
	if single {
		quote = "'"
	}
	define(code.Name, func(r *registry) {
		on(r, func(c *context, n *ast.SimpleStringLiteral) {
			if n.IsSingleQuoted() != single && !strings.Contains(n.Value(), quote) && ancestor[*ast.StringInterpolation](n) == nil {
				c.report(code, n.Literal())
			}
		})
		on(r, func(c *context, n *ast.StringInterpolation) {
			if n.IsSingleQuoted() == single || ancestor[*ast.StringInterpolation](n) != nil {
				return
			}
			for _, part := range n.Elements().Slice() {
				switch e := part.(type) {
				case *ast.InterpolationString:
					if strings.Contains(e.Value(), quote) {
						return
					}
				case *ast.InterpolationExpression:
					found := false
					ast.Walk(e, func(x ast.Node) bool {
						switch x.(type) {
						case *ast.SimpleStringLiteral, *ast.StringInterpolation:
							found = true
						}
						return !found
					})
					if found {
						return
					}
				}
			}
			c.report(code, n)
		})
	})
}

func stringParts(s ast.StringLiteral) []string {
	switch n := s.(type) {
	case *ast.SimpleStringLiteral:
		return []string{n.Value()}
	case *ast.StringInterpolation:
		var parts []string
		for _, e := range n.Elements().Slice() {
			if t, ok := e.(*ast.InterpolationString); ok {
				parts = append(parts, t.Value())
			}
		}
		return parts
	default:
		return nil
	}
}
