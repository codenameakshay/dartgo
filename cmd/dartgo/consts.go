package main

import (
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

// constsMain is oracle/bin/consts.dart: `hash <root>` and `dump <file-or-dir>` as for
// resolved, with each unit's constant values (constsUnitText) as its dump.
// ponytail: reuses the resolved command's project walk and flags by swapping its graph.
func constsMain(args []string) int {
	resolvedGraph = func(shared *link.Shared, g *libgraph.Graph, analyzed []string) (map[string]string, error) {
		return resolvedUnitTexts(shared, g, analyzed, constsUnitText)
	}
	return resolvedMain(args)
}

// resolvedUnitTexts links g, resolves the libraries of the analyzed files and returns
// text(unit) of each analyzed file by path (resolved_link.go's resolvedGraph with
// another printer).
func resolvedUnitTexts(shared *link.Shared, g *libgraph.Graph, analyzed []string, text func(*ast.CompilationUnit) string) (map[string]string, error) {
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
	res, err := linkContext(shared, g, link.ParseFunc(elementsParse(true)))
	if err != nil {
		return nil, err
	}
	parse := elementsParse(false)
	texts := map[string]string{}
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
			texts[path] = text(unit)
		}
	}
	return texts, nil
}
