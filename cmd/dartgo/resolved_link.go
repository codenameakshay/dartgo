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

// sharedLink keeps the cycles linked by the contexts of the current run.
var sharedLink = link.NewShared()

// shareLinks lets a context reuse the cycles an earlier one linked; tests turn it off to
// compare with linking each context alone.
var shareLinks = true

func linkContext(g *libgraph.Graph, parse link.ParseFunc) (*link.Result, error) {
	if !shareLinks {
		return link.LinkProject(g, parse)
	}
	return sharedLink.Link(g, parse)
}

// startRun forgets the linked cycles of an earlier run in the same process.
func startRun() { sharedLink = link.NewShared() }

func init() {
	resolvedGraph = func(g *libgraph.Graph, analyzed []string) (map[string]string, error) {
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
		res, err := linkContext(g, link.ParseFunc(elementsParse(true)))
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
