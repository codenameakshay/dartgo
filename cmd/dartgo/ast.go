package main

import (
	"strconv"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// astThrew is the output for a file the analyzer throws on, like oracle/bin/ast.dart.
const astThrew = "// PARSER THREW\n"

type astPrinter struct {
	b     []byte
	props bool
}

func (p *astPrinter) prop(pr ast.Prop) {
	p.b = append(p.b, 'P', '\t')
	p.b = append(p.b, pr.Name...)
	p.tab()
	switch pr.Kind {
	case ast.PropBool:
		p.b = strconv.AppendBool(p.b, pr.Bool)
	case ast.PropInt:
		if pr.Int == nil {
			p.b = append(p.b, "null"...)
		} else {
			p.int(*pr.Int)
		}
	case ast.PropText:
		p.b = appendJSONString(p.b, pr.Text)
	default:
		p.b = append(p.b, pr.Text...)
	}
	p.b = append(p.b, '\n')
}

func (p *astPrinter) int(n int) {
	p.b = strconv.AppendInt(p.b, int64(n), 10)
}

func (p *astPrinter) tab() { p.b = append(p.b, '\t') }

func (p *astPrinter) token(depth int, t *scanner.Token) {
	p.b = append(p.b, 'T', '\t')
	p.int(depth)
	p.tab()
	p.b = append(p.b, t.Type.Name...)
	p.tab()
	p.int(t.Offset)
	if t.IsSynthetic() {
		p.b = append(p.b, "\ts\t"...)
	} else {
		p.b = append(p.b, "\t-\t"...)
	}
	p.b = appendJSONString(p.b, t.Lexeme())
	p.b = append(p.b, '\n')
}

func (p *astPrinter) str(s *string) {
	if s == nil {
		p.b = append(p.b, "null"...)
		return
	}
	p.b = appendJSONString(p.b, *s)
}

func (p *astPrinter) directiveTag(t *ast.DocDirectiveTag) {
	p.b = append(p.b, 'R', '\t')
	p.b = append(p.b, t.Type.Name...)
	for _, n := range []int{t.Offset, t.End, t.NameOffset, t.NameEnd} {
		p.tab()
		p.int(n)
	}
	for _, a := range t.PositionalArguments {
		p.b = append(p.b, "\tp:"...)
		p.int(a.Offset)
		p.b = append(p.b, ':')
		p.int(a.End)
		p.b = append(p.b, ':')
		p.b = appendJSONString(p.b, a.Value)
	}
	for _, a := range t.NamedArguments {
		p.b = append(p.b, "\tn:"...)
		p.int(a.Offset)
		p.b = append(p.b, ':')
		p.int(a.End)
		p.b = append(p.b, ':')
		p.b = appendJSONString(p.b, *a.Name)
		p.b = append(p.b, ':')
		p.b = appendJSONString(p.b, a.Value)
	}
	p.b = append(p.b, '\n')
}

func (p *astPrinter) comment(depth int, c *ast.Comment) {
	p.b = append(p.b, "H\t"...)
	p.b = strconv.AppendBool(p.b, c.HasNodoc())
	p.b = append(p.b, '\n')
	for _, blk := range c.CodeBlocks() {
		p.b = append(p.b, "K\t"...)
		if blk.Type == ast.CodeBlockFenced {
			p.b = append(p.b, "fenced"...)
		} else {
			p.b = append(p.b, "indented"...)
		}
		p.tab()
		p.str(blk.InfoString)
		for _, l := range blk.Lines {
			p.tab()
			p.int(l.Offset)
			p.b = append(p.b, ':')
			p.int(l.Offset + l.Length - l.Offset)
		}
		p.b = append(p.b, '\n')
	}
	for _, d := range c.DocImports() {
		p.b = append(p.b, "I\t"...)
		p.int(d.Offset)
		p.b = append(p.b, '\n')
		p.node(depth+1, d.Import)
	}
	for _, d := range c.DocDirectives() {
		switch d := d.(type) {
		case *ast.SimpleDocDirective:
			p.directiveTag(d.Tag)
		case *ast.BlockDocDirective:
			p.directiveTag(d.OpeningTag)
			if d.ClosingTag != nil {
				p.directiveTag(d.ClosingTag)
			}
		}
	}
}

func (p *astPrinter) node(depth int, n ast.Node) {
	p.b = append(p.b, 'N', '\t')
	p.int(depth)
	p.tab()
	p.b = append(p.b, n.NodeKind().String()...)
	p.tab()
	p.int(n.Offset())
	p.tab()
	p.int(n.End())
	p.b = append(p.b, '\n')
	if p.props {
		for _, pr := range ast.Props(n) {
			p.prop(pr)
		}
	}
	if c, ok := n.(*ast.Comment); ok {
		p.comment(depth, c)
	}
	for _, e := range ast.SyntacticEntities(n) {
		if e.Node != nil {
			p.node(depth+1, e.Node)
		} else {
			p.token(depth+1, e.Token)
		}
	}
}

func astDump(b []byte, data []byte) ([]byte, int) { return astDumpProps(b, data, false) }

func astPropsDump(b []byte, data []byte) ([]byte, int) { return astDumpProps(b, data, true) }

func astDumpProps(b []byte, data []byte, props bool) ([]byte, int) {
	res := astbuilder.ParseString(data)
	if res.Threw {
		b = append(b, astThrew...)
		return b, 1
	}
	p := &astPrinter{b: b, props: props}
	if !printTree(p, res) {
		p.b = append(b, astThrew...)
	}
	return p.b, countLines(p.b[len(b):])
}

func countLines(b []byte) int {
	n := 0
	for _, c := range b {
		if c == '\n' {
			n++
		}
	}
	return n
}

// printTree prints the tree; it reports false if the printer itself panics, which is
// a tree the analyzer could not have built.
func printTree(p *astPrinter, res astbuilder.Result) (ok bool) {
	start := len(p.b)
	defer func() {
		if recover() != nil {
			p.b = p.b[:start]
			ok = false
		}
	}()
	unit := res.Unit
	p.node(0, unit)
	for t := unit.BeginToken(); ; t = t.Next {
		for c := t.PrecedingComments(); c != nil; c = c.Next {
			p.b = append(p.b, 'C', '\t')
			p.b = append(p.b, c.Type.Name...)
			p.tab()
			p.int(c.Offset)
			p.tab()
			p.b = appendJSONString(p.b, c.Lexeme())
			p.b = append(p.b, '\n')
		}
		if t.IsEOF() {
			break
		}
	}
	p.b = append(p.b, "V\t"...)
	p.int(res.Version.Package.Major)
	p.b = append(p.b, '.')
	p.int(res.Version.Package.Minor)
	p.tab()
	if o := res.Version.Override; o != nil {
		p.int(o.Major)
		p.b = append(p.b, '.')
		p.int(o.Minor)
	} else {
		p.b = append(p.b, "null"...)
	}
	p.tab()
	if t := languageVersionToken(unit); t != nil {
		p.int(t.Offset)
	} else {
		p.b = append(p.b, "null"...)
	}
	p.b = append(p.b, "\nL\t"...)
	for i, s := range unit.LineInfo().LineStarts {
		if i > 0 {
			p.b = append(p.b, ',')
		}
		p.int(s)
	}
	p.b = append(p.b, '\n')
	for _, d := range res.Diagnostics {
		p.b = append(p.b, "E\t"...)
		p.b = append(p.b, d.Code.Name...)
		p.tab()
		p.int(d.Offset)
		p.tab()
		p.int(d.Offset + d.Length - d.Offset)
		p.tab()
		p.b = appendJSONString(p.b, d.Message)
		p.b = append(p.b, '\n')
	}
	return true
}

func languageVersionToken(unit *ast.CompilationUnit) *scanner.Token {
	t := unit.BeginToken()
	if t.Type == scanner.TokenTypeScriptTag {
		t = t.Next
	}
	for c := t.PrecedingComments(); c != nil; c = c.Next {
		if c.IsLanguageVersionToken() {
			return c
		}
	}
	return nil
}
