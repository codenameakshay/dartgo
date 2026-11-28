// Port of back_end/code.dart.
package format

import "strings"

// Code is the tree of text a solution produces.
type Code interface{ isCode() }

type GroupCode struct {
	indent   int
	children []Code
}

type newlineCode struct {
	blank  bool
	indent int
}

type textCode struct{ text string }

type enableFormattingCode struct {
	enabled      bool
	sourceOffset int
}

func (*GroupCode) isCode()            {}
func (*newlineCode) isCode()          {}
func (*textCode) isCode()             {}
func (*enableFormattingCode) isCode() {}

func NewGroupCode(indent int) *GroupCode { return &GroupCode{indent: indent} }

func (g *GroupCode) Write(text string) { g.children = append(g.children, &textCode{text}) }

func (g *GroupCode) Newline(blank bool, indent int) {
	if len(g.children) > 0 {
		g.children = append(g.children, &newlineCode{blank, indent})
	}
}

func (g *GroupCode) Group(c *GroupCode) { g.children = append(g.children, c) }

func (g *GroupCode) SetFormattingEnabled(enabled bool, sourceOffset int) {
	g.children = append(g.children, &enableFormattingCode{enabled, sourceOffset})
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

func (b *stringBuilder) traverse(c Code) {
	switch c := c.(type) {
	case *newlineCode:
		if b.disableStart == -1 {
			b.buf.WriteString(b.lineEnding)
			if c.blank {
				b.buf.WriteString(b.lineEnding)
			}
			b.indent = c.indent
		}
	case *textCode:
		if b.disableStart == -1 {
			for i := 0; i < b.indent; i++ {
				b.buf.WriteByte(' ')
			}
			b.indent = 0
			b.buf.WriteString(c.text)
		}
	case *GroupCode:
		b.indent = c.indent
		for _, child := range c.children {
			b.traverse(child)
		}
	case *enableFormattingCode:
		if !c.enabled {
			if b.disableStart == -1 {
				b.disableStart = c.sourceOffset
			}
		} else if b.disableStart != -1 {
			b.buf.WriteString(b.source.Substring(b.disableStart, c.sourceOffset))
			b.disableStart = -1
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
