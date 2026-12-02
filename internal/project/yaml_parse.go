package project

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

type yevType uint8

const (
	eStreamStart yevType = iota
	eStreamEnd
	eDocStart
	eDocEnd
	eAlias
	eScalar
	eSeqStart
	eSeqEnd
	eMapStart
	eMapEnd
)

type yevent struct {
	typ    yevType
	start  yposition
	end    int
	anchor string
	tag    string
	hasTag bool
	// value is a scalar's text or an alias name.
	value string
	style yscalarStyle
}

type ystate uint8

const (
	psStreamStart ystate = iota
	psDocumentStart
	psDocumentContent
	psDocumentEnd
	psBlockNode
	psFlowNode
	psBlockSequenceFirstEntry
	psBlockSequenceEntry
	psIndentlessSequenceEntry
	psBlockMappingFirstKey
	psBlockMappingKey
	psBlockMappingValue
	psFlowSequenceFirstEntry
	psFlowSequenceEntry
	psFlowSequenceEntryMappingKey
	psFlowSequenceEntryMappingValue
	psFlowSequenceEntryMappingEnd
	psFlowMappingFirstKey
	psFlowMappingKey
	psFlowMappingValue
	psFlowMappingEmptyValue
	psEnd
)

type yparser struct {
	s             *yscanner
	states        []ystate
	state         ystate
	tagDirectives map[string]string
}

func (p *yparser) pop() ystate {
	st := p.states[len(p.states)-1]
	p.states = p.states[:len(p.states)-1]
	return st
}

func (p *yparser) push(st ystate) { p.states = append(p.states, st) }

func emptyScalar(at yposition) yevent {
	return yevent{typ: eScalar, start: at, end: at.offset}
}

func (p *yparser) parse() yevent {
	if p.state == psEnd {
		p.s.fail("no more events")
	}
	switch p.state {
	case psStreamStart:
		p.s.scan()
		p.state = psDocumentStart
		return yevent{typ: eStreamStart}
	case psDocumentStart:
		return p.parseDocumentStart()
	case psDocumentContent:
		t := p.s.peekToken()
		switch t.typ {
		case tVersionDirective, tTagDirective, tDocumentStart, tDocumentEnd, tStreamEnd:
			p.state = p.pop()
			return emptyScalar(t.start)
		}
		return p.parseNode(true, false)
	case psDocumentEnd:
		clear(p.tagDirectives)
		p.state = psDocumentStart
		t := p.s.peekToken()
		end := t.start.offset
		if t.typ == tDocumentEnd {
			p.s.scan()
			end = t.end
		}
		return yevent{typ: eDocEnd, end: end}
	case psBlockNode:
		return p.parseNode(true, false)
	case psFlowNode:
		return p.parseNode(false, false)
	case psBlockSequenceFirstEntry:
		p.s.scan()
		return p.parseBlockSequenceEntry()
	case psBlockSequenceEntry:
		return p.parseBlockSequenceEntry()
	case psIndentlessSequenceEntry:
		return p.parseIndentlessSequenceEntry()
	case psBlockMappingFirstKey:
		p.s.scan()
		return p.parseBlockMappingKey()
	case psBlockMappingKey:
		return p.parseBlockMappingKey()
	case psBlockMappingValue:
		return p.parseBlockMappingValue()
	case psFlowSequenceFirstEntry:
		return p.parseFlowSequenceEntry(true)
	case psFlowSequenceEntry:
		return p.parseFlowSequenceEntry(false)
	case psFlowSequenceEntryMappingKey:
		t := p.s.peekToken()
		switch t.typ {
		case tValue, tFlowEntry, tFlowSequenceEnd:
			p.state = psFlowSequenceEntryMappingValue
			return emptyScalar(t.start)
		}
		p.push(psFlowSequenceEntryMappingValue)
		return p.parseNode(false, false)
	case psFlowSequenceEntryMappingValue:
		t := p.s.peekToken()
		if t.typ == tValue {
			if t = p.s.advance(); t.typ != tFlowEntry && t.typ != tFlowSequenceEnd {
				p.push(psFlowSequenceEntryMappingEnd)
				return p.parseNode(false, false)
			}
		}
		p.state = psFlowSequenceEntryMappingEnd
		return emptyScalar(t.start)
	case psFlowSequenceEntryMappingEnd:
		p.state = psFlowSequenceEntry
		return yevent{typ: eMapEnd, end: p.s.peekToken().start.offset}
	case psFlowMappingFirstKey:
		return p.parseFlowMappingKey(true)
	case psFlowMappingKey:
		return p.parseFlowMappingKey(false)
	case psFlowMappingValue:
		t := p.s.peekToken()
		if t.typ == tValue {
			if t = p.s.advance(); t.typ != tFlowEntry && t.typ != tFlowMappingEnd {
				p.push(psFlowMappingKey)
				return p.parseNode(false, false)
			}
		}
		p.state = psFlowMappingKey
		return emptyScalar(t.start)
	case psFlowMappingEmptyValue:
		p.state = psFlowMappingKey
		return emptyScalar(p.s.peekToken().start)
	}
	panic("unreachable")
}

