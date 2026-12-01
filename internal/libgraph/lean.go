package libgraph

import (
	"bytes"
	"strings"
	"unsafe"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type leanFlags struct{ fs *features.FeatureSet }

func (f leanFlags) IsExperimentEnabled(flag parser.ExperimentalFlag) bool {
	for _, feature := range features.Features {
		if feature.EnableString == flag.Name() {
			return f.fs.IsEnabled(feature)
		}
	}
	return false
}

func leanScannerConfiguration(fs *features.FeatureSet) *scanner.ScannerConfiguration {
	return &scanner.ScannerConfiguration{
		EnableTripleShift:   fs.IsEnabled(features.FeatureTriple_shift),
		EnableAugmentations: fs.IsEnabled(features.FeatureAugmentations),
		SplitSurrogates:     true,
	}
}

type leanString struct {
	value string
	ok    bool
}

// leanListener reads the directives of a file from parser events. Anything the full
// parse would handle differently from a clean directive sets bad.
type leanListener struct {
	parser.NopListener
	u    *Unlinked
	bad  bool
	meta int
	only bool
	lit  *scanner.Token
	end  int

	p       *parser.Parser // set when doc comments are scanned
	fs      *features.FeatureSet
	version features.LibraryLanguageVersion
	metas   []*scanner.Token

	strs    []leanString
	names   []string
	dotted  []string
	cfgs    []Config
	combs   []Combinator
	comb    []string
	prefix  *ImportPrefix
	libName string
}

func (l *leanListener) reset() {
	l.strs = l.strs[:0]
	l.names = l.names[:0]
	l.dotted = l.dotted[:0]
	l.cfgs = nil
	l.combs = nil
	l.comb = nil
	l.prefix = nil
	l.libName = ""
}

func (l *leanListener) BeginUncategorizedTopLevelDeclaration(*scanner.Token) { l.reset() }
func (l *leanListener) HandleDirectivesOnly()                                { l.only = true }

func (l *leanListener) BeginMetadata(t *scanner.Token) {
	if l.meta == 0 {
		l.metas = append(l.metas, t)
	}
	l.meta++
}
func (l *leanListener) EndMetadata(_, _, _ *scanner.Token) { l.meta-- }

// docs is the `@docImport`s of the doc comment of a directive, found like AstBuilder.findComment.
func (l *leanListener) docs(keyword *scanner.Token) []Directive {
	if l.p == nil {
		return nil
	}
	dartdoc := l.p.FindDartDoc(keyword)
	for i := len(l.metas) - 1; dartdoc == nil && i >= 0; i-- {
		dartdoc = l.p.FindDartDoc(l.metas[i])
	}
	if dartdoc == nil {
		return nil
	}
	return docImports(astbuilder.NewDocCommentBuilder(l.p, nil, "", l.fs, l.version, &ast.LineInfo{}, dartdoc).Build())
}

func (l *leanListener) HandleRecoverableError(*diag.Message, *scanner.Token, *scanner.Token) {
	l.bad = true
}
func (l *leanListener) HandleErrorToken(*scanner.Token) { l.bad = true }
func (l *leanListener) HandleExperimentNotEnabled(parser.ExperimentalFlag, *scanner.Token, *scanner.Token) {
	l.bad = true
}
func (l *leanListener) HandleUnescapeError(*diag.Message, *scanner.Token, int, int) { l.bad = true }
func (l *leanListener) HandleInvalidStatement(*scanner.Token, *diag.Message)        { l.bad = true }
func (l *leanListener) HandleInvalidTopLevelDeclaration(*scanner.Token)             { l.bad = true }
func (l *leanListener) HandleRecoverImport(*scanner.Token)                          { l.bad = true }

func (l *leanListener) BeginLiteralString(t *scanner.Token) {
	if l.meta == 0 {
		l.lit = t
	}
}

func (l *leanListener) HandleAdjacentStringLiterals(*scanner.Token, int) {
	if l.meta == 0 {
		l.bad = true
	}
}

func (l *leanListener) EndLiteralString(interpolations int, _ *scanner.Token) {
	if l.meta != 0 {
		return
	}
	if interpolations != 0 || l.lit == nil {
		l.bad = true
		return
	}
	l.strs = append(l.strs, leanString{stringValue(l.lit, l), true})
}

func stringValue(t *scanner.Token, l *leanListener) string {
	lex := t.Lexeme()
	if n := len(lex); n >= 2 && (lex[0] == '\'' || lex[0] == '"') && lex[n-1] == lex[0] &&
		!(n >= 6 && lex[1] == lex[0] && lex[2] == lex[0]) && strings.IndexByte(lex, '\\') < 0 {
		return strings.Clone(lex[1 : n-1])
	}
	return strings.Clone(parser.UnescapeString(lex, t, l))
}

func (l *leanListener) HandleIdentifier(t *scanner.Token, ctx parser.IdentifierContext) {
	if l.meta != 0 {
		return
	}
	switch {
	case ctx == parser.IdentifierContextDottedName || ctx == parser.IdentifierContextDottedNameContinuation:
		l.names = append(l.names, t.Lexeme())
	case ctx == parser.IdentifierContextCombinator:
		l.comb = append(l.comb, strings.Clone(t.Lexeme()))
	case ctx == parser.IdentifierContextImportPrefixDeclaration:
		l.prefix = &ImportPrefix{}
		if !t.IsSynthetic() {
			name := strings.Clone(t.Lexeme())
			l.prefix.Name = &name
		}
	case ctx.InLibraryOrPartOfDeclaration():
		if ctx.IsContinuation() {
			l.libName += "." + t.Lexeme()
		} else {
			l.libName = t.Lexeme()
		}
	}
}

func (l *leanListener) HandleDottedName(count int, _ *scanner.Token) {
	if l.meta != 0 {
		return
	}
	if count != len(l.names) {
		l.bad = true
		return
	}
	l.dotted = append(l.dotted, strings.Clone(strings.Join(l.names, ".")))
	l.names = l.names[:0]
}

func (l *leanListener) popString() leanString {
	if len(l.strs) == 0 {
		l.bad = true
		return leanString{}
	}
	s := l.strs[len(l.strs)-1]
	l.strs = l.strs[:len(l.strs)-1]
	return s
}

func (l *leanListener) EndConditionalUri(_, _, eq *scanner.Token) {
	if l.meta != 0 {
		return
	}
	uri := l.popString()
	var cfg Config
	if eq != nil {
		cfg.Value = l.popString().value
	}
	if len(l.dotted) == 0 {
		l.bad = true
		return
	}
	cfg.Name = l.dotted[len(l.dotted)-1]
	l.dotted = l.dotted[:len(l.dotted)-1]
	if uri.ok {
		s := uri.value
		cfg.URI = &s
	}
	l.cfgs = append(l.cfgs, cfg)
}

func (l *leanListener) HandleImportPrefix(deferred, as *scanner.Token) {
	if l.meta != 0 {
		return
	}
	if as != nil {
		if l.prefix == nil {
			l.prefix = &ImportPrefix{}
		}
		l.prefix.Deferred = deferred != nil
	} else {
		l.prefix = nil
	}
}

func (l *leanListener) finishCombinator(show bool) {
	l.combs = append(l.combs, Combinator{Show: show, Names: l.comb})
	l.comb = nil
}

func (l *leanListener) EndShow(*scanner.Token) { l.finishCombinator(true) }
func (l *leanListener) EndHide(*scanner.Token) { l.finishCombinator(false) }

func (l *leanListener) uri() *string {
	s := l.popString()
	if len(l.strs) != 0 {
		l.bad = true
	}
	if !s.ok {
		return nil
	}
	return &s.value
}

func (l *leanListener) semi(t *scanner.Token) {
	if t == nil {
		l.bad = true
		return
	}
	l.end = max(l.end, t.End())
}

func (l *leanListener) EndTopLevelDeclaration(*scanner.Token) {
	l.metas = l.metas[:0]
	if l.only {
		l.bad = true
	}
}

func (l *leanListener) EndImport(kw, semi *scanner.Token) {
	l.semi(semi)
	d := Directive{Offset: kw.Offset, Configs: l.cfgs, Combinators: l.combs, Prefix: l.prefix}
	d.URI = l.uri()
	l.u.Imports = append(l.u.Imports, d)
	if d.URI != nil && *d.URI == "dart:core" {
		l.u.HasDartCoreImport = true
	}
}

func (l *leanListener) EndExport(kw, semi *scanner.Token) {
	l.semi(semi)
	d := Directive{Offset: kw.Offset, Configs: l.cfgs, Combinators: l.combs}
	d.URI = l.uri()
	l.u.Exports = append(l.u.Exports, d)
}

func (l *leanListener) EndPart(kw, semi *scanner.Token) {
	l.semi(semi)
	d := Directive{Offset: kw.Offset}
	d.URI = l.uri()
	l.u.Parts = append(l.u.Parts, d)
}

func (l *leanListener) EndLibraryName(kw, semi *scanner.Token, hasName bool) {
	l.semi(semi)
	if !l.u.HasLibrary {
		l.u.LibraryDocs = l.docs(kw)
	}
	l.u.HasLibrary = true
	l.u.LibraryName = nil
	if hasName {
		name := strings.Clone(l.libName)
		l.u.LibraryName = &name
	}
}

func (l *leanListener) EndPartOf(kw, _, semi *scanner.Token, hasName bool) {
	l.semi(semi)
	if hasName {
		if !l.u.HasPartOfName {
			l.u.HasPartOfName = true
			l.u.PartOfName = strings.Clone(l.libName)
			l.u.PartOfNameDocs = l.docs(kw)
		}
		return
	}
	uri := l.uri()
	if !l.u.HasPartOfURI {
		l.u.HasPartOfURI = true
		l.u.PartOfURI = uri
		l.u.PartOfURIDocs = l.docs(kw)
	}
}

func isIdentByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$'
}

