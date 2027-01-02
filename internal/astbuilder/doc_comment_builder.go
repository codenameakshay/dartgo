// Hand-maintained port of pkg/analyzer/lib/src/fasta/doc_comment_builder.dart.
// Text is held as UTF-16 code units so that offsets and indexes match Dart's.

package astbuilder

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

type units = []uint16

func toUnits(s string) units { return utf16.Encode([]rune(s)) }

func fromUnits(u units) string { return string(utf16.Decode(u)) }

func indexOfUnit(u units, c uint16, from int) int {
	for i := from; i < len(u); i++ {
		if u[i] == c {
			return i
		}
	}
	return -1
}

func indexOfPair(u units, a, b uint16, from int) int {
	for i := from; i+1 < len(u); i++ {
		if u[i] == a && u[i+1] == b {
			return i
		}
	}
	return -1
}

func startsWithAt(u units, ascii string, index int) bool {
	if index < 0 || index+len(ascii) > len(u) {
		return false
	}
	for i := 0; i < len(ascii); i++ {
		if u[index+i] != uint16(ascii[i]) {
			return false
		}
	}
	return true
}

func isWS(c uint16) bool { return parser.IsWhitespace(int(c)) }

func isRightCurlyBrace(c uint16) bool { return c == 0x7D }

func isEqualSign(c uint16) bool { return c == 0x3D }

func readWhitespace(content units, index int) int {
	length := len(content)
	if index >= length {
		return index
	}
	for isWS(content[index]) {
		index++
		if index >= length {
			return index
		}
	}
	return index
}

func findCommentReferenceEnd(comment units, index, end int) int {
	if index >= end || !parser.IsLetter(int(comment[index])) {
		return index
	}
	for index < end && parser.IsLetterOrDigit(int(comment[index])) {
		index++
	}
	if index >= end || comment[index] != 0x2E {
		return index
	}
	index++
	if index >= end || !parser.IsLetter(int(comment[index])) {
		return index
	}
	index++
	for index < end && parser.IsLetterOrDigit(int(comment[index])) {
		index++
	}
	return index
}

func isLinkText(comment units, rightIndex int, canBeLinkReference bool) bool {
	length := len(comment)
	index := rightIndex + 1
	if index >= length {
		return false
	}
	ch := comment[index]
	if ch == 0x28 {
		return true
	}
	if canBeLinkReference && ch == 0x3A {
		return true
	}
	for isWS(ch) {
		index++
		if index >= length {
			return false
		}
		ch = comment[index]
	}
	return ch == 0x5B
}

type docLine struct {
	offset  int
	content units
}

type characterSequence interface {
	offset() int
	next() (docLine, bool)
}

func newCharacterSequence(token *scanner.Token) characterSequence {
	if strings.HasPrefix(token.Lexeme(), "///") {
		return &singleLineSequence{token: token, off: -1}
	}
	return &multiLineSequence{lexeme: toUnits(token.Lexeme()), tokenOffset: token.Offset, off: -1, end: -1}
}

type multiLineSequence struct {
	lexeme      units
	tokenOffset int
	off         int
	end         int
}

func (s *multiLineSequence) offset() int { return s.off }

func indexOfEndOfLine(content units, start int) int {
	end := indexOfUnit(content, '\n', start)
	if end == -1 {
		return len(content)
	}
	if end > start && content[end-1] == '\r' && !sdkver.Before(3, 14, 0) {
		end--
	}
	return end
}