func (p *yparser) parseDocumentStart() yevent {
	t := p.s.peekToken()
	for t.typ == tDocumentEnd {
		t = p.s.advance()
	}
	switch t.typ {
	case tVersionDirective, tTagDirective, tDocumentStart:
	case tStreamEnd:
		p.state = psEnd
		p.s.scan()
		return yevent{typ: eStreamEnd}
	default:
		p.processDirectives()
		p.push(psDocumentEnd)
		p.state = psBlockNode
		return yevent{typ: eDocStart, start: t.start}
	}
	start := t.start
	p.processDirectives()
	t = p.s.peekToken()
	if t.typ != tDocumentStart {
		t.start.failThrough(t.end, "expected document start")
	}
	p.push(psDocumentEnd)
	p.state = psDocumentContent
	p.s.scan()
	return yevent{typ: eDocStart, start: start, end: t.end}
}

func (p *yparser) parseNode(block, indentlessSequence bool) yevent {
	t := p.s.peekToken()
	start := t.start
	end := t.end
	if t.typ == tAlias {
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eAlias, start: start, end: t.end, value: t.value}
	}
	var anchor string
	var tagTok *ytoken
	if t.typ == tAnchor {
		anchor = t.value
		if t = p.s.advance(); t.typ == tTag {
			end = t.end
			tt := t
			tagTok = &tt
			t = p.s.advance()
		}
	} else if t.typ == tTag {
		tt := t
		tagTok = &tt
		if t = p.s.advance(); t.typ == tAnchor {
			end = t.end
			anchor = t.value
			t = p.s.advance()
		}
	}
	var tag string
	hasTag := tagTok != nil
	if hasTag {
		if !tagTok.hasHandle {
			tag = tagTok.value
		} else {
			prefix, ok := p.tagDirectives[tagTok.handle]
			if !ok {
				tagTok.start.failThrough(tagTok.end, "undefined tag handle")
			}
			tag = prefix + tagTok.value
		}
	}
	if indentlessSequence && t.typ == tBlockEntry {
		p.state = psIndentlessSequenceEntry
		return yevent{typ: eSeqStart, start: start, end: max(end, t.end), anchor: anchor, tag: tag, hasTag: hasTag}
	}
	switch {
	case t.typ == tScalar:
		if !hasTag && t.style != stylePlain {
			tag, hasTag = "!", true
		}
		p.state = p.pop()
		p.s.scan()
		return yevent{typ: eScalar, start: start, end: t.end, value: t.value, style: t.style, anchor: anchor, tag: tag, hasTag: hasTag}
	case t.typ == tFlowSequenceStart:
		p.state = psFlowSequenceFirstEntry
		return yevent{typ: eSeqStart, start: start, end: max(end, t.end), anchor: anchor, tag: tag, hasTag: hasTag}
	case t.typ == tFlowMappingStart:
		p.state = psFlowMappingFirstKey
		return yevent{typ: eMapStart, start: start, end: max(end, t.end), anchor: anchor, tag: tag, hasTag: hasTag}
	case block && t.typ == tBlockSequenceStart:
		p.state = psBlockSequenceFirstEntry
		return yevent{typ: eSeqStart, start: start, end: max(end, t.end), anchor: anchor, tag: tag, hasTag: hasTag}
	case block && t.typ == tBlockMappingStart:
		p.state = psBlockMappingFirstKey
		return yevent{typ: eMapStart, start: start, end: max(end, t.end), anchor: anchor, tag: tag, hasTag: hasTag}
	case anchor != "" || hasTag:
		p.state = p.pop()
		return yevent{typ: eScalar, start: start, end: end, anchor: anchor, tag: tag, hasTag: hasTag}
	}
	start.fail("expected node content")
	panic("unreachable")
}

