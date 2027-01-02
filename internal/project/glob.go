package project

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Glob is a pattern of the Dart glob package matched against POSIX paths:
// `*` and `?` stop at a slash, `**` does not, `[a-z]`, `[!a-z]` and `{a,b}` work.
type Glob struct {
	Pattern string
	root    *gseq
}

type gnode interface{}

type gseq struct{ nodes []gnode }
type gstar struct{}
type gdoublestar struct{}
type gany struct{}
type gliteral struct{ text string }
type grange struct {
	ranges  [][2]rune
	negated bool
}
type goptions struct{ options []*gseq }

type globParser struct {
	s   string
	pos int
}

func (p *globParser) done() bool { return p.pos >= len(p.s) }
func (p *globParser) scan(t string) bool {
	if strings.HasPrefix(p.s[p.pos:], t) {
		p.pos += len(t)
		return true
	}
	return false
}
func (p *globParser) matches(t string) bool { return strings.HasPrefix(p.s[p.pos:], t) }
func (p *globParser) fail(msg string)       { panic(fmt.Errorf("%s", msg)) }
func (p *globParser) readChar() rune {
	if p.done() {
		p.fail("expected more input.")
	}
	r, n := utf8.DecodeRuneInString(p.s[p.pos:])
	p.pos += n
	return r
}

// ParseGlob parses a glob pattern.
func ParseGlob(pattern string) (g *Glob, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
				return
			}
			panic(r)
		}
	}()
	p := &globParser{s: pattern}
	return &Glob{Pattern: pattern, root: p.sequence(false)}, nil
}

func (p *globParser) sequence(inOptions bool) *gseq {
	var nodes []gnode
	if p.done() {
		p.fail("expected a glob.")
	}
	for !p.done() {
		if inOptions && (p.matches(",") || p.matches("}")) {
			break
		}
		nodes = append(nodes, p.node(inOptions))
	}
	return &gseq{nodes}
}

func (p *globParser) node(inOptions bool) gnode {
	if p.scan("*") {
		if p.scan("*") {
			return gdoublestar{}
		}
		return gstar{}
	}
	if p.scan("?") {
		return gany{}
	}
	if p.scan("[") {
		return p.rng()
	}
	if p.scan("{") {
		return p.options()
	}
	return p.literal(inOptions)
}

func (p *globParser) rng() gnode {
	if p.matches("]") {
		p.fail(`unexpected "]".`)
	}
	negated := p.scan("!") || p.scan("^")
	readRangeChar := func() rune {
		c := p.readChar()
		if negated || c != '/' {
			return c
		}
		p.fail(`"/" may not be used in a range.`)
		return 0
	}
	var ranges [][2]rune
	for !p.scan("]") {
		p.scan("\\")
		c := readRangeChar()
		if p.scan("-") {
			if p.matches("]") {
				ranges = append(ranges, [2]rune{c, c}, [2]rune{'-', '-'})
				continue
			}
			p.scan("\\")
			end := readRangeChar()
			if end < c {
				p.fail("Range out of order.")
			}
			ranges = append(ranges, [2]rune{c, end})
		} else {
			ranges = append(ranges, [2]rune{c, c})
		}
	}
	return grange{ranges, negated}
}

func (p *globParser) options() gnode {
	if p.matches("}") {
		p.fail(`unexpected "}".`)
	}
	var options []*gseq
	for {
		options = append(options, p.sequence(true))
		if !p.scan(",") {
			break
		}
	}
	if len(options) == 1 {
		if !p.scan(",") {
			p.fail(`expected ",".`)
		}
	}
	if !p.scan("}") {
		p.fail(`expected "}".`)
	}
	return goptions{options}
}

func (p *globParser) literalRun(inOptions bool) string {
	start := p.pos
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if strings.IndexByte("*{[?\\}])(", c) >= 0 || inOptions && (c == ',') {
			break
		}
		p.pos++
	}
	return p.s[start:p.pos]
}

