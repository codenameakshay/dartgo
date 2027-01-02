// Package pubspec validates pubspec.yaml as the Dart analysis server does.
package pubspec

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/lint"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Validate runs the built-in pubspec validators. The caller applies analysis
// options' severity processors separately.
func Validate(path, content string) []*diag.Diagnostic {
	return ValidateWithLints(path, content, nil)
}

// ValidateWithLints also runs the enabled pubspec lint visitors.
func ValidateWithLints(path, content string, enabled []string) []*diag.Diagnostic {
	root, err := project.ParseYAMLNode(content)
	if err != nil {
		return nil // The server does not report pubspec YAML parse errors.
	}
	v := validator{dir: filepath.Dir(path), report: diag.NewReporter()}
	v.dependencies(root)
	if root != nil && root.Kind == project.MapNode {
		for _, key := range root.Keys {
			if s, ok := key.String(); ok && slices.Contains([]string{"author", "authors", "transformers", "web"}, s) {
				v.add(key, diag.DeprecatedField.WithArguments()(s))
			}
		}
	}
	v.flutter(root.ValueAt("flutter"))
	name := root.ValueAt("name")
	if name == nil {
		v.report.Report(diag.MissingName.AtOffset(0, 0))
	} else if _, ok := name.String(); !ok {
		v.add(name, diag.NameNotString)
	}
	v.screenshots(root.ValueAt("screenshots"))
	v.platforms(root.ValueAt("platforms"))
	v.workspace(root.ValueAt("workspace"))
	lint.Pubspec(root, enabled, v.report)
	return filterIgnores(strings.TrimPrefix(content, "\ufeff"), v.report.Listener.Diagnostics)
}

type validator struct {
	dir    string
	report *diag.Reporter
}

func (v validator) add(n *project.Node, code diag.LocatableDiagnostic) {
	v.report.Report(code.At(n))
}

func (v validator) path(s string) string {
	if filepath.IsAbs(s) {
		return filepath.Clean(s)
	}
	return filepath.Join(v.dir, s)
}

func (v validator) dependencies(root *project.Node) {
	declared := func(section string) *project.Node {
		n := root.ValueAt(section)
		if n == nil || n.IsNullScalar() {
			return nil
		}
		if n.Kind == project.MapNode {
			return n
		}
		v.add(n, diag.DependenciesFieldNotMap.WithArguments()(section))
		return nil
	}
	deps, dev := declared("dependencies"), declared("dev_dependencies")
	publishTo, _ := root.ValueAt("publish_to").String()
	version := root.ValueAt("version")
	publishable := version != nil && !version.IsNullScalar() && publishTo != "none"
	if deps != nil {
		for _, value := range deps.Vals {
			v.dependency(value, publishable)
		}
	}
	if dev != nil {
		for i, key := range dev.Keys {
			if deps != nil && deps.HasKey(key) {
				v.add(key, diag.UnnecessaryDevDependency.WithArguments()(key.DartString()))
			}
			v.dependency(dev.Vals[i], false)
		}
	}
}

func (v validator) dependency(n *project.Node, publishable bool) {
	value := n.ValueAt("path")
	if s, ok := value.String(); ok {
		if strings.Contains(s, "\\") {
			v.add(value, diag.PathNotPosix.WithArguments()(s))
			return
		}
		dir := v.path(s)
		if !project.IsDir(dir) {
			v.add(value, diag.PathDoesNotExist.WithArguments()(s))
		} else if _, err := os.Stat(filepath.Join(dir, "pubspec.yaml")); err != nil {
			v.add(value, diag.PathPubspecDoesNotExist.WithArguments()(s))
		}
		if publishable {
			v.add(n.KeyAt("path"), diag.InvalidDependency.WithArguments()("path"))
		}
	}
	if git := n.ValueAt("git"); git != nil && !git.IsNullScalar() && publishable {
		v.add(n.KeyAt("git"), diag.InvalidDependency.WithArguments()("git"))
	}
}

