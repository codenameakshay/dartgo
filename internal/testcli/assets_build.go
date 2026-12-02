package testcli

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// errFallbackToProbe signals that the native Go asset builder encountered an
// unsupported or invalid manifest/asset construct and should defer to the
// stock `flutter test` asset probe.
var errFallbackToProbe = errors.New("fallback to flutter asset probe")

const (
	nativeAssetsManifestFile = "NativeAssetsManifest.json"
	nativeAssetsEmptyJSON    = `{"format-version":[1,0,0],"native-assets":{}}`
	fontManifestFile         = "FontManifest.json"
	noticesZFile             = "NOTICES.Z"
)

var (
	assetVariantDirRE = regexp.MustCompile(`^(\d+(\.\d*)?)x$`)
	pixelRatioKeyRE   = regexp.MustCompile(`/?(\d+(\.\d*)?)x$`)
	shaderIncludeRE   = regexp.MustCompile(`(?m)^\s*#\s*include\s+([<"])([^>"]+)[>"]`)
	licenseSeparator  = "\n" + strings.Repeat("-", 80) + "\n"
)

type assetKind int

const (
	assetKindRegular assetKind = iota
	assetKindFont
	assetKindShader
)

type manifestAssetEntry struct {
	Path            string
	Flavors         map[string]bool
	Platforms       map[string]bool
	HasTransformers bool
}

type manifestFontAsset struct {
	Asset  string
	Weight *int
	Style  string
}

type manifestFont struct {
	Family string
	Fonts  []manifestFontAsset
}

type manifestDeferredComponent struct {
	Name   string
	Assets []manifestAssetEntry
}

type parsedFlutterManifest struct {
	AppName            string
	Empty              bool
	UsesMaterialDesign bool
	Assets             []manifestAssetEntry
	Shaders            []manifestAssetEntry
	Fonts              []manifestFont
	DeferredComponents []manifestDeferredComponent
	AdditionalLicenses []string
}

type resolvedAsset struct {
	BaseDir     string
	RelativeURI string // slash-separated relative path (raw/unescaped)
	EntryPath   string // URI-escaped entry path used under unit_test_assets
	OriginURI   string
	PackageName string
	Kind        assetKind
	Flavors     map[string]bool
}

func (a resolvedAsset) lookupFile() string {
	return filepath.Join(a.BaseDir, filepath.FromSlash(a.RelativeURI))
}

func (a resolvedAsset) symbolicPrefix() string {
	escapedRel := escapeURIPath(a.RelativeURI)
	if a.EntryPath == escapedRel {
		return ""
	}
	if prefix, ok := strings.CutSuffix(a.EntryPath, escapedRel); ok {
		return prefix
	}
	return ""
}

func escapeURIPath(slashPath string) string {
	u := &url.URL{Path: slashPath}
	return u.EscapedPath()
}

func decodeURIPath(escaped string) string {
	s, err := url.PathUnescape(escaped)
	if err != nil {
		return escaped
	}
	return s
}

func parseFlutterManifest(src string) (parsedFlutterManifest, error) {
	var m parsedFlutterManifest
	node, err := project.ParseYAMLNode(src)
	if err != nil {
		return m, fmt.Errorf("%w: invalid pubspec.yaml: %v", errFallbackToProbe, err)
	}
	if node == nil || node.IsNullScalar() {
		m.Empty = true
		return m, nil
	}
	if node.Kind != project.MapNode {
		return m, fmt.Errorf("%w: pubspec.yaml is not a map", errFallbackToProbe)
	}
	if len(node.Keys) == 0 {
		m.Empty = true
		return m, nil
	}
	if n := node.ValueAt("name"); n != nil {
		if s, ok := n.String(); ok {
			m.AppName = s
		}
	}
	fl := node.ValueAt("flutter")
	if fl == nil || fl.IsNullScalar() {
		return m, nil
	}
	if fl.Kind != project.MapNode {
		return m, fmt.Errorf("%w: flutter section is not a map", errFallbackToProbe)
	}
	if umd := fl.ValueAt("uses-material-design"); umd != nil && !umd.IsNullScalar() {
		b, ok := umd.Bool()
		if !ok {
			return m, fmt.Errorf("%w: uses-material-design is not a bool", errFallbackToProbe)
		}
		m.UsesMaterialDesign = b
	}
	if assetsNode := fl.ValueAt("assets"); assetsNode != nil && !assetsNode.IsNullScalar() {
		entries, err := parseAssetsEntries(assetsNode)
		if err != nil {
			return m, err
		}
		m.Assets = entries
	}
	if shadersNode := fl.ValueAt("shaders"); shadersNode != nil && !shadersNode.IsNullScalar() {
		entries, err := parseAssetsEntries(shadersNode)
		if err != nil {
			return m, err
		}
		m.Shaders = entries
	}
	if fontsNode := fl.ValueAt("fonts"); fontsNode != nil && !fontsNode.IsNullScalar() {
		fonts, err := parseManifestFonts(fontsNode)
		if err != nil {
			return m, err
		}
		m.Fonts = fonts
	}
	if dcNode := fl.ValueAt("deferred-components"); dcNode != nil && !dcNode.IsNullScalar() {
		if dcNode.Kind != project.ListNode {
			return m, fmt.Errorf("%w: deferred-components is not a list", errFallbackToProbe)
		}
		for _, item := range dcNode.List {
			if item == nil || item.Kind != project.MapNode {
				return m, fmt.Errorf("%w: deferred component is not a map", errFallbackToProbe)
			}
			var dc manifestDeferredComponent
			if nameNode := item.ValueAt("name"); nameNode != nil {
				if s, ok := nameNode.String(); ok {
					dc.Name = s
				}
			}
			if aNode := item.ValueAt("assets"); aNode != nil && !aNode.IsNullScalar() {
				entries, err := parseAssetsEntries(aNode)
				if err != nil {
					return m, err
				}
				dc.Assets = entries
			}
			m.DeferredComponents = append(m.DeferredComponents, dc)
		}
	}
	if licNode := fl.ValueAt("licenses"); licNode != nil && !licNode.IsNullScalar() {
		if licNode.Kind != project.ListNode {
			return m, fmt.Errorf("%w: licenses is not a list", errFallbackToProbe)
		}
		for _, item := range licNode.List {
			if item == nil || item.Kind != project.ScalarNode || item.Value == nil {
				return m, fmt.Errorf("%w: invalid license entry", errFallbackToProbe)
			}
			m.AdditionalLicenses = append(m.AdditionalLicenses, fmt.Sprint(item.Value))
		}
	}
	return m, nil
}