// lateDirective only scans the remainder if it contains a possible directive
// word. The parser can recover directives after modifiers or metadata, even
// with a missing URI, so the prefilter cannot use position or operand shape.
func lateDirective(rest string, fs *features.FeatureSet) bool {
	for _, w := range [...]string{"import", "export", "part", "library"} {
		for i := 0; ; {
			j := strings.Index(rest[i:], w)
			if j < 0 {
				break
			}
			j += i
			i = j + len(w)
			if j > 0 && isIdentByte(rest[j-1]) || i < len(rest) && isIdentByte(rest[i]) || inCommentLine(rest, j) {
				continue
			}
			return lateDirectiveToken(rest, fs)
		}
	}
	return false
}

// lateDirectiveToken reports a directive keyword outside every bracket, unless it
// is used as a name (after `.`, or before `=`, `:`, `,`, `(`, `.`, `?.` or `<`), or
// any scanner error, since the full parser's recovery of malformed code is not
// modelled here.
func lateDirectiveToken(rest string, fs *features.FeatureSet) bool {
	sc := scanner.NewUtf8BytesScanner(rest, leanScannerConfiguration(fs), false, nil, false)
	first := sc.Tokenize()
	if sc.HasErrors() {
		return true
	}
	depth := 0
	var prev *scanner.Token
	for t := first; !t.IsEOF(); prev, t = t, t.Next {
		switch t.Type {
		case scanner.TokenTypeOpenCurlyBracket, scanner.TokenTypeOpenParen, scanner.TokenTypeOpenSquareBracket, scanner.TokenTypeStringInterpolationExpression:
			depth++
		case scanner.TokenTypeCloseCurlyBracket, scanner.TokenTypeCloseParen, scanner.TokenTypeCloseSquareBracket:
			depth--
			if depth < 0 {
				return true
			}
		case scanner.KeywordImport, scanner.KeywordExport, scanner.KeywordPart, scanner.KeywordLibrary:
			if depth > 0 || prev != nil && (prev.Type == scanner.TokenTypePeriod || prev.Type == scanner.TokenTypeQuestionPeriod) {
				continue
			}
			switch t.Next.Type {
			case scanner.TokenTypeEq, scanner.TokenTypeColon, scanner.TokenTypeComma, scanner.TokenTypeOpenParen,
				scanner.TokenTypePeriod, scanner.TokenTypeQuestionPeriod, scanner.TokenTypeLt:
				continue
			}
			return true
		}
	}
	return depth != 0
}

