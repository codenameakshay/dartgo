package lint

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var pubspecRules = map[string]func(*project.Node, *diagnostic.Reporter){
	codePackageNames.Name:        checkPackageName,
	codeSecurePubspecUrls.Name:   checkSecureURLs,
	codeSortPubDependencies.Name: checkPubDependencyOrder,
}

// IsPubspecRule reports whether a rule visits the manifest rather than Dart code.
func IsPubspecRule(name string) bool { return pubspecRules[strings.ToLower(name)] != nil }

// Pubspec runs the enabled rules with pubspec visitors on a parsed manifest.
func Pubspec(root *project.Node, enabled []string, report *diagnostic.Reporter) {
	for _, name := range enabled {
		if lint := pubspecRules[strings.ToLower(name)]; lint != nil {
			lint(root, report)
		}
	}
}

var packageName = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^_*[a-z](?:_?[a-z\d])*$`) })

func pubText(n *project.Node) (string, bool) {
	if n == nil || n.Kind != project.ScalarNode || n.IsNullScalar() {
		return "", false
	}
	return n.DartString(), true
}

func checkPackageName(root *project.Node, report *diagnostic.Reporter) {
	node := root.ValueAt("name")
	if name, ok := pubText(node); ok {
		k := scanner.Keywords[name]
		if !packageName().MatchString(name) || k != nil && k.KeywordStyle == scanner.KeywordStyleReserved {
			report.AtEntity(node, codePackageNames, []any{name}, nil)
		}
	}
}

func checkSecureURLs(root *project.Node, report *diagnostic.Reporter) {
	check := func(node *project.Node) {
		if text, ok := pubText(node); ok {
			if uri, err := project.ParseURI(text); err == nil && (uri.Scheme == "http" || uri.Scheme == "git") {
				report.AtEntity(node, codeSecurePubspecUrls, []any{uri.Scheme}, nil)
			}
		}
	}
	for _, field := range []string{"documentation", "homepage", "issue_tracker", "repository"} {
		check(root.ValueAt(field))
	}
	for _, field := range []string{"dependencies", "dev_dependencies", "dependency_overrides"} {
		if deps := root.ValueAt(field); deps != nil && deps.Kind == project.MapNode {
			for i, dependency := range deps.Vals {
				if deps.Keys[i].Kind != project.ScalarNode {
					continue
				}
				for _, field := range []string{"git", "hosted"} {
					if source := dependency.ValueAt(field); source != nil {
						if source.Kind == project.ScalarNode {
							check(source)
						} else {
							check(source.ValueAt("url"))
						}
					}
				}
			}
		}
	}
}

func hasPubDependency(deps *project.Node, name string) bool {
	if deps != nil && deps.Kind == project.MapNode {
		for _, key := range deps.Keys {
			if text, ok := pubText(key); ok && text == name {
				return true
			}
		}
	}
	return false
}

func (c *context) manifest() *project.Node {
	if !c.readManifest {
		c.readManifest = true
		if state := c.library.Files[0].State; state != nil && state.Package != nil {
			if data, err := os.ReadFile(filepath.Join(state.Package.Root, "pubspec.yaml")); err == nil {
				c.pubspec, _ = project.ParseYAMLNode(string(data))
			}
		}
	}
	return c.pubspec
}

// WebImportPolicy mirrors the SDK's last-package cache. Select it in library
// request order before dispatching workers: basic workspaces can contain more
// than one pubspec under the same package root.
type WebImportPolicy struct {
	root  string
	avoid bool
}

func (p *WebImportPolicy) ForLibrary(f *libgraph.File, rules []string) bool {
	if f == nil || f.Package == nil || !slices.Contains(rules, codeAvoidWebLibrariesInFlutter.Name) {
		return false
	}
	if root := f.Package.Root; root != p.root {
		p.root, p.avoid = root, flutterAvoidsWeb(f)
	}
	return p.avoid
}

func flutterAvoidsWeb(f *libgraph.File) bool {
	if f == nil || f.Package == nil {
		return false
	}
	for _, dir := range project.Ancestors(filepath.Dir(f.Path)) {
		data, err := os.ReadFile(filepath.Join(dir, "pubspec.yaml"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return false
		}
		root, _ := project.ParseYAMLNode(string(data))
		dep := root.ValueAt("dependencies").ValueAt("flutter")
		web := root.ValueAt("flutter").ValueAt("plugin").ValueAt("platforms").ValueAt("web")
		return dep != nil && !dep.IsNullScalar() && (web == nil || web.IsNullScalar())
	}
	return false
}

func registerPubspec() {
	define(codeDependOnReferencedPackages.Name, func(r *registry) {
		check := func(c *context, node ast.StringLiteral) {
			state := c.library.Files[0].State
			if state == nil || state.Package == nil || !state.Package.Pub {
				return
			}
			value := node.StringValue()
			if value == nil {
				return
			}
			path, isPackage := strings.CutPrefix(*value, "package:")
			name, _, hasSlash := strings.Cut(path, "/")
			if !isPackage || !hasSlash || name == "flutter_gen" {
				return
			}
			root := c.manifest()
			packageName, ok := pubText(root.ValueAt("name"))
			if !ok || name == packageName || hasPubDependency(root.ValueAt("dependencies"), name) {
				return
			}
			rel, _ := filepath.Rel(state.Package.Root, state.Path)
			rel = filepath.ToSlash(rel)
			public := strings.HasPrefix(rel, "lib/") || strings.HasPrefix(rel, "bin/") ||
				rel == "hook/build.dart" || rel == "hook/link.dart"
			if public || !hasPubDependency(root.ValueAt("dev_dependencies"), name) {
				c.report(codeDependOnReferencedPackages, node, name)
			}
		}
		on(r, func(c *context, n *ast.ImportDirective) { check(c, n.Uri()) })
		on(r, func(c *context, n *ast.ExportDirective) { check(c, n.Uri()) })
	})
	defineNode(codeAvoidWebLibrariesInFlutter, func(c *context, n *ast.ImportDirective) {
		if value := n.Uri().StringValue(); value != nil {
			switch *value {
			case "dart:html", "dart:js", "dart:js_util":
				avoid := false
				if o, ok := c.library.Options.(interface{ AvoidWebImports() bool }); ok {
					avoid = o.AvoidWebImports()
				} else {
					avoid = flutterAvoidsWeb(c.library.Files[0].State)
				}
				if avoid {
					c.report(codeAvoidWebLibrariesInFlutter, n)
				}
			}
		}
	})
}