func (s *multiLineSequence) next() (docLine, bool) {
	lexeme, tokenOffset := s.lexeme, s.tokenOffset
	// Before Dart 3.14 the last line included the end of the comment.
	hasEnd := len(lexeme) >= 2 && startsWithAt(lexeme, "*/", len(lexeme)-2) && !sdkver.Before(3, 14, 0)
	if s.off == -1 {
		s.off = tokenOffset
		endIndex := indexOfEndOfLine(lexeme, 0)
		if endIndex == len(lexeme) && hasEnd {
			endIndex -= 2
		}
		s.end = tokenOffset + endIndex
		return docLine{s.off, lexeme[s.off-tokenOffset : endIndex]}, true
	}
	if s.end == tokenOffset+len(lexeme)-2 && hasEnd {
		return docLine{}, false
	}
	s.off = s.end + 1
	if s.off-tokenOffset >= len(lexeme) {
		return docLine{}, false
	}
	for isWS(lexeme[s.off-tokenOffset]) {
		s.off++
		if s.off-tokenOffset >= len(lexeme) {
			return docLine{}, false
		}
	}
	endIndex := indexOfEndOfLine(lexeme, s.off-tokenOffset)
	lineIncludesEnd := endIndex == len(lexeme) && hasEnd
	if lineIncludesEnd {
		endIndex -= 2
	}
	s.end = tokenOffset + endIndex
	if startsWithAt(lexeme, "* ", s.off-tokenOffset) {
		s.off += 2
	} else if s.end == s.off+1 && lexeme[s.off-tokenOffset] == '*' {
		s.off++
	}
	if lineIncludesEnd && s.off == s.end {
		return docLine{}, false
	}
	return docLine{s.off, lexeme[s.off-tokenOffset : endIndex]}, true
}

type singleLineSequence struct {
	token *scanner.Token
	off   int
}

func (s *singleLineSequence) offset() int { return s.off }

func (s *singleLineSequence) next() (docLine, bool) {
	if s.off == -1 {
		s.off = s.token.Offset
	} else {
		for {
			next := s.token.Next
			if next == nil {
				return docLine{}, false
			}
			s.token = next
			s.off = next.Offset
			if strings.HasPrefix(s.token.Lexeme(), "///") {
				break
			}
		}
	}
	prefixLength := 3
	if strings.HasPrefix(s.token.Lexeme(), "/// ") && !sdkver.Before(3, 14, 0) {
		prefixLength++
	}
	s.off += prefixLength
	return docLine{s.off, toUnits(s.token.Lexeme())[prefixLength:]}, true
}

type blockDocDirectiveBuilder struct {
	openingTag         *ast.DocDirectiveTag
	closingTag         *ast.DocDirectiveTag
	innerDocDirectives []ast.DocDirective
}

func (b *blockDocDirectiveBuilder) build() *ast.BlockDocDirective {
	if b.openingTag == nil {
		panic("Attempting to build a block doc directive with no opening tag.")
	}
	return &ast.BlockDocDirective{OpeningTag: b.openingTag, ClosingTag: b.closingTag}
}

func (b *blockDocDirectiveBuilder) matches(tag *ast.DocDirectiveTag) bool {
	return b.openingTag != nil && b.openingTag.Type.OpposingName != nil && *b.openingTag.Type.OpposingName == tag.Type.Name
}

func (b *blockDocDirectiveBuilder) push(d ast.DocDirective) {
	b.innerDocDirectives = append(b.innerDocDirectives, d)
}

type directiveParser struct {
	offset        int
	contentOffset int
	nameOffset    int
	nameEnd       int
	content       units
	index         int
	end           *int
	reporter      *diagnostic.Reporter
}

func (p *directiveParser) directive(typ *ast.DocDirectiveType) *ast.DocDirectiveTag {
	if p.index == len(p.content) {
		e := p.offset + p.index
		p.end = &e
	}
	positional, named := p.parseArguments()
	return &ast.DocDirectiveTag{
		Offset:              p.offset,
		End:                 *p.end,
		NameOffset:          p.nameOffset,
		NameEnd:             p.nameEnd,
		Type:                typ,
		PositionalArguments: positional,
		NamedArguments:      named,
	}
}

func (p *directiveParser) simpleDirective(typ *ast.DocDirectiveType) *ast.SimpleDocDirective {
	return &ast.SimpleDocDirective{Tag: p.directive(typ)}
}

