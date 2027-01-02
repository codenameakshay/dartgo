package cli

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// quietFlutterManifest reports whether Flutter 3.50.1 reads the pubspec at path
// without printing anything or failing. It ports the checks of
// FlutterManifest.createFromString (flutter_tools/lib/src/flutter_manifest.dart),
// where any validation error prints "Error detected in pubspec.yaml:" and aborts.
// Anything the YAML layer cannot represent faithfully, and anything Flutter
// would only reject lazily or through Uri.parse, counts as not quiet.
func quietFlutterManifest(path string) bool { return quietManifest(path, map[string]bool{}) }

func quietManifest(path string, active map[string]bool) bool {
	root := filepath.Dir(path)
	key, err := filepath.EvalSymlinks(root)
	if err != nil || active[key] {
		return false
	}
	active[key] = true
	defer delete(active, key)
	n, ok := readQuietManifest(path)
	if !ok || n == nil || n.IsNullScalar() {
		return ok
	}
	// Flutter 3.47 (Dart 3.13) started eagerly loading workspace members in FlutterProject._setManifest.
	if sdkver.Before(3, 13, 0) {
		return true
	}
	ws := n.ValueAt("workspace")
	return ws == nil || ws.IsNullScalar() || quietWorkspace(root, ws, active)
}

func readQuietManifest(path string) (*project.Node, bool) {
	manifestInputs.Add(path)
	b, err := os.ReadFile(path)
	if err != nil || !utf8.Valid(b) {
		return nil, false
	}
	n, warned, err := project.ParseYAMLNodeWithWarnings(string(b))
	if err != nil || warned {
		return nil, false
	}
	// _createFromYaml skips _validate for a null document.
	return n, n == nil || n.IsNullScalar() || validManifest(n)
}

// quietWorkspace checks the members FlutterProject._setManifest reads for a
// workspace: each member's pubspec and its example's, expanding globs matching
// Flutter 3.50.1's FlutterProject._resolveWorkspacePattern (skipping hidden
// directories and build/ directories).
func quietWorkspace(root string, ws *project.Node, active map[string]bool) bool {
	if ws.Kind != project.ListNode {
		return false
	}
	for _, entry := range ws.List {
		pattern, ok := entry.String()
		if !ok {
			return false
		}
		members, ok := resolveWorkspacePattern(root, pattern)
		if !ok {
			return false
		}
		for _, member := range members {
			manifest := filepath.Join(member, "pubspec.yaml")
			manifestInputs.Add(manifest)
			if !project.IsFile(manifest) {
				continue
			}
			if !quietManifest(manifest, active) {
				return false
			}
			example := filepath.Join(member, "example", "pubspec.yaml")
			manifestInputs.Add(example)
			if project.IsFile(example) {
				if _, ok := readQuietManifest(example); !ok {
					return false
				}
			}
		}
	}
	return true
}

