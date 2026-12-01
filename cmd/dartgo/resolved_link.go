package main

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/oracleprint"
	"github.com/codenameakshay/dartgo/internal/project"
)

// resolveLibrary resolves the fully parsed units of one library, the library file's
// first and then its parts, against the linked elements. internal/resolve sets it;
// unset, the units print unresolved.
var resolveLibrary func(res *link.Result, files []*libgraph.File, units []*ast.CompilationUnit) error

// shareLinks lets a context reuse the cycles an earlier one linked; tests turn it off to
// compare with linking each context alone.
var shareLinks = true

func linkContext(shared *link.Shared, g *libgraph.Graph, parse link.ParseFunc) (*link.Result, error) {
	if !shareLinks {
		return link.LinkProject(g, parse)
	}
	return shared.Link(g, parse)
}

func init() {
	resolvedGraph = func(shared *link.Shared, g *libgraph.Graph, analyzed []string) (map[string]string, error) {
		g.Discover(analyzed)
		var libs []*libgraph.File
		byLib := map[*libgraph.File][]string{}
		for _, path := range analyzed {
			lib := g.AnalysisLibraryOf(g.Add(path))
			if _, ok := byLib[lib]; !ok {
				libs = append(libs, lib)
			}
			byLib[lib] = append(byLib[lib], path)
		}
		var roots []*libgraph.File
		for _, lib := range libs {
			if !lib.IsPart() {
				roots = append(roots, lib)
			}
		}
		slices.SortFunc(roots, func(a, b *libgraph.File) int { return project.CompareDartStrings(a.Path, b.Path) })
		g.ComputeCycles(roots)
		g.ComputeDocumentationCycles()
		var res *link.Result
		var err error
		if shareLinks {
			res, err = shared.LinkForResolution(g, elementsParse(true), roots)
		} else {
			res, err = link.LinkProject(g, elementsParse(true))
		}
		if err != nil {
			return nil, err
		}
		parse := elementsParse(false)
		texts := map[string]string{}
		// ponytail: one library's units live at a time, but every text is kept until the
		// caller prints; stream per library if dumps of large projects get too big.
		for _, lib := range libs {
			files := libgraph.FileKinds(lib)
			units := make([]*ast.CompilationUnit, len(files))
			byPath := map[string]*ast.CompilationUnit{}
			for i, f := range files {
				units[i] = parse(f)
				byPath[f.Path] = units[i]
			}
			if resolveLibrary != nil {
				if err := resolveLibrary(res, files, units); err != nil {
					return nil, err
				}
			}
			for _, path := range byLib[lib] {
				unit, ok := byPath[path]
				if !ok {
					unit = parse(g.Add(path))
				}
				texts[path] = oracleprint.ResolvedUnitText(unit)
			}
		}
		return texts, nil
	}
}
