package project

import "fmt"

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

func emptyScalar() yevent { return yevent{typ: eScalar} }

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
		switch p.s.peekToken().typ {
		case tVersionDirective, tTagDirective, tDocumentStart, tDocumentEnd, tStreamEnd:
			p.state = p.pop()
			return emptyScalar()
		}
		return p.parseNode(true, false)
	case psDocumentEnd:
		clear(p.tagDirectives)
		p.state = psDocumentStart
		if p.s.peekToken().typ == tDocumentEnd {
			p.s.scan()
		}
		return yevent{typ: eDocEnd}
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
		switch p.s.peekToken().typ {
		case tValue, tFlowEntry, tFlowSequenceEnd:
			p.state = psFlowSequenceEntryMappingValue
			return emptyScalar()
		}
		p.push(psFlowSequenceEntryMappingValue)
		return p.parseNode(false, false)
	case psFlowSequenceEntryMappingValue:
		if p.s.peekToken().typ == tValue {
			if t := p.s.advance(); t.typ != tFlowEntry && t.typ != tFlowSequenceEnd {
				p.push(psFlowSequenceEntryMappingEnd)
				return p.parseNode(false, false)
			}
		}
		p.state = psFlowSequenceEntryMappingEnd
		return emptyScalar()
	case psFlowSequenceEntryMappingEnd:
		p.state = psFlowSequenceEntry
		p.s.peekToken()
		return yevent{typ: eMapEnd}
	case psFlowMappingFirstKey:
		return p.parseFlowMappingKey(true)
	case psFlowMappingKey:
		return p.parseFlowMappingKey(false)
	case psFlowMappingValue:
		if p.s.peekToken().typ == tValue {
			if t := p.s.advance(); t.typ != tFlowEntry && t.typ != tFlowMappingEnd {
				p.push(psFlowMappingKey)
				return p.parseNode(false, false)
			}
		}
		p.state = psFlowMappingKey
		return emptyScalar()
	case psFlowMappingEmptyValue:
		p.s.peekToken()
		p.state = psFlowMappingKey
		return emptyScalar()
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
		return yevent{typ: eDocStart}
	}
	p.processDirectives()
	if p.s.peekToken().typ != tDocumentStart {
		p.s.fail("expected document start")
	}
	p.push(psDocumentEnd)
	p.state = psDocumentContent
	p.s.scan()
	return yevent{typ: eDocStart}
}

func (p *yparser) parseNode(block, indentlessSequence bool) yevent {
	t := p.s.peekToken()
	if t.typ == tAlias {
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eAlias, value: t.value}
	}
	var anchor string
	var tagTok *ytoken
	if t.typ == tAnchor {
		anchor = t.value
		if t = p.s.advance(); t.typ == tTag {
			tt := t
			tagTok = &tt
			t = p.s.advance()
		}
	} else if t.typ == tTag {
		tt := t
		tagTok = &tt
		if t = p.s.advance(); t.typ == tAnchor {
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
				p.s.fail("undefined tag handle")
			}
			tag = prefix + tagTok.value
		}
	}
	if indentlessSequence && t.typ == tBlockEntry {
		p.state = psIndentlessSequenceEntry
		return yevent{typ: eSeqStart, anchor: anchor, tag: tag, hasTag: hasTag}
	}
	switch {
	case t.typ == tScalar:
		if !hasTag && t.style != stylePlain {
			tag, hasTag = "!", true
		}
		p.state = p.pop()
		p.s.scan()
		return yevent{typ: eScalar, value: t.value, style: t.style, anchor: anchor, tag: tag, hasTag: hasTag}
	case t.typ == tFlowSequenceStart:
		p.state = psFlowSequenceFirstEntry
		return yevent{typ: eSeqStart, anchor: anchor, tag: tag, hasTag: hasTag}
	case t.typ == tFlowMappingStart:
		p.state = psFlowMappingFirstKey
		return yevent{typ: eMapStart, anchor: anchor, tag: tag, hasTag: hasTag}
	case block && t.typ == tBlockSequenceStart:
		p.state = psBlockSequenceFirstEntry
		return yevent{typ: eSeqStart, anchor: anchor, tag: tag, hasTag: hasTag}
	case block && t.typ == tBlockMappingStart:
		p.state = psBlockMappingFirstKey
		return yevent{typ: eMapStart, anchor: anchor, tag: tag, hasTag: hasTag}
	case anchor != "" || hasTag:
		p.state = p.pop()
		return yevent{typ: eScalar, anchor: anchor, tag: tag, hasTag: hasTag}
	}
	p.s.fail("expected node content")
	panic("unreachable")
}

func (p *yparser) parseBlockSequenceEntry() yevent {
	t := p.s.peekToken()
	switch t.typ {
	case tBlockEntry:
		if t = p.s.advance(); t.typ == tBlockEntry || t.typ == tBlockEnd {
			p.state = psBlockSequenceEntry
			return emptyScalar()
		}
		p.push(psBlockSequenceEntry)
		return p.parseNode(true, false)
	case tBlockEnd:
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eSeqEnd}
	case tKey:
		p.s.scan()
		p.push(psBlockSequenceEntry)
		return p.parseNode(true, false)
	}
	p.s.fail("while parsing a block collection, expected '-'")
	panic("unreachable")
}

func (p *yparser) parseIndentlessSequenceEntry() yevent {
	if p.s.peekToken().typ != tBlockEntry {
		p.state = p.pop()
		return yevent{typ: eSeqEnd}
	}
	switch p.s.advance().typ {
	case tBlockEntry, tKey, tValue, tBlockEnd:
		p.state = psIndentlessSequenceEntry
		return emptyScalar()
	}
	p.push(psIndentlessSequenceEntry)
	return p.parseNode(true, false)
}

