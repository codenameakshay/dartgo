package lint

import (
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/tosource"
)

var dottedLibraryName = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^_?[_a-z\d]*(?:\.[a-z][_a-z\d]*)*$`) })

func registerU9bDirectives() {
	defineNode(codeAlwaysUsePackageImports, func(c *context, n *ast.ImportDirective) {
		if _, ok := resolvedLintLibPackage(c); !ok {
			return
		}
		if value := n.Uri().StringValue(); value != nil {
			if uri, err := project.ParseURI(*value); err == nil && uri.Scheme == "" {
				c.report(codeAlwaysUsePackageImports, n.Uri())
			}
		}
	})
	defineNode(codeMigrateDesignWidgets, func(c *context, n *ast.ImportDirective) {
		if uri := n.Uri().StringValue(); uri != nil && (*uri == "package:flutter/material.dart" || *uri == "package:flutter/cupertino.dart") {
			c.report(codeMigrateDesignWidgets, n.Uri(), *uri)
		}
	})
	defineNode(codeDirectivesOrderingDart, checkDirectivesOrdering)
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
			checkOrphanPartConfiguration(c, n)
			return
		}
		if s, ok := u.(model.DirectiveUriWithSource); ok && s.Source() != nil && project.IsFile(s.Source().FullName()) {
			return
		}
		c.report(codeConditionalUriDoesNotExist, n.Uri(), u.RelativeUriString())
	})
	defineNode(codeLibraryNames, func(c *context, n *ast.LibraryDirective) {
		if name := n.Name(); name != nil {
			text := tosource.ToSource(name)
			if !dottedLibraryName().MatchString(text) {
				c.report(codeLibraryNames, name, text)
			}
		}
	})
	// The SDK visitor returns immediately because no project metadata is set.
	define(codePackagePrefixedLibraryNames.Name, func(*registry) {})
	defineNode(codePreferRelativeImports, func(c *context, n *ast.ImportDirective) {
		pkg, ok := lintLibPackage(c)
		if !ok {
			return
		}
		var uri project.URI
		var path string
		if linked := n.LibraryImport(); linked != nil {
			if imp, ok := linked.Uri().(model.DirectiveUriWithSource); ok {
				uri, _ = project.ParseURI(imp.RelativeUriString())
				path = imp.Source().FullName()
			}
		} else if imp := orphanPartImport(c, n); imp != nil && imp.Kind == libgraph.WithFile {
			uri, path = imp.Relative, imp.File.Path
		}
		name, _, _ := strings.Cut(uri.Path, "/")
		if uri.Scheme == "package" && name == pkg.Name && strings.HasPrefix(path, pkg.Root+string(filepath.Separator)) {
			c.report(codePreferRelativeImports, n.Uri())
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

func orphanPartImport(c *context, n *ast.ImportDirective) *libgraph.DirURI {
	file := c.file.State
	if c.library.Element == nil && file != nil && file.IsPart() {
		for _, imp := range file.Imports {
			if imp.Offset == n.ImportKeyword().Offset {
				return &imp.Primary
			}
		}
	}
	return nil
}

func checkOrphanPartConfiguration(c *context, n *ast.Configuration) {
	file, value := c.file.State, n.Uri().StringValue()
	if c.library.Element != nil || file == nil || !file.IsPart() || value == nil {
		return
	}
	for _, list := range [][]*libgraph.DirectiveState{file.Imports, file.Exports, file.Parts} {
		for _, directive := range list {
			for _, uri := range directive.Configs {
				if uri.Rel == nil || *uri.Rel != *value {
					continue
				}
				if uri.File == nil || !uri.File.Exists {
					c.report(codeConditionalUriDoesNotExist, n.Uri(), *value)
				}
				return
			}
		}
	}
}

func checkDirectivesOrdering(c *context, n *ast.CompilationUnit) {
	type entry struct {
		node ast.NamespaceDirective
		uri  *string
	}
	var groups [3][]entry
	for _, d := range n.Directives().Slice() {
		switch d := d.(type) {
		case *ast.ImportDirective:
			groups[0] = append(groups[0], entry{d, d.Uri().StringValue()})
		case *ast.ExportDirective:
			groups[1] = append(groups[1], entry{d, d.Uri().StringValue()})
		case *ast.LibraryDirective:
			if doc := d.DocumentationComment(); doc != nil {
				for _, i := range doc.DocImports() {
					groups[2] = append(groups[2], entry{i.Import, i.Import.Uri().StringValue()})
				}
			}
		case *ast.PartOfDirective:
			if !sdkver.Before(3, 14, 0) {
				if doc := d.DocumentationComment(); doc != nil {
					for _, i := range doc.DocImports() {
						groups[2] = append(groups[2], entry{i.Import, i.Import.Uri().StringValue()})
					}
				}
			}
		}
	}
	reported := map[ast.Node]bool{}
	report := func(code *diagnostic.Code, n ast.Node, args ...any) {
		if !reported[n] {
			reported[n] = true
			c.report(code, n, args...)
		}
	}
	for i, group := range groups {
		name := [...]string{"imports", "exports", "@docImports"}[i]
		seenOther, seenRelative := false, false
		for _, d := range group {
			if d.uri != nil && strings.HasPrefix(*d.uri, "dart:") {
				if seenOther {
					report(codeDirectivesOrderingDart, d.node, name)
				}
				continue
			}
			seenOther = true
			if d.uri == nil || !strings.Contains(*d.uri, ":") {
				seenRelative = true
			} else if seenRelative && strings.HasPrefix(*d.uri, "package:") {
				report(codeDirectivesOrderingPackageBeforeRelative, d.node, name)
			}
		}
	}
	var seenOther bool
	directives := n.Directives().Slice()
	for i := len(directives) - 1; i >= 0; i-- {
		switch d := directives[i].(type) {
		case *ast.ExportDirective:
			if seenOther {
				report(codeDirectivesOrderingExports, d)
			}
		case *ast.PartDirective:
			// A trailing part directive does not end the export section.
		default:
			seenOther = true
		}
	}
	for _, group := range groups {
		var prev [3]*string
		for _, d := range group {
			section := 0
			if d.uri != nil && strings.Contains(*d.uri, ":") {
				switch {
				case strings.HasPrefix(*d.uri, "dart:"):
					section = 1
				case strings.HasPrefix(*d.uri, "package:"):
					section = 2
				default:
					continue
				}
			}
			if p := prev[section]; p != nil && d.uri != nil && compareLintDirectives(*p, *d.uri) > 0 {
				report(codeDirectivesOrderingAlphabetical, d.node)
			}
			prev[section] = d.uri
		}
	}
}

func compareLintDirectives(a, b string) int {
	if strings.HasPrefix(a, "package:") && strings.HasPrefix(b, "package:") || strings.HasPrefix(a, "/") || strings.HasPrefix(b, "/") {
		pa, ra, oka := strings.Cut(a, "/")
		pb, rb, okb := strings.Cut(b, "/")
		if oka && okb {
			if cmp := project.CompareDartStrings(pa, pb); cmp != 0 {
				return cmp
			}
			return project.CompareDartStrings(ra, rb)
		}
	}
	return project.CompareDartStrings(a, b)
}

func lintLibPackage(c *context) (*project.WSPackage, bool) {
	state := c.library.Files[0].State
	if state == nil || state.Package == nil {
		return nil, false
	}
	pkg := state.Package
	return pkg, strings.HasPrefix(state.Path, filepath.Join(pkg.Root, "lib")+string(filepath.Separator))
}

func resolvedLintLibPackage(c *context) (*project.WSPackage, bool) {
	if c.library.Files[0].Unit.DeclaredFragment() == nil {
		return nil, false
	}
	return lintLibPackage(c)
}
