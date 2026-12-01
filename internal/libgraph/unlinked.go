// Package libgraph builds the library graph of a project: the files reachable from
// the analyzed files, the libraries and parts they form and the cycles of libraries.
package libgraph

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
)

// Config is a conditional `if (name == value) 'uri'` of an import, export or part.
type Config struct {
	Name, Value string
	URI         *string
}

// ValueOrTrue is the value a variable must have: `true` when none is written.
func (c Config) ValueOrTrue() string {
	if c.Value == "" {
		return "true"
	}
	return c.Value
}

// Directive is an import, export, part or doc import.
type Directive struct {
	Offset      int
	URI         *string
	Configs     []Config
	Combinators []Combinator
	Prefix      *ImportPrefix
}

type Combinator struct {
	Show  bool
	Names []string
}

type ImportPrefix struct {
	Name     *string // nil for a synthetic name
	Deferred bool
}

// Unlinked is what the syntax tree of a file says about the shape of its library.
type Unlinked struct {
	HasLibrary        bool
	LibraryName       *string
	LibraryDocs       []Directive
	HasPartOfName     bool
	PartOfName        string
	PartOfNameDocs    []Directive
	HasPartOfURI      bool
	PartOfURI         *string
	PartOfURIDocs     []Directive
	Imports           []Directive
	Exports           []Directive
	Parts             []Directive
	HasDartCoreImport bool
}

// own copies a string value out of the syntax tree: the pointer StringValue returns
// would keep the node, and through it the whole tree, alive.
func own(p *string) *string {
	if p == nil {
		return nil
	}
	s := strings.Clone(*p)
	return &s
}

func joinTokens(d *ast.DottedName) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	for _, t := range d.Tokens() {
		b.WriteString(t.Lexeme())
	}
	return b.String()
}

func configs(list *ast.NodeList[*ast.Configuration]) []Config {
	var out []Config
	for _, c := range list.Slice() {
		cfg := Config{Name: joinTokens(c.Name())}
		if v := c.Value(); v != nil {
			if s := v.StringValue(); s != nil {
				cfg.Value = strings.Clone(*s)
			}
		}
		if u := c.Uri(); u != nil {
			cfg.URI = own(u.StringValue())
		}
		out = append(out, cfg)
	}
	return out
}

func importDirective(d *ast.ImportDirective) Directive {
	out := Directive{Offset: d.ImportKeyword().Offset, Configs: configs(d.Configurations()), Combinators: combinators(d.Combinators())}
	if u := d.Uri(); u != nil {
		out.URI = own(u.StringValue())
	}
	if prefix := d.Prefix(); prefix != nil {
		out.Prefix = &ImportPrefix{Deferred: d.DeferredKeyword() != nil}
		if !prefix.Token().IsSynthetic() {
			name := strings.Clone(prefix.Name())
			out.Prefix.Name = &name
		}
	}
	return out
}

func combinators(list *ast.NodeList[ast.Combinator]) []Combinator {
	var out []Combinator
	for _, node := range list.Slice() {
		var c Combinator
		var names *ast.NodeList[*ast.SimpleIdentifier]
		switch node := node.(type) {
		case *ast.ShowCombinator:
			c.Show, names = true, node.ShownNames()
		case *ast.HideCombinator:
			names = node.HiddenNames()
		default:
			continue
		}
		for _, n := range names.Slice() {
			c.Names = append(c.Names, strings.Clone(n.Name()))
		}
		out = append(out, c)
	}
	return out
}

func docImports(c *ast.Comment) []Directive {
	if c == nil {
		return nil
	}
	var out []Directive
	for _, di := range c.DocImports() {
		out = append(out, importDirective(di.Import))
	}
	return out
}

// extract is FileState.serializeAstUnlinked2 restricted to the directives.
func extract(unit *ast.CompilationUnit) *Unlinked {
	u := &Unlinked{}
	for _, d := range unit.Directives().Slice() {
		switch d := d.(type) {
		case *ast.ExportDirective:
			e := Directive{Offset: d.ExportKeyword().Offset, Configs: configs(d.Configurations()), Combinators: combinators(d.Combinators())}
			if s := d.Uri(); s != nil {
				e.URI = own(s.StringValue())
			}
			u.Exports = append(u.Exports, e)
		case *ast.ImportDirective:
			imp := importDirective(d)
			u.Imports = append(u.Imports, imp)
			if imp.URI != nil && *imp.URI == "dart:core" {
				u.HasDartCoreImport = true
			}
		case *ast.LibraryDirective:
			if !u.HasLibrary {
				u.LibraryDocs = docImports(d.DocumentationComment())
			}
			u.HasLibrary = true
			u.LibraryName = nil
			if d.Name() != nil {
				name := joinTokens(d.Name())
				u.LibraryName = &name
			}
		case *ast.PartDirective:
			p := Directive{Offset: d.PartKeyword().Offset}
			if s := d.Uri(); s != nil {
				p.URI = own(s.StringValue())
			}
			u.Parts = append(u.Parts, p)
		case *ast.PartOfDirective:
			if d.LibraryName() != nil {
				if !u.HasPartOfName {
					u.HasPartOfName = true
					u.PartOfName = joinTokens(d.LibraryName())
					u.PartOfNameDocs = docImports(d.DocumentationComment())
				}
			} else if d.Uri() != nil {
				if !u.HasPartOfURI {
					u.HasPartOfURI = true
					u.PartOfURI = own(d.Uri().StringValue())
					u.PartOfURIDocs = docImports(d.DocumentationComment())
				}
			}
		}
	}
	return u
}
