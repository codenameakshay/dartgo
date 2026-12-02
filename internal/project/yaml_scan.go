package project

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// The scanner, parser and loader are a port of package:yaml 3.1.4
// (lib/src/scanner.dart, parser.dart, loader.dart). They work on UTF-16 code
// units so that columns, and so indentation, match the Dart implementation.

type ytokType uint8

const (
	tStreamStart ytokType = iota
	tStreamEnd
	tVersionDirective
	tTagDirective
	tDocumentStart
	tDocumentEnd
	tBlockSequenceStart
	tBlockMappingStart
	tBlockEnd
	tFlowSequenceStart
	tFlowSequenceEnd
	tFlowMappingStart
	tFlowMappingEnd
	tBlockEntry
	tFlowEntry
	tKey
	tValue
	tAlias
	tAnchor
	tTag
	tScalar
)

type yscalarStyle uint8

const (
	stylePlain yscalarStyle = iota
	styleSingle
	styleDouble
	styleLiteral
	styleFolded
)

type ytoken struct {
	typ   ytokType
	style yscalarStyle
	start yposition
	end   int
	// Implicit mapping tokens inserted before this token once ':' is found.
	key, mapping bool
	// value is a scalar's text, an anchor or alias name, a tag suffix or a %TAG prefix.
	value     string
	handle    string
	hasHandle bool
	major     int
	minor     int
}

type yamlError struct{ err error }

type yposition struct{ line, col, offset int }

type yamlSyntaxError struct {
	start yposition
	end   int
	msg   string
}

func (e *yamlSyntaxError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.start.line+1, e.start.col+1, e.msg)
}

// YAMLSyntaxError unpacks a YAML syntax error produced by ParseYAMLNode.
func YAMLSyntaxError(err error) (offset, length int, msg string, ok bool) {
	var ye *yamlSyntaxError
	if errors.As(err, &ye) {
		return ye.start.offset, ye.end - ye.start.offset, ye.msg, true
	}
	return 0, 0, "", false
}

func (p yposition) fail(msg string) {
	p.failThrough(p.offset, msg)
}

func (p yposition) failThrough(end int, msg string) {
	panic(yamlError{&yamlSyntaxError{p, end, strings.ToUpper(msg[:1]) + msg[1:] + "."}})
}

func (p yposition) failMessage(msg string) {
	panic(yamlError{&yamlSyntaxError{p, p.offset, msg}})
}

type ysimpleKey struct {
	tokenNumber, line, col int
	required               bool
}

type yindent struct {
	col int
	typ ytokType
}

type yscanner struct {
	src                 []uint16
	pos, line, col      int
	tokenStart          yposition
	streamStartProduced bool
	streamEndProduced   bool
	tokens              []ytoken
	head                int
	tokensParsed        int
	tokenAvailable      bool
	indents             []yindent
	simpleKeyAllowed    bool
	simpleKeys          []*ysimpleKey
	pendingKeys         map[int]struct{}
	warned              bool
}

const (
	cTab   = 0x9
	cLF    = 0xA
	cCR    = 0xD
	cSP    = 0x20
	cNEL   = 0x85
	cBOM   = 0xFEFF
	cNoChr = -1
)

func newYScanner(src string) *yscanner {
	return &yscanner{
		src:              encodeUTF16(src),
		indents:          []yindent{{col: -1, typ: tStreamStart}},
		simpleKeyAllowed: true,
		simpleKeys:       []*ysimpleKey{nil},
		pendingKeys:      map[int]struct{}{},
	}
}

func encodeUTF16(src string) []uint16 {
	out := make([]uint16, 0, len(src))
	for _, r := range src {
		if r < 0x10000 {
			out = append(out, uint16(r))
		} else {
			out = utf16.AppendRune(out, r)
		}
	}
	return out
}

func decodeUTF16(buf []uint16) string {
	var b strings.Builder
	b.Grow(len(buf))
	for i, c := range buf {
		if c >= 0x80 {
			for _, r := range utf16.Decode(buf[i:]) {
				b.WriteRune(r)
			}
			break
		}
		b.WriteByte(byte(c))
	}
	return b.String()
}

func (s *yscanner) fail(msg string) {
	s.location().fail(msg)
}

func (s *yscanner) location() yposition { return yposition{s.line, s.col, s.pos} }

