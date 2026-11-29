package lint

import (
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

func init() {
	defineNode(codeUnnecessaryLibraryName, func(c *context, n *ast.LibraryDirective) {
		if c.feature(features.FeatureUnnamedLibraries) && n.Name() != nil {
			c.report(codeUnnecessaryLibraryName, n.Name())
		}
	})
	defineNode(codeUseStringInPartOfDirectives, func(c *context, n *ast.PartOfDirective) {
		if !c.feature(features.FeatureEnhanced_parts) && n.LibraryName() != nil {
			c.report(codeUseStringInPartOfDirectives, n)
		}
	})
	defineNode(codeAvoidRelativeLibImports, func(c *context, n *ast.ImportDirective) {
		if value := n.Uri().StringValue(); value != nil {
			if uri, err := project.ParseURI(*value); err == nil && uri.Scheme == "" && strings.Contains(uri.Path, "/lib/") {
				c.report(codeAvoidRelativeLibImports, n.Uri())
			}
		}
	})
	defineNode(codeImplementationImports, func(c *context, n *ast.ImportDirective) {
		var from, to string
		if c.library.Element != nil && n.LibraryImport() != nil {
			from = c.library.Element.Uri()
			if imp, ok := n.LibraryImport().Uri().(model.DirectiveUriWithSource); ok {
				to = imp.Source().Uri()
			}
		} else if file := c.file.State; c.library.Element == nil && file != nil && file.IsPart() {
			// Orphan parts have import URIs in the graph but no linked fragment.
			from = file.URIString()
			for _, imp := range file.Imports {
				if imp.Offset == n.Offset() && imp.Primary.Kind == libgraph.WithFile {
					to = imp.Primary.File.URIString()
					break
				}
			}
		}
		from, fromPackage := strings.CutPrefix(from, "package:")
		to, toPackage := strings.CutPrefix(to, "package:")
		segments := strings.Split(to, "/")
		if fromPackage && toPackage && len(segments) > 2 && segments[1] == "src" &&
			segments[0] != strings.SplitN(from, "/", 2)[0] {
			c.report(codeImplementationImports, n.Uri())
		}
	})
	defineNode(codeFileNames, func(c *context, n *ast.CompilationUnit) {
		if c.library.Element == nil || n.DeclaredFragment() == nil {
			return
		}
		name := filepath.Base(c.library.Files[0].Path)
		if !validDartFilename(name) {
			c.reportSpan(codeFileNames, 0, 0, name)
		}
	})
}

func validDartFilename(name string) bool {
	stem, ok := strings.CutSuffix(name, ".dart")
	if !ok || stem == "" {
		return true
	}
	if len(stem) > 2 && strings.Contains(stem[1:len(stem)-1], ".") {
		return true
	}
	for i, ch := range stem {
		if ch != '_' && !(ch >= 'a' && ch <= 'z') && !(i != 0 && ch >= '0' && ch <= '9') {
			return false
		}
	}
	return true
}