func (p *directiveParser) parseArgument() (arg *ast.DocDirectiveArgument, named bool) {
	onlyLettersOrDigits := true
	argumentStart := p.index
	length := len(p.content)
	for p.index < length {
		c := p.content[p.index]
		if isWS(c) {
			break
		}
		if isRightCurlyBrace(c) {
			break
		}
		if isEqualSign(c) && onlyLettersOrDigits {
			name := fromUnits(p.content[argumentStart:p.index])
			p.index++
			if p.index == length {
				return &ast.DocDirectiveArgument{
					Offset: p.contentOffset + argumentStart,
					End:    p.contentOffset + p.index,
					Name:   &name,
					Value:  "",
				}, true
			}
			valueStart := p.index
			for p.index < length {
				c := p.content[p.index]
				if isWS(c) {
					break
				}
				if isRightCurlyBrace(c) {
					break
				}
				p.index++
			}
			return &ast.DocDirectiveArgument{
				Offset: p.contentOffset + argumentStart,
				End:    p.contentOffset + p.index,
				Name:   &name,
				Value:  fromUnits(p.content[valueStart:p.index]),
			}, true
		}
		if !parser.IsLetterOrDigit(int(c)) {
			onlyLettersOrDigits = false
		}
		p.index++
	}
	return &ast.DocDirectiveArgument{
		Offset: p.contentOffset + argumentStart,
		End:    p.contentOffset + p.index,
		Value:  fromUnits(p.content[argumentStart:p.index]),
	}, false
}

func (p *directiveParser) parseArguments() (positional, named []*ast.DocDirectiveArgument) {
	if p.end != nil {
		return nil, nil
	}
	length := len(p.content)
	for p.index < length {
		if isRightCurlyBrace(p.content[p.index]) {
			p.index++
			e := p.offset + p.index
			p.end = &e
			return positional, named
		}
		arg, isNamed := p.parseArgument()
		if isNamed {
			named = append(named, arg)
		} else {
			positional = append(positional, arg)
		}
		p.index = readWhitespace(p.content, p.index)
	}
	e := p.offset + p.index
	p.end = &e
	if p.reporter != nil {
		p.reporter.Report(diagnostic.DocDirectiveMissingClosingBrace.AtOffset(1, p.offset+p.index-1))
	}
	return positional, named
}

// DocCommentBuilder temporarily stores data for a documentation Comment, which
// is ultimately built with Build.
type DocCommentBuilder struct {
	parser          *parser.Parser
	reporter        *diagnostic.Reporter
	uri             string
	featureSet      *features.FeatureSet
	languageVersion features.LibraryLanguageVersion
	lineInfo        *ast.LineInfo
	references      []*ast.CommentReference
	codeBlocks      []*ast.MdCodeBlock
	docImports      []*ast.DocImport
	docDirectives   []ast.DocDirective
	hasNodoc        bool
	startToken      *scanner.Token
	seq             characterSequence
	blockStack      []*blockDocDirectiveBuilder
}

func NewDocCommentBuilder(p *parser.Parser, r *diagnostic.Reporter, uri string, fs *features.FeatureSet, v features.LibraryLanguageVersion, lineInfo *ast.LineInfo, startToken *scanner.Token) *DocCommentBuilder {
	return &DocCommentBuilder{
		parser:          p,
		reporter:        r,
		uri:             uri,
		featureSet:      fs,
		languageVersion: v,
		lineInfo:        lineInfo,
		startToken:      startToken,
		seq:             newCharacterSequence(startToken),
	}
}

func (b *DocCommentBuilder) report(l *diagnostic.Located) {
	if b.reporter != nil {
		b.reporter.Report(l)
	}
}

func (b *DocCommentBuilder) Build() *ast.Comment {
	b.parseDocComment()
	return ast.NewComment(b.codeBlocks, b.docDirectives, b.docImports, b.hasNodoc, b.references, docTokens(b.startToken))
}