func parseAssetsEntries(node *project.Node) ([]manifestAssetEntry, error) {
	if node.Kind != project.ListNode {
		return nil, fmt.Errorf("%w: assets is not a list", errFallbackToProbe)
	}
	var out []manifestAssetEntry
	for _, item := range node.List {
		if item == nil || item.IsNullScalar() {
			return nil, fmt.Errorf("%w: null asset entry", errFallbackToProbe)
		}
		switch item.Kind {
		case project.ScalarNode:
			s, ok := item.String()
			if !ok || s == "" {
				return nil, fmt.Errorf("%w: invalid asset scalar", errFallbackToProbe)
			}
			out = append(out, manifestAssetEntry{Path: s})
		case project.MapNode:
			if len(item.Keys) == 0 {
				continue
			}
			pathNode := item.ValueAt("path")
			if pathNode == nil {
				return nil, fmt.Errorf("%w: asset map missing path", errFallbackToProbe)
			}
			p, ok := pathNode.String()
			if !ok || p == "" {
				return nil, fmt.Errorf("%w: asset map path is not a string", errFallbackToProbe)
			}
			entry := manifestAssetEntry{Path: p}
			if fn := item.ValueAt("flavors"); fn != nil && !fn.IsNullScalar() {
				if fn.Kind != project.ListNode {
					return nil, fmt.Errorf("%w: flavors is not a list", errFallbackToProbe)
				}
				entry.Flavors = map[string]bool{}
				for _, f := range fn.List {
					fs, ok := f.String()
					if !ok {
						return nil, fmt.Errorf("%w: flavor is not a string", errFallbackToProbe)
					}
					entry.Flavors[fs] = true
				}
			}
			if pn := item.ValueAt("platforms"); pn != nil && !pn.IsNullScalar() {
				if pn.Kind != project.ListNode {
					return nil, fmt.Errorf("%w: platforms is not a list", errFallbackToProbe)
				}
				entry.Platforms = map[string]bool{}
				for _, pl := range pn.List {
					ps, ok := pl.String()
					if !ok {
						return nil, fmt.Errorf("%w: platform is not a string", errFallbackToProbe)
					}
					switch ps {
					case "android", "ios", "web", "windows", "linux", "macos":
						entry.Platforms[ps] = true
					default:
						return nil, fmt.Errorf("%w: unknown asset platform %q", errFallbackToProbe, ps)
					}
				}
			}
			if tn := item.ValueAt("transformers"); tn != nil && !tn.IsNullScalar() {
				if tn.Kind != project.ListNode {
					return nil, fmt.Errorf("%w: transformers is not a list", errFallbackToProbe)
				}
				if len(tn.List) > 0 {
					entry.HasTransformers = true
				}
			}
			out = append(out, entry)
		default:
			return nil, fmt.Errorf("%w: unexpected asset entry shape", errFallbackToProbe)
		}
	}
	return out, nil
}

func parseManifestFonts(node *project.Node) ([]manifestFont, error) {
	if node.Kind != project.ListNode {
		return nil, fmt.Errorf("%w: fonts is not a list", errFallbackToProbe)
	}
	var out []manifestFont
	for _, item := range node.List {
		if item == nil || item.Kind != project.MapNode {
			return nil, fmt.Errorf("%w: font family entry is not a map", errFallbackToProbe)
		}
		famNode := item.ValueAt("family")
		fontsNode := item.ValueAt("fonts")
		fam, ok := famNode.String()
		if !ok || fontsNode == nil || fontsNode.Kind != project.ListNode {
			return nil, fmt.Errorf("%w: malformed font family entry", errFallbackToProbe)
		}
		var assets []manifestFontAsset
		for _, f := range fontsNode.List {
			if f == nil || f.Kind != project.MapNode {
				return nil, fmt.Errorf("%w: font asset entry is not a map", errFallbackToProbe)
			}
			aNode := f.ValueAt("asset")
			aStr, ok := aNode.String()
			if !ok || aStr == "" {
				return nil, fmt.Errorf("%w: malformed font asset", errFallbackToProbe)
			}
			fa := manifestFontAsset{Asset: aStr}
			if wn := f.ValueAt("weight"); wn != nil && !wn.IsNullScalar() {
				w, ok := wn.Value.(int)
				if !ok {
					return nil, fmt.Errorf("%w: font weight is not an int", errFallbackToProbe)
				}
				fa.Weight = &w
			}
			if sn := f.ValueAt("style"); sn != nil && !sn.IsNullScalar() {
				s, ok := sn.String()
				if !ok {
					return nil, fmt.Errorf("%w: font style is not a string", errFallbackToProbe)
				}
				fa.Style = s
			}
			assets = append(assets, fa)
		}
		if len(assets) > 0 {
			out = append(out, manifestFont{Family: fam, Fonts: assets})
		}
	}
	return out, nil
}