func (s *yscanner) indent() int   { return s.indents[len(s.indents)-1].col }
func (s *yscanner) inBlock() bool { return len(s.simpleKeys) == 1 }
func (s *yscanner) done() bool    { return s.pos >= len(s.src) }
func (s *yscanner) peek() int     { return s.peekAt(0) }

func (s *yscanner) peekAt(offset int) int {
	i := s.pos + offset
	if i < 0 || i >= len(s.src) {
		return cNoChr
	}
	return int(s.src[i])
}

func (s *yscanner) readChar() int {
	if s.done() {
		s.fail("unexpected end of input")
	}
	c := int(s.src[s.pos])
	s.pos++
	if c == cLF || (c == cCR && s.peek() != cLF) {
		s.line++
		s.col = 0
	} else {
		s.col++
	}
	return c
}

func (s *yscanner) readCodePoint() {
	if first := s.readChar(); isHighSurrogate(first) && isLowSurrogate(s.peek()) {
		s.readChar()
	}
}

func (s *yscanner) matches(str string) bool {
	if s.pos+len(str) > len(s.src) {
		return false
	}
	for i := 0; i < len(str); i++ {
		if s.src[s.pos+i] != uint16(str[i]) {
			return false
		}
	}
	return true
}

func (s *yscanner) expect(str string) {
	if !s.matches(str) {
		s.location().failMessage(fmt.Sprintf("expected %q.", str))
	}
	for range str {
		s.readChar()
	}
}

func (s *yscanner) text(start int) string { return decodeUTF16(s.src[start:s.pos]) }

func isHighSurrogate(c int) bool { return c >= 0 && c>>10 == 0x36 }
func isLowSurrogate(c int) bool  { return c >= 0 && c>>10 == 0x37 }

func (s *yscanner) isBreakAt(o int) bool {
	c := s.peekAt(o)
	return c == cCR || c == cLF
}

func (s *yscanner) isBlankAt(o int) bool {
	c := s.peekAt(o)
	return c == cSP || c == cTab
}

func (s *yscanner) isBlankOrEndAt(o int) bool {
	c := s.peekAt(o)
	return c == cNoChr || c == cSP || c == cTab || c == cCR || c == cLF
}

func (s *yscanner) isBreak() bool      { return s.isBreakAt(0) }
func (s *yscanner) isBlank() bool      { return s.isBlankAt(0) }
func (s *yscanner) isBlankOrEnd() bool { return s.isBlankOrEndAt(0) }
func (s *yscanner) isBreakOrEnd() bool { return s.done() || s.isBreak() }
func (s *yscanner) isPlainChar() bool  { return s.isPlainCharAt(0) }
func isStandardCharacter(c int) bool {
	return (c >= 0x20 && c <= 0x7E) || (c >= 0xA0 && c <= 0xD7FF) || (c >= 0xE000 && c <= 0xFFFD)
}
func (s *yscanner) isDigit() bool { c := s.peek(); return c >= '0' && c <= '9' }
func (s *yscanner) isDocumentIndicator() bool {
	return s.col == 0 && s.isBlankOrEndAt(3) && (s.matches("---") || s.matches("..."))
}

func (s *yscanner) isStandardCharacterAt(o int) bool {
	first := s.peekAt(o)
	if first == cNoChr {
		return false
	}
	if isHighSurrogate(first) {
		return isLowSurrogate(s.peekAt(o + 1))
	}
	return isStandardCharacter(first)
}

func (s *yscanner) isPlainCharAt(o int) bool {
	switch s.peekAt(o) {
	case ':':
		return s.isPlainSafeAt(o + 1)
	case '#':
		prev := s.peekAt(o - 1)
		return prev != cSP && prev != cTab
	}
	return s.isPlainSafeAt(o)
}

func (s *yscanner) isPlainSafeAt(o int) bool {
	switch s.peekAt(o) {
	case cNoChr:
		return false
	case ',', '[', ']', '{', '}':
		return s.inBlock()
	case cSP, cTab, cLF, cCR, cBOM:
		return false
	case cNEL:
		return true
	}
	return s.isStandardCharacterAt(o)
}

func (s *yscanner) isNonBreak() bool {
	switch s.peek() {
	case cNoChr, cLF, cCR, cBOM:
		return false
	case cTab, cNEL:
		return true
	}
	return s.isStandardCharacterAt(0)
}