// inCommentLine reports whether the line holding s[j] starts with `//` or `*`. A
// directive keyword there is in a comment, a multi-line string, or follows a `*`
// operator, and none of those can start a directive unless a block comment ends
// earlier on the line.
func inCommentLine(s string, j int) bool {
	k := strings.LastIndexByte(s[:j], '\n') + 1
	line := strings.TrimLeft(s[k:j], " \t\r")
	if strings.HasPrefix(line, "//") {
		return true
	}
	return strings.HasPrefix(line, "*") && !strings.Contains(line, "*/")
}

// byteIndex is the index in s of UTF-16 code unit offset off.
func byteIndex(s string, off int) int {
	units := 0
	for i, r := range s {
		if units >= off {
			return i
		}
		units++
		if r >= 0x10000 {
			units++
		}
	}
	return len(s)
}

// Why the full parse is needed: the reasons leanRead gives up.
const (
	leanOK    = ""
	leanScan  = "scanner error"
	leanEvent = "parser error or unusual event"
	leanLate  = "directive after a declaration"
	leanPanic = "parser panic"
)

// leanDirectives reads the directives of data without building a syntax tree. ok is
// false when the full parse could read the file differently; the caller then parses
// fully. override is the language version comment in either case.
func leanDirectives(data []byte, forOverriding, fs *features.FeatureSet, pkg features.Version) (u *Unlinked, override *features.Version, ok bool) {
	u, override, why := leanRead(data, forOverriding, fs, pkg)
	return u, override, why == leanOK
}