// docTokens is the comment's tokens: the run of `///` lines that starts at start,
// or start alone.
func docTokens(start *scanner.Token) []*scanner.Token {
	tokens := []*scanner.Token{start}
	if strings.HasPrefix(start.Lexeme(), "///") {
		for t := start.Next; t != nil; t = t.Next {
			if strings.HasPrefix(t.Lexeme(), "///") {
				tokens = append(tokens, t)
			}
		}
	}
	return tokens
}

func (b *DocCommentBuilder) reportMissingClosingTag(openingTag *ast.DocDirectiveTag) {
	b.report(diagnostic.DocDirectiveMissingClosingTag.WithArguments()(*openingTag.Type.OpposingName).AtOffset(openingTag.End-openingTag.Offset, openingTag.Offset))
}

func (b *DocCommentBuilder) endBlockDocDirectiveTag(p *directiveParser, typ *ast.DocDirectiveType) {
	closingTag := p.directive(typ)
	for i := len(b.blockStack) - 1; i >= 0; i-- {
		builder := b.blockStack[i]
		if builder.matches(closingTag) {
			builder.closingTag = closingTag
			b.blockStack = append(b.blockStack[:i], b.blockStack[i+1:]...)
			higher := b.blockStack[i-1]
			higher.push(builder.build())
			for _, d := range builder.innerDocDirectives {
				higher.push(d)
			}
			for len(b.blockStack) > i {
				builder := b.blockStack[i]
				b.blockStack = append(b.blockStack[:i], b.blockStack[i+1:]...)
				if builder.openingTag != nil {
					b.reportMissingClosingTag(builder.openingTag)
				}
				higher.push(builder.build())
				for _, d := range builder.innerDocDirectives {
					higher.push(d)
				}
			}
			return
		}
	}
	b.report(diagnostic.DocDirectiveMissingOpeningTag.WithArguments()(closingTag.Type.Name).AtOffset(closingTag.End-closingTag.Offset, closingTag.Offset))
	b.pushDocDirective(&ast.SimpleDocDirective{Tag: closingTag})
}

func (b *DocCommentBuilder) fencedCodeBlockDelimiter(content units, minimumTickCount int) int {
	// The SDK compares exactly three units, even for a longer opening fence.
	if minimumTickCount != 3 {
		return -1
	}
	index := readWhitespace(content, 0)
	if startsWithAt(content, "```", index) {
		return index
	}
	return -1
}

func (b *DocCommentBuilder) parseBlockDocDirectiveTag(p *directiveParser, typ *ast.DocDirectiveType) {
	opening := p.directive(typ)
	b.blockStack = append(b.blockStack, &blockDocDirectiveBuilder{openingTag: opening})
}

func (b *DocCommentBuilder) parseDocComment() {
	isPreviousLineEmpty := true
	lineInfo, ok := b.seq.next()
	b.blockStack = append(b.blockStack, &blockDocDirectiveBuilder{})
	for ok {
		offset, content := lineInfo.offset, lineInfo.content
		whitespaceEndIndex := readWhitespace(content, 0)
		if isPreviousLineEmpty && whitespaceEndIndex >= 4 {
			lineInfo, ok = b.parseIndentedCodeBlock(content)
			if ok {
				isPreviousLineEmpty = len(lineInfo.content) == 0
			}
			continue
		}
		if b.parseFencedCodeBlock(content) {
			isPreviousLineEmpty = false
		} else if b.parseDocDirectiveTag(whitespaceEndIndex, content) {
			isPreviousLineEmpty = false
		} else if b.parseDocImport(whitespaceEndIndex, content) {
			isPreviousLineEmpty = false
		} else if b.parseNodoc(whitespaceEndIndex, content) {
			isPreviousLineEmpty = false
		} else if b.startToken.Type == scanner.TokenTypeMultiLineComment && fromUnits(content) == "/**" && !sdkver.Before(3, 14, 0) {
			isPreviousLineEmpty = true
		} else {
			b.parseReferences(offset, content)
			isPreviousLineEmpty = len(content) == 0
		}
		lineInfo, ok = b.seq.next()
	}

	for len(b.blockStack) > 1 {
		builder := b.blockStack[len(b.blockStack)-1]
		b.blockStack = b.blockStack[:len(b.blockStack)-1]
		if builder.openingTag != nil {
			b.reportMissingClosingTag(builder.openingTag)
		}
		b.pushDocDirective(builder.build())
		for _, d := range builder.innerDocDirectives {
			b.pushDocDirective(d)
		}
	}

	b.docDirectives = append(b.docDirectives, b.blockStack[0].innerDocDirectives...)
}

