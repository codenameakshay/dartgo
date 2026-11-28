// Port of back_end/code.dart.
package format

import "strings"

type codeKind uint8

const (
	codeText codeKind = iota
	codeNewline
	codeGroup
	codeEnableFormatting
)

// codeItem is one child of a GroupCode: text, a newline (blank, num = indent), a
// nested group, or a formatting toggle (blank = enabled, num = source offset).
type codeItem struct {
	text  string
	group *GroupCode
	num   int32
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
		g.children = append(g.children, codeItem{kind: codeNewline, blank: blank, num: int32(indent)})
	}
}

func (g *GroupCode) Group(c *GroupCode) {
	g.children = append(g.children, codeItem{kind: codeGroup, group: c})
}

func (g *GroupCode) SetFormattingEnabled(enabled bool, sourceOffset int) {
	g.children = append(g.children, codeItem{kind: codeEnableFormatting, blank: enabled, num: int32(sourceOffset)})
}

// Build writes the code out as text.
func (g *GroupCode) Build(source *SourceCode, lineEnding string) string {
	if lineEnding == "" {
		lineEnding = "\n"
	}
	b := &stringBuilder{source: source, lineEnding: lineEnding, disableStart: -1}
	b.traverse(g)
	return b.finish()
}

type stringBuilder struct {
	source       *SourceCode
	lineEnding   string
	buf          strings.Builder
	indent       int
	disableStart int
}

func (b *stringBuilder) traverse(g *GroupCode) {
	b.indent = g.indent
	for i := range g.children {
		c := &g.children[i]
		switch c.kind {
		case codeNewline:
			if b.disableStart == -1 {
				b.buf.WriteString(b.lineEnding)
				if c.blank {
					b.buf.WriteString(b.lineEnding)
				}
				b.indent = int(c.num)
			}
		case codeText:
			if b.disableStart == -1 {
				for i := 0; i < b.indent; i++ {
					b.buf.WriteByte(' ')
				}
				b.indent = 0
				b.buf.WriteString(c.text)
			}
		case codeGroup:
			b.traverse(c.group)
		case codeEnableFormatting:
			if !c.blank {
				if b.disableStart == -1 {
					b.disableStart = int(c.num)
				}
			} else if b.disableStart != -1 {
				b.buf.WriteString(b.source.Substring(b.disableStart, int(c.num)))
				b.disableStart = -1
			}
		}
	}
}

func (b *stringBuilder) finish() string {
	if b.disableStart != -1 {
		b.buf.WriteString(b.source.Substring(b.disableStart, Length16(b.source.Text)))
	} else if b.source.IsCompilationUnit {
		b.buf.WriteString(b.lineEnding)
	}
	return b.buf.String()
}