func (s *yscanner) isNonSpace() bool {
	switch s.peek() {
	case cNoChr, cLF, cCR, cBOM, cSP:
		return false
	case cNEL:
		return true
	}
	return s.isStandardCharacterAt(0)
}

func (s *yscanner) isTagChar() bool {
	c := s.peek()
	switch c {
	case '-', ';', '/', ':', '@', '&', '=', '+', '$', '.', '~', '?', '*', '\'', '(', ')', '%':
		return true
	}
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func (s *yscanner) isAnchorChar() bool {
	if !s.isNonSpace() {
		return false
	}
	switch s.peek() {
	case ',', '[', ']', '{', '}':
		return false
	}
	return true
}

func (s *yscanner) isHex() bool {
	c := s.peek()
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func (s *yscanner) scan() ytoken {
	if s.streamEndProduced {
		s.fail("out of tokens")
	}
	if !s.tokenAvailable {
		s.fetchMoreTokens()
	}
	t := s.frontToken()
	front := &s.tokens[s.head]
	s.tokenAvailable = false
	if front.mapping {
		front.mapping = false
		return t
	}
	if front.key {
		front.key = false
		return t
	}
	if s.head++; s.head == len(s.tokens) {
		s.tokens, s.head = s.tokens[:0], 0
	}
	s.tokensParsed++
	s.streamEndProduced = t.typ == tStreamEnd
	return t
}

func (s *yscanner) advance() ytoken {
	s.scan()
	return s.peekToken()
}

func (s *yscanner) peekToken() ytoken {
	if s.streamEndProduced {
		s.fail("out of tokens")
	}
	if !s.tokenAvailable {
		s.fetchMoreTokens()
	}
	return s.frontToken()
}

func (s *yscanner) frontToken() ytoken {
	t := s.tokens[s.head]
	if t.mapping {
		return ytoken{typ: tBlockMappingStart, start: t.start, end: t.start.offset}
	}
	if t.key {
		return ytoken{typ: tKey, start: t.start, end: t.start.offset}
	}
	return t
}

func (s *yscanner) fetchMoreTokens() {
	for {
		if len(s.tokens) > s.head {
			s.staleSimpleKeys()
			if s.tokens[len(s.tokens)-1].typ == tStreamEnd {
				break
			}
			if _, pending := s.pendingKeys[s.tokensParsed]; !pending {
				break
			}
		}
		s.fetchNextToken()
	}
	s.tokenAvailable = true
}

func (s *yscanner) fetchNextToken() {
	if !s.streamStartProduced {
		s.streamStartProduced = true
		s.addToken(ytoken{typ: tStreamStart})
		return
	}
	s.scanToNextToken()
	s.tokenStart = s.location()
	s.staleSimpleKeys()
	s.unrollIndent(s.col)
	if s.done() {
		s.unrollIndent(-1)
		s.removeSimpleKey()
		s.simpleKeyAllowed = false
		s.addToken(ytoken{typ: tStreamEnd})
		return
	}
	if s.col == 0 {
		if s.peek() == '%' {
			s.unrollIndent(-1)
			s.removeSimpleKey()
			s.simpleKeyAllowed = false
			if t, ok := s.scanDirective(); ok {
				s.addToken(t)
			}
			return
		}
		if s.isBlankOrEndAt(3) {
			if s.matches("---") {
				s.fetchDocumentIndicator(tDocumentStart)
				return
			}
			if s.matches("...") {
				s.fetchDocumentIndicator(tDocumentEnd)
				return
			}
		}
	}
	switch s.peek() {
	case '[':
		s.fetchFlowCollectionStart(tFlowSequenceStart)
	case '{':
		s.fetchFlowCollectionStart(tFlowMappingStart)
	case ']':
		s.fetchFlowCollectionEnd(tFlowSequenceEnd)
	case '}':
		s.fetchFlowCollectionEnd(tFlowMappingEnd)
	case ',':
		s.removeSimpleKey()
		s.simpleKeyAllowed = true
		s.addCharToken(tFlowEntry)
	case '*':
		s.fetchAnchor(false)
	case '&':
		s.fetchAnchor(true)
	case '!':
		s.saveSimpleKey()
		s.simpleKeyAllowed = false
		s.addToken(s.scanTag())
	case '\'':
		s.fetchFlowScalar(true)
	case '"':
		s.fetchFlowScalar(false)
	case '|':
		if !s.inBlock() {
			s.fail("unexpected character")
		}
		s.fetchBlockScalar(true)
	case '>':
		if !s.inBlock() {
			s.fail("unexpected character")
		}
		s.fetchBlockScalar(false)
	case '%', '@', '`':
		s.fail("unexpected character")
	case '-':
		if s.isPlainSafeAt(1) {
			s.fetchPlainScalar()
		} else {
			s.fetchBlockEntry()
		}
	case '?':
		if s.isPlainSafeAt(1) {
			s.fetchPlainScalar()
		} else {
			s.fetchKey()
		}
	case ':':
		if !s.inBlock() && len(s.tokens) > s.head {
			t := s.tokens[len(s.tokens)-1]
			if t.typ == tFlowSequenceEnd || t.typ == tFlowMappingEnd || (t.typ == tScalar && (t.style == styleSingle || t.style == styleDouble)) {
				s.fetchValue()
				return
			}
		}
		if s.isPlainSafeAt(1) {
			s.fetchPlainScalar()
		} else {
			s.fetchValue()
		}
	default:
		if !s.isNonBreak() {
			s.fail("unexpected character")
		}
		s.fetchPlainScalar()
	}
}

func (s *yscanner) addToken(t ytoken) {
	t.start = s.tokenStart
	if (t.typ != tScalar || t.style != stylePlain) && t.typ != tVersionDirective && t.typ != tTagDirective {
		t.end = s.pos
	}
	s.tokens = append(s.tokens, t)
}

func (s *yscanner) staleSimpleKeys() {
	if !s.inBlock() {
		return
	}
	if key := s.simpleKeys[0]; key != nil && key.line != s.line {
		if key.required {
			s.fail("expected ':'")
		}
		s.clearSimpleKey()
	}
}

func (s *yscanner) saveSimpleKey() {
	required := s.inBlock() && s.indent() == s.col
	if !s.simpleKeyAllowed {
		return
	}
	s.removeSimpleKey()
	number := s.tokensParsed + len(s.tokens) - s.head
	s.simpleKeys[len(s.simpleKeys)-1] = &ysimpleKey{number, s.line, s.col, required}
	s.pendingKeys[number] = struct{}{}
}

func (s *yscanner) removeSimpleKey() {
	if key := s.simpleKeys[len(s.simpleKeys)-1]; key != nil && key.required {
		s.fail("could not find expected ':' for simple key")
	}
	s.clearSimpleKey()
}

func (s *yscanner) clearSimpleKey() {
	i := len(s.simpleKeys) - 1
	if key := s.simpleKeys[i]; key != nil {
		delete(s.pendingKeys, key.tokenNumber)
		s.simpleKeys[i] = nil
	}
}

func (s *yscanner) rollIndent(start yposition, typ ytokType, before *ytoken) {
	col := start.col
	if !s.inBlock() || (s.indent() != -1 && s.indent() >= col) {
		return
	}
	s.indents = append(s.indents, yindent{col, typ})
	if before == nil {
		s.addToken(ytoken{typ: typ})
	} else {
		before.mapping = true
	}
}

func (s *yscanner) unrollIndent(col int) {
	if !s.inBlock() {
		return
	}
	for s.indent() > col {
		s.addToken(ytoken{typ: tBlockEnd})
		s.indents = s.indents[:len(s.indents)-1]
	}
}

func (s *yscanner) fetchDocumentIndicator(typ ytokType) {
	s.unrollIndent(-1)
	s.removeSimpleKey()
	s.simpleKeyAllowed = false
	s.readCodePoint()
	s.readCodePoint()
	s.readCodePoint()
	s.addToken(ytoken{typ: typ})
}

func (s *yscanner) fetchFlowCollectionStart(typ ytokType) {
	s.saveSimpleKey()
	s.simpleKeys = append(s.simpleKeys, nil)
	s.simpleKeyAllowed = true
	s.addCharToken(typ)
}

func (s *yscanner) fetchFlowCollectionEnd(typ ytokType) {
	s.removeSimpleKey()
	if !s.inBlock() {
		s.simpleKeys = s.simpleKeys[:len(s.simpleKeys)-1]
	}
	s.simpleKeyAllowed = false
	s.addCharToken(typ)
}

func (s *yscanner) fetchBlockEntry() {
	if s.inBlock() {
		if !s.simpleKeyAllowed {
			s.fail("block sequence entries are not allowed here")
		}
		s.rollIndent(s.tokenStart, tBlockSequenceStart, nil)
	}
	s.removeSimpleKey()
	s.simpleKeyAllowed = true
	s.addCharToken(tBlockEntry)
}

func (s *yscanner) fetchKey() {
	if s.inBlock() {
		if !s.simpleKeyAllowed {
			s.fail("mapping keys are not allowed here")
		}
		s.rollIndent(s.tokenStart, tBlockMappingStart, nil)
	}
	s.simpleKeyAllowed = s.inBlock()
	s.addCharToken(tKey)
}

func (s *yscanner) fetchValue() {
	if key := s.simpleKeys[len(s.simpleKeys)-1]; key != nil {
		before := &s.tokens[s.head+key.tokenNumber-s.tokensParsed]
		before.key = true
		s.rollIndent(before.start, tBlockMappingStart, before)
		s.clearSimpleKey()
		s.simpleKeyAllowed = false
	} else if s.inBlock() {
		if !s.simpleKeyAllowed {
			s.location().failMessage("Mapping values are not allowed here. Did you miss a colon earlier?")
		}
		s.rollIndent(s.tokenStart, tBlockMappingStart, nil)
		s.simpleKeyAllowed = true
	} else if s.simpleKeyAllowed {
		s.simpleKeyAllowed = false
		s.addCharToken(tKey)
	}
	s.addCharToken(tValue)
}

func (s *yscanner) addCharToken(typ ytokType) {
	s.readCodePoint()
	s.addToken(ytoken{typ: typ})
}

func (s *yscanner) fetchAnchor(anchor bool) {
	s.saveSimpleKey()
	s.simpleKeyAllowed = false
	s.addToken(s.scanAnchor(anchor))
}

func (s *yscanner) fetchBlockScalar(literal bool) {
	s.removeSimpleKey()
	s.simpleKeyAllowed = true
	s.addToken(s.scanBlockScalar(literal))
}

func (s *yscanner) fetchFlowScalar(single bool) {
	s.saveSimpleKey()
	s.simpleKeyAllowed = false
	s.addToken(s.scanFlowScalar(single))
}

func (s *yscanner) fetchPlainScalar() {
	s.saveSimpleKey()
	s.simpleKeyAllowed = false
	s.addToken(s.scanPlainScalar())
}

func (s *yscanner) scanToNextToken() {
	afterLineBreak := false
	for {
		if s.col == 0 && s.peek() == cBOM {
			s.pos++
			s.col++
		}
		for s.peek() == cSP || ((!s.inBlock() || !afterLineBreak) && s.peek() == cTab) {
			s.readChar()
		}
		if s.peek() == cTab {
			s.fail("tab characters are not allowed as indentation")
		}
		s.skipComment()
		if !s.isBreak() {
			return
		}
		s.skipLine()
		if s.inBlock() {
			s.simpleKeyAllowed = true
		}
		afterLineBreak = true
	}
}

func (s *yscanner) scanDirective() (ytoken, bool) {
	s.readChar()
	var t ytoken
	switch s.scanDirectiveName() {
	case "YAML":
		s.skipBlanks()
		major := s.scanVersionNumber()
		s.expect(".")
		t = ytoken{typ: tVersionDirective, major: major, minor: s.scanVersionNumber()}
	case "TAG":
		s.skipBlanks()
		handle := s.scanTagHandle(true)
		if !s.isBlank() {
			s.fail("expected whitespace")
		}
		s.skipBlanks()
		prefix := s.scanTagURI(true)
		if !s.isBlankOrEnd() {
			s.fail("expected whitespace")
		}
		t = ytoken{typ: tTagDirective, handle: handle, hasHandle: true, value: prefix}
	default:
		s.warned = true
		for !s.isBreakOrEnd() {
			s.readCodePoint()
		}
		return ytoken{}, false
	}
	t.end = s.pos
	s.skipBlanks()
	s.skipComment()
	if !s.isBreakOrEnd() {
		s.tokenStart.failThrough(s.pos, "expected comment or line break after directive")
	}
	s.skipLine()
	return t, true
}

func (s *yscanner) scanDirectiveName() string {
	start := s.pos
	for s.isNonSpace() {
		s.readCodePoint()
	}
	name := s.text(start)
	if name == "" {
		s.fail("expected directive name")
	} else if !s.isBlankOrEnd() {
		s.fail("unexpected character in directive name")
	}
	return name
}

func (s *yscanner) scanVersionNumber() int {
	start := s.pos
	for s.isDigit() {
		s.readChar()
	}
	text := s.text(start)
	n, err := strconv.Atoi(text)
	if errors.Is(err, strconv.ErrRange) {
		panic(yamlError{fmt.Errorf("FormatException: Positive input exceeds the limit of integer\n%s", text)})
	}
	if err != nil {
		s.fail("expected version number")
	}
	return n
}

func (s *yscanner) scanAnchor(anchor bool) ytoken {
	s.readCodePoint()
	start := s.pos
	for s.isAnchorChar() {
		s.readCodePoint()
	}
	name := s.text(start)
	next := s.peek()
	if name == "" || (!s.isBlankOrEnd() && !strings.ContainsRune("?:,]}%@`", rune(next))) {
		s.fail("expected alphanumeric character")
	}
	if anchor {
		return ytoken{typ: tAnchor, value: name}
	}
	return ytoken{typ: tAlias, value: name}
}

func (s *yscanner) scanTag() ytoken {
	if s.peekAt(1) == '<' {
		s.readChar()
		s.readChar()
		suffix := s.scanTagURI(true)
		s.expect(">")
		return ytoken{typ: tTag, hasHandle: true, value: suffix}
	}
	handle := s.scanTagHandle(false)
	if len(handle) > 1 && strings.HasPrefix(handle, "!") && strings.HasSuffix(handle, "!") {
		return ytoken{typ: tTag, hasHandle: true, handle: handle, value: s.scanTagURI(false)}
	}
	if suffix := s.scanTagURI(false); suffix != "" {
		return ytoken{typ: tTag, hasHandle: true, handle: "!", value: suffix}
	}
	return ytoken{typ: tTag, value: "!"}
}

func (s *yscanner) scanTagHandle(directive bool) string {
	s.expect("!")
	start := s.pos
	for s.isTagChar() {
		s.readChar()
	}
	handle := "!" + s.text(start)
	if s.peek() == '!' {
		s.readCodePoint()
		handle += "!"
	} else if directive && handle != "!" {
		s.expect("!")
	}
	return handle
}

// scanTagURI returns only the characters it scans: package:yaml drops the
// handle it was given as a head, so `!foo` scans as the non-specific tag `!`.
func (s *yscanner) scanTagURI(flowSeparators bool) string {
	start := s.pos
	for {
		c := s.peek()
		if !s.isTagChar() && !(flowSeparators && (c == ',' || c == '[' || c == ']')) {
			break
		}
		s.readChar()
	}
	decoded, ok := uriDecodeFull(s.text(start))
	if !ok {
		panic(yamlError{fmt.Errorf("Invalid argument(s): Invalid URL encoding")})
	}
	return decoded
}

func uriDecodeFull(s string) (string, bool) {
	if !strings.Contains(s, "%") {
		return s, true
	}
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			b = append(b, s[i])
			continue
		}
		if i+3 > len(s) {
			return "", false
		}
		v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
		if err != nil {
			return "", false
		}
		b = append(b, byte(v))
		i += 2
	}
	return string(b), utf8.Valid(b)
}

