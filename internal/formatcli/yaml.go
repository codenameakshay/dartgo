package formatcli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// parseYAML reads the YAML subset analysis_options.yaml files use: block maps and
// block lists nested by indentation (a list may sit at its key's indent), `- key: v`
// list items, flow lists and maps of scalars, quoted and plain scalars, comments and
// `|`/`>` block scalars. Maps are map[string]any, lists []any; scalars are string,
// int, float64, bool or nil. Anchors on block values and aliases are supported.
// Not supported: tags, multi-line plain or quoted scalars, merge keys and multiple documents.
func parseYAML(src string) (any, error) {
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
	anchors    map[string]any
	aliasNodes int
}

// stripComment removes a trailing `# comment` that is outside quotes.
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

// keyColon returns the index of the `:` ending a mapping key in t, or -1.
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

func (p *yparser) block(indent int) (any, error) {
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

// child parses the value after a `key:` or bare `-` on the current line: a deeper
// block, a list at the same indent (maps only), or null.
func (p *yparser) child(indent int, allowSameIndentSeq bool) (any, error) {
	if p.i >= len(p.lines) {
		return nil, nil
	}
	n := p.lines[p.i]
	if n.indent > indent || (allowSameIndentSeq && n.indent == indent && isSeqItem(n.text)) {
		return p.block(n.indent)
	}
	return nil, nil
}

func (p *yparser) value(indent int, text string, allowSameIndentSeq bool) (any, error) {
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
	var v any
	var err error
	switch {
	case text == "":
		v, err = p.child(indent, allowSameIndentSeq)
	case text[0] == '|' || text[0] == '>':
		v = p.blockScalar(indent, text[0] == '|')
	default:
		v, err = p.scalar(text)
	}
	if anchor != "" && err == nil {
		if p.anchors == nil {
			p.anchors = map[string]any{}
		}
		p.anchors[anchor] = v
	}
	return v, err
}

func (p *yparser) mapping(indent int) (any, error) {
	m := map[string]any{}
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
		key := fmt.Sprint(k)
		rest := strings.TrimSpace(l.text[c+1:])
		p.i++
		v, err := p.value(indent, rest, true)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", l.no, err)
		}
		m[key] = v
	}
	if p.i < len(p.lines) && p.lines[p.i].indent > indent {
		return nil, fmt.Errorf("line %d: unexpected indentation", p.lines[p.i].no)
	}
	return m, nil
}

func (p *yparser) blockScalar(indent int, literal bool) string {
	var parts []string
	for p.i < len(p.lines) && p.lines[p.i].indent > indent {
		parts = append(parts, p.lines[p.i].text)
		p.i++
	}
	if literal {
		return strings.Join(parts, "\n") + "\n"
	}
	return strings.Join(parts, " ") + "\n"
}

func (p *yparser) seq(indent int) (any, error) {
	list := []any{}
	for p.i < len(p.lines) && p.lines[p.i].indent == indent && isSeqItem(p.lines[p.i].text) {
		l := p.lines[p.i]
		rest := strings.TrimLeft(l.text[1:], " ")
		var v any
		var err error
		switch {
		case rest == "":
			p.i++
			v, err = p.child(indent, false)
		case keyColon(rest) >= 0:
			// `- key: value` starts a map whose keys line up after the dash.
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
		list = append(list, v)
	}
	return list, nil
}

var (
	intRe   = regexp.MustCompile(`^[-+]?[0-9]+$`)
	floatRe = regexp.MustCompile(`^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$`)
)

// scalar parses an inline value: flow list or map, quoted string or plain scalar.
func (p *yparser) scalar(s string) (any, error) {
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

func (p *yparser) plain(s string) (any, error) {
	switch {
	case s == "" || s == "~" || s == "null" || s == "Null" || s == "NULL":
		return nil, nil
	case s == "true" || s == "True" || s == "TRUE":
		return true, nil
	case s == "false" || s == "False" || s == "FALSE":
		return false, nil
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
		return u, nil
	case s[0] == '\'':
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return nil, fmt.Errorf("bad single-quoted string %s", s)
		}
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	case intRe.MatchString(s):
		n, err := strconv.Atoi(strings.TrimPrefix(s, "+"))
		if err != nil {
			return s, nil
		}
		return n, nil
	case strings.HasPrefix(s, "0x"):
		if n, err := strconv.ParseInt(s[2:], 16, 64); err == nil {
			return int(n), nil
		}
	case floatRe.MatchString(s):
		f, _ := strconv.ParseFloat(s, 64)
		return f, nil
	}
	return s, nil
}

// Charge references before the options merger copies their contents.
func (p *yparser) chargeAlias(v any) bool {
	p.aliasNodes++
	if p.aliasNodes > 16_384 {
		return false
	}
	switch v := v.(type) {
	case []any:
		for _, element := range v {
			if !p.chargeAlias(element) {
				return false
			}
		}
	case yamlMap:
		for _, entry := range v {
			if !p.chargeAlias(entry) {
				return false
			}
		}
	}
	return true
}

// flow parses `[a, b]` or `{k: v}` starting at s[*pos].
func (p *yparser) flow(s string, pos *int) (any, error) {
	skip := func() {
		for *pos < len(s) && (s[*pos] == ' ' || s[*pos] == '\t') {
			*pos++
		}
	}
	// item reads one scalar or nested collection up to `,`, `]`, `}` or (for keys) `:`.
	item := func(stop string) (any, error) {
		skip()
		if *pos < len(s) && (s[*pos] == '[' || s[*pos] == '{') {
			return p.flow(s, pos)
		}
		start := *pos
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
			} else if strings.IndexByte(stop, c) >= 0 && (c != ':' || *pos+1 == len(s) || s[*pos+1] == ' ') {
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
	list := []any{}
	m := map[string]any{}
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
			var val any
			skip()
			if *pos < len(s) && s[*pos] == ':' {
				*pos++
				if val, err = item(",}"); err != nil {
					return nil, err
				}
			}
			m[fmt.Sprint(v)] = val
		} else {
			list = append(list, v)
		}
		skip()
		if *pos < len(s) && s[*pos] == ',' {
			*pos++
		}
	}
	if open == '{' {
		return m, nil
	}
	return list, nil
}
