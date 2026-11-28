package project

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// NodeKind is the kind of a YAML node.
type NodeKind int

const (
	ScalarNode NodeKind = iota
	MapNode
	ListNode
)

// Node is a parsed YAML value. A scalar's Value is nil, bool, int, float64 or string;
// map entries keep their source order.
type Node struct {
	Kind  NodeKind
	Value any
	List  []*Node
	Keys  []*Node
	Vals  []*Node
}

// ValueAt is the value of the entry whose key is the string key, or nil.
func (n *Node) ValueAt(key string) *Node {
	if n == nil || n.Kind != MapNode {
		return nil
	}
	for i, k := range n.Keys {
		if k.Kind == ScalarNode {
			if s, ok := k.Value.(string); ok && s == key {
				return n.Vals[i]
			}
		}
	}
	return nil
}

// IsNullScalar reports whether n is a scalar null.
func (n *Node) IsNullScalar() bool { return n != nil && n.Kind == ScalarNode && n.Value == nil }

// String is the scalar's value when it is a string.
func (n *Node) String() (string, bool) {
	if n != nil && n.Kind == ScalarNode {
		s, ok := n.Value.(string)
		return s, ok
	}
	return "", false
}

// Bool is the scalar's value when it is a bool.
func (n *Node) Bool() (bool, bool) {
	if n != nil && n.Kind == ScalarNode {
		b, ok := n.Value.(bool)
		return b, ok
	}
	return false, false
}

// Any converts the tree to map[string]any, []any and scalars, the shape ParseYAML returns.
func (n *Node) Any() any {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case MapNode:
		m := map[string]any{}
		for i, k := range n.Keys {
			m[fmt.Sprint(k.Value)] = n.Vals[i].Any()
		}
		return m
	case ListNode:
		l := make([]any, len(n.List))
		for i, e := range n.List {
			l[i] = e.Any()
		}
		return l
	}
	return n.Value
}

// ParseYAML reads the YAML subset analysis_options.yaml files use. Maps are
// map[string]any, lists []any; scalars are string, int, float64, bool or nil.
// See ParseYAMLNode for what is supported.
func ParseYAML(src string) (any, error) {
	n, err := ParseYAMLNode(src)
	if n == nil {
		return nil, err
	}
	return n.Any(), err
}

// ParseYAMLNode reads block maps and block lists nested by indentation (a list may
// sit at its key's indent), `- key: v` list items, flow lists and maps,
// quoted and plain scalars, comments and `|`/`>` block scalars. Anchors on block
// values and aliases are supported. Not supported: tags, multi-line plain or quoted
// scalars, merge keys and multiple documents.
func ParseYAMLNode(src string) (*Node, error) {
	if !utf8.ValidString(src) {
		return nil, fmt.Errorf("invalid UTF-8 in YAML")
	}
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\r", "\n")
	var lines []*yline
	for n, raw := range strings.Split(src, "\n") {
		text := strings.TrimRight(stripComment(raw), " \t")
		trimmed := strings.TrimLeft(text, " ")
		if trimmed == "" || text == "---" || text == "..." {
			continue
		}
		if strings.HasPrefix(trimmed, "\t") {
			return nil, fmt.Errorf("line %d: tab used for indentation", n+1)
		}
		lines = append(lines, &yline{len(text) - len(trimmed), trimmed, n + 1})
	}
	if len(lines) == 0 {
		return nil, nil
	}
	p := &yparser{lines: lines}
	v, err := p.block(lines[0].indent)
	if err == nil && p.i < len(lines) {
		err = fmt.Errorf("line %d: unexpected indentation", lines[p.i].no)
	}
	return v, err
}

type yline struct {
	indent int
	text   string
	no     int
}

type yparser struct {
	lines      []*yline
	i          int
	anchors    map[string]*Node
	aliasNodes int
}

func nullNode() *Node        { return &Node{Kind: ScalarNode} }
func scalarNode(v any) *Node { return &Node{Kind: ScalarNode, Value: v} }
func stripComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case (c == '"' || c == '\'') && (i == 0 || strings.ContainsRune(" \t[{,:-", rune(s[i-1]))):
			quote = c
		case c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i]
		}
	}
	return s
}

func isSeqItem(t string) bool { return t == "-" || strings.HasPrefix(t, "- ") }

func keyColon(t string) int {
	if t == "" || t[0] == '[' || t[0] == '{' {
		return -1
	}
	var quote byte
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case (c == '"' || c == '\'') && i == 0:
			quote = c
		case c == ':' && (i+1 == len(t) || t[i+1] == ' '):
			return i
		}
	}
	return -1
}

func (p *yparser) block(indent int) (*Node, error) {
	l := p.lines[p.i]
	switch {
	case isSeqItem(l.text):
		return p.seq(indent)
	case keyColon(l.text) >= 0:
		return p.mapping(indent)
	}
	p.i++
	return p.value(indent, l.text, false)
}