func (s *yscanner) scanBlockScalar(literal bool) ytoken {
	s.readCodePoint()
	const (
		strip = iota
		clip
		keep
	)
	chomping, increment := clip, 0
	if c := s.peek(); c == '+' || c == '-' {
		chomping = strip
		if c == '+' {
			chomping = keep
		}
		s.readCodePoint()
		if s.isDigit() {
			if s.peek() == '0' {
				s.tokenStart.failThrough(s.pos, "0 may not be used as an indentation indicator")
			}
			increment = s.readChar() - '0'
		}
	} else if s.isDigit() {
		if s.peek() == '0' {
			s.tokenStart.failThrough(s.pos, "0 may not be used as an indentation indicator")
		}
		increment = s.readChar() - '0'
		if c := s.peek(); c == '+' || c == '-' {
			chomping = strip
			if c == '+' {
				chomping = keep
			}
			s.readCodePoint()
		}
	}
	s.skipBlanks()
	s.skipComment()
	if !s.isBreakOrEnd() {
		s.fail("expected comment or line break")
	}
	s.skipLine()
	indent := 0
	if increment != 0 {
		indent = increment
		if s.indent() >= 0 {
			indent = s.indent() + increment
		}
	}
	indent, trailingBreaks := s.scanBlockScalarBreaks(indent)
	var buf []uint16
	leadingBreak, leadingBlank := 0, false
	for s.col == indent && !s.done() {
		if s.isDocumentIndicator() {
			break
		}
		trailingBlank := s.isBlank()
		if !literal && leadingBreak > 0 && !leadingBlank && !trailingBlank {
			if trailingBreaks == 0 {
				buf = append(buf, cSP)
			}
		} else {
			buf = appendBreaks(buf, leadingBreak)
		}
		leadingBreak = 0
		buf = appendBreaks(buf, trailingBreaks)
		leadingBlank = s.isBlank()
		start := s.pos
		for !s.isBreakOrEnd() {
			s.readCodePoint()
		}
		buf = append(buf, s.src[start:s.pos]...)
		if !s.done() {
			s.readLine()
		}
		leadingBreak = 1
		indent, trailingBreaks = s.scanBlockScalarBreaks(indent)
	}
	if chomping != strip {
		buf = appendBreaks(buf, leadingBreak)
	}
	if chomping == keep {
		buf = appendBreaks(buf, trailingBreaks)
	}
	style := styleFolded
	if literal {
		style = styleLiteral
	}
	return ytoken{typ: tScalar, value: decodeUTF16(buf), style: style}
}