// leanRead always reads what it can; why says whether the result can be trusted.
func leanRead(data []byte, forOverriding, fs *features.FeatureSet, pkg features.Version) (u *Unlinked, override *features.Version, why string) {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	var src string
	if len(data) > 0 {
		src = unsafe.String(&data[0], len(data))
	}
	changed := func(sc *scanner.Utf8BytesScanner, t *scanner.Token) {
		major, minor := t.Major(), t.Minor()
		if major < 0 || minor < 0 {
			return
		}
		v := features.Version{Major: major, Minor: minor}
		override = &v
		if v.Compare(features.CurrentVersion) > 0 {
			override = nil
		} else {
			fs = forOverriding.RestrictToVersion(v)
			sc.SetConfiguration(leanScannerConfiguration(fs))
		}
	}
	withDocs := bytes.Contains(data, []byte("@docImport"))
	sc := scanner.NewUtf8BytesScanner(src, leanScannerConfiguration(fs), withDocs, changed, false)
	tokens := sc.TokenizeDirectives()
	l := &leanListener{u: &Unlinked{}}
	defer func() {
		if recover() != nil {
			u, why = l.u, leanPanic
		}
	}()
	p := parser.NewParser(l, leanFlags{fs}, true)
	if withDocs {
		l.p, l.fs = p, fs
		l.version = features.LibraryLanguageVersion{Package: pkg, Override: override}
	}
	p.ParseDirectives(tokens)
	switch {
	case sc.HasErrors():
		why = leanScan
	case l.bad || l.meta != 0:
		why = leanEvent
	case lateDirective(src[byteIndex(src, l.end):], fs):
		why = leanLate
	}
	return l.u, override, why
}
