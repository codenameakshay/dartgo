// Port of back_end/code.dart.
package format

import "strings"

type codeKind uint8

const (
	codeText codeKind = iota
	codeNewline
	codeGroup
	codeEnableFormatting
	codeMarker
)

// codeItem is one child of a GroupCode: text, a newline (blank, num = indent), a
// nested group, a formatting toggle (blank = enabled, num = source offset) or a
// selection marker (blank = start, num = offset into the next text).
type codeItem struct {
	text  string
	group *GroupCode
	num   int
	kind  codeKind
	blank bool
}

// GroupCode is the tree of text a solution produces.
type GroupCode struct {
	indent   int
	children []codeItem
}

func NewGroupCode(indent int) *GroupCode { return &GroupCode{indent: indent} }

func (g *GroupCode) Write(text string) {
	g.children = append(g.children, codeItem{kind: codeText, text: text})
}

func (g *GroupCode) Newline(blank bool, indent int) {
	if len(g.children) > 0 {
		g.children = append(g.children, codeItem{kind: codeNewline, blank: blank, num: indent})
	}
}

func (g *GroupCode) Group(c *GroupCode) {
	g.children = append(g.children, codeItem{kind: codeGroup, group: c})
}

func (g *GroupCode) SetFormattingEnabled(enabled bool, sourceOffset int) {
	g.children = append(g.children, codeItem{kind: codeEnableFormatting, blank: enabled, num: sourceOffset})
}

func (g *GroupCode) StartSelection(offset int) {
	g.children = append(g.children, codeItem{kind: codeMarker, blank: true, num: offset})
}

func (g *GroupCode) EndSelection(offset int) {
	g.children = append(g.children, codeItem{kind: codeMarker, num: offset})
}

const spaces64 = "                                                                "

// Build writes the code out as text, with the selection mapped into it when source
// has one.
func (g *GroupCode) Build(source *SourceCode, lineEnding string) *SourceCode {
	if lineEnding == "" {
		lineEnding = "\n"
	}
	b := &stringBuilder{source: source, lineEnding: lineEnding, disableStart: -1, selStart: -1, selEnd: -1}
	b.buf.Grow(len(source.Text) + 64)
	b.traverse(g)
	return b.finish()
}

type stringBuilder struct {
	source       *SourceCode
	lineEnding   string
	buf          strings.Builder
	len16        int // UTF-16 length of buf, kept only when the source has a selection
	indent       int
	disableStart int
	selStart     int
	selEnd       int
}

func (b *stringBuilder) write(s string) {
	b.buf.WriteString(s)
	if b.source.HasSelection {
		b.len16 += Length16(s)
	}
}

func (b *stringBuilder) traverse(g *GroupCode) {
	b.indent = g.indent
	for i := range g.children {
		c := &g.children[i]
		switch c.kind {
		case codeNewline:
			if b.disableStart == -1 {
				b.write(b.lineEnding)
				if c.blank {
					b.write(b.lineEnding)
				}
				b.indent = c.num
			}
		case codeText:
			if b.disableStart == -1 {
				for n := b.indent; n > 0; {
					chunk := min(n, len(spaces64))
					b.buf.WriteString(spaces64[:chunk])
					n -= chunk
				}
				b.len16 += b.indent
				b.indent = 0
				b.write(c.text)
			}
		case codeGroup:
			b.traverse(c.group)
		case codeMarker:
			b.marker(c.blank, c.num)
		case codeEnableFormatting:
			if !c.blank {
				if b.disableStart == -1 {
					b.disableStart = c.num
				}
			} else if b.disableStart != -1 {
				b.write(b.source.Substring(b.disableStart, c.num))
				b.disableStart = -1
			}
		}
	}
}

func (b *stringBuilder) marker(start bool, offset int) {
	var pos int
	if b.disableStart == -1 {
		pos = b.len16 + b.indent + offset
	} else {
		// The marker is inside a region that is written unformatted later, so its
		// place follows from its offset in the original source.
		at := b.source.SelectionStart
		if !start {
			at += b.source.SelectionLength
		}
		pos = b.len16 + at - b.disableStart
	}
	if start {
		b.selStart = pos
	} else {
		b.selEnd = pos
	}
}

func (b *stringBuilder) finish() *SourceCode {
	if b.disableStart != -1 {
		b.write(b.source.Substring(b.disableStart, Length16(b.source.Text)))
	} else if b.source.IsCompilationUnit {
		b.write(b.lineEnding)
	}
	out := &SourceCode{URI: b.source.URI, Text: b.buf.String(), IsCompilationUnit: b.source.IsCompilationUnit}
	if b.source.HasSelection {
		start := b.selStart
		if start < 0 {
			start = b.len16
		}
		end := b.selEnd
		if end < 0 {
			end = b.len16
		}
		out.WithSelection(start, end-start)
	}
	return out
}