func appendBreaks(buf []uint16, n int) []uint16 {
	for range n {
		buf = append(buf, cLF)
	}
	return buf
}

func (s *yscanner) scanBlockScalarBreaks(indent int) (int, int) {
	maxIndent, breaks := 0, 0
	for {
		for (indent == 0 || s.col < indent) && s.peek() == cSP {
			s.readChar()
		}
		maxIndent = max(maxIndent, s.col)
		if !s.isBreak() {
			break
		}
		s.readLine()
		breaks++
	}
	if indent == 0 {
		indent = max(maxIndent, s.indent()+1)
	}
	return indent, breaks
}

func (s *yscanner) scanFlowScalar(single bool) ytoken {
	quote := '"'
	if single {
		quote = '\''
	}
	var buf []uint16
	s.readChar()
	for {
		if s.isDocumentIndicator() {
			s.fail("unexpected document indicator")
		}
		if s.done() {
			s.fail("unexpected end of file")
		}
		leadingBlanks := false
		for !s.isBlankOrEnd() {
			c := s.peek()
			switch {
			case single && c == '\'' && s.peekAt(1) == '\'':
				s.readChar()
				s.readChar()
				buf = append(buf, '\'')
				continue
			case c == int(quote):
			case !single && c == '\\' && s.isBreakAt(1):
				s.readChar()
				s.skipLine()
				leadingBlanks = true
			case !single && c == '\\':
				buf = s.scanEscape(buf)
				continue
			default:
				start := s.pos
				s.readCodePoint()
				buf = append(buf, s.src[start:s.pos]...)
				continue
			}
			break
		}
		if s.peek() == int(quote) {
			break
		}
		var whitespace []uint16
		leadingBreak, trailingBreaks := 0, 0
		for s.isBlank() || s.isBreak() {
			if s.isBlank() {
				c := s.readChar()
				if !leadingBlanks {
					whitespace = append(whitespace, uint16(c))
				}
			} else if !leadingBlanks {
				whitespace = whitespace[:0]
				s.readLine()
				leadingBreak = 1
				leadingBlanks = true
			} else {
				s.readLine()
				trailingBreaks++
			}
		}
		if leadingBlanks {
			if leadingBreak > 0 && trailingBreaks == 0 {
				buf = append(buf, cSP)
			} else {
				buf = appendBreaks(buf, trailingBreaks)
			}
		} else {
			buf = append(buf, whitespace...)
		}
	}
	s.readChar()
	style := styleDouble
	if single {
		style = styleSingle
	}
	return ytoken{typ: tScalar, value: decodeUTF16(buf), style: style}
}

