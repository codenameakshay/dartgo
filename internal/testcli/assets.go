package testcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

const (
	assetsDirName  = "unit_test_assets"
	assetsStamp    = "unit_test_assets.dartgo"
	assetsManifest = "AssetManifest.bin"
)

var variantRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`/?(\d+(\.\d*)?)x$`) }) // asset.dart _assetVariantDirectoryRegExp (unanchored)

// assetsBuilderVersion is bumped when the native builder's output changes, so
// bundles written by an older builder are rebuilt.
const assetsBuilderVersion = "2"

// assetsStampValue is what the stamp file holds: the SDK key, the builder
// version and AssetManifest.bin's size and mtime. A stock `flutter test` from
// another SDK that rewrites the bundle changes the last part.
func assetsStampValue(root, versionKey string) string {
	st, err := os.Stat(filepath.Join(root, "build", assetsDirName, assetsManifest))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s\nbuilder=%s manifest=%d:%d", versionKey, assetsBuilderVersion, st.Size(), st.ModTime().UnixNano())
}

func writeAssetsStamp(root, versionKey string) error {
	v := assetsStampValue(root, versionKey)
	if v == "" {
		return fmt.Errorf("no %s to stamp", assetsManifest)
	}
	return os.WriteFile(filepath.Join(root, "build", assetsStamp), []byte(v), 0o644)
}

// pubspecAssetPaths lists the files and directories a pubspec names under
// flutter: assets, fonts, shaders, deferred-components, and licenses, relative
// to the package.
func pubspecAssetPaths(pubspec string) []string {
	paths, _ := parsePubspecAssetPaths(pubspec)
	return paths
}

// parsePubspecAssetPaths returns declared asset paths and reports whether the
// pubspec was valid and free of asset transformers.
func parsePubspecAssetPaths(pubspec string) ([]string, bool) {
	assets, shaders, ok := parsePubspecAssetSpecs(pubspec)
	if !ok {
		return nil, false
	}
	// Preserve original order: assets, fonts, shaders, deferred, licenses
	// (parsePubspecAssetSpecs returns all paths in `assets` and shader paths in `shaders`).
	_ = shaders
	return assets, true
}

// parsePubspecAssetSpecs returns all declared asset paths (including shaders)
// and the subset of shader paths separately so callers can also track
// `#include`d shader dependencies.
func parsePubspecAssetSpecs(pubspec string) (allPaths, shaderPaths []string, ok bool) {
	fm, err := parseFlutterManifest(pubspec)
	if err != nil {
		return nil, nil, false
	}
	for _, a := range fm.Assets {
		if a.HasTransformers {
			return nil, nil, false
		}
		allPaths = append(allPaths, a.Path)
	}
	for _, f := range fm.Fonts {
		for _, fa := range f.Fonts {
			allPaths = append(allPaths, fa.Asset)
		}
	}
	for _, s := range fm.Shaders {
		if s.HasTransformers {
			return nil, nil, false
		}
		allPaths = append(allPaths, s.Path)
		shaderPaths = append(shaderPaths, s.Path)
	}
	for _, dc := range fm.DeferredComponents {
		for _, a := range dc.Assets {
			if a.HasTransformers {
				return nil, nil, false
			}
			allPaths = append(allPaths, a.Path)
		}
	}
	allPaths = append(allPaths, fm.AdditionalLicenses...)
	return allPaths, shaderPaths, true
}

// shaderIncludesChanged walks recursive `#include` directives from srcPath
// (ignoring `<flutter/...>` engine includes pinned by versionKey) and reports
// whether any included file is missing or newer than t.
func shaderIncludesChanged(root, srcPath string, t time.Time) bool {
	visited := map[string]bool{filepath.Clean(srcPath): true}
	var walk func(filePath string) bool
	walk = func(filePath string) bool {
		b, err := os.ReadFile(filePath)
		if err != nil {
			return true
		}
		for _, m := range shaderIncludeRE().FindAllSubmatch(b, -1) {
			delim := string(m[1])
			inc := string(m[2])
			if delim == "<" && strings.HasPrefix(inc, "flutter/") {
				continue
			}
			incPath, found := resolveShaderInclude(root, srcPath, filePath, inc)
			if !found {
				return true
			}
			if visited[incPath] {
				continue
			}
			visited[incPath] = true
			st, err := os.Stat(incPath)
			if err != nil || st.IsDir() || st.ModTime().After(t) {
				return true
			}
			if walk(incPath) {
				return true
			}
		}
		return false
	}
	return walk(srcPath)
}