type assetDirCache struct {
	variantsPerFolder map[string][]string
	cache             map[string][]string
}

func newAssetDirCache() *assetDirCache {
	return &assetDirCache{
		variantsPerFolder: map[string][]string{},
		cache:             map[string][]string{},
	}
}

func (c *assetDirCache) variantsFor(assetPath string) []string {
	if v, ok := c.cache[assetPath]; ok {
		return v
	}
	dirName := filepath.Dir(assetPath)
	st, err := os.Stat(dirName)
	if err != nil || !st.IsDir() {
		return nil
	}
	potential, ok := c.variantsPerFolder[dirName]
	if !ok {
		entries, err := os.ReadDir(dirName)
		if err == nil {
			for _, ent := range entries {
				subPath := filepath.Join(dirName, ent.Name())
				subSt, err := os.Stat(subPath)
				if err != nil || !subSt.IsDir() {
					continue
				}
				if !assetVariantDirRE.MatchString(ent.Name()) {
					continue
				}
				subEntries, err := os.ReadDir(subPath)
				if err != nil {
					continue
				}
				for _, se := range subEntries {
					fp := filepath.Join(subPath, se.Name())
					fst, err := os.Stat(fp)
					if err == nil && !fst.IsDir() {
						potential = append(potential, fp)
					}
				}
			}
		}
		c.variantsPerFolder[dirName] = potential
	}
	base := filepath.Base(assetPath)
	var out []string
	if fst, err := os.Stat(assetPath); err == nil && !fst.IsDir() {
		out = append(out, assetPath)
	}
	for _, fp := range potential {
		if filepath.Base(fp) == base {
			out = append(out, fp)
		}
	}
	c.cache[assetPath] = out
	return out
}

type assetVariantEntry struct {
	main     resolvedAsset
	variants []resolvedAsset
}

type assetVariantMap struct {
	order []string
	byKey map[string]*assetVariantEntry
}

func newAssetVariantMap() *assetVariantMap {
	return &assetVariantMap{byKey: map[string]*assetVariantEntry{}}
}

func (m *assetVariantMap) set(main resolvedAsset, variants []resolvedAsset) error {
	if prev, ok := m.byKey[main.EntryPath]; ok {
		if !sameStringSet(prev.main.Flavors, main.Flavors) {
			return fmt.Errorf("%w: flavor conflict on %s", errFallbackToProbe, main.EntryPath)
		}
		prev.main = main
		prev.variants = variants
		return nil
	}
	m.order = append(m.order, main.EntryPath)
	m.byKey[main.EntryPath] = &assetVariantEntry{main: main, variants: variants}
	return nil
}

func sameStringSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func (m *assetVariantMap) filterUnflavored() {
	var kept []string
	for _, k := range m.order {
		e := m.byKey[k]
		if len(e.main.Flavors) > 0 {
			delete(m.byKey, k)
			continue
		}
		kept = append(kept, k)
	}
	m.order = kept
}

func (m *assetVariantMap) merge(other *assetVariantMap) {
	for _, k := range other.order {
		e := other.byKey[k]
		if _, exists := m.byKey[k]; !exists {
			m.order = append(m.order, k)
		}
		m.byKey[k] = e
	}
}

type pkgLookup map[string]packageEntry

func (pl pkgLookup) libDir(pkgName string) (string, bool) {
	p, ok := pl[pkgName]
	if !ok || p.RootURI == "" {
		return "", false
	}
	if p.PackageURI == "" {
		return p.RootURI, true
	}
	return filepath.Clean(filepath.Join(p.RootURI, filepath.FromSlash(p.PackageURI))), true
}

func ensureValidAssetPath(baseDir, rawPath, pkgName string) error {
	if u, err := url.Parse(rawPath); err != nil {
		return fmt.Errorf("%w: invalid asset uri %q", errFallbackToProbe, rawPath)
	} else if u.Scheme != "" && u.Scheme != "file" {
		return fmt.Errorf("%w: asset uri has scheme %q", errFallbackToProbe, u.Scheme)
	}
	if filepath.IsAbs(rawPath) || strings.HasPrefix(rawPath, "/") {
		return fmt.Errorf("%w: absolute asset path %q", errFallbackToProbe, rawPath)
	}
	if pkgName != "" {
		baseAbs, err1 := filepath.Abs(baseDir)
		resAbs, err2 := filepath.Abs(filepath.Join(baseDir, filepath.FromSlash(rawPath)))
		if err1 != nil || err2 != nil || (baseAbs != resAbs && !isUnder(baseAbs, resAbs)) {
			return fmt.Errorf("%w: dependency asset escapes package %s", errFallbackToProbe, pkgName)
		}
	}
	return nil
}