func (s *yscanner) scanEscape(buf []uint16) []uint16 {
	start := s.location()
	codeLength := 0
	switch c := s.peekAt(1); c {
	case '0':
		buf = append(buf, 0)
	case 'a':
		buf = append(buf, 7)
	case 'b':
		buf = append(buf, 8)
	case 't', cTab:
		buf = append(buf, cTab)
	case 'n':
		buf = append(buf, cLF)
	case 'v':
		buf = append(buf, 0xB)
	case 'f':
		buf = append(buf, 0xC)
	case 'r':
		buf = append(buf, cCR)
	case 'e':
		buf = append(buf, 0x1B)
	case ' ', '"', '/', '\\':
		buf = append(buf, uint16(c))
	case 'N':
		buf = append(buf, cNEL)
	case '_':
		buf = append(buf, 0xA0)
	case 'L':
		buf = append(buf, 0x2028)
	case 'P':
		buf = append(buf, 0x2029)
	case 'x':
		codeLength = 2
	case 'u':
		codeLength = 4
	case 'U':
		codeLength = 8
	default:
		s.fail("unknown escape character")
	}
	s.readChar()
	s.readChar()
	if codeLength == 0 {
		return buf
	}
	value := 0
	for range codeLength {
		if !s.isHex() {
			end := s.pos
			if !s.done() {
				end++
			}
			start.failThrough(end, fmt.Sprintf("expected %d-digit hexidecimal number", codeLength))
		}
		d := s.readChar()
		switch {
		case d <= '9':
			d -= '0'
		case d <= 'F':
			d -= 'A' - 10
		default:
			d -= 'a' - 10
		}
		value = value<<4 + d
	}
	if (value >= 0xD800 && value <= 0xDFFF) || value > 0x10FFFF {
		start.failThrough(s.pos, "invalid Unicode character escape code")
	}
	return utf16.AppendRune(buf, rune(value))
}