type packageGraphFile struct {
	ConfigVersion int `json:"configVersion"`
	Packages      []struct {
		Name            string   `json:"name"`
		Dependencies    []string `json:"dependencies"`
		DevDependencies []string `json:"devDependencies"`
	} `json:"packages"`
}

// transitivePackages computes the transitive dependency closure of the package
// at root (following root's dependencies + dev_dependencies, and transitive
// dependencies only), matching flutter_tools' computeTransitiveDependencies.
// It reads .dart_tool/package_graph.json next to package_config.json when
// available and falls back to walking pubspec.yaml files.
func transitivePackages(root, appName, configPath string, allPkgs []packageEntry) ([]packageEntry, bool) {
	if len(allPkgs) == 0 {
		return nil, false
	}
	byName := make(map[string]packageEntry, len(allPkgs))
	for _, p := range allPkgs {
		byName[p.Name] = p
	}
	if appName == "" {
		if b, err := os.ReadFile(filepath.Join(root, "pubspec.yaml")); err == nil {
			if node, err := project.ParseYAMLNode(string(b)); err == nil {
				if n := node.ValueAt("name"); n != nil {
					if s, ok := n.String(); ok {
						appName = s
					}
				}
			}
		}
	}
	if appName == "" {
		return allPkgs, false
	}

	// Fast path: read .dart_tool/package_graph.json next to package_config.json.
	if configPath != "" {
		graphPath := filepath.Join(filepath.Dir(configPath), "package_graph.json")
		if b, err := os.ReadFile(graphPath); err == nil {
			var g packageGraphFile
			if json.Unmarshal(b, &g) == nil && g.ConfigVersion == 1 {
				deps := make(map[string][]string, len(g.Packages))
				devDeps := make(map[string][]string, len(g.Packages))
				for _, p := range g.Packages {
					deps[p.Name] = p.Dependencies
					devDeps[p.Name] = p.DevDependencies
				}
				if rootDeps, ok := deps[appName]; ok {
					return walkDepClosure(appName, rootDeps, devDeps[appName], deps, byName), true
				}
			}
		}
	}

	// Fallback: walk pubspec.yaml dependencies + dev_dependencies.
	rootPubspec, err := os.ReadFile(filepath.Join(root, "pubspec.yaml"))
	if err != nil {
		return allPkgs, false
	}
	rootNode, err := project.ParseYAMLNode(string(rootPubspec))
	if err != nil || rootNode == nil || rootNode.Kind != project.MapNode {
		return allPkgs, false
	}
	rootDeps := mapKeys(rootNode.ValueAt("dependencies"))
	rootDevDeps := mapKeys(rootNode.ValueAt("dev_dependencies"))
	depsCache := map[string][]string{}
	getDeps := func(name string) []string {
		if d, ok := depsCache[name]; ok {
			return d
		}
		p, ok := byName[name]
		if !ok || p.RootURI == "" {
			depsCache[name] = nil
			return nil
		}
		b, err := os.ReadFile(filepath.Join(p.RootURI, "pubspec.yaml"))
		if err != nil {
			depsCache[name] = nil
			return nil
		}
		n, err := project.ParseYAMLNode(string(b))
		if err != nil || n == nil || n.Kind != project.MapNode {
			depsCache[name] = nil
			return nil
		}
		d := mapKeys(n.ValueAt("dependencies"))
		depsCache[name] = d
		return d
	}

	seen := map[string]bool{appName: true}
	var out []packageEntry
	if p, ok := byName[appName]; ok {
		out = append(out, p)
	}
	stack := make([]string, 0, len(rootDeps)+len(rootDevDeps))
	stack = append(stack, rootDeps...)
	stack = append(stack, rootDevDeps...)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		if p, ok := byName[cur]; ok {
			out = append(out, p)
			stack = append(stack, getDeps(cur)...)
		}
	}
	return out, true
}

func walkDepClosure(rootName string, rootDeps, rootDevDeps []string, deps map[string][]string, byName map[string]packageEntry) []packageEntry {
	seen := map[string]bool{rootName: true}
	var out []packageEntry
	if p, ok := byName[rootName]; ok {
		out = append(out, p)
	}
	stack := make([]string, 0, len(rootDeps)+len(rootDevDeps))
	stack = append(stack, rootDeps...)
	stack = append(stack, rootDevDeps...)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		if p, ok := byName[cur]; ok {
			out = append(out, p)
		}
		stack = append(stack, deps[cur]...)
	}
	return out
}

func mapKeys(n *project.Node) []string {
	if n == nil || n.Kind != project.MapNode {
		return nil
	}
	out := make([]string, 0, len(n.Keys))
	for _, k := range n.Keys {
		if s, ok := k.String(); ok {
			out = append(out, s)
		}
	}
	return out
}