func (b *DocCommentBuilder) parseDocDirectiveTag(index int, content units) bool {
	if !startsWithAt(content, "{@", index) {
		return false
	}
	startOffset := b.seq.offset() + index
	index += 2
	length := len(content)
	if index >= length {
		return false
	}
	nameIndex := index
	for {
		c := content[index]
		if isWS(c) || isRightCurlyBrace(c) {
			break
		}
		index++
		if index >= length {
			break
		}
	}
	nameEnd := index
	index = readWhitespace(content, index)
	name := fromUnits(content[nameIndex:nameEnd])
	p := &directiveParser{
		offset:        startOffset,
		contentOffset: b.seq.offset(),
		nameOffset:    b.seq.offset() + nameIndex,
		nameEnd:       b.seq.offset() + nameEnd,
		content:       content,
		index:         index,
		reporter:      b.reporter,
	}
	switch name {
	case "animation":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeAnimation))
		return true
	case "canonicalFor":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeCanonicalFor))
		return true
	case "category":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeCategory))
		return true
	case "end-inject-html":
		b.endBlockDocDirectiveTag(p, ast.DocDirectiveTypeEndInjectHtml)
		return true
	case "end-tool":
		b.endBlockDocDirectiveTag(p, ast.DocDirectiveTypeEndTool)
		return true
	case "endtemplate":
		b.endBlockDocDirectiveTag(p, ast.DocDirectiveTypeEndTemplate)
		return true
	case "example":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeExample))
		return true
	case "inject-html":
		b.parseBlockDocDirectiveTag(p, ast.DocDirectiveTypeInjectHtml)
		return true
	case "macro":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeMacro))
		return true
	case "subCategory":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeSubCategory))
		return true
	case "template":
		b.parseBlockDocDirectiveTag(p, ast.DocDirectiveTypeTemplate)
		return true
	case "tool":
		b.parseBlockDocDirectiveTag(p, ast.DocDirectiveTypeTool)
		return true
	case "youtube":
		b.pushDocDirective(p.simpleDirective(ast.DocDirectiveTypeYoutube))
		return true
	}
	b.report(diagnostic.DocDirectiveUnknown.WithArguments()(name).AtOffset(nameEnd-nameIndex, b.seq.offset()+nameIndex))
	return false
}

func (b *DocCommentBuilder) parseDocImport(index int, content units) bool {
	const docImportLength = len("@docImport ")
	const importLength = len("import ")
	if !startsWithAt(content, "@docImport ", index) {
		return false
	}
	index = readWhitespace(content, index+docImportLength)
	syntheticImport := "import " + fromUnits(content[index:])

	sc := scanner.NewUtf8BytesScanner(syntheticImport, scannerConfiguration(b.featureSet, false), false, nil, false)
	sc.TokenStartShift = b.seq.offset() + (index - importLength)
	token := sc.Tokenize()

	listener := NewAstBuilder(b.reporter, b.uri, true, b.featureSet, b.languageVersion, b.lineInfo, nil)
	p := parser.NewParser(listener, flags{b.featureSet}, true)
	listener.SetParser(p)
	p.ParseUnit(token)

	if len(listener.Directives()) == 0 {
		return false
	}
	if directive, ok := listener.Directives()[0].(*ast.ImportDirective); ok {
		b.docImports = append(b.docImports, &ast.DocImport{Offset: b.seq.offset(), Import: directive})
		return true
	}
	return false
}