func (s *yscanner) scanPlainScalar() ytoken {
	var buf, whitespace []uint16
	runStart, runEnd := -1, -1
	leadingBreak, trailingBreaks := false, false
	indent := s.indent() + 1
	end := s.pos
	for {
		if s.isDocumentIndicator() || s.peek() == '#' {
			break
		}
		if s.isPlainChar() {
			if leadingBreak {
				if !trailingBreaks {
					buf = append(buf, cSP)
				} else {
					buf = append(buf, cLF)
				}
				leadingBreak, trailingBreaks = false, false
			} else {
				buf = append(buf, whitespace...)
				whitespace = whitespace[:0]
			}
		}
		start := s.pos
		for s.isPlainChar() {
			s.readCodePoint()
		}
		if s.pos > start {
			end = s.pos
		}
		if runStart < 0 && len(buf) == 0 {
			runStart, runEnd = start, s.pos
		} else {
			if runStart >= 0 {
				buf = append(s.src[runStart:runEnd:runEnd], buf...)
				runStart = -2
			}
			buf = append(buf, s.src[start:s.pos]...)
		}
		if !s.isBlank() && !s.isBreak() {
			break
		}
		for s.isBlank() || s.isBreak() {
			if s.isBlank() {
				if leadingBreak && s.col < indent && s.peek() == cTab {
					s.fail("expected a space but found a tab")
				}
				c := s.readChar()
				if !leadingBreak {
					whitespace = append(whitespace, uint16(c))
				}
			} else if !leadingBreak {
				s.readLine()
				leadingBreak = true
				whitespace = whitespace[:0]
			} else {
				s.readLine()
				trailingBreaks = true
			}
		}
		if s.inBlock() && s.col < indent {
			break
		}
	}
	if leadingBreak {
		s.simpleKeyAllowed = true
	}
	if runStart >= 0 {
		buf = s.src[runStart:runEnd]
	}
	return ytoken{typ: tScalar, value: decodeUTF16(buf), style: stylePlain, end: end}
}

func (s *yscanner) skipLine() {
	c := s.peek()
	if c != cCR && c != cLF {
		return
	}
	s.readChar()
	if c == cCR && s.peek() == cLF {
		s.readChar()
	}
}

func (s *yscanner) readLine() {
	if c := s.peek(); c != cCR && c != cLF {
		s.fail("expected newline")
	}
	s.skipLine()
}

func (s *yscanner) skipBlanks() {
	for s.isBlank() {
		s.readChar()
	}
}

func (s *yscanner) skipComment() {
	if s.peek() != '#' {
		return
	}
	for !s.isBreakOrEnd() {
		s.readChar()
	}
}