func resolveSingleAsset(pkgs pkgLookup, baseDir, assetRel, pkgName, originURI string, kind assetKind, flavors map[string]bool) (resolvedAsset, error) {
	if err := ensureValidAssetPath(baseDir, assetRel, pkgName); err != nil {
		return resolvedAsset{}, err
	}
	// Normalize via URL path segments.
	cleanRel := strings.TrimPrefix(assetRel, "./")
	segs := strings.Split(cleanRel, "/")
	if len(segs) >= 3 && segs[0] == "packages" && segs[1] != "" {
		localPath := filepath.Join(baseDir, filepath.FromSlash(cleanRel))
		if st, err := os.Stat(localPath); err != nil || st.IsDir() {
			depPkg := segs[1]
			libDir, ok := pkgs.libDir(depPkg)
			if !ok {
				return resolvedAsset{}, fmt.Errorf("%w: unresolved package asset %s", errFallbackToProbe, assetRel)
			}
			relUnderLib := path.Join(segs[2:]...)
			return resolvedAsset{
				BaseDir:     libDir,
				RelativeURI: relUnderLib,
				EntryPath:   escapeURIPath(cleanRel),
				OriginURI:   originURI,
				PackageName: pkgName,
				Kind:        kind,
				Flavors:     flavors,
			}, nil
		}
	}
	entryRel := cleanRel
	if pkgName != "" {
		entryRel = "packages/" + pkgName + "/" + cleanRel
	}
	return resolvedAsset{
		BaseDir:     baseDir,
		RelativeURI: cleanRel,
		EntryPath:   escapeURIPath(entryRel),
		OriginURI:   originURI,
		PackageName: pkgName,
		Kind:        kind,
		Flavors:     flavors,
	}, nil
}