func (b *DocCommentBuilder) parseFencedCodeBlock(content units) bool {
	index := b.fencedCodeBlockDelimiter(content, 3)
	if index == -1 {
		return false
	}
	tickCount := 0
	length := len(content)
	for content[index] == 0x60 {
		tickCount++
		index++
		if index >= length {
			break
		}
	}
	var infoString *string
	if index != length {
		infoString = parseInfoString(fromUnits(content[index:]))
	}
	lines := []ast.MdCodeBlockLine{{Offset: b.seq.offset(), Length: len(content)}}
	for {
		lineInfo, ok := b.seq.next()
		if !ok {
			break
		}
		lines = append(lines, ast.MdCodeBlockLine{Offset: lineInfo.offset, Length: len(lineInfo.content)})
		if b.fencedCodeBlockDelimiter(lineInfo.content, tickCount) > -1 {
			break
		}
	}
	b.codeBlocks = append(b.codeBlocks, &ast.MdCodeBlock{InfoString: infoString, Lines: lines, Type: ast.CodeBlockFenced})
	return true
}

func parseInfoString(text string) *string {
	text = strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF })
	if text == "" {
		return nil
	}
	return &text
}

func (b *DocCommentBuilder) parseIndentedCodeBlock(content units) (docLine, bool) {
	lines := []ast.MdCodeBlockLine{{Offset: b.seq.offset(), Length: len(content)}}
	for {
		lineInfo, ok := b.seq.next()
		if !ok {
			b.codeBlocks = append(b.codeBlocks, &ast.MdCodeBlock{Lines: lines, Type: ast.CodeBlockIndented})
			return docLine{}, false
		}
		if readWhitespace(lineInfo.content, 0) >= 4 {
			lines = append(lines, ast.MdCodeBlockLine{Offset: lineInfo.offset, Length: len(lineInfo.content)})
		} else {
			b.codeBlocks = append(b.codeBlocks, &ast.MdCodeBlock{Lines: lines, Type: ast.CodeBlockIndented})
			return lineInfo, true
		}
	}
}

func (b *DocCommentBuilder) parseNodoc(index int, content units) bool {
	const nodocLength = len("@nodoc")
	if !startsWithAt(content, "@nodoc", index) {
		return false
	}
	if len(content) == index+nodocLength || content[index+nodocLength] == 0x20 {
		b.hasNodoc = true
		return true
	}
	return false
}

func (b *DocCommentBuilder) parseOneCommentReference(source units, offset int, isSynthetic bool) *ast.CommentReference {
	cfg := &scanner.ScannerConfiguration{
		SplitSurrogates:     true,
		EnableTripleShift:   parser.ExperimentalFlagTripleShift.IsEnabledByDefault(),
		EnableAugmentations: parser.ExperimentalFlagAugmentations.IsEnabledByDefault(),
	}
	result := scanner.ScanString(fromUnits(source), cfg, false, nil, false)
	if result.HasErrors {
		return nil
	}
	token := result.Tokens
	begin := token
	var newKeyword, firstToken, firstPeriod, secondToken, secondPeriod *scanner.Token
	if sdkver.Before(3, 14, 0) && parser.Optional("new", token) {
		newKeyword = token
		token = token.Next
	}
	if token.IsIdentifier() && parser.Optional(".", token.Next) {
		secondToken = token
		secondPeriod = token.Next
		if secondPeriod.Next.IsIdentifier() && parser.Optional(".", secondPeriod.Next.Next) {
			firstToken = secondToken
			firstPeriod = secondPeriod
			secondToken = secondPeriod.Next
			secondPeriod = secondToken.Next
		}
		identifier := secondPeriod.Next
		if identifier.Kind() == scanner.KEYWORD_TOKEN && parser.Optional("new", identifier) {
			b.parser.Rewriter().ReplaceTokenFollowing(secondPeriod, scanner.NewStringTokenImplFromString(scanner.TokenTypeIdentifier, identifier.Lexeme(), identifier.CharOffset(), nil))
		}
		token = secondPeriod.Next
	}
	if token.IsEOF() {
		var prev *scanner.Token
		switch {
		case secondPeriod != nil:
			prev = secondPeriod
		case newKeyword != nil:
			prev = newKeyword
		default:
			prev = b.parser.SyntheticPreviousToken(token)
		}
		token = b.parser.Rewriter().InsertSyntheticIdentifier(prev, "")
		isSynthetic = true
		if begin == token.Next {
			begin = token
		}
	}
	var operatorKeyword *scanner.Token
	if parser.Optional("operator", token) {
		operatorKeyword = token
		token = token.Next
	}
	if token.IsUserDefinableOperator() {
		if token.Next.IsEOF() {
			return b.parseOneCommentReferenceRest(begin, offset, newKeyword, firstToken, firstPeriod, secondToken, secondPeriod, token, isSynthetic)
		}
	} else {
		if operatorKeyword != nil {
			token = operatorKeyword
		}
		if token.Next.IsEOF() && token.IsIdentifier() {
			return b.parseOneCommentReferenceRest(begin, offset, newKeyword, firstToken, firstPeriod, secondToken, secondPeriod, token, isSynthetic)
		}
	}
	return nil
}