func newerThan(path string, t time.Time) bool {
	st, err := os.Stat(path)
	return err == nil && st.ModTime().After(t)
}

// assetChanged also checks for deletions and resolution variants.
func assetChanged(path string, t time.Time) bool {
	st, err := os.Stat(path)
	if err != nil {
		return true
	}
	if !st.IsDir() {
		if st.ModTime().After(t) || newerThan(filepath.Dir(path), t) {
			return true
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			return true
		}
		for _, ent := range entries {
			if variantRE().MatchString(ent.Name()) {
				variant := filepath.Join(filepath.Dir(path), ent.Name())
				if newerThan(variant, t) || newerThan(filepath.Join(variant, filepath.Base(path)), t) {
					return true
				}
			}
		}
		return false
	}
	newer := false
	// WalkDir does not follow a symlink used as the root of a directory asset.
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return true
	}
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := d.Info(); err != nil || info.ModTime().After(t) || d.Type()&fs.ModeSymlink != 0 {
			newer = true
			return filepath.SkipAll
		}
		return nil
	})
	return newer || err != nil
}

// assetsFresh reports whether build/unit_test_assets can be reused as is. It
// is stricter than flutter's own check: a changed pubspec, lockfile, package
// config, asset, font or shader of the package or of any local transitive
// dependency it uses, or a different Flutter build, forces a rebuild.
func assetsFresh(root, versionKey, pubCache, flutterRoot string) bool {
	return assetsFreshWith(root, versionKey, pubCache, flutterRoot, "", nil, nil)
}

func assetsFreshWith(root, versionKey, pubCache, flutterRoot, config string, packages, closure []packageEntry) bool {
	if config == "" {
		config, _ = testrunner.FindPackageConfig(root)
	}
	if packages == nil {
		packages = packageRoots(config)
	}
	if closure == nil {
		closure, _ = transitivePackages(root, "", config, packages)
	}
	if nativeAssetHook(closure) != "" {
		// Flutter's hook runner checks its own inputs and outputs. Do not
		// second-guess its cache, which also covers files outside the project.
		// buildHookAssets looks for a cached build first.
		return false
	}
	return bundleFresh(root, versionKey, pubCache, flutterRoot, config, packages, closure)
}

// bundleFresh is assetsFreshWith without the native assets.
func bundleFresh(root, versionKey, pubCache, flutterRoot, config string, packages, closure []packageEntry) bool {
	if config == "" {
		return false
	}
	assets := filepath.Join(root, "build", assetsDirName)
	manifest, err := os.Stat(filepath.Join(assets, assetsManifest))
	if err != nil {
		return false
	}
	stamp, err := os.ReadFile(filepath.Join(root, "build", assetsStamp))
	if err != nil || string(stamp) != assetsStampValue(root, versionKey) {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, "build", "test_cache", "flavor.txt")); !errors.Is(err, os.ErrNotExist) {
		return false // An intervening stock run can replace the bundle with a flavored one.
	}
	t := manifest.ModTime()
	if newerThan(config, t) ||
		newerThan(filepath.Join(filepath.Dir(config), "package_graph.json"), t) ||
		newerThan(filepath.Join(filepath.Dir(filepath.Dir(config)), "pubspec.lock"), t) {
		return false
	}

	seenDirs := map[string]bool{}
	var pkgs []packageEntry
	addPkg := func(p packageEntry) {
		clean := filepath.Clean(p.RootURI)
		if clean == "" || seenDirs[clean] {
			return
		}
		seenDirs[clean] = true
		pkgs = append(pkgs, p)
	}
	addPkg(packageEntry{Name: "", RootURI: root})
	for _, p := range closure {
		if isUnder(pubCache, p.RootURI) || isUnder(flutterRoot, p.RootURI) {
			continue
		}
		addPkg(p)
	}
	pl := make(pkgLookup, len(packages))
	for _, p := range packages {
		pl[p.Name] = p
	}
	for _, p := range pkgs {
		pubspec := filepath.Join(p.RootURI, "pubspec.yaml")
		if newerThan(pubspec, t) {
			return false
		}
		b, err := os.ReadFile(pubspec)
		if err != nil {
			continue
		}
		rels, shaders, ok := parsePubspecAssetSpecs(string(b))
		if !ok {
			return false
		}
		shaderSet := make(map[string]bool, len(shaders))
		for _, s := range shaders {
			shaderSet[s] = true
		}
		for _, rel := range rels {
			target := filepath.Join(p.RootURI, filepath.FromSlash(rel))
			if _, statErr := os.Stat(target); errors.Is(statErr, os.ErrNotExist) {
				if rest, isPkg := strings.CutPrefix(rel, "packages/"); isPkg {
					depName, subPath, hasSub := strings.Cut(rest, "/")
					if hasSub && depName != "" {
						libDir, found := pl.libDir(depName)
						if !found {
							return false
						}
						if isUnder(pubCache, libDir) || isUnder(flutterRoot, libDir) {
							continue
						}
						target = filepath.Join(libDir, filepath.FromSlash(subPath))
					}
				}
			}
			if assetChanged(target, t) {
				return false
			}
			if shaderSet[rel] && shaderIncludesChanged(root, target, t) {
				return false
			}
		}
	}
	return true
}

