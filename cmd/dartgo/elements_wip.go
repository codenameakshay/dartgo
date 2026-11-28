//go:build wip

package main

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/oracleprint"
)

func init() {
	linkGraph = func(g *libgraph.Graph, parse func(*libgraph.File) *ast.CompilationUnit) (map[string]string, error) {
		res, err := link.LinkProject(g, link.ParseFunc(parse))
		if err != nil {
			return nil, err
		}
		texts := make(map[string]string, len(res.Libraries))
		for uri, lib := range res.Libraries {
			texts[uri] = oracleprint.LibraryText(lib, oracleprint.OracleConfig())
		}
		return texts, nil
	}
}