func (p *yparser) parseBlockSequenceEntry() yevent {
	t := p.s.peekToken()
	switch t.typ {
	case tBlockEntry:
		at := t.start
		if t = p.s.advance(); t.typ == tBlockEntry || t.typ == tBlockEnd {
			p.state = psBlockSequenceEntry
			return emptyScalar(at)
		}
		p.push(psBlockSequenceEntry)
		return p.parseNode(true, false)
	case tBlockEnd:
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eSeqEnd, end: t.end}
	case tKey:
		p.s.scan()
		p.push(psBlockSequenceEntry)
		return p.parseNode(true, false)
	}
	t.start.fail("while parsing a block collection, expected '-'")
	panic("unreachable")
}

func (p *yparser) parseIndentlessSequenceEntry() yevent {
	t := p.s.peekToken()
	if t.typ != tBlockEntry {
		p.state = p.pop()
		return yevent{typ: eSeqEnd, end: t.start.offset}
	}
	switch p.s.advance().typ {
	case tBlockEntry, tKey, tValue, tBlockEnd:
		p.state = psIndentlessSequenceEntry
		return emptyScalar(t.start)
	}
	p.push(psIndentlessSequenceEntry)
	return p.parseNode(true, false)
}

func (p *yparser) parseBlockMappingKey() yevent {
	t := p.s.peekToken()
	switch t.typ {
	case tKey:
		switch p.s.advance().typ {
		case tKey, tValue, tBlockEnd:
			p.state = psBlockMappingValue
			return emptyScalar(t.start)
		}
		p.push(psBlockMappingValue)
		return p.parseNode(true, true)
	case tValue:
		p.state = psBlockMappingValue
		return emptyScalar(t.start)
	case tBlockEnd:
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eMapEnd, end: t.end}
	}
	t.start.fail("expected a key while parsing a block mapping")
	panic("unreachable")
}

func (p *yparser) parseBlockMappingValue() yevent {
	t := p.s.peekToken()
	if t.typ != tValue {
		p.state = psBlockMappingKey
		return emptyScalar(t.start)
	}
	switch p.s.advance().typ {
	case tKey, tValue, tBlockEnd:
		p.state = psBlockMappingKey
		return emptyScalar(t.start)
	}
	p.push(psBlockMappingKey)
	return p.parseNode(true, true)
}

func (p *yparser) parseFlowSequenceEntry(first bool) yevent {
	if first {
		p.s.scan()
	}
	t := p.s.peekToken()
	if t.typ != tFlowSequenceEnd {
		if !first {
			if t.typ != tFlowEntry {
				t.start.fail("while parsing a flow sequence, expected ',' or ']'")
			}
			t = p.s.advance()
		}
		if t.typ == tKey {
			p.state = psFlowSequenceEntryMappingKey
			p.s.scan()
			return yevent{typ: eMapStart, start: t.start}
		} else if t.typ != tFlowSequenceEnd {
			p.push(psFlowSequenceEntry)
			return p.parseNode(false, false)
		}
	}
	p.s.scan()
	p.state = p.pop()
	return yevent{typ: eSeqEnd, end: t.end}
}