// buildAssets builds build/unit_test_assets natively in Go when possible,
// falling back automatically to buildAssetsProbe when asset transformers or unsupported
// manifest constructs are present. buildHookAssets handles packages with build hooks.
func buildAssets(
	ctx context.Context,
	env testrunner.Env,
	flutter, root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
	verbose bool,
	stderr io.Writer,
) error {
	_, err := buildAssetsWithDigest(ctx, env, flutter, root, appName, allPkgs, closure, versionKey, verbose, stderr, false)
	return err
}

func buildAssetsWithDigest(
	ctx context.Context,
	env testrunner.Env,
	flutter, root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
	verbose bool,
	stderr io.Writer,
	computeDigest bool,
) (string, error) {
	if nativeAssetHook(closure) != "" {
		return buildHookAssets(ctx, env, flutter, root, appName, allPkgs, closure, versionKey, verbose, stderr, computeDigest)
	}
	digest, err := buildAssetsNativeWithDigest(ctx, env, root, appName, allPkgs, closure, versionKey, computeDigest)
	if err == nil {
		return digest, nil
	}
	if ctx.Err() != nil {
		return "", err
	}
	if !errors.Is(err, errFallbackToProbe) {
		return "", err
	}
	if verbose {
		fmt.Fprintf(stderr, "dartgo test: falling back to flutter asset probe (%v)\n", err)
	}
	if err := buildAssetsProbe(ctx, flutter, root, versionKey, stderr); err != nil || !computeDigest {
		return "", err
	}
	return hashBundleDir(filepath.Join(root, "build", assetsDirName))
}

// buildAssetsProbe lets flutter test build build/unit_test_assets and the native
// assets, by running it on an empty test file: the tool's own code makes the
// bundle, so it is the same directory a stock run produces.
func buildAssetsProbe(ctx context.Context, flutter, root, versionKey string, stderr io.Writer) error {
	buildDir := filepath.Join(root, "build")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	probeDir, err := os.MkdirTemp(buildDir, "dartgo_assets_probe-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(probeDir)
	probe := filepath.Join(probeDir, "probe_test.dart")
	if err := os.WriteFile(probe, []byte("void main() {}\n"), 0o644); err != nil {
		return err
	}
	config := "import 'dart:async';\nFuture<void> testExecutable(FutureOr<void> Function() main) async => await main();\n"
	if err := os.WriteFile(filepath.Join(probeDir, "flutter_test_config.dart"), []byte(config), 0o644); err != nil {
		return err
	}
	stamp := filepath.Join(buildDir, assetsStamp)
	if err := os.Remove(stamp); err != nil && !os.IsNotExist(err) {
		return err
	}
	manifest := filepath.Join(buildDir, assetsDirName, assetsManifest)
	backup := filepath.Join(probeDir, assetsManifest)
	// Flutter's own cache check is narrower (for example, it cannot see a
	// deleted variant). Make Flutter write the bundle when we found it stale.
	if err := os.Rename(manifest, backup); err == nil {
		defer func() {
			if _, err := os.Stat(manifest); os.IsNotExist(err) {
				_ = os.Rename(backup, manifest)
			}
		}()
	} else if !os.IsNotExist(err) {
		return err
	}
	cmd := prepCommand(ctx, flutter, "test", "--no-pub", "--reporter=silent", "-j", "1", probe)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := runPrep(cmd)
	var exit *exec.ExitError
	emptyProbe := errors.As(runErr, &exit) && exit.ExitCode() == 79
	if _, err := os.Stat(manifest); err != nil || runErr != nil && !emptyProbe {
		_, _ = stderr.Write(out.Bytes())
		return fmt.Errorf("flutter test did not build %s (%v)", filepath.Dir(manifest), runErr)
	}
	return writeAssetsStamp(root, versionKey)
}
