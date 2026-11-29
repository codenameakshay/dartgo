package verify

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Hand port of todo_finder.dart: TODO, FIXME, HACK and UNDONE comments are
// reported as diagnostics of type TODO.

type TodoFinder = *todoFinder

type todoFinder struct{ reporter DiagnosticReporter }

func NewTodoFinder(diagnosticReporter DiagnosticReporter) TodoFinder {
	return &todoFinder{diagnosticReporter}
}

// Dart RegExp uses ECMAScript's whitespace, not Go's ASCII-only \s.
const todoREWhitespace = `[\t-\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var todoCommentNewlineAndMarker = regexp.MustCompile(todoREWhitespace + `*\n` + todoREWhitespace + `*\*` + todoREWhitespace + "*")

type lineCol struct{ line, column int }

func todoLocation(li *ast.LineInfo, offset int) lineCol {
	line := sort.Search(len(li.LineStarts), func(i int) bool { return li.LineStarts[i] > offset }) - 1
	if line < 0 {
		line = 0
	}
	return lineCol{line + 1, offset - li.LineStarts[line] + 1}
}

func (f *todoFinder) FindIn(unit *ast.CompilationUnit) {
	li := unit.LineInfo()
	for token := unit.BeginToken(); token != nil && (!token.IsEOF() || token.PrecedingComments() != nil); {
		for c := token.PrecedingComments(); c != nil; {
			if c.Type == scanner.TokenTypeSingleLineComment || c.Type == scanner.TokenTypeMultiLineComment {
				c = f.scrape(c, li)
			} else {
				c = c.Next
			}
		}
		if token.Next == token {
			break
		}
		token = token.Next
	}
}

func trimRight(s string) string {
	return strings.TrimRightFunc(s, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) })
}

func todoStringLength(s string) int { return len(utf16.Encode([]rune(s))) }

func (f *todoFinder) scrape(comment *scanner.Token, li *ast.LineInfo) *scanner.Token {
	next := comment.Next
	var loc *lineCol
	m := &todoMatcher{s: comment.Lexeme(), startAt: 1}
	for m.moveNext() {
		todoText := m.text
		if loc == nil {
			l := todoLocation(li, comment.Offset)
			loc = &l
		}
		matchOffset := todoStringLength(m.s[:m.offset])
		offset := comment.Offset + matchOffset
		column := loc.column + matchOffset
		end := offset + todoStringLength(todoText)
		if comment.Type == scanner.TokenTypeMultiLineComment {
			if strings.HasSuffix(todoText, "*/") {
				todoText = trimRight(todoText[:len(todoText)-2])
				end = offset + todoStringLength(todoText)
			}
			todoText = todoCommentNewlineAndMarker.ReplaceAllString(todoText, " ")
		} else {
			line := loc.line
			for next != nil {
				nl := todoLocation(li, next.Offset)
				first := nl.column + strings.IndexFunc(next.Lexeme(), func(r rune) bool { return r != '/' && r != ' ' })
				isContinuation := next.Type == scanner.TokenTypeSingleLineComment &&
					!strings.HasPrefix(next.Lexeme(), "///") &&
					func() bool { line++; return nl.line == line }() &&
					nl.column == loc.column &&
					first == column+1 &&
					!(&todoMatcher{s: next.Lexeme(), startAt: 1}).moveNext()
				if !isContinuation {
					break
				}
				end = next.End()
				todoText += " " + trimRight(next.Lexeme()[first-nl.column:])
				next = next.Next
			}
		}
		f.reporter.Report(Todo_forKind(m.kind).WithArguments()(todoText).AtOffset(end-offset, offset))
	}
	return next
}

// todoMatcher is _TodoFinder: it finds the TODO-like markers of one comment.
type todoMatcher struct {
	s          string
	startAt    int
	offset     int
	text, kind string
}

func (m *todoMatcher) moveNext() bool {
	s := m.s
	for i := m.startAt; i < len(s)-3; i++ {
		switch {
		case strings.HasPrefix(s[i:], "TODO"):
			if m.check(i, i+4) {
				return true
			}
		case strings.HasPrefix(s[i:], "HACK"):
			if m.check(i, i+4) {
				return true
			}
		case strings.HasPrefix(s[i:], "FIXME"):
			if m.check(i, i+5) {
				return true
			}
		case strings.HasPrefix(s[i:], "UNDONE"):
			if m.check(i, i+6) {
				return true
			}
		}
	}
	return false
}

func (m *todoMatcher) check(from, to int) bool {
	s := m.s
	switch s[from-1] {
	case ' ', '\t', '\n', '\r', '*', '/':
	default:
		return false
	}
	if len(s) == to {
		m.match(from, to, to)
		return true
	}
	if c := s[to]; c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' {
		return false
	}
	scanFrom := to + 1
	for {
		lb := -1
		for i := scanFrom; i < len(s); i++ {
			if s[i] == '\r' || s[i] == '\n' {
				lb = i
				break
			}
		}
		if lb < 0 {
			m.match(from, to, len(s))
			return true
		}
		nextLineAt := lb
		if s[nextLineAt] == '\r' && len(s) > nextLineAt+1 && s[nextLineAt+1] == '\n' {
			nextLineAt++
		}
		i := nextLineAt + 1
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if !(len(s) > i+2 && s[i] == '*' && s[i+1] == ' ' && s[i+2] == ' ') {
			m.match(from, to, lb)
			return true
		}
		scanFrom = i + 3
	}
}

func (m *todoMatcher) match(from, kindTo, finalTo int) {
	m.offset, m.text, m.kind, m.startAt = from, m.s[from:finalTo], m.s[from:kindTo], finalTo
}