func (p *globParser) literal(inOptions bool) gnode {
	var b strings.Builder
	b.WriteString(p.literalRun(inOptions))
	for p.scan("\\") {
		b.WriteRune(p.readChar())
		b.WriteString(p.literalRun(inOptions))
	}
	for _, c := range []string{"]", "(", ")"} {
		if p.matches(c) {
			p.fail(`unexpected "` + c + `"`)
		}
	}
	if !inOptions && p.matches("}") {
		p.fail(`unexpected "}"`)
	}
	return gliteral{b.String()}
}

func (n *gseq) canMatchAbsolute() bool { return len(n.nodes) > 0 && canAbs(n.nodes[0]) }
func (n *gseq) canMatchRelative() bool { return len(n.nodes) == 0 || canRel(n.nodes[0]) }

func canAbs(n gnode) bool {
	switch n := n.(type) {
	case gliteral:
		return strings.HasPrefix(n.text, "/")
	case goptions:
		for _, o := range n.options {
			if o.canMatchAbsolute() {
				return true
			}
		}
	}
	return false
}

func canRel(n gnode) bool {
	switch n := n.(type) {
	case gliteral:
		return !strings.HasPrefix(n.text, "/")
	case goptions:
		for _, o := range n.options {
			if o.canMatchRelative() {
				return true
			}
		}
		return false
	}
	return true
}

// Matches reports whether the glob matches the whole of p, a path relative to the
// directory the glob is located in.
func (g *Glob) Matches(p string) bool {
	if g.root.canMatchAbsolute() {
		wd, err := os.Getwd()
		wd = filepath.ToSlash(wd)
		if err == nil {
			abs := p
			if !strings.HasPrefix(p, "/") {
				abs = path.Join(wd, p)
			}
			if matchSeq(g.root.nodes, 0, abs, 0, func(i int) bool { return i == len(abs) }) {
				return true
			}
		}
	}
	if g.root.canMatchRelative() {
		rel := path.Clean(p)
		if p == "" {
			rel = "."
		}
		return matchSeq(g.root.nodes, 0, rel, 0, func(i int) bool { return i == len(rel) })
	}
	return false
}

func matchSeq(nodes []gnode, idx int, s string, pos int, cont func(int) bool) bool {
	if idx == len(nodes) {
		return cont(pos)
	}
	next := func(i int) bool { return matchSeq(nodes, idx+1, s, i, cont) }
	switch n := nodes[idx].(type) {
	case gliteral:
		return strings.HasPrefix(s[pos:], n.text) && next(pos+len(n.text))
	case gstar:
		for i := pos; ; {
			if next(i) {
				return true
			}
			if i >= len(s) || s[i] == '/' {
				return false
			}
			_, w := utf8.DecodeRuneInString(s[i:])
			i += w
		}
	case gdoublestar:
		if pos == 0 && (strings.HasPrefix(s, "../") || strings.HasPrefix(s, "/")) {
			return false
		}
		for i := pos; ; {
			if next(i) {
				return true
			}
			if i >= len(s) {
				return false
			}
			_, w := utf8.DecodeRuneInString(s[i:])
			i += w
		}
	case gany:
		if pos >= len(s) || s[pos] == '/' {
			return false
		}
		_, w := utf8.DecodeRuneInString(s[pos:])
		return next(pos + w)
	case grange:
		if pos >= len(s) {
			return false
		}
		r, w := utf8.DecodeRuneInString(s[pos:])
		in := false
		for _, rg := range n.ranges {
			if r >= rg[0] && r <= rg[1] {
				in = true
			}
		}
		if n.negated {
			in = !in && r != '/'
			if !in {
				return false
			}
		} else if !in || r == '/' {
			return false
		}
		return next(pos + w)
	case goptions:
		for _, o := range n.options {
			opt := o
			if matchSeq(opt.nodes, 0, s, pos, next) {
				return true
			}
		}
		return false
	}
	return false
}