func (p *yparser) child(indent int, allowSameIndentSeq bool) (*Node, error) {
	if p.i >= len(p.lines) {
		return nullNode(), nil
	}
	n := p.lines[p.i]
	if n.indent > indent || (allowSameIndentSeq && n.indent == indent && isSeqItem(n.text)) {
		return p.block(n.indent)
	}
	return nullNode(), nil
}

func (p *yparser) value(indent int, text string, allowSameIndentSeq bool) (*Node, error) {
	var anchor string
	if strings.HasPrefix(text, "&") {
		end := strings.IndexAny(text, " \t")
		if end < 0 {
			end = len(text)
		}
		anchor, text = text[1:end], strings.TrimSpace(text[end:])
		if anchor == "" {
			return nil, fmt.Errorf("missing anchor name")
		}
	}
	var v *Node
	var err error
	switch {
	case text == "":
		v, err = p.child(indent, allowSameIndentSeq)
	case text[0] == '|' || text[0] == '>':
		v = scalarNode(p.blockScalar(indent, text))
	case text[0] == '[' || text[0] == '{':
		v, err = p.flowValue(text)
	default:
		v, err = p.scalar(text)
	}
	if anchor != "" && err == nil {
		if p.anchors == nil {
			p.anchors = map[string]*Node{}
		}
		p.anchors[anchor] = v
	}
	return v, err
}

func (p *yparser) flowValue(text string) (*Node, error) {
	var b strings.Builder
	depth := 0
	var quote byte
	for {
		for i := 0; i < len(text); i++ {
			c := text[i]
			switch {
			case quote == '"' && c == '\\':
				i++
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case (c == '"' || c == '\'') && (i == 0 || strings.ContainsRune(" \t[{,:", rune(text[i-1]))):
				quote = c
			case c == '[' || c == '{':
				depth++
			case c == ']' || c == '}':
				depth--
			}
		}
		b.WriteString(text)
		if depth <= 0 || p.i >= len(p.lines) {
			return p.scalar(b.String())
		}
		b.WriteByte(' ')
		text = p.lines[p.i].text
		p.i++
	}
}

func (n *Node) addEntry(key, value *Node) error {
	for _, existing := range n.Keys {
		if reflect.DeepEqual(key, existing) {
			return fmt.Errorf("duplicate YAML mapping key")
		}
	}
	n.Keys = append(n.Keys, key)
	n.Vals = append(n.Vals, value)
	return nil
}

func (p *yparser) mapping(indent int) (*Node, error) {
	m := &Node{Kind: MapNode}
	for p.i < len(p.lines) && p.lines[p.i].indent == indent {
		l := p.lines[p.i]
		c := keyColon(l.text)
		if c < 0 || isSeqItem(l.text) {
			break
		}
		k, err := p.scalar(l.text[:c])
		if err != nil {
			return nil, err
		}
		rest := strings.TrimSpace(l.text[c+1:])
		p.i++
		v, err := p.value(indent, rest, true)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", l.no, err)
		}
		if err := m.addEntry(k, v); err != nil {
			return nil, fmt.Errorf("line %d: %w", l.no, err)
		}
	}
	if p.i < len(p.lines) && p.lines[p.i].indent > indent {
		return nil, fmt.Errorf("line %d: unexpected indentation", p.lines[p.i].no)
	}
	return m, nil
}

func (p *yparser) blockScalar(indent int, header string) string {
	var parts []string
	for p.i < len(p.lines) && p.lines[p.i].indent > indent {
		parts = append(parts, p.lines[p.i].text)
		p.i++
	}
	sep := " "
	if header[0] == '|' {
		sep = "\n"
	}
	s := strings.Join(parts, sep)
	if len(parts) > 0 && !strings.Contains(header[1:], "-") {
		s += "\n"
	}
	return s
}

func (p *yparser) seq(indent int) (*Node, error) {
	list := &Node{Kind: ListNode, List: []*Node{}}
	for p.i < len(p.lines) && p.lines[p.i].indent == indent && isSeqItem(p.lines[p.i].text) {
		l := p.lines[p.i]
		rest := strings.TrimLeft(l.text[1:], " ")
		var v *Node
		var err error
		switch {
		case rest == "":
			p.i++
			v, err = p.child(indent, false)
		case keyColon(rest) >= 0:
			l.indent += len(l.text) - len(rest)
			l.text = rest
			v, err = p.mapping(l.indent)
		default:
			p.i++
			v, err = p.value(indent, rest, false)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", l.no, err)
		}
		list.List = append(list.List, v)
	}
	return list, nil
}

var (
	intRe   = regexp.MustCompile(`^[-+]?[0-9]+$`)
	floatRe = regexp.MustCompile(`^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$`)
)