func (p *yparser) parseFlowMappingKey(first bool) yevent {
	if first {
		p.s.scan()
	}
	t := p.s.peekToken()
	if t.typ != tFlowMappingEnd {
		if !first {
			if t.typ != tFlowEntry {
				t.start.fail("while parsing a flow mapping, expected ',' or '}'")
			}
			t = p.s.advance()
		}
		if t.typ == tKey {
			if t = p.s.advance(); t.typ != tValue && t.typ != tFlowEntry && t.typ != tFlowMappingEnd {
				p.push(psFlowMappingValue)
				return p.parseNode(false, false)
			}
			p.state = psFlowMappingValue
			return emptyScalar(t.start)
		} else if t.typ != tFlowMappingEnd {
			p.push(psFlowMappingEmptyValue)
			return p.parseNode(false, false)
		}
	}
	p.s.scan()
	p.state = p.pop()
	return yevent{typ: eMapEnd, end: t.end}
}

func (p *yparser) processDirectives() {
	sawVersion := false
	for t := p.s.peekToken(); t.typ == tVersionDirective || t.typ == tTagDirective; t = p.s.advance() {
		if t.typ == tVersionDirective {
			if sawVersion {
				t.start.failThrough(t.end, "duplicate %YAML directive")
			}
			if t.major != 1 || t.minor == 0 {
				t.start.failThrough(t.end, "incompatible YAML document. This parser only supports YAML 1.1 and 1.2")
			}
			if t.minor > 2 {
				p.s.warned = true
			}
			sawVersion = true
		} else {
			if _, dup := p.tagDirectives[t.handle]; dup {
				t.start.failThrough(t.end, "duplicate %TAG directive")
			}
			p.tagDirectives[t.handle] = t.value
		}
	}
	for handle, prefix := range map[string]string{"!": "!", "!!": "tag:yaml.org,2002:"} {
		if _, ok := p.tagDirectives[handle]; !ok {
			p.tagDirectives[handle] = prefix
		}
	}
}

type yloader struct {
	p          *yparser
	aliases    map[string]*Node
	active     map[string]bool
	plain      map[*Node]bool
	aliasNodes int
	docStart   yposition
	docEnd     int
}

// ParseYAMLNodeWithPlain parses YAML like ParseYAMLNode and also returns the
// set of scalar nodes whose YAML style is plain (ScalarStyle.PLAIN).
func ParseYAMLNodeWithPlain(src string) (*Node, map[*Node]bool, error) {
	if !utf8.ValidString(src) {
		return nil, nil, fmt.Errorf("invalid UTF-8 in YAML")
	}
	scanner := newYScanner(strings.TrimPrefix(src, "\ufeff"))
	plain := map[*Node]bool{}
	node, err := loadYAMLWithPlain(scanner, plain)
	return node, plain, err
}

// loadYAML loads the stream's only document like package:yaml's loadYamlNode.
// It returns nil for a stream with no document.
func loadYAML(s *yscanner) (*Node, error) {
	return loadYAMLWithPlain(s, nil)
}

func loadYAMLWithPlain(s *yscanner, plain map[*Node]bool) (n *Node, err error) {
	l := &yloader{
		p:       &yparser{s: s, tagDirectives: map[string]string{}},
		aliases: map[string]*Node{},
		active:  map[string]bool{},
		plain:   plain,
	}
	defer func() {
		if r := recover(); r != nil {
			n, err = nil, fmt.Errorf("internal YAML error: %v", r)
			if ye, ok := r.(yamlError); ok {
				err = ye.err
			}
		}
	}()
	l.p.parse()
	doc, ok := l.loadDocument()
	if !ok {
		return nil, nil
	}
	if _, more := l.loadDocument(); more {
		l.docStart.failThrough(l.docEnd, "only expected one document")
	}
	return doc, nil
}

func (l *yloader) loadDocument() (*Node, bool) {
	if l.p.state == psEnd {
		return nil, false
	}
	ev := l.p.parse()
	if ev.typ == eStreamEnd {
		return nil, false
	}
	l.docStart = ev.start
	n := l.loadNode(l.p.parse())
	l.docEnd = max(ev.end, l.p.parse().end)
	clear(l.aliases)
	return n, true
}