func (p *yparser) parseBlockMappingKey() yevent {
	switch p.s.peekToken().typ {
	case tKey:
		switch p.s.advance().typ {
		case tKey, tValue, tBlockEnd:
			p.state = psBlockMappingValue
			return emptyScalar()
		}
		p.push(psBlockMappingValue)
		return p.parseNode(true, true)
	case tValue:
		p.state = psBlockMappingValue
		return emptyScalar()
	case tBlockEnd:
		p.s.scan()
		p.state = p.pop()
		return yevent{typ: eMapEnd}
	}
	p.s.fail("expected a key while parsing a block mapping")
	panic("unreachable")
}

func (p *yparser) parseBlockMappingValue() yevent {
	if p.s.peekToken().typ != tValue {
		p.state = psBlockMappingKey
		return emptyScalar()
	}
	switch p.s.advance().typ {
	case tKey, tValue, tBlockEnd:
		p.state = psBlockMappingKey
		return emptyScalar()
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
				p.s.fail("while parsing a flow sequence, expected ',' or ']'")
			}
			t = p.s.advance()
		}
		if t.typ == tKey {
			p.state = psFlowSequenceEntryMappingKey
			p.s.scan()
			return yevent{typ: eMapStart}
		} else if t.typ != tFlowSequenceEnd {
			p.push(psFlowSequenceEntry)
			return p.parseNode(false, false)
		}
	}
	p.s.scan()
	p.state = p.pop()
	return yevent{typ: eSeqEnd}
}

func (p *yparser) parseFlowMappingKey(first bool) yevent {
	if first {
		p.s.scan()
	}
	t := p.s.peekToken()
	if t.typ != tFlowMappingEnd {
		if !first {
			if t.typ != tFlowEntry {
				p.s.fail("while parsing a flow mapping, expected ',' or '}'")
			}
			t = p.s.advance()
		}
		if t.typ == tKey {
			if t = p.s.advance(); t.typ != tValue && t.typ != tFlowEntry && t.typ != tFlowMappingEnd {
				p.push(psFlowMappingValue)
				return p.parseNode(false, false)
			}
			p.state = psFlowMappingValue
			return emptyScalar()
		} else if t.typ != tFlowMappingEnd {
			p.push(psFlowMappingEmptyValue)
			return p.parseNode(false, false)
		}
	}
	p.s.scan()
	p.state = p.pop()
	return yevent{typ: eMapEnd}
}

func (p *yparser) processDirectives() {
	sawVersion := false
	for t := p.s.peekToken(); t.typ == tVersionDirective || t.typ == tTagDirective; t = p.s.advance() {
		if t.typ == tVersionDirective {
			if sawVersion {
				p.s.fail("duplicate %YAML directive")
			}
			if t.major != 1 || t.minor == 0 {
				p.s.fail("incompatible YAML document; only YAML 1.1 and 1.2 are supported")
			}
			sawVersion = true
		} else {
			if _, dup := p.tagDirectives[t.handle]; dup {
				p.s.fail("duplicate %TAG directive")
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
	aliasNodes int
}

// loadYAML loads the stream's only document like package:yaml's loadYamlNode.
// It returns nil for a stream with no document.
func loadYAML(src string) (n *Node, err error) {
	l := &yloader{
		p:       &yparser{s: newYScanner(src), tagDirectives: map[string]string{}},
		aliases: map[string]*Node{},
		active:  map[string]bool{},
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
		l.p.s.fail("only expected one document")
	}
	return doc, nil
}

func (l *yloader) loadDocument() (*Node, bool) {
	if l.p.state == psEnd {
		return nil, false
	}
	if l.p.parse().typ == eStreamEnd {
		return nil, false
	}
	n := l.loadNode(l.p.parse())
	l.p.parse()
	clear(l.aliases)
	return n, true
}

func (l *yloader) loadNode(ev yevent) *Node {
	switch ev.typ {
	case eAlias:
		n, ok := l.aliases[ev.value]
		if !ok {
			l.p.s.fail("undefined alias")
		}
		if l.active[ev.value] {
			l.p.s.fail("self-referential collections are not supported")
		}
		if !l.chargeAlias(n) {
			l.p.s.fail("excessive YAML alias expansion")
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
				l.p.s.fail("invalid scalar for tag " + ev.tag)
			}
			n = scalarNode(v)
		default:
			n = scalarNode(resolvePlain(ev.value))
		}
		l.register(ev.anchor, n)
		return n
	case eSeqStart:
		if ev.hasTag && ev.tag != "!" && ev.tag != "tag:yaml.org,2002:seq" {
			l.p.s.fail("invalid tag for sequence")
		}
		n := &Node{Kind: ListNode, List: []*Node{}}
		l.register(ev.anchor, n)
		l.activate(ev.anchor)
		for e := l.p.parse(); e.typ != eSeqEnd; e = l.p.parse() {
			n.List = append(n.List, l.loadNode(e))
		}
		delete(l.active, ev.anchor)
		return n
	case eMapStart:
		if ev.hasTag && ev.tag != "!" && ev.tag != "tag:yaml.org,2002:map" {
			l.p.s.fail("invalid tag for mapping")
		}
		n := &Node{Kind: MapNode}
		l.register(ev.anchor, n)
		l.activate(ev.anchor)
		for e := l.p.parse(); e.typ != eMapEnd; e = l.p.parse() {
			k := l.loadNode(e)
			v := l.loadNode(l.p.parse())
			if err := n.addEntry(k, v); err != nil {
				l.p.s.fail(err.Error())
			}
		}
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
	for _, entry := range v.Vals {
		if !l.chargeAlias(entry) {
			return false
		}
	}
	return true
}
