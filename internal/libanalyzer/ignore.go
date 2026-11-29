package libanalyzer

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Port of ignore_comments/ignore_info.dart.

// IgnoredElement is one entry of an `// ignore:` or `// ignore_for_file:` comment.
type IgnoredElement struct {
	Kind ignoredKind
	// Name is the lower-cased diagnostic name (IgnoredName) or type (IgnoredType),
	// or the text of a trailing comment (IgnoredComment).
	Name       string
	PluginName *string
	Offset     int
	Length     int
}

type ignoredKind int

const (
	IgnoredName ignoredKind = iota
	IgnoredType
	IgnoredComment
)

func (e *IgnoredElement) matches(code *diagnostic.Code) bool {
	switch e.Kind {
	case IgnoredName:
		if e.PluginName != nil {
			return false
		}
		if e.Name == strings.ToLower(code.Name) {
			return true
		}
		unique := strings.ToLower(code.Unique())
		if i := strings.IndexByte(unique, '.'); i >= 0 {
			unique = unique[i+1:]
		}
		return e.Name == unique
	case IgnoredType:
		switch code.Type {
		case diagnostic.TypeHint:
			return e.Name == "hint"
		case diagnostic.TypeLint:
			return e.Name == "lint"
		case diagnostic.TypeStaticWarning:
			return e.Name == "warning"
		}
	}
	return false
}

// IgnoreInfo is the ignore comments of a file.
type IgnoreInfo struct {
	OnLine  map[int][]*IgnoredElement
	ForFile []*IgnoredElement
	lines   *ast.LineInfo
}

func (i *IgnoreInfo) HasIgnores() bool { return len(i.OnLine) > 0 || len(i.ForFile) > 0 }

// Ignored reports whether d is ignored on its line or for the file.
func (i *IgnoreInfo) Ignored(d *diagnostic.Diagnostic) bool {
	line, _ := location(i.lines, d.Offset)
	for _, e := range i.ForFile {
		if e.matches(d.Code) {
			return true
		}
	}
	for _, e := range i.OnLine[line] {
		if e.matches(d.Code) {
			return true
		}
	}
	return false
}

// location is LineInfo.getLocation: the 1-based line and column of offset.
func location(lines *ast.LineInfo, offset int) (line, column int) {
	starts := lines.LineStarts
	lo, hi := 0, len(starts)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if starts[mid] <= offset {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if len(starts) == 0 {
		return 1, offset + 1
	}
	return lo + 1, offset - starts[lo] + 1
}

// NewIgnoreInfo is IgnoreInfo.forDart. content is the parsed text.
func NewIgnoreInfo(unit *ast.CompilationUnit, content string) *IgnoreInfo {
	info := &IgnoreInfo{OnLine: map[int][]*IgnoredElement{}, lines: unit.LineInfo()}
	var text []uint16
	for _, comment := range IgnoreComments(unit) {
		lexeme := comment.Lexeme()
		if strings.Contains(lexeme, "ignore:") {
			if text == nil {
				text = utf16.Encode([]rune(content))
			}
			line, column := location(info.lines, comment.Offset)
			start := info.lines.LineStarts[line-1]
			before := string(utf16.Decode(text[start : start+column-1]))
			if strings.TrimFunc(before, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) }) == "" {
				line++
			}
			info.OnLine[line] = append(info.OnLine[line], IgnoredElements(comment)...)
		} else if strings.Contains(lexeme, "ignore_for_file:") {
			info.ForFile = append(info.ForFile, IgnoredElements(comment)...)
		}
	}
	return info
}

// IgnoreComments returns the ignore comments attached to tokens in unit.
func IgnoreComments(unit *ast.CompilationUnit) []*scanner.Token {
	var result []*scanner.Token
	preceding := func(t *scanner.Token) {
		for c := t.PrecedingComments(); c != nil; c = c.Next {
			if l := c.Lexeme(); isIgnoreComment(l) || isIgnoreForFileComment(l) {
				result = append(result, c)
			}
		}
	}
	t := unit.BeginToken()
	for t != t.Next {
		preceding(t)
		t = t.Next
	}
	preceding(t)
	return result
}