func (b *DocCommentBuilder) parseOneCommentReferenceRest(begin *scanner.Token, referenceOffset int, newKeyword, firstToken, firstPeriod, secondToken, secondPeriod, identifierOrOperator *scanner.Token, isSynthetic bool) *ast.CommentReference {
	token := begin
	for {
		token.Offset += referenceOffset
		token = token.Next
		if token.IsEOF() {
			break
		}
	}
	identifier := ast.NewSimpleIdentifier(identifierOrOperator)
	if firstToken != nil {
		target := ast.NewPrefixedIdentifier(ast.NewSimpleIdentifier(secondToken), firstPeriod, ast.NewSimpleIdentifier(firstToken))
		expression := ast.NewPropertyAccess(secondPeriod, identifier, target)
		return ast.NewCommentReference(expression, isSynthetic, newKeyword)
	} else if secondToken != nil {
		expression := ast.NewPrefixedIdentifier(identifier, secondPeriod, ast.NewSimpleIdentifier(secondToken))
		return ast.NewCommentReference(expression, isSynthetic, newKeyword)
	}
	return ast.NewCommentReference(identifier, isSynthetic, newKeyword)
}

func (b *DocCommentBuilder) parseReferences(offset int, content units) {
	index := 0
	end := len(content)
	seenOnlyWhitespace := true
	for index < end {
		ch := content[index]
		if ch == 0x5B {
			index++
			if index < end && content[index] == 0x3A {
				index = indexOfPair(content, ':', ']', index+1) + 1
				if index == 0 || index > end {
					break
				}
			} else {
				referenceStart := index
				index = indexOfUnit(content, ']', index)
				isSynthetic := false
				if index == -1 || index >= end {
					index = findCommentReferenceEnd(content, referenceStart, end)
					isSynthetic = true
				}
				if !isLinkText(content, index, seenOnlyWhitespace) {
					reference := b.parseOneCommentReference(content[referenceStart:index], offset+referenceStart, isSynthetic)
					if reference != nil {
						b.references = append(b.references, reference)
					}
				}
			}
			seenOnlyWhitespace = false
		} else if ch == 0x60 {
			endCodeBlock := indexOfUnit(content, '`', index+1)
			if endCodeBlock != -1 && endCodeBlock < end {
				index = endCodeBlock
			}
			seenOnlyWhitespace = false
		} else if !isWS(ch) {
			seenOnlyWhitespace = false
		}
		index++
	}
}

func (b *DocCommentBuilder) pushDocDirective(d ast.DocDirective) {
	b.blockStack[len(b.blockStack)-1].push(d)
}
