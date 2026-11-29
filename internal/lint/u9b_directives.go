package lint

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/tosource"
)

var dottedLibraryName = regexp.MustCompile(`^_?[_a-z\d]*(?:\.[a-z][_a-z\d]*)*$`)

func init() {
	define(codeCombinatorsOrdering.Name, func(r *registry) {
		check := func(c *context, n ast.Node, ids []*ast.SimpleIdentifier) {
			for i := 1; i < len(ids); i++ {
				if project.CompareDartStrings(ids[i-1].Name(), ids[i].Name()) > 0 {
					c.report(codeCombinatorsOrdering, n)
					return
				}
			}
		}
		on(r, func(c *context, n *ast.ShowCombinator) { check(c, n, n.ShownNames().Slice()) })
		on(r, func(c *context, n *ast.HideCombinator) { check(c, n, n.HiddenNames().Slice()) })
	})
	defineNode(codeConditionalUriDoesNotExist, func(c *context, n *ast.Configuration) {
		u, ok := n.ResolvedUri().(model.DirectiveUriWithRelativeUriString)
		if !ok {
			return
		}
		if s, ok := u.(model.DirectiveUriWithSource); ok && s.Source() != nil {
			if _, err := os.Stat(s.Source().FullName()); err == nil {
				return
			}
		}
		c.report(codeConditionalUriDoesNotExist, n.Uri(), u.RelativeUriString())
	})
	defineNode(codeLibraryNames, func(c *context, n *ast.LibraryDirective) {
		if name := n.Name(); name != nil {
			text := tosource.ToSource(name)
			if !dottedLibraryName.MatchString(text) {
				c.report(codeLibraryNames, name, text)
			}
		}
	})
	// The SDK visitor returns immediately because no project metadata is set.
	define(codePackagePrefixedLibraryNames.Name, func(*registry) {})
	defineNode(codePreferRelativeImports, func(c *context, n *ast.ImportDirective) {
		pkg, ok := lintLibPackage(c)
		if !ok || n.LibraryImport() == nil {
			return
		}
		if imp, ok := n.LibraryImport().Uri().(model.DirectiveUriWithSource); ok {
			uri, err := project.ParseURI(imp.RelativeUriString())
			name, _, _ := strings.Cut(uri.Path, "/")
			if err == nil && uri.Scheme == "package" && name == pkg.Name &&
				strings.HasPrefix(imp.Source().FullName(), pkg.Root+string(filepath.Separator)) {
				c.report(codePreferRelativeImports, n.Uri())
			}
		}
	})
	define(codeSimpleDirectivePaths.Name, func(r *registry) {
		check := func(c *context, n ast.StringLiteral) {
			if n == nil {
				return
			}
			value := n.StringValue()
			if value == nil || *value == "" {
				return
			}
			uri, err := project.ParseURI(*value)
			if err != nil {
				return
			}
			if uri.String() != *value {
				c.report(codeSimpleDirectivePaths, n)
			} else if uri.Scheme == "" && !uri.HasAuthority && !strings.HasPrefix(uri.Path, "/") && uri.Path != "" {
				from := filepath.Dir(c.file.Path)
				rel, err := filepath.Rel(from, filepath.Join(from, filepath.FromSlash(uri.Path)))
				if err == nil && filepath.ToSlash(rel) != *value {
					c.report(codeSimpleDirectivePaths, n)
				}
			}
		}
		on(r, func(c *context, n *ast.Configuration) { check(c, n.Uri()) })
		on(r, func(c *context, n *ast.ImportDirective) { check(c, n.Uri()) })
		on(r, func(c *context, n *ast.ExportDirective) { check(c, n.Uri()) })
		on(r, func(c *context, n *ast.PartDirective) { check(c, n.Uri()) })
		on(r, func(c *context, n *ast.PartOfDirective) { check(c, n.Uri()) })
	})
}

func lintLibPackage(c *context) (*project.WSPackage, bool) {
	state := c.library.Files[0].State
	if state == nil || state.Package == nil {
		return nil, false
	}
	pkg := state.Package
	return pkg, strings.HasPrefix(state.Path, filepath.Join(pkg.Root, "lib")+string(filepath.Separator))
}