func isIgnoreComment(s string) bool {
	if len(s) < 9 || s[0] != '/' || s[1] != '/' {
		return false
	}
	from := 2
	for from < len(s) && s[from] == '/' {
		from++
	}
	for from < len(s) && s[from] == ' ' {
		from++
	}
	return strings.HasPrefix(s[from:], "ignore:")
}

func isIgnoreForFileComment(s string) bool {
	if len(s) < 18 || s[0] != '/' || s[1] != '/' {
		return false
	}
	from := 2
	for from < len(s) && s[from] == ' ' {
		from++
	}
	return strings.HasPrefix(s[from:], "ignore_for_file:")
}

func isLetter(c uint16) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func isWordChar(c uint16) bool {
	return isLetter(c) || c >= '0' && c <= '9' || c == '_'
}
func isSpace(c uint16) bool      { return c == ' ' || c == '\t' }
func isWhitespace(c uint16) bool { return isSpace(c) || c == '\n' || c == '\r' }

// IgnoredElements parses the diagnostic names, types and explanation in comment.
func IgnoredElements(comment *scanner.Token) []*IgnoredElement {
	lexeme := utf16.Encode([]rune(comment.Lexeme()))
	str := func(from, to int) string { return string(utf16.Decode(lexeme[from:to])) }
	var result []*IgnoredElement
	offset := 0
	for i, c := range lexeme {
		if c == ':' {
			offset = i + 1
			break
		}
	}
	n := len(lexeme)
	skipPastWhitespace := func() {
		for offset < n && isWhitespace(lexeme[offset]) {
			offset++
		}
	}
	readWord := func() {
		if !isLetter(lexeme[offset]) && lexeme[offset] != '_' {
			return
		}
		offset++
		for offset < n && isWordChar(lexeme[offset]) {
			offset++
		}
	}
	has := false
	trailing := func(from, at int) []*IgnoredElement {
		if has {
			result = append(result, &IgnoredElement{Kind: IgnoredComment, Name: str(from, n), Offset: comment.Offset + at})
		}
		return result
	}
	for {
		skipPastWhitespace()
		if offset == n {
			return result
		}
		wordOffset := offset
		readWord()
		if wordOffset == offset {
			return trailing(offset, wordOffset)
		}
		word := str(wordOffset, offset)
		if strings.ToLower(word) == "type" {
			skipPastWhitespace()
			if offset == n || lexeme[offset] != '=' {
				return result
			}
			offset++
			skipPastWhitespace()
			if offset == n {
				return result
			}
			typeOffset := offset
			readWord()
			if typeOffset == offset {
				return trailing(offset, wordOffset)
			}
			if offset < n && !isSpace(lexeme[offset]) && lexeme[offset] != ',' {
				return trailing(wordOffset, wordOffset)
			}
			has = true
			result = append(result, &IgnoredElement{Kind: IgnoredType, Name: strings.ToLower(str(typeOffset, offset)), Offset: comment.Offset + wordOffset, Length: offset - wordOffset})
		} else {
			var pluginName *string
			if offset < n && lexeme[offset] == '/' {
				plugin := word
				pluginName = &plugin
				offset++
				if offset == n {
					return result
				}
				nameOffset := offset
				readWord()
				word = str(nameOffset, offset)
				if nameOffset == offset {
					return trailing(offset, nameOffset)
				}
			}
			if offset < n && !isSpace(lexeme[offset]) && lexeme[offset] != ',' {
				return trailing(wordOffset, wordOffset)
			}
			has = true
			result = append(result, &IgnoredElement{Kind: IgnoredName, Name: strings.ToLower(word), PluginName: pluginName, Offset: comment.Offset + wordOffset})
		}
		if offset == n {
			return result
		}
		skipPastWhitespace()
		if offset == n {
			return result
		}
		if lexeme[offset] != ',' {
			return trailing(offset, wordOffset)
		}
		offset++
		if offset == n {
			return result
		}
	}
}
