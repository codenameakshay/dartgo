package ast

// LineInfo maps offsets to lines.
type LineInfo struct {
	LineStarts []int
}

// CodeBlockType is the kind of a markdown code block in a doc comment.
type CodeBlockType int

const (
	CodeBlockFenced CodeBlockType = iota
	CodeBlockIndented
)

// MdCodeBlockLine is one line of a code block.
type MdCodeBlockLine struct {
	Offset, Length int
}

// MdCodeBlock is a fenced or indented code block in a doc comment.
type MdCodeBlock struct {
	InfoString *string
	Lines      []MdCodeBlockLine
	Type       CodeBlockType
}

// DocImport is an `@docImport` in a doc comment.
type DocImport struct {
	Offset int
	Import *ImportDirective
}

// DocDirective is a doc directive: SimpleDocDirective or BlockDocDirective.
type DocDirective interface {
	DirectiveType() *DocDirectiveType
}

// DocDirectiveArgument is a positional or a named argument of a doc directive.
type DocDirectiveArgument struct {
	Offset, End int
	Value       string
	Name        *string
}

// DocDirectiveTag is one tag of a doc directive.
type DocDirectiveTag struct {
	Offset, End, NameOffset, NameEnd int
	Type                             *DocDirectiveType
	PositionalArguments              []*DocDirectiveArgument
	NamedArguments                   []*DocDirectiveArgument
}

type SimpleDocDirective struct {
	Tag *DocDirectiveTag
}

func (d *SimpleDocDirective) DirectiveType() *DocDirectiveType { return d.Tag.Type }

type BlockDocDirective struct {
	OpeningTag *DocDirectiveTag
	ClosingTag *DocDirectiveTag
}

func (d *BlockDocDirective) DirectiveType() *DocDirectiveType { return d.OpeningTag.Type }

// DocDirectiveType is the kind of a doc directive.
type DocDirectiveType struct {
	Name string
}
