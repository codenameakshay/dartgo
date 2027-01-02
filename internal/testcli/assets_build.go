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
	"time"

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
	assetVariantDirRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`/?(\d+(\.\d*)?)x$`) }) // asset.dart _assetVariantDirectoryRegExp (unanchored)
	pixelRatioKeyRE   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`/?(\d+(\.\d*)?)x$`) })
	shaderIncludeRE   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?m)^\s*#\s*include\s+([<"])([^>"]+)[>"]`) })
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

// escapeURIPath percent-encodes like Dart's Uri path: unreserved characters and
// !$&'()*+,;=:@/ stay as they are, every other UTF-8 byte becomes %XX.
func escapeURIPath(slashPath string) string {
	var b strings.Builder
	for i := 0; i < len(slashPath); i++ {
		c := slashPath[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~!$&'()*+,;=:@/", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// checkManifestURI falls back for pubspec entries that Dart's Uri.parse would
// normalize in ways escapeURIPath does not replicate.
func checkManifestURI(p string) error {
	if strings.ContainsAny(p, "%#?") {
		return fmt.Errorf("%w: asset uri %q needs Uri.parse normalization", errFallbackToProbe, p)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." {
			return fmt.Errorf("%w: asset uri %q has a dot segment", errFallbackToProbe, p)
		}
	}
	return nil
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
	for _, k := range mapKeys(fl) { // flutter_manifest.dart _validateFlutter
		switch k {
		case "uses-material-design", "assets", "shaders", "fonts", "licenses", "module", "plugin",
			"generate", "config", "deferred-components", "default-flavor":
		default:
			return m, fmt.Errorf("%w: unexpected flutter key %q", errFallbackToProbe, k)
		}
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
				if w < 100 || w > 900 || w%100 != 0 { // flutter_manifest.dart _validateFonts
					return nil, fmt.Errorf("%w: invalid font weight %d", errFallbackToProbe, w)
				}
				fa.Weight = &w
			}
			if sn := f.ValueAt("style"); sn != nil && !sn.IsNullScalar() {
				s, ok := sn.String()
				if !ok {
					return nil, fmt.Errorf("%w: font style is not a string", errFallbackToProbe)
				}
				if s != "normal" && s != "italic" {
					return nil, fmt.Errorf("%w: invalid font style %q", errFallbackToProbe, s)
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
				if !assetVariantDirRE().MatchString(ent.Name()) {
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
		if err := sameSource(prev.main, main); err != nil {
			return err
		}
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

// sameSource falls back when one entry path is claimed by two different files
// (or a shader and a plain file): Flutter keeps the first or fails there.
func sameSource(a, b resolvedAsset) error {
	if filepath.Clean(a.lookupFile()) != filepath.Clean(b.lookupFile()) || (a.Kind == assetKindShader) != (b.Kind == assetKindShader) {
		return fmt.Errorf("%w: conflicting sources for %s", errFallbackToProbe, b.EntryPath)
	}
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

func (m *assetVariantMap) merge(other *assetVariantMap) error {
	for _, k := range other.order {
		e := other.byKey[k]
		if prev, exists := m.byKey[k]; !exists {
			m.order = append(m.order, k)
		} else if err := sameSource(prev.main, e.main); err != nil {
			return err
		}
		m.byKey[k] = e
	}
	return nil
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
			if err := checkManifestURI(e.Path); err != nil {
				return err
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
		if err := checkManifestURI(se.Path); err != nil {
			return nil, err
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
			if err := checkManifestURI(fa.Asset); err != nil {
				return nil, err
			}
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
				Asset:  escapeURIPath(assetPath),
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

type nativeAssetPlan struct {
	jobsByEntry            map[string]bundleFileJob
	manifestMap            map[string][]string
	fonts                  []fontManifestFamily
	additionalLicenseFiles []string
	impellerc              string
	hasShaders             bool
	inputFiles             []string
	inputDirs              []string
}

// planNativeAssets resolves the single canonical asset plan shared by both
// buildAssetsNative and result-cache input hashing. Any unsupported construct,
// missing asset, non-executable impellerc, or unresolved shader include returns
// an error (errFallbackToProbe) so both the native builder and result replay
// fall back / bypass identically.
func planNativeAssets(
	env testrunner.Env,
	root, appName string,
	allPkgs, closure []packageEntry,
) (*nativeAssetPlan, error) {
	rootPubspec := filepath.Join(root, "pubspec.yaml")
	pubspecBytes, err := os.ReadFile(rootPubspec)
	if err != nil {
		return nil, fmt.Errorf("%w: read pubspec.yaml: %v", errFallbackToProbe, err)
	}
	rootManifest, err := parseFlutterManifest(string(pubspecBytes))
	if err != nil {
		return nil, err
	}
	if rootManifest.Empty {
		return nil, fmt.Errorf("%w: empty pubspec.yaml", errFallbackToProbe)
	}
	if appName == "" {
		appName = rootManifest.AppName
	}

	pkgs := make(pkgLookup, len(allPkgs))
	for _, p := range allPkgs {
		pkgs[p.Name] = p
	}

	fileSet := map[string]struct{}{filepath.Clean(rootPubspec): {}}
	dirSet := map[string]struct{}{}
	addFile := func(p string) {
		if p != "" {
			fileSet[filepath.Clean(p)] = struct{}{}
		}
	}
	addDir := func(d string) {
		if d != "" {
			dirSet[filepath.Clean(d)] = struct{}{}
		}
	}
	addDeclaredDirs := func(fm parsedFlutterManifest, baseDir string) {
		lists := [][]manifestAssetEntry{fm.Assets, fm.Shaders}
		for _, dc := range fm.DeferredComponents {
			lists = append(lists, dc.Assets)
		}
		for _, list := range lists {
			for _, e := range list {
				if strings.HasSuffix(e.Path, "/") {
					dirPath := filepath.Join(baseDir, filepath.FromSlash(e.Path))
					segs := strings.Split(strings.TrimSuffix(e.Path, "/"), "/")
					if len(segs) >= 2 && segs[0] == "packages" && segs[1] != "" {
						if st, err := os.Stat(dirPath); err != nil || !st.IsDir() {
							if libDir, ok := pkgs.libDir(segs[1]); ok {
								dirPath = filepath.Join(libDir, filepath.FromSlash(path.Join(segs[2:]...)))
							}
						}
					}
					addDir(dirPath)
				}
			}
		}
	}

	assetVariants, err := parsePackageAssets(pkgs, rootManifest, root, "")
	if err != nil {
		return nil, err
	}
	addDeclaredDirs(rootManifest, root)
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
		addFile(pkgPubspecPath)
		depManifest, err := parseFlutterManifest(string(b))
		if err != nil {
			return nil, err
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
						return nil, fmt.Errorf("%w: license escapes package %s", errFallbackToProbe, dep.Name)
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
			return nil, err
		}
		addDeclaredDirs(depManifest, dep.RootURI)
		if err := assetVariants.merge(depAssets); err != nil {
			return nil, err
		}
		fonts = append(fonts, collectFontManifest(depManifest, pkgs, dep.Name, false)...)
	}

	// Materialize bundle file jobs from assetVariants.
	jobsByEntry := map[string]bundleFileJob{}
	manifestMap := map[string][]string{}
	scannedVariantParents := map[string]bool{}
	for _, key := range assetVariants.order {
		e := assetVariants.byKey[key]
		mainFile := e.main.lookupFile()
		mainDir := filepath.Dir(mainFile)
		addDir(mainDir)
		if !scannedVariantParents[mainDir] {
			scannedVariantParents[mainDir] = true
			if entries, err := os.ReadDir(mainDir); err == nil {
				for _, ent := range entries {
					// A link can lead to a folder outside the package, or get a target later.
					if (ent.IsDir() || ent.Type()&os.ModeSymlink != 0) && assetVariantDirRE().MatchString(ent.Name()) {
						addDir(filepath.Join(mainDir, ent.Name()))
					}
				}
			}
		}
		mainExists := false
		if st, err := os.Stat(mainFile); err == nil && !st.IsDir() {
			mainExists = true
		}
		if !mainExists && len(e.variants) == 0 {
			return nil, fmt.Errorf("%w: no file or variants found for %s", errFallbackToProbe, e.main.EntryPath)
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
			vp := v.lookupFile()
			addFile(vp)
			addDir(filepath.Dir(vp))
			decodedVariants = append(decodedVariants, decodeURIPath(v.EntryPath))
			jobsByEntry[v.EntryPath] = bundleFileJob{
				entryPath: v.EntryPath,
				srcPath:   vp,
				kind:      v.Kind,
			}
		}
		manifestMap[decodedMain] = decodedVariants
	}

	// Add MaterialIcons font and framework shaders (not included in AssetManifest.bin).
	if rootManifest.UsesMaterialDesign {
		matFont := filepath.Join(env.FlutterRoot, "bin", "cache", "artifacts", "material_fonts", "MaterialIcons-Regular.otf")
		if _, err := os.Stat(matFont); err != nil {
			return nil, fmt.Errorf("%w: missing MaterialIcons font: %v", errFallbackToProbe, err)
		}
		addFile(matFont)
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
			addFile(src)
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
			addFile(src)
			if _, exists := jobsByEntry["shaders/stretch_effect.frag"]; !exists {
				jobsByEntry["shaders/stretch_effect.frag"] = bundleFileJob{
					entryPath: "shaders/stretch_effect.frag",
					srcPath:   src,
					kind:      assetKindShader,
				}
			}
		}
	}

	// Verify impellerc is executable and resolve transitive shader #includes
	// for every shader job.
	impellerc := impellercPath(env.FlutterRoot)
	var shaderPaths []string
	for _, j := range jobsByEntry {
		if j.kind == assetKindShader {
			shaderPaths = append(shaderPaths, j.srcPath)
		}
	}
	hasShaders := len(shaderPaths) > 0
	if hasShaders {
		if !isExecutable(impellerc) {
			return nil, fmt.Errorf("%w: impellerc missing at %s", errFallbackToProbe, impellerc)
		}
		addFile(impellerc)
		shaderLibPath := filepath.Join(filepath.Dir(impellerc), "shader_lib")
		sort.Strings(shaderPaths)
		for _, sp := range shaderPaths {
			visited := map[string]bool{filepath.Clean(sp): true}
			var collectIncludes func(includer string) error
			collectIncludes = func(includer string) error {
				src, err := os.ReadFile(includer)
				if err != nil {
					return err
				}
				for _, m := range shaderIncludeRE().FindAllSubmatch(src, -1) {
					inc := string(m[2])
					incPath, found := resolveShaderIncludeWithLib(root, sp, includer, shaderLibPath, inc)
					if !found {
						return fmt.Errorf("%w: unresolved shader include %q in %s", errFallbackToProbe, inc, includer)
					}
					realInc := incPath
					if eval, eerr := filepath.EvalSymlinks(incPath); eerr == nil && eval != "" {
						realInc = eval
					}
					if visited[realInc] {
						continue
					}
					visited[realInc] = true
					addFile(realInc)
					if err := collectIncludes(realInc); err != nil {
						return err
					}
				}
				return nil
			}
			if err := collectIncludes(sp); err != nil {
				return nil, err
			}
		}
	}

	for _, lf := range additionalLicenseFiles {
		if st, err := os.Stat(lf); err != nil || st.IsDir() {
			return nil, fmt.Errorf("%w: missing license file %s", errFallbackToProbe, lf)
		}
		addFile(lf)
	}
	for _, p := range allPkgs {
		if p.RootURI == "" {
			continue
		}
		rootClean := filepath.Clean(p.RootURI)
		base := rootClean
		if p.PackageURI != "" {
			pkgDir := filepath.Clean(filepath.Join(rootClean, filepath.FromSlash(p.PackageURI)))
			if pkgDir != rootClean {
				cand := filepath.Clean(filepath.Join(pkgDir, ".."))
				if cand == rootClean || isUnder(rootClean, cand) {
					base = cand
				}
			}
		}
		for _, candidate := range []string{"NOTICES", "LICENSE"} {
			candPath := filepath.Join(base, candidate)
			if st, err := os.Stat(candPath); err == nil && !st.IsDir() {
				addFile(candPath)
				break
			}
		}
	}

	files := make([]string, 0, len(fileSet))
	for f := range fileSet {
		files = append(files, f)
	}
	sort.Strings(files)
	dirs := make([]string, 0, len(dirSet))
	for d := range dirSet {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	return &nativeAssetPlan{
		jobsByEntry:            jobsByEntry,
		manifestMap:            manifestMap,
		fonts:                  fonts,
		additionalLicenseFiles: additionalLicenseFiles,
		impellerc:              impellerc,
		hasShaders:             hasShaders,
		inputFiles:             files,
		inputDirs:              dirs,
	}, nil
}

// resolveAssetInputPaths returns the exact asset input files and watched
// directories from the same native asset plan used by buildAssetsNative.
func resolveAssetInputPaths(
	env testrunner.Env,
	root, appName string,
	allPkgs, closure []packageEntry,
) ([]string, []string, error) {
	plan, err := planNativeAssets(env, root, appName, allPkgs, closure)
	if err != nil {
		return nil, nil, err
	}
	return plan.inputFiles, plan.inputDirs, nil
}

// hashAssetInputList hashes the paths and contents of resolved asset inputs so
// EnsureAssets can verify that build/unit_test_assets was built from the exact
// same bytes (including hosted and Flutter SDK assets) used for result caching.
func hashAssetInputList(files []string) (string, error) {
	h := sha256.New()
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		_, _ = io.WriteString(h, p)
		_, _ = io.WriteString(h, "\x00")
		sum := sha256.Sum256(b)
		_, _ = h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashBundleDir hashes all files inside build/unit_test_assets (sorted by
// relative path) so EnsureAssets can authenticate a reused bundle against the
// exact content produced during its build.
func hashBundleDir(dir string) (string, error) {
	cleanDir := filepath.Clean(dir)
	var rels []string
	err := filepath.WalkDir(cleanDir, func(p string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(cleanDir, p)
		if rerr != nil {
			return rerr
		}
		rels = append(rels, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(rels)
	h := sha256.New()
	for _, rel := range rels {
		b, err := os.ReadFile(filepath.Join(cleanDir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		_, _ = io.WriteString(h, rel)
		_, _ = io.WriteString(h, "\x00")
		sum := sha256.Sum256(b)
		_, _ = h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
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
	_, err := buildAssetsNativeWithDigest(ctx, env, root, appName, allPkgs, closure, versionKey, false)
	return err
}

func buildAssetsNativeWithDigest(
	ctx context.Context,
	env testrunner.Env,
	root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
	computeDigest bool,
) (string, error) {
	if nativeAssetHook(closure) != "" {
		return "", fmt.Errorf("%w: native asset hook present", errFallbackToProbe)
	}
	return buildBundle(ctx, env, root, appName, allPkgs, closure, versionKey, []byte(nativeAssetsEmptyJSON), computeDigest)
}

// buildBundle is buildAssetsNativeWithDigest with the given NativeAssetsManifest.json.
func buildBundle(
	ctx context.Context,
	env testrunner.Env,
	root, appName string,
	allPkgs, closure []packageEntry,
	versionKey string,
	nativeAssets []byte,
	computeDigest bool,
) (string, error) {
	plan, err := planNativeAssets(env, root, appName, allPkgs, closure)
	if err != nil {
		return "", err
	}
	jobsByEntry := plan.jobsByEntry
	manifestMap := plan.manifestMap
	fonts := plan.fonts
	additionalLicenseFiles := plan.additionalLicenseFiles
	impellerc := plan.impellerc

	// Build into a staging directory under build/ and swap into place cleanly.
	buildDir := filepath.Join(root, "build")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return "", err
	}
	stageDir, err := os.MkdirTemp(buildDir, ".dartgo_assets_stage-")
	if err != nil {
		return "", err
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
		return "", err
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
					if err := compileOrCopyShader(ctx, root, impellerc, shaderCacheDir, j.srcPath, dst); err != nil {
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
		return "", firstErr
	}
	if noticesErr != nil {
		return "", noticesErr
	}

	// Write manifests last so AssetManifest.bin has the newest mtime.
	for _, mf := range []struct {
		name string
		data []byte
	}{
		{fontManifestFile, fontManifestJSON},
		{noticesZFile, noticesZ},
		{nativeAssetsManifestFile, nativeAssets},
		{assetsManifest, assetManifestBin},
	} {
		if err := os.WriteFile(filepath.Join(stageDir, mf.name), mf.data, 0o644); err != nil {
			return "", err
		}
	}

	// Compute the bundle digest from the private staging directory BEFORE
	// publishing so a concurrent edit to build/unit_test_assets can never be
	// certified under the original source digest.
	var stagedDigest string
	if computeDigest {
		var derr error
		stagedDigest, derr = hashBundleDir(stageDir)
		if derr != nil {
			return "", derr
		}
	}

	// Atomically replace build/unit_test_assets.
	finalDir := filepath.Join(buildDir, assetsDirName)
	stamp := filepath.Join(buildDir, assetsStamp)
	_ = os.Remove(stamp)
	if err := os.RemoveAll(finalDir); err != nil {
		return "", err
	}
	if err := os.Rename(stageDir, finalDir); err != nil {
		return "", err
	}
	cleanupStage = false

	// Clear any stale flavor.txt from an earlier flavored stock run.
	_ = os.Remove(filepath.Join(buildDir, "test_cache", "flavor.txt"))

	if err := writeAssetsStamp(root, versionKey); err != nil {
		return "", err
	}
	return stagedDigest, nil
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

// resolveShaderInclude finds an #include the way impellerc does: against its
// working directory (the project root), then the top-level shader's directory
// (--include), and as a last resort the including file's directory.
func resolveShaderInclude(root, top, includer, inc string) (string, bool) {
	return resolveShaderIncludeWithLib(root, top, includer, "", inc)
}

func resolveShaderIncludeWithLib(root, top, includer, shaderLibDir, inc string) (string, bool) {
	p, _, found := resolveShaderIncludeWithCandidates(root, top, includer, shaderLibDir, inc)
	return p, found
}

// resolveShaderIncludeWithCandidates resolves inc in impellerc's search order
// and also returns every higher-priority candidate path that was checked before
// the winning file so callers can watch those candidate directories for
// transient shadowing files during compilation.
func resolveShaderIncludeWithCandidates(root, top, includer, shaderLibDir, inc string) (string, []string, bool) {
	bases := []string{root, filepath.Dir(top)}
	if shaderLibDir != "" {
		bases = append(bases, shaderLibDir)
	}
	bases = append(bases, filepath.Dir(includer))
	var missed []string
	sep := string(filepath.Separator)
	for _, base := range bases {
		raw := strings.TrimRight(base, sep) + sep + filepath.FromSlash(inc)
		if st, err := os.Stat(raw); err == nil && !st.IsDir() {
			return raw, missed, true
		}
		missed = append(missed, raw)
	}
	return "", missed, false
}

func computeShaderCacheKey(root, srcPath string, flags []string) (string, bool) {
	return computeShaderCacheKeyWithCompiler(root, "", srcPath, flags)
}

func computeShaderCacheKeyWithCompiler(root, impellerc, srcPath string, flags []string) (string, bool) {
	key, _, _, ok := computeShaderCacheKeyWithInputs(root, impellerc, srcPath, flags)
	return key, ok
}

func computeShaderCacheKeyWithInputs(root, impellerc, srcPath string, flags []string) (string, []testrunner.FileStamp, []string, bool) {
	srcStamp, ok := testrunner.StatFileStamp(srcPath)
	if !ok {
		return "", nil, nil, false
	}
	b, err := os.ReadFile(srcPath)
	if err != nil {
		return "", nil, nil, false
	}
	stamps := []testrunner.FileStamp{srcStamp}
	var missedCandidates []string
	h := sha256.New()
	var shaderLibDir string
	if impellerc != "" {
		impStamp, ok := testrunner.StatFileStamp(impellerc)
		if !ok {
			return "", nil, nil, false
		}
		impBytes, err := os.ReadFile(impellerc)
		if err != nil {
			return "", nil, nil, false
		}
		stamps = append(stamps, impStamp)
		impSum := sha256.Sum256(impBytes)
		h.Write([]byte("impellerc:"))
		h.Write(impSum[:])
		h.Write([]byte{0})
		shaderLibDir = filepath.Join(filepath.Dir(impellerc), "shader_lib")
	}
	for _, f := range flags {
		h.Write([]byte(f))
		h.Write([]byte{0})
	}
	h.Write(b)
	h.Write([]byte{0})

	visited := map[string]bool{filepath.Clean(srcPath): true}
	var hashIncludes func(includer string, src []byte) bool
	hashIncludes = func(includer string, src []byte) bool {
		matches := shaderIncludeRE().FindAllSubmatch(src, -1)
		for _, m := range matches {
			delim := string(m[1])
			inc := string(m[2])
			if shaderLibDir == "" && delim == "<" && strings.HasPrefix(inc, "flutter/") {
				continue
			}
			incPath, missed, found := resolveShaderIncludeWithCandidates(root, srcPath, includer, shaderLibDir, inc)
			missedCandidates = append(missedCandidates, missed...)
			if !found {
				return false
			}
			incStamp, ok := testrunner.StatFileStamp(incPath)
			if !ok {
				return false
			}
			stamps = append(stamps, incStamp)
			realInc := incPath
			if eval, eerr := filepath.EvalSymlinks(incPath); eerr == nil && eval != "" {
				realInc = eval
			}
			if visited[realInc] {
				continue
			}
			visited[realInc] = true
			ib, err := os.ReadFile(incPath)
			if err != nil {
				return false
			}
			h.Write([]byte(inc))
			h.Write([]byte{0})
			h.Write(ib)
			h.Write([]byte{0})
			if !hashIncludes(realInc, ib) {
				return false
			}
		}
		return true
	}
	if !hashIncludes(srcPath, b) {
		return "", nil, nil, false
	}
	return hex.EncodeToString(h.Sum(nil)), stamps, missedCandidates, true
}

// collectShaderPathStamps mirrors POSIX path resolution (component-by-component,
// following every individual symlink hop with any remaining path suffix) for all
// shader inputs, search bases, and higher-priority include candidates. Every
// directory, intermediate symlink, symlink parent, and deepest existing parent
// of a missing target or candidate is stamped via os.Lstat so any symlink hop
// retarget, directory swap, or transient shadowing file blocks global cache
// publication.
func collectShaderPathStamps(bases []string, inputStamps []testrunner.FileStamp, missedCandidates []string) ([]testrunner.PathStamp, bool) {
	seen := map[string]bool{}
	var out []testrunner.PathStamp
	record := func(p string) (testrunner.PathStamp, bool) {
		clean := filepath.Clean(p)
		st, ok := testrunner.StatPathStamp(clean)
		if !ok {
			return testrunner.PathStamp{}, false
		}
		if !seen[clean] {
			seen[clean] = true
			out = append(out, st)
		}
		return st, true
	}

	const maxSymlinkHops = 40
	sep := string(filepath.Separator)
	wd, _ := os.Getwd()
	var watchPath func(raw string, depth int) bool
	watchPath = func(raw string, depth int) bool {
		if raw == "" {
			return true
		}
		if depth > maxSymlinkHops {
			return false
		}
		// Never call filepath.Clean / filepath.Abs before walking segments so
		// ".." is evaluated only AFTER preceding symlink hops are expanded
		// (matching POSIX kernel path lookup).
		if !filepath.IsAbs(raw) {
			if wd == "" {
				return false
			}
			raw = strings.TrimRight(wd, sep) + sep + raw
		}
		vol := filepath.VolumeName(raw)
		rest := strings.TrimPrefix(raw, vol)
		cur := vol
		if strings.HasPrefix(rest, sep) {
			cur += sep
			rest = strings.TrimPrefix(rest, sep)
		}
		if cur != "" {
			if _, ok := record(cur); !ok {
				return false
			}
		}
		if rest == "" {
			return true
		}
		segs := strings.Split(rest, sep)
		for i, seg := range segs {
			if seg == "" || seg == "." {
				continue
			}
			if seg == ".." {
				// cur is already symlink-free here, so stepping to its parent
				// matches POSIX resolution of ".." after symlink expansion.
				cur = filepath.Dir(cur)
				continue
			}
			nextPath := filepath.Join(cur, seg)
			st, ok := record(nextPath)
			if !ok {
				// Component does not exist (e.g., missing higher-priority
				// candidate or dangling symlink target). Its parent `cur` was
				// already stamped above, so creating this entry updates `cur`.
				if _, lerr := os.Lstat(nextPath); os.IsNotExist(lerr) {
					return true
				}
				return false
			}
			if st.IsSymlink {
				target := st.LinkTarget
				if !filepath.IsAbs(target) {
					target = strings.TrimRight(cur, sep) + sep + target
				}
				if i+1 < len(segs) {
					tail := strings.Join(segs[i+1:], sep)
					target = strings.TrimRight(target, sep) + sep + tail
				}
				return watchPath(target, depth+1)
			}
			cur = nextPath
		}
		return true
	}

	for _, b := range bases {
		if !watchPath(b, 0) {
			return nil, false
		}
	}
	for _, st := range inputStamps {
		if !watchPath(st.Path, 0) {
			return nil, false
		}
	}
	for _, cand := range missedCandidates {
		if !watchPath(cand, 0) {
			return nil, false
		}
	}
	return out, true
}

func compileOrCopyShader(ctx context.Context, root, impellerc, cacheDir, srcPath, dstPath string) error {
	targetFlags := []string{"--sksl", "--runtime-stage-vulkan", "--iplr"}
	shaderLibPath := filepath.Join(filepath.Dir(impellerc), "shader_lib")
	searchBases := []string{root, filepath.Dir(srcPath), shaderLibPath}

	var cacheFile string
	var keyBefore string
	var inputStamps []testrunner.FileStamp
	var pathStamps []testrunner.PathStamp
	canPublishCache := true
	compileStart := time.Now()
	if cacheDir != "" {
		if key, stamps, missed, ok := computeShaderCacheKeyWithInputs(root, impellerc, srcPath, targetFlags); ok {
			keyBefore = key
			inputStamps = stamps
			cacheFile = filepath.Join(cacheDir, key+".iplr")
			if err := copyFile(cacheFile, dstPath); err == nil {
				return nil
			}
			var okPaths bool
			pathStamps, okPaths = collectShaderPathStamps(searchBases, stamps, missed)
			if !okPaths {
				canPublishCache = false
			}
		}
	}

	// Invoke impellerc with the exact same root, srcPath, impellerc, and
	// shaderLibPath used by planNativeAssets and computeShaderCacheKeyWithInputs.
	runImpellerc := func(targets []string) error {
		abs := func(p string) string { // cmd.Dir changes, so pass absolute paths
			if a, err := filepath.Abs(p); err == nil {
				return a
			}
			return p
		}
		args := append([]string{}, targets...)
		args = append(args,
			"--iplr",
			"--sl="+abs(dstPath),
			"--spirv="+abs(dstPath)+".spirv",
			"--input="+abs(srcPath),
			"--input-type=frag",
			"--include="+abs(filepath.Dir(srcPath)),
			"--include="+abs(shaderLibPath),
		)
		cmd := prepCommand(ctx, impellerc, args...)
		cmd.Dir = root // includes resolve against the working directory first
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

	// Revalidate shader files, every ancestor/symlink up to filesystem root,
	// and higher-priority include candidate directories before publishing into
	// the global shader cache.
	if canPublishCache && cacheFile != "" &&
		testrunner.FileStampsUnchangedSince(compileStart, inputStamps) &&
		testrunner.PathStampsUnchangedSince(compileStart, pathStamps) {
		if keyAfter, _, _, ok := computeShaderCacheKeyWithInputs(root, impellerc, srcPath, targetFlags); ok && keyAfter == keyBefore {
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
	// Flutter sorts by the encoded entry path (asset.dart:939), not the decoded key.
	keys := make([]string, 0, len(manifest))
	for k := range manifest {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return escapeURIPath(keys[i]) < escapeURIPath(keys[j]) })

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
	m := pixelRatioKeyRE().FindStringSubmatch(dir)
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