func parsePackageAssets(pkgs pkgLookup, fm parsedFlutterManifest, baseDir, pkgName string) (*assetVariantMap, error) {
	result := newAssetVariantMap()
	cache := newAssetDirCache()

	addFile := func(rel, origin string, kind assetKind, flavors map[string]bool) error {
		asset, err := resolveSingleAsset(pkgs, baseDir, rel, pkgName, origin, kind, flavors)
		if err != nil {
			return err
		}
		var variants []resolvedAsset
		assetFile := asset.lookupFile()
		prefix := asset.symbolicPrefix()
		for _, vp := range cache.variantsFor(assetFile) {
			relPath, err := filepath.Rel(asset.BaseDir, vp)
			if err != nil {
				continue
			}
			relSlash := filepath.ToSlash(relPath)
			entryPath := escapeURIPath(relSlash)
			if prefix != "" {
				entryPath = prefix + entryPath
			}
			variants = append(variants, resolvedAsset{
				BaseDir:     asset.BaseDir,
				RelativeURI: relSlash,
				EntryPath:   entryPath,
				OriginURI:   origin,
				PackageName: pkgName,
				Kind:        kind,
				Flavors:     flavors,
			})
		}
		return result.set(asset, variants)
	}

	addFolder := func(entry manifestAssetEntry) error {
		if err := ensureValidAssetPath(baseDir, entry.Path, pkgName); err != nil {
			return err
		}
		dirPath := filepath.Join(baseDir, filepath.FromSlash(entry.Path))
		segs := strings.Split(strings.TrimSuffix(entry.Path, "/"), "/")
		isPkgAsset := false
		var pkgLibPath, resolvedPkgName string
		if len(segs) >= 2 && segs[0] == "packages" && segs[1] != "" {
			if st, err := os.Stat(dirPath); err != nil || !st.IsDir() {
				libDir, ok := pkgs.libDir(segs[1])
				if !ok {
					return fmt.Errorf("%w: unresolved package dir asset %s", errFallbackToProbe, entry.Path)
				}
				isPkgAsset = true
				pkgLibPath = libDir
				resolvedPkgName = segs[1]
				dirPath = filepath.Join(libDir, filepath.FromSlash(path.Join(segs[2:]...)))
			}
		}
		st, err := os.Stat(dirPath)
		if err != nil || !st.IsDir() {
			return fmt.Errorf("%w: missing asset directory %s", errFallbackToProbe, dirPath)
		}
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			return fmt.Errorf("%w: read asset directory %s: %v", errFallbackToProbe, dirPath, err)
		}
		for _, ent := range entries {
			fp := filepath.Join(dirPath, ent.Name())
			fst, err := os.Stat(fp)
			if err != nil || fst.IsDir() {
				continue
			}
			var rel string
			if isPkgAsset {
				r, err := filepath.Rel(pkgLibPath, fp)
				if err != nil {
					continue
				}
				rel = "packages/" + resolvedPkgName + "/" + filepath.ToSlash(r)
			} else {
				r, err := filepath.Rel(baseDir, fp)
				if err != nil {
					continue
				}
				rel = filepath.ToSlash(r)
			}
			if err := addFile(rel, entry.Path, assetKindRegular, entry.Flavors); err != nil {
				return err
			}
		}
		return nil
	}

	addEntries := func(list []manifestAssetEntry) error {
		for _, e := range list {
			if e.HasTransformers {
				return fmt.Errorf("%w: asset %s uses transformers", errFallbackToProbe, e.Path)
			}
			if strings.HasSuffix(e.Path, "/") {
				if err := addFolder(e); err != nil {
					return err
				}
			} else {
				if err := addFile(e.Path, e.Path, assetKindRegular, e.Flavors); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := addEntries(fm.Assets); err != nil {
		return nil, err
	}
	for _, se := range fm.Shaders {
		if se.HasTransformers {
			return nil, fmt.Errorf("%w: shader %s uses transformers", errFallbackToProbe, se.Path)
		}
		for _, ae := range fm.Assets {
			if ae.Path == se.Path || (strings.HasSuffix(ae.Path, "/") && strings.HasPrefix(se.Path, ae.Path)) {
				return nil, fmt.Errorf("%w: shader %s overlaps asset %s", errFallbackToProbe, se.Path, ae.Path)
			}
		}
		if err := addFile(se.Path, se.Path, assetKindShader, se.Flavors); err != nil {
			return nil, err
		}
	}
	// Deferred components are merged into regular assets for TargetPlatform.tester.
	if pkgName == "" {
		for _, dc := range fm.DeferredComponents {
			if err := addEntries(dc.Assets); err != nil {
				return nil, err
			}
		}
	}

	// Filter out flavored assets (TargetPlatform.tester has flavor == null).
	result.filterUnflavored()

	// Add font files declared in flutter.fonts (after flavor filtering, matching asset.dart:1160).
	for _, font := range fm.Fonts {
		for _, fa := range font.Fonts {
			baseAsset, err := resolveSingleAsset(pkgs, baseDir, fa.Asset, pkgName, fa.Asset, assetKindFont, nil)
			if err != nil {
				return nil, err
			}
			if st, err := os.Stat(baseAsset.lookupFile()); err != nil || st.IsDir() {
				return nil, fmt.Errorf("%w: missing font asset %s", errFallbackToProbe, fa.Asset)
			}
			if err := result.set(baseAsset, nil); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

type fontManifestAsset struct {
	Weight *int   `json:"weight,omitempty"`
	Style  string `json:"style,omitempty"`
	Asset  string `json:"asset"`
}

type fontManifestFamily struct {
	Family string              `json:"family"`
	Fonts  []fontManifestAsset `json:"fonts"`
}

func collectFontManifest(fm parsedFlutterManifest, pkgs pkgLookup, pkgName string, primary bool) []fontManifestFamily {
	out := make([]fontManifestFamily, 0)
	if primary && fm.UsesMaterialDesign {
		out = append(out, fontManifestFamily{
			Family: "MaterialIcons",
			Fonts:  []fontManifestAsset{{Asset: "fonts/MaterialIcons-Regular.otf"}},
		})
	}
	for _, f := range fm.Fonts {
		famName := f.Family
		if pkgName != "" {
			famName = "packages/" + pkgName + "/" + famName
		}
		assets := make([]fontManifestAsset, 0, len(f.Fonts))
		for _, fa := range f.Fonts {
			assetPath := fa.Asset
			if pkgName != "" {
				isExternalPkg := false
				if strings.HasPrefix(assetPath, "packages/") {
					if p, ok := pkgs[pkgName]; ok {
						localPath := filepath.Join(p.RootURI, filepath.FromSlash(assetPath))
						if st, err := os.Stat(localPath); err != nil || st.IsDir() {
							isExternalPkg = true
						}
					}
				}
				if !isExternalPkg {
					assetPath = "packages/" + pkgName + "/" + assetPath
				}
			}
			assets = append(assets, fontManifestAsset{
				Weight: fa.Weight,
				Style:  fa.Style,
				Asset:  assetPath,
			})
		}
		out = append(out, fontManifestFamily{Family: famName, Fonts: assets})
	}
	return out
}

type bundleFileJob struct {
	entryPath string
	srcPath   string
	kind      assetKind
}

// buildAssetsNative constructs build/unit_test_assets directly in Go for
// TargetPlatform.tester (unflavored, includeAssetsFromDevDependencies=true),
// matching Flutter 3.50.1's ManifestAssetBundle + writeBundle + NativeAssetsManifest.json.
func buildAssetsNative(
	ctx context.Context,
	env testrunner.Env,
	root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
) error {
	if nativeAssetHook(closure) != "" {
		return fmt.Errorf("%w: native asset hook present", errFallbackToProbe)
	}
	pubspecBytes, err := os.ReadFile(filepath.Join(root, "pubspec.yaml"))
	if err != nil {
		return fmt.Errorf("%w: read pubspec.yaml: %v", errFallbackToProbe, err)
	}
	rootManifest, err := parseFlutterManifest(string(pubspecBytes))
	if err != nil {
		return err
	}
	if rootManifest.Empty {
		return fmt.Errorf("%w: empty pubspec.yaml", errFallbackToProbe)
	}
	if appName == "" {
		appName = rootManifest.AppName
	}

	pkgs := make(pkgLookup, len(allPkgs))
	for _, p := range allPkgs {
		pkgs[p.Name] = p
	}

	assetVariants, err := parsePackageAssets(pkgs, rootManifest, root, "")
	if err != nil {
		return err
	}

	fonts := collectFontManifest(rootManifest, pkgs, "", true)

	// Collect assets, fonts, and additional licenses from transitive dependencies.
	// Flutter's LicenseCollector.obtainLicenses appends additional license files
	// verbatim (without prepending a package-name header) after the deduplicated
	// package NOTICES/LICENSE entries.
	var additionalLicenseFiles []string

	for _, dep := range closure {
		pkgPubspecPath := filepath.Join(dep.RootURI, "pubspec.yaml")
		b, err := os.ReadFile(pkgPubspecPath)
		if err != nil {
			continue
		}
		depManifest, err := parseFlutterManifest(string(b))
		if err != nil {
			return err
		}
		isApp := depManifest.AppName == appName || dep.Name == appName
		if len(depManifest.AdditionalLicenses) > 0 {
			var pkgRootAbs string
			if !isApp {
				pkgRootAbs, _ = filepath.Abs(dep.RootURI)
			}
			for _, rel := range depManifest.AdditionalLicenses {
				absPath := filepath.Join(dep.RootURI, filepath.FromSlash(rel))
				if !isApp {
					resAbs, err := filepath.Abs(absPath)
					if err != nil || (pkgRootAbs != resAbs && !isUnder(pkgRootAbs, resAbs)) {
						return fmt.Errorf("%w: license escapes package %s", errFallbackToProbe, dep.Name)
					}
				}
				additionalLicenseFiles = append(additionalLicenseFiles, absPath)
			}
		}
		if isApp {
			continue
		}
		depAssets, err := parsePackageAssets(pkgs, depManifest, dep.RootURI, dep.Name)
		if err != nil {
			return err
		}
		assetVariants.merge(depAssets)
		fonts = append(fonts, collectFontManifest(depManifest, pkgs, dep.Name, false)...)
	}

	// Materialize bundle file jobs from assetVariants.
	jobsByEntry := map[string]bundleFileJob{}
	manifestMap := map[string][]string{}
	for _, key := range assetVariants.order {
		e := assetVariants.byKey[key]
		mainFile := e.main.lookupFile()
		mainExists := false
		if st, err := os.Stat(mainFile); err == nil && !st.IsDir() {
			mainExists = true
		}
		if !mainExists && len(e.variants) == 0 {
			return fmt.Errorf("%w: no file or variants found for %s", errFallbackToProbe, e.main.EntryPath)
		}
		variants := e.variants
		if mainExists {
			found := false
			for _, v := range variants {
				if v.EntryPath == e.main.EntryPath {
					found = true
					break
				}
			}
			if !found {
				variants = append([]resolvedAsset{e.main}, variants...)
			}
		}
		decodedMain := decodeURIPath(e.main.EntryPath)
		decodedVariants := make([]string, 0, len(variants))
		for _, v := range variants {
			decodedVariants = append(decodedVariants, decodeURIPath(v.EntryPath))
			jobsByEntry[v.EntryPath] = bundleFileJob{
				entryPath: v.EntryPath,
				srcPath:   v.lookupFile(),
				kind:      v.Kind,
			}
		}
		manifestMap[decodedMain] = decodedVariants
	}

	// Add MaterialIcons font and framework shaders (not included in AssetManifest.bin).
	if rootManifest.UsesMaterialDesign {
		matFont := filepath.Join(env.FlutterRoot, "bin", "cache", "artifacts", "material_fonts", "MaterialIcons-Regular.otf")
		if _, err := os.Stat(matFont); err != nil {
			return fmt.Errorf("%w: missing MaterialIcons font: %v", errFallbackToProbe, err)
		}
		if _, exists := jobsByEntry["fonts/MaterialIcons-Regular.otf"]; !exists {
			jobsByEntry["fonts/MaterialIcons-Regular.otf"] = bundleFileJob{
				entryPath: "fonts/MaterialIcons-Regular.otf",
				srcPath:   matFont,
				kind:      assetKindFont,
			}
		}
	}
	matShaderDir := filepath.Join(env.FlutterRoot, "packages", "flutter", "lib", "src", "material", "shaders")
	if st, err := os.Stat(matShaderDir); err == nil && st.IsDir() {
		src := filepath.Join(matShaderDir, "ink_sparkle.frag")
		if _, err := os.Stat(src); err == nil {
			if _, exists := jobsByEntry["shaders/ink_sparkle.frag"]; !exists {
				jobsByEntry["shaders/ink_sparkle.frag"] = bundleFileJob{
					entryPath: "shaders/ink_sparkle.frag",
					srcPath:   src,
					kind:      assetKindShader,
				}
			}
		}
	}
	widShaderDir := filepath.Join(env.FlutterRoot, "packages", "flutter", "lib", "src", "widgets", "shaders")
	if st, err := os.Stat(widShaderDir); err == nil && st.IsDir() {
		src := filepath.Join(widShaderDir, "stretch_effect.frag")
		if _, err := os.Stat(src); err == nil {
			if _, exists := jobsByEntry["shaders/stretch_effect.frag"]; !exists {
				jobsByEntry["shaders/stretch_effect.frag"] = bundleFileJob{
					entryPath: "shaders/stretch_effect.frag",
					srcPath:   src,
					kind:      assetKindShader,
				}
			}
		}
	}

	// Verify impellerc exists if we have any shaders to compile.
	impellerc := impellercPath(env.FlutterRoot)
	hasShaders := false
	for _, j := range jobsByEntry {
		if j.kind == assetKindShader {
			hasShaders = true
			break
		}
	}
	if hasShaders {
		if !isExecutable(impellerc) {
			return fmt.Errorf("%w: impellerc missing at %s", errFallbackToProbe, impellerc)
		}
	}

	// Build into a staging directory under build/ and swap into place cleanly.
	buildDir := filepath.Join(root, "build")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	stageDir, err := os.MkdirTemp(buildDir, ".dartgo_assets_stage-")
	if err != nil {
		return err
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			_ = os.RemoveAll(stageDir)
		}
	}()

	// Precompute generated metadata payloads concurrently with file copies/shaders.
	var (
		assetManifestBin []byte
		fontManifestJSON []byte
		noticesZ         []byte
		noticesErr       error
		metaWG           sync.WaitGroup
	)
	assetManifestBin = encodeAssetManifestBin(manifestMap)
	fontManifestJSON, err = json.Marshal(fonts)
	if err != nil {
		return err
	}

	metaWG.Add(1)
	go func() {
		defer metaWG.Done()
		noticesZ, noticesErr = buildNoticesZ(allPkgs, additionalLicenseFiles)
	}()

	// Execute copy and shader compile jobs in parallel.
	jobs := make([]bundleFileJob, 0, len(jobsByEntry))
	for _, j := range jobsByEntry {
		jobs = append(jobs, j)
	}
	engineRev, _ := env.Version["engineRevision"].(string)
	if engineRev == "" {
		sum := sha256.Sum256([]byte(versionKey))
		engineRev = hex.EncodeToString(sum[:8])
	}
	shaderCacheDir := shaderGlobalCacheDir(engineRev)

	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 2 {
		workers = 2
	}
	jobCh := make(chan bundleFileJob, len(jobs))
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	var (
		firstErr error
		errMu    sync.Mutex
		wg       sync.WaitGroup
	)
	setErr := func(e error) {
		errMu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		errMu.Unlock()
	}

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				if ctx.Err() != nil {
					setErr(ctx.Err())
					return
				}
				dst := filepath.Join(stageDir, filepath.FromSlash(j.entryPath))
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					setErr(err)
					return
				}
				if j.kind == assetKindShader {
					if err := compileOrCopyShader(ctx, impellerc, shaderCacheDir, j.srcPath, dst); err != nil {
						setErr(err)
						return
					}
				} else {
					if err := copyFile(j.srcPath, dst); err != nil {
						setErr(err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	metaWG.Wait()
	if firstErr != nil {
		return firstErr
	}
	if noticesErr != nil {
		return noticesErr
	}

	// Write manifests last so AssetManifest.bin has the newest mtime.
	for _, mf := range []struct {
		name string
		data []byte
	}{
		{fontManifestFile, fontManifestJSON},
		{noticesZFile, noticesZ},
		{nativeAssetsManifestFile, []byte(nativeAssetsEmptyJSON)},
		{assetsManifest, assetManifestBin},
	} {
		if err := os.WriteFile(filepath.Join(stageDir, mf.name), mf.data, 0o644); err != nil {
			return err
		}
	}

	// Atomically replace build/unit_test_assets.
	finalDir := filepath.Join(buildDir, assetsDirName)
	stamp := filepath.Join(buildDir, assetsStamp)
	_ = os.Remove(stamp)
	if err := os.RemoveAll(finalDir); err != nil {
		return err
	}
	if err := os.Rename(stageDir, finalDir); err != nil {
		return err
	}
	cleanupStage = false

	// Clear any stale flavor.txt from an earlier flavored stock run.
	_ = os.Remove(filepath.Join(buildDir, "test_cache", "flavor.txt"))

	return os.WriteFile(stamp, []byte(versionKey), 0o644)
}

func impellercPath(flutterRoot string) string {
	engine := testrunner.HostEngineDir(runtime.GOOS, runtime.GOARCH)
	name := "impellerc"
	if runtime.GOOS == "windows" {
		name = "impellerc.exe"
	}
	return filepath.Join(flutterRoot, "bin", "cache", "artifacts", "engine", engine, name)
}

func shaderGlobalCacheDir(engineRev string) string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "dartgo", "shaders", engineRev)
}

func computeShaderCacheKey(srcPath string, flags []string) (string, bool) {
	b, err := os.ReadFile(srcPath)
	if err != nil {
		return "", false
	}
	h := sha256.New()
	for _, f := range flags {
		h.Write([]byte(f))
		h.Write([]byte{0})
	}
	h.Write(b)
	h.Write([]byte{0})

	visited := map[string]bool{srcPath: true}
	var hashIncludes func(dir string, src []byte) bool
	hashIncludes = func(dir string, src []byte) bool {
		matches := shaderIncludeRE.FindAllSubmatch(src, -1)
		for _, m := range matches {
			delim := string(m[1])
			inc := string(m[2])
			// Engine shader_lib includes (<flutter/...>) are pinned by engineRev.
			if delim == "<" && strings.HasPrefix(inc, "flutter/") {
				continue
			}
			incPath := filepath.Clean(filepath.Join(dir, filepath.FromSlash(inc)))
			if visited[incPath] {
				continue
			}
			visited[incPath] = true
			ib, err := os.ReadFile(incPath)
			if err != nil {
				return false
			}
			h.Write([]byte(inc))
			h.Write([]byte{0})
			h.Write(ib)
			h.Write([]byte{0})
			if !hashIncludes(filepath.Dir(incPath), ib) {
				return false
			}
		}
		return true
	}
	if !hashIncludes(filepath.Dir(srcPath), b) {
		return "", false
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

func compileOrCopyShader(ctx context.Context, impellerc, cacheDir, srcPath, dstPath string) error {
	targetFlags := []string{"--sksl", "--runtime-stage-vulkan", "--iplr"}
	var cacheFile string
	if cacheDir != "" {
		if key, ok := computeShaderCacheKey(srcPath, targetFlags); ok {
			cacheFile = filepath.Join(cacheDir, key+".iplr")
			if err := copyFile(cacheFile, dstPath); err == nil {
				return nil
			}
		}
	}

	shaderLibPath := filepath.Join(filepath.Dir(impellerc), "shader_lib")
	runImpellerc := func(targets []string) error {
		args := append([]string{}, targets...)
		args = append(args,
			"--iplr",
			"--sl="+dstPath,
			"--spirv="+dstPath+".spirv",
			"--input="+srcPath,
			"--input-type=frag",
			"--include="+filepath.Dir(srcPath),
			"--include="+shaderLibPath,
		)
		cmd := prepCommand(ctx, impellerc, args...)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		return runPrep(cmd)
	}

	err := runImpellerc([]string{"--sksl", "--runtime-stage-vulkan"})
	if err != nil && ctx.Err() == nil {
		// Retry without --sksl, matching flutter_tools' ShaderCompiler.compileShader.
		err = runImpellerc([]string{"--runtime-stage-vulkan"})
	}
	_ = os.Remove(dstPath + ".spirv")
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: impellerc failed on %s: %v", errFallbackToProbe, srcPath, err)
	}

	if cacheFile != "" {
		if err := os.MkdirAll(cacheDir, 0o755); err == nil {
			tmp, err := os.CreateTemp(cacheDir, ".shader-*")
			if err == nil {
				tmpPath := tmp.Name()
				_ = tmp.Close()
				if copyFile(dstPath, tmpPath) == nil {
					if os.Rename(tmpPath, cacheFile) != nil {
						_ = os.Remove(tmpPath)
					}
				} else {
					_ = os.Remove(tmpPath)
				}
			}
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// buildNoticesZ reproduces Flutter's LicenseCollector.obtainLicenses + gzip compression.
func buildNoticesZ(allPkgs []packageEntry, additionalLicenseFiles []string) ([]byte, error) {
	type pkgFile struct {
		name string
		text string
	}
	results := make([]pkgFile, len(allPkgs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	for i, p := range allPkgs {
		if p.RootURI == "" {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, pkg packageEntry) {
			defer func() { <-sem; wg.Done() }()
			rootClean := filepath.Clean(pkg.RootURI)
			base := rootClean
			if pkg.PackageURI != "" {
				pkgDir := filepath.Clean(filepath.Join(rootClean, filepath.FromSlash(pkg.PackageURI)))
				if pkgDir != rootClean {
					cand := filepath.Clean(filepath.Join(pkgDir, ".."))
					if cand == rootClean || isUnder(rootClean, cand) {
						base = cand
					}
				}
			}
			for _, candidate := range []string{"NOTICES", "LICENSE"} {
				b, err := os.ReadFile(filepath.Join(base, candidate))
				if err == nil {
					results[idx] = pkgFile{name: pkg.Name, text: string(b)}
					return
				}
			}
		}(i, p)
	}
	wg.Wait()

	packageLicenses := map[string]map[string]struct{}{}
	for _, r := range results {
		if r.name == "" {
			continue
		}
		rawLicenses := strings.Split(r.text, licenseSeparator)
		for _, raw := range rawLicenses {
			var pkgNames []string
			var licText string
			hasSplit := false
			if len(rawLicenses) > 1 {
				if idx := strings.Index(raw, "\n\n"); idx >= 0 {
					pkgNames = strings.Split(raw[:idx], "\n")
					licText = raw[idx+2:]
					hasSplit = true
				}
			}
			if !hasSplit {
				pkgNames = []string{r.name}
				licText = raw
			}
			set := packageLicenses[licText]
			if set == nil {
				set = map[string]struct{}{}
				packageLicenses[licText] = set
			}
			for _, pn := range pkgNames {
				set[pn] = struct{}{}
			}
		}
	}

	combined := make([]string, 0, len(packageLicenses)+len(additionalLicenseFiles))
	for licText, set := range packageLicenses {
		names := make([]string, 0, len(set))
		for n := range set {
			names = append(names, n)
		}
		sort.Strings(names)
		combined = append(combined, strings.Join(names, "\n")+"\n\n"+licText)
	}
	sort.Strings(combined)

	for _, f := range additionalLicenseFiles {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("%w: missing additional license %s", errFallbackToProbe, f)
		}
		combined = append(combined, string(b))
	}

	joined := strings.Join(combined, licenseSeparator)
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := gz.Write([]byte(joined)); err != nil {
		_ = gz.Close()
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeAssetManifestBin encodes the asset manifest map using Flutter's
// StandardMessageCodec binary format.
func encodeAssetManifestBin(manifest map[string][]string) []byte {
	keys := make([]string, 0, len(manifest))
	for k := range manifest {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var w stdCodecWriter
	w.writeMapHeader(len(keys))
	for _, k := range keys {
		w.writeString(k)
		variants := manifest[k]
		w.writeListHeader(len(variants))
		for _, v := range variants {
			dpr, hasDPR := parseAssetScale(v)
			if hasDPR {
				w.writeMapHeader(2)
			} else {
				w.writeMapHeader(1)
			}
			w.writeString("asset")
			w.writeString(v)
			if hasDPR {
				w.writeString("dpr")
				w.writeFloat64(dpr)
			}
		}
	}
	return w.buf
}

func parseAssetScale(key string) (float64, bool) {
	segs := strings.Split(key, "/")
	if len(segs) <= 1 {
		return 0, false
	}
	dir := segs[len(segs)-2]
	m := pixelRatioKeyRE.FindStringSubmatch(dir)
	if m == nil {
		return 0, false
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

const (
	smcFloat64 = 6
	smcString  = 7
	smcList    = 12
	smcMap     = 13
)

type stdCodecWriter struct {
	buf []byte
}

func (w *stdCodecWriter) writeSize(n int) {
	switch {
	case n < 254:
		w.buf = append(w.buf, byte(n))
	case n <= 0xffff:
		var tmp [2]byte
		binary.NativeEndian.PutUint16(tmp[:], uint16(n))
		w.buf = append(w.buf, 254, tmp[0], tmp[1])
	default:
		var tmp [4]byte
		binary.NativeEndian.PutUint32(tmp[:], uint32(n))
		w.buf = append(w.buf, 255, tmp[0], tmp[1], tmp[2], tmp[3])
	}
}

func (w *stdCodecWriter) writeString(s string) {
	w.buf = append(w.buf, smcString)
	w.writeSize(len(s))
	w.buf = append(w.buf, s...)
}

func (w *stdCodecWriter) writeFloat64(f float64) {
	w.buf = append(w.buf, smcFloat64)
	if rem := len(w.buf) % 8; rem != 0 {
		w.buf = append(w.buf, make([]byte, 8-rem)...)
	}
	var tmp [8]byte
	binary.NativeEndian.PutUint64(tmp[:], math.Float64bits(f))
	w.buf = append(w.buf, tmp[:]...)
}

func (w *stdCodecWriter) writeListHeader(n int) {
	w.buf = append(w.buf, smcList)
	w.writeSize(n)
}

func (w *stdCodecWriter) writeMapHeader(n int) {
	w.buf = append(w.buf, smcMap)
	w.writeSize(n)
}