func (l *yloader) loadNode(ev yevent) *Node {
	switch ev.typ {
	case eAlias:
		n, ok := l.aliases[ev.value]
		if !ok {
			ev.start.failThrough(ev.end, "undefined alias")
		}
		if l.active[ev.value] {
			ev.start.failThrough(ev.end, "self-referential collections are not supported")
		}
		if !l.chargeAlias(n) {
			ev.start.fail("excessive YAML alias expansion")
		}
		return n
	case eScalar:
		var n *Node
		switch {
		case ev.hasTag && ev.tag == "!":
			n = scalarNode(ev.value)
		case ev.hasTag:
			v, ok := resolveTagged(ev.tag, ev.value)
			if !ok {
				// package:yaml indexes numeric scalars before checking their length.
				switch ev.tag {
				case "tag:yaml.org,2002:int", "tag:yaml.org,2002:float":
					if ev.value == "" {
						panic(yamlError{errors.New("RangeError (length): Invalid value: Valid value range is empty: 0")})
					}
					r, size := utf8.DecodeRuneInString(ev.value)
					if ev.tag == "tag:yaml.org,2002:float" && r < 0x10000 && size == len(ev.value) {
						panic(yamlError{errors.New("RangeError (length): Invalid value: Only valid value is 0: 1")})
					}
				}
				switch ev.tag {
				case "tag:yaml.org,2002:null", "tag:yaml.org,2002:bool", "tag:yaml.org,2002:int", "tag:yaml.org,2002:float":
					ev.start.failThrough(ev.end, "invalid "+ev.tag[len("tag:yaml.org,2002:"):]+" scalar")
				default:
					ev.start.failThrough(ev.end, "undefined tag: "+ev.tag)
				}
			}
			n = scalarNode(v)
		default:
			n = scalarNode(resolvePlain(ev.value))
		}
		n.start = ev.start
		n.end = ev.end
		if l.plain != nil && ev.style == stylePlain {
			l.plain[n] = true
		}
		l.register(ev.anchor, n)
		return n
	case eSeqStart:
		if ev.hasTag && ev.tag != "!" && ev.tag != "tag:yaml.org,2002:seq" {
			ev.start.failThrough(ev.end, "invalid tag for sequence")
		}
		n := &Node{Kind: ListNode, List: []*Node{}, start: ev.start}
		l.register(ev.anchor, n)
		l.activate(ev.anchor)
		e := l.p.parse()
		for ; e.typ != eSeqEnd; e = l.p.parse() {
			n.List = append(n.List, l.loadNode(e))
		}
		n.end = e.end
		delete(l.active, ev.anchor)
		return n
	case eMapStart:
		if ev.hasTag && ev.tag != "!" && ev.tag != "tag:yaml.org,2002:map" {
			ev.start.failThrough(ev.end, "invalid tag for mapping")
		}
		n := &Node{Kind: MapNode, start: ev.start}
		l.register(ev.anchor, n)
		l.activate(ev.anchor)
		index := map[uint64][]*Node{}
		e := l.p.parse()
		for ; e.typ != eMapEnd; e = l.p.parse() {
			k := l.loadNode(e)
			v := l.loadNode(l.p.parse())
			if err := n.addEntry(index, k, v); err != nil {
				panic(yamlError{&yamlSyntaxError{k.start, k.end, "Duplicate mapping key."}})
			}
		}
		n.end = e.end
		delete(l.active, ev.anchor)
		return n
	}
	panic("unreachable")
}

func (l *yloader) register(anchor string, n *Node) {
	if anchor != "" {
		l.aliases[anchor] = n
	}
}

func (l *yloader) activate(anchor string) {
	if anchor != "" {
		l.active[anchor] = true
	}
}

func (l *yloader) chargeAlias(v *Node) bool {
	l.aliasNodes++
	if l.aliasNodes > 16_384 {
		return false
	}
	for _, element := range v.List {
		if !l.chargeAlias(element) {
			return false
		}
	}
	for _, key := range v.Keys {
		if !l.chargeAlias(key) {
			return false
		}
	}
	for _, entry := range v.Vals {
		if !l.chargeAlias(entry) {
			return false
		}
	}
	return true
}