func (p *yparser) scalar(s string) (*Node, error) {
	s = strings.TrimSpace(s)
	if s != "" && (s[0] == '[' || s[0] == '{') {
		pos := 0
		v, err := p.flow(s, &pos)
		if err == nil && strings.TrimSpace(s[pos:]) != "" {
			err = fmt.Errorf("unexpected text after flow collection")
		}
		return v, err
	}
	return p.plain(s)
}

func (p *yparser) plain(s string) (*Node, error) {
	switch {
	case s == "" || s == "~" || s == "null" || s == "Null" || s == "NULL":
		return nullNode(), nil
	case s == "true" || s == "True" || s == "TRUE":
		return scalarNode(true), nil
	case s == "false" || s == "False" || s == "FALSE":
		return scalarNode(false), nil
	case s[0] == '*':
		value, ok := p.anchors[s[1:]]
		if !ok {
			return nil, fmt.Errorf("unknown alias %s", s)
		}
		if !p.chargeAlias(value) {
			return nil, fmt.Errorf("excessive YAML alias expansion")
		}
		return value, nil
	case s[0] == '"':
		u, err := strconv.Unquote(s)
		if err != nil {
			return nil, fmt.Errorf("bad double-quoted string %s", s)
		}
		return scalarNode(u), nil
	case s[0] == '\'':
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return nil, fmt.Errorf("bad single-quoted string %s", s)
		}
		return scalarNode(strings.ReplaceAll(s[1:len(s)-1], "''", "'")), nil
	case intRe.MatchString(s):
		n, err := strconv.Atoi(strings.TrimPrefix(s, "+"))
		if err != nil {
			return scalarNode(s), nil
		}
		return scalarNode(n), nil
	case strings.HasPrefix(s, "0x"):
		if n, err := strconv.ParseInt(s[2:], 16, 64); err == nil {
			return scalarNode(int(n)), nil
		}
	case floatRe.MatchString(s):
		f, _ := strconv.ParseFloat(s, 64)
		return scalarNode(f), nil
	}
	return scalarNode(s), nil
}

func (p *yparser) chargeAlias(v *Node) bool {
	p.aliasNodes++
	if p.aliasNodes > 16_384 {
		return false
	}
	for _, element := range v.List {
		if !p.chargeAlias(element) {
			return false
		}
	}
	for _, entry := range v.Vals {
		if !p.chargeAlias(entry) {
			return false
		}
	}
	return true
}

func (p *yparser) flow(s string, pos *int) (*Node, error) {
	skip := func() {
		for *pos < len(s) && (s[*pos] == ' ' || s[*pos] == '\t') {
			*pos++
		}
	}
	item := func(stop string) (*Node, error) {
		skip()
		if *pos < len(s) && (s[*pos] == '[' || s[*pos] == '{') {
			return p.flow(s, pos)
		}
		start := *pos
		quoted := start < len(s) && (s[start] == '"' || s[start] == '\'')
		var quote byte
		for *pos < len(s) {
			c := s[*pos]
			if quote != 0 {
				if c == '\\' && quote == '"' {
					*pos++
				} else if c == quote {
					quote = 0
				}
			} else if (c == '"' || c == '\'') && *pos == start {
				quote = c
			} else if strings.IndexByte(stop, c) >= 0 && (c != ':' || quoted || *pos+1 == len(s) || strings.ContainsRune(" \t,}", rune(s[*pos+1]))) {
				break
			}
			*pos++
		}
		if quote != 0 {
			return nil, fmt.Errorf("unterminated quote in flow collection")
		}
		return p.plain(strings.TrimSpace(s[start:*pos]))
	}
	open := s[*pos]
	closer, stop := byte(']'), ",]"
	if open == '{' {
		closer, stop = '}', ",}:"
	}
	*pos++
	list := &Node{Kind: ListNode, List: []*Node{}}
	m := &Node{Kind: MapNode}
	for {
		skip()
		if *pos >= len(s) {
			return nil, fmt.Errorf("unterminated flow collection")
		}
		if s[*pos] == closer {
			*pos++
			break
		}
		v, err := item(stop)
		if err != nil {
			return nil, err
		}
		if open == '{' {
			val := nullNode()
			skip()
			if *pos < len(s) && s[*pos] == ':' {
				*pos++
				if val, err = item(",}"); err != nil {
					return nil, err
				}
			}
			if err := m.addEntry(v, val); err != nil {
				return nil, err
			}
		} else {
			list.List = append(list.List, v)
		}
		skip()
		if *pos < len(s) && s[*pos] == ',' {
			*pos++
		} else if *pos < len(s) && s[*pos] != closer {
			return nil, fmt.Errorf("expected comma or end of flow collection")
		}
	}
	if open == '{' {
		return m, nil
	}
	return list, nil
}