// resolveWorkspacePattern mirrors FlutterProject._resolveWorkspacePattern
// (flutter_tools/lib/src/project.dart). Returns (nil, false) if any segment
// fails glob parsing so the caller hands off to Flutter.
func resolveWorkspacePattern(root, pattern string) ([]string, bool) {
	raw := strings.Split(strings.ReplaceAll(pattern, `\`, "/"), "/")
	var segments []string
	for _, s := range raw {
		if s != "" {
			segments = append(segments, s)
		}
	}
	if len(segments) == 0 {
		return nil, true
	}
	current := []string{root}
	for _, segment := range segments {
		if segment == "**" {
			var next []string
			visited := map[string]bool{}
			for _, dir := range current {
				if !project.IsDir(dir) {
					continue
				}
				if !visited[dir] {
					visited[dir] = true
					next = append(next, dir)
					collectWorkspaceSubdirs(dir, &next, visited)
				}
			}
			current = next
			continue
		}
		g, err := project.ParseGlob(segment)
		if err != nil {
			return nil, false
		}
		var next []string
		for _, dir := range current {
			manifestInputs.Add(dir)
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				name := e.Name()
				if (!sdkver.Before(3, 14, 0) && (strings.HasPrefix(name, ".") || name == "build")) || !g.Matches(name) {
					continue
				}
				next = append(next, filepath.Join(dir, name))
			}
		}
		current = next
	}
	return current, true
}

func collectWorkspaceSubdirs(dir string, results *[]string, visited map[string]bool) {
	manifestInputs.Add(dir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		// Flutter 3.50 (Dart 3.14) switched to _resolveWorkspacePattern, which skips hidden and build/ dirs.
		if !sdkver.Before(3, 14, 0) && (strings.HasPrefix(name, ".") || name == "build") {
			continue
		}
		sub := filepath.Join(dir, name)
		if !visited[sub] {
			visited[sub] = true
			*results = append(*results, sub)
			collectWorkspaceSubdirs(sub, results, visited)
		}
	}
}

// Mirrors _validate. A workspace's members are checked by quietWorkspace.
func validManifest(n *project.Node) bool {
	if n.Kind != project.MapNode {
		return false
	}
	for i, k := range n.Keys {
		key, ok := k.String()
		if !ok {
			return false
		}
		v := n.Vals[i]
		switch key {
		case "name":
			if _, ok := v.String(); !ok {
				return false
			}
		case "flutter":
			if !v.IsNullScalar() && !validFlutter(v) {
				return false
			}
		}
	}
	return true
}

// Mirrors _validateFlutter. "disable-swift-package-manager" always errors in
// Flutter, so it falls into the default case with every unknown key.
func validFlutter(n *project.Node) bool {
	if n.Kind != project.MapNode {
		return false
	}
	for i, k := range n.Keys {
		key, ok := k.String()
		if !ok {
			return false
		}
		v := n.Vals[i]
		valid := false
		switch key {
		case "uses-material-design":
			_, valid = v.Bool()
		case "assets":
			valid = validAssets(v)
		case "shaders":
			if sdkver.Before(3, 12, 0) {
				// Before Flutter 3.44 (Dart 3.12), shaders only accepted a list of URI strings.
				valid = validShaderStrings(v)
			} else {
				valid = validAssets(v)
			}
		case "fonts":
			valid = validFonts(v)
		case "licenses":
			valid = isStringList(v)
		case "module":
			valid = validModule(v)
		case "plugin":
			valid = validPlugin(v)
		case "generate":
			valid = true
		case "config":
			valid = validConfig(v)
		case "deferred-components":
			valid = validDeferredComponents(v)
		case "default-flavor":
			_, valid = v.String()
		}
		if !valid {
			return false
		}
	}
	return true
}

// Mirrors _parseList<String>.
func isStringList(n *project.Node) bool {
	if n.Kind != project.ListNode {
		return false
	}
	for _, e := range n.List {
		if _, ok := e.String(); !ok {
			return false
		}
	}
	return true
}

// absent is true for a missing key or an explicit null.
func absent(n *project.Node) bool { return n == nil || n.IsNullScalar() }

// Mirrors the "config" read in FlutterFeaturesConfig._isEnabledAtProjectLevel:
// a non-map throws and a non-bool feature value throws. Flutter only reads the
// features it knows, so this is stricter and hands off on unknown non-bool keys.
func validConfig(n *project.Node) bool {
	if n.IsNullScalar() {
		return true
	}
	if n.Kind != project.MapNode {
		return false
	}
	for _, v := range n.Vals {
		if _, ok := v.Bool(); !ok && !v.IsNullScalar() {
			return false
		}
	}
	return true
}

// Mirrors the pre-Flutter 3.44 shaders check in _validateFlutter and _extractAssetUris:
// shaders must be a YAML list whose entries are non-empty parseable URI strings.
func validShaderStrings(n *project.Node) bool {
	if n.Kind != project.ListNode {
		return false
	}
	for _, e := range n.List {
		s, ok := e.String()
		if !ok || s == "" {
			return false
		}
		if _, err := url.Parse(s); err != nil {
			return false
		}
	}
	return true
}

// Mirrors _validateAssets / _computeAssetsSafe.
func validAssets(n *project.Node) bool {
	if n.IsNullScalar() {
		return true
	}
	if n.Kind != project.ListNode {
		return false
	}
	for _, e := range n.List {
		if !validAssetEntry(e) {
			return false
		}
	}
	return true
}

var validAssetPlatforms = map[string]bool{"android": true, "ios": true, "web": true, "windows": true, "linux": true, "macos": true}

// Mirrors AssetsEntry.parseFromYamlSafe. Uri.Parse is approximated with
// url.Parse, which may only reject more.
func validAssetEntry(e *project.Node) bool {
	if s, ok := e.String(); ok {
		_, err := url.Parse(s)
		return s != "" && err == nil
	}
	if e.Kind != project.MapNode {
		return false
	}
	if len(e.Keys) == 0 {
		return true
	}
	if _, ok := e.ValueAt("path").String(); !ok {
		return false
	}
	if f := e.ValueAt("flavors"); !absent(f) && !isStringList(f) {
		return false
	}
	// _parsePlatformsSection
	if p := e.ValueAt("platforms"); !absent(p) {
		if !isStringList(p) {
			return false
		}
		for _, s := range p.List {
			if name, _ := s.String(); !validAssetPlatforms[name] {
				return false
			}
		}
	}
	// _parseTransformersSection and AssetTransformerEntry.tryParse
	if t := e.ValueAt("transformers"); !absent(t) {
		if t.Kind != project.ListNode {
			return false
		}
		for _, entry := range t.List {
			if entry.Kind != project.MapNode {
				return false
			}
			if pkg, _ := entry.ValueAt("package").String(); pkg == "" {
				return false
			}
			if a := entry.ValueAt("args"); !absent(a) && !isStringList(a) {
				return false
			}
		}
	}
	return true
}

// Mirrors the "fonts" case of _validateFlutter and _validateFonts.
func validFonts(n *project.Node) bool {
	if n.Kind != project.ListNode {
		return false
	}
	if len(n.List) == 0 {
		return true
	}
	if n.List[0].Kind != project.MapNode {
		return false
	}
	for _, family := range n.List {
		if !validFontFamily(family) {
			return false
		}
	}
	return true
}

func validFontFamily(family *project.Node) bool {
	if family.Kind != project.MapNode {
		return false
	}
	for _, k := range family.Keys {
		if name, _ := k.String(); name != "family" && name != "fonts" {
			return false
		}
	}
	if f := family.ValueAt("family"); !absent(f) {
		if _, ok := f.String(); !ok {
			return false
		}
	}
	files := family.ValueAt("fonts")
	if absent(files) {
		return true
	}
	if files.Kind != project.ListNode {
		return false
	}
	for _, file := range files.List {
		if file.Kind != project.MapNode {
			return false
		}
		for i, k := range file.Keys {
			name, ok := k.String()
			if !ok {
				return false
			}
			v := file.Vals[i]
			valid := false
			switch name {
			case "asset":
				_, valid = v.String()
			case "weight":
				w, ok := v.Value.(int)
				valid = ok && v.Kind == project.ScalarNode && w >= 100 && w <= 900 && w%100 == 0
			case "style":
				s, _ := v.String()
				valid = s == "normal" || s == "italic"
			}
			if !valid {
				return false
			}
		}
	}
	return true
}

// Mirrors the "module" case of _validateFlutter.
func validModule(n *project.Node) bool {
	if n.Kind != project.MapNode {
		return false
	}
	if v := n.ValueAt("androidX"); !absent(v) {
		if _, ok := v.Bool(); !ok {
			return false
		}
	}
	for _, key := range []string{"androidPackage", "iosBundleIdentifier"} {
		if v := n.ValueAt(key); !absent(v) {
			if _, ok := v.String(); !ok {
				return false
			}
		}
	}
	return true
}

// Mirrors _validateDeferredComponents. An empty list makes Flutter throw a
// RangeError on yamlList[0].
func validDeferredComponents(n *project.Node) bool {
	if n.IsNullScalar() {
		return true
	}
	if n.Kind != project.ListNode || len(n.List) == 0 || n.List[0].Kind != project.MapNode {
		return false
	}
	for _, c := range n.List {
		if c.Kind != project.MapNode {
			return false
		}
		if _, ok := c.ValueAt("name").String(); !ok {
			return false
		}
		if c.KeyAt("libraries") != nil && !isStringList(c.ValueAt("libraries")) {
			return false
		}
		if c.KeyAt("assets") != nil && !validAssets(c.ValueAt("assets")) {
			return false
		}
	}
	return true
}

// Mirrors Plugin.validatePluginYaml and _validateLegacyYaml.
func validPlugin(n *project.Node) bool {
	if n.Kind != project.MapNode {
		return false
	}
	legacyKeys := []string{"androidPackage", "iosPrefix", "pluginClass"}
	legacy := false
	for _, key := range legacyKeys {
		legacy = legacy || n.KeyAt(key) != nil
	}
	multi := n.KeyAt("platforms") != nil
	if legacy == multi {
		return false
	}
	if multi {
		return validPlatforms(n.ValueAt("platforms"))
	}
	for _, key := range legacyKeys {
		if v := n.ValueAt(key); !absent(v) {
			if _, ok := v.String(); !ok {
				return false
			}
		}
	}
	return true
}

// Mirrors Plugin._validateMultiPlatformYaml. "web" is not validated there.
func validPlatforms(p *project.Node) bool {
	if p.Kind != project.MapNode {
		return false
	}
	for _, platform := range []string{"android", "ios", "linux", "macos", "windows"} {
		if p.KeyAt(platform) == nil {
			continue
		}
		v := p.ValueAt(platform)
		if v.Kind != project.MapNode {
			return false
		}
		if v.KeyAt("default_package") != nil {
			continue
		}
		// AndroidPlugin.validate needs a package; IOSPlugin.validate and
		// MacOSPlugin.validate also accept sharedDarwinSource.
		if !validPlatform(v, platform == "android", platform == "ios" || platform == "macos") {
			return false
		}
	}
	return true
}

var pluginIdentifier = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[a-zA-Z_$][a-zA-Z0-9_$]*(\.[a-zA-Z_$][a-zA-Z0-9_$]*)*$`)
})

// Mirrors the static validate of AndroidPlugin, IOSPlugin, MacOSPlugin,
// WindowsPlugin and LinuxPlugin (platform_plugins.dart).
func validPlatform(n *project.Node, android, darwin bool) bool {
	pkg, pkgOK := n.ValueAt("package").String()
	class, classOK := n.ValueAt("pluginClass").String()
	dartClass, dartOK := n.ValueAt("dartPluginClass").String()
	ffi, _ := n.ValueAt("ffiPlugin").Bool()
	shared, _ := n.ValueAt("sharedDarwinSource").Bool()
	_, defaultOK := n.ValueAt("default_package").String()
	declared := dartOK || ffi || defaultOK || (darwin && shared)
	if android {
		declared = declared || (pkgOK && classOK)
	} else {
		declared = declared || classOK
	}
	if !declared {
		return false
	}
	// Flutter 3.47 (Dart 3.13) added native plugin identifier validation in platform_plugins.dart.
	if sdkver.Before(3, 13, 0) {
		return true
	}
	return (!android || !pkgOK || pluginIdentifier().MatchString(pkg)) &&
		(!classOK || pluginIdentifier().MatchString(class)) &&
		(!dartOK || pluginIdentifier().MatchString(dartClass))
}