func (v validator) flutter(n *project.Node) {
	if n == nil || n.IsNullScalar() {
		return
	}
	if n.Kind != project.MapNode {
		v.add(n, diag.FlutterFieldNotMap)
		return
	}
	assets := n.ValueAt("assets")
	if assets == nil {
		return
	}
	if assets.Kind != project.ListNode {
		v.add(assets, diag.AssetFieldNotList)
		return
	}
	for _, asset := range assets.List {
		switch asset.Kind {
		case project.ScalarNode:
			s, ok := asset.String()
			if !ok {
				v.add(asset, diag.AssetNotStringOrMap)
				return
			}
			v.asset(asset, s)
		case project.MapNode:
			node := asset.ValueAt("path")
			switch {
			case node == nil:
				v.add(asset, diag.AssetMissingPath)
			case node.Kind != project.ScalarNode:
				v.add(node, diag.AssetPathNotString)
			default:
				s, ok := node.String()
				if !ok {
					v.add(node, diag.AssetNotString)
					return
				}
				v.asset(node, s)
			}
		default:
			v.add(asset, diag.AssetNotStringOrMap)
		}
	}
}

func (v validator) asset(n *project.Node, s string) {
	if strings.HasPrefix(s, "packages/") || assetExists(v.path(s)) {
		return
	}
	if strings.HasSuffix(s, "/") {
		v.add(n, diag.AssetDirectoryDoesNotExist.WithArguments()(s))
	} else {
		v.add(n, diag.AssetDoesNotExist.WithArguments()(s))
	}
}

func assetExists(path string) bool {
	if project.IsFile(path) || project.IsDir(path) {
		return true
	}
	dir, name := filepath.Split(path)
	folders, _, _ := project.Children(dir)
	for _, d := range folders {
		if project.IsFile(filepath.Join(d, name)) {
			return true
		}
	}
	return false
}

func (v validator) screenshots(n *project.Node) {
	if n == nil || n.Kind != project.ListNode {
		return
	}
	for _, entry := range n.List {
		p := entry.ValueAt("path")
		if s, ok := p.String(); ok && !project.IsFile(v.path(s)) {
			v.add(p, diag.PathDoesNotExist.WithArguments()(s))
		}
	}
}

func (v validator) platforms(n *project.Node) {
	if n == nil {
		return
	}
	if n.Kind != project.MapNode {
		v.add(n, diag.InvalidPlatformsField)
		return
	}
	known := []string{"android", "ios", "linux", "macos", "web", "windows"}
	for i, k := range n.Keys {
		if s, ok := k.String(); !ok || !slices.Contains(known, s) {
			v.add(k, diag.UnknownPlatform.WithArguments()(k.DartString()))
		}
		if value := n.Vals[i]; !value.IsNullScalar() {
			v.add(value, diag.PlatformValueDisallowed)
		}
	}
}

func (v validator) workspace(n *project.Node) {
	if n == nil {
		return
	}
	if n.Kind != project.ListNode {
		v.add(n, diag.WorkspaceFieldNotList)
		return
	}
	for _, entry := range n.List {
		p, ok := entry.String()
		if !ok {
			v.add(entry, diag.WorkspaceValueNotString)
			if entry.Kind == project.ScalarNode {
				return
			}
			continue
		}
		if !project.Within(v.dir, v.path(p)) {
			v.add(entry, diag.WorkspaceValueNotSubdirectory.WithArguments()(v.dir))
			continue
		}
		if !sdkver.Before(3, 12, 0) {
			// Dart 3.12.0 added glob base-path handling in workspace_validator.dart.
			parts := strings.Split(p, "/")
			for i, part := range parts {
				// Characters escaped by package:glob's Glob.quote.
				if strings.ContainsAny(part, `*?[]{}\\,-()`) {
					if i == 0 {
						p = "."
					} else {
						p = strings.Join(parts[:i], "/")
					}
					break
				}
			}
		}
		if !project.IsDir(v.path(p)) {
			v.add(entry, diag.PathDoesNotExist.WithArguments()(p))
		}
	}
}
