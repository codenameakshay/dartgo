package testcli

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

func TestAssetInputsIncludeVariantsAndMissingFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "2.0x"), 0o755); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(root, "a.png")
	variant := filepath.Join(root, "2.0x", "a.png")
	for _, path := range []string{main, variant} {
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cachedAt := time.Now().Add(time.Second)
	if assetChanged(main, cachedAt) {
		t.Fatal("unchanged variants were stale")
	}
	newer := cachedAt.Add(time.Second)
	if err := os.Chtimes(variant, newer, newer); err != nil {
		t.Fatal(err)
	}
	if !assetChanged(main, cachedAt) {
		t.Fatal("variant edit did not invalidate its main asset")
	}
	if err := os.Remove(main); err != nil {
		t.Fatal(err)
	}
	if !assetChanged(main, newer) {
		t.Fatal("deleting a declared asset did not invalidate the bundle")
	}
}

func TestAssetProbeRebuildsAndDoesNotStampAfterFailure(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "build", assetsDirName)
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(bundle, assetsManifest)
	if err := os.WriteFile(manifest, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	flutter := filepath.Join(root, "flutter")
	script := `test ! -e build/unit_test_assets/AssetManifest.bin || exit 90
if [ "$DARTGO_ASSET_FAIL" = yes ]; then
  echo "asset probe failed" >&2
  exit 1
fi
printf fresh > build/unit_test_assets/AssetManifest.bin
exit 79
`
	writeScript(t, flutter, script)
	stamp := filepath.Join(root, "build", assetsStamp)
	if err := os.WriteFile(stamp, []byte("same sdk"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	t.Setenv("DARTGO_ASSET_FAIL", "yes")
	if err := buildAssetsProbe(context.Background(), flutter, root, "same sdk", &stderr); err == nil ||
		!strings.Contains(stderr.String(), "asset probe failed") {
		t.Fatalf("failed probe was accepted: err=%v, stderr=%q", err, stderr.String())
	}
	if _, err := os.Stat(stamp); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed probe left a freshness stamp: %v", err)
	}
	if b, err := os.ReadFile(manifest); err != nil || string(b) != "stale" {
		t.Fatalf("failed probe did not restore the old manifest: %q, %v", b, err)
	}
	t.Setenv("DARTGO_ASSET_FAIL", "no")
	if err := buildAssetsProbe(context.Background(), flutter, root, "same sdk", &stderr); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(manifest); err != nil || string(b) != "fresh" {
		t.Fatalf("successful probe did not create the manifest: %q, %v", b, err)
	}
	if b, err := os.ReadFile(stamp); err != nil || string(b) != assetsStampValue(root, "same sdk") {
		t.Fatalf("successful probe did not stamp the SDK key: %q, %v", b, err)
	}
}

func TestTransitivePackagesIgnoresUnrelatedWorkspaceHook(t *testing.T) {
	ws := t.TempDir()
	put := func(rel, body string, age int) {
		p := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		at := fileTime(age)
		_ = os.Chtimes(p, at, at)
		old := fileTime(-100)
		_ = os.Chtimes(filepath.Dir(p), old, old)
	}

	// Workspace with app_a (no hooks) and app_b -> objective_c (has hook/build.dart).
	put("pubspec.lock", "", -100)
	put(".dart_tool/package_config.json", `{
		"configVersion": 2,
		"packages": [
			{"name": "app_a", "rootUri": "../app_a", "packageUri": "lib/"},
			{"name": "app_b", "rootUri": "../app_b", "packageUri": "lib/"},
			{"name": "dep_clean", "rootUri": "../dep_clean", "packageUri": "lib/"},
			{"name": "objective_c", "rootUri": "../objective_c", "packageUri": "lib/"}
		]
	}`, -100)
	put(".dart_tool/package_graph.json", `{
		"configVersion": 1,
		"roots": ["app_a", "app_b"],
		"packages": [
			{"name": "app_a", "dependencies": ["dep_clean"], "devDependencies": []},
			{"name": "app_b", "dependencies": ["objective_c"], "devDependencies": []},
			{"name": "dep_clean", "dependencies": [], "devDependencies": ["objective_c"]},
			{"name": "objective_c", "dependencies": [], "devDependencies": []}
		]
	}`, -100)
	put("app_a/pubspec.yaml", "name: app_a\ndependencies:\n  dep_clean: any\n", -100)
	put("app_b/pubspec.yaml", "name: app_b\ndependencies:\n  objective_c: any\n", -100)
	put("dep_clean/pubspec.yaml", "name: dep_clean\ndev_dependencies:\n  objective_c: any\n", -100)
	put("objective_c/pubspec.yaml", "name: objective_c\n", -100)
	put("objective_c/hook/build.dart", "void main() {}\n", -100)
	put("app_a/build/unit_test_assets/AssetManifest.bin", "m", -10)
	if err := writeAssetsStamp(filepath.Join(ws, "app_a"), "key"); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(ws, ".dart_tool", "package_config.json")
	allPkgs := packageRoots(configPath)
	if got := nativeAssetHook(allPkgs); got != "objective_c" {
		t.Fatalf("expected objective_c in full workspace, got %q", got)
	}
	closureA, ok := transitivePackages(filepath.Join(ws, "app_a"), "app_a", configPath, allPkgs)
	if !ok {
		t.Fatal("expected transitivePackages to succeed")
	}
	if got := nativeAssetHook(closureA); got != "" {
		t.Fatalf("app_a closure should not include unrelated hook package, got %q", got)
	}
	if !assetsFresh(filepath.Join(ws, "app_a"), "key", filepath.Join(ws, "cache"), filepath.Join(ws, "sdk")) {
		t.Fatal("app_a assets should be fresh despite sibling workspace hook")
	}

	// app_b DOES depend on objective_c -> hook must trigger.
	closureB, ok := transitivePackages(filepath.Join(ws, "app_b"), "app_b", configPath, allPkgs)
	if !ok || nativeAssetHook(closureB) != "objective_c" {
		t.Fatalf("app_b closure should include objective_c hook, got ok=%v hook=%q", ok, nativeAssetHook(closureB))
	}

	// Fallback without package_graph.json should walk pubspec.yaml accurately.
	if err := os.Remove(filepath.Join(ws, ".dart_tool", "package_graph.json")); err != nil {
		t.Fatal(err)
	}
	closureAFallback, ok := transitivePackages(filepath.Join(ws, "app_a"), "app_a", configPath, allPkgs)
	if !ok || nativeAssetHook(closureAFallback) != "" {
		t.Fatalf("pubspec fallback for app_a should ignore sibling hook, got ok=%v hook=%q", ok, nativeAssetHook(closureAFallback))
	}
	closureBFallback, ok := transitivePackages(filepath.Join(ws, "app_b"), "app_b", configPath, allPkgs)
	if !ok || nativeAssetHook(closureBFallback) != "objective_c" {
		t.Fatalf("pubspec fallback for app_b should detect objective_c hook, got ok=%v hook=%q", ok, nativeAssetHook(closureBFallback))
	}
}

func TestEncodeAssetManifestBinMatchesStandardMessageCodec(t *testing.T) {
	// Empty map: 0x0d 0x00.
	if got := encodeAssetManifestBin(map[string][]string{}); !bytes.Equal(got, []byte{smcMap, 0}) {
		t.Fatalf("empty manifest = %x, want 0d00", got)
	}

	// Asset with 2.0x variant must align float64 to 8 bytes.
	got := encodeAssetManifestBin(map[string][]string{
		"assets/a.png": {"assets/a.png", "assets/2.0x/a.png"},
	})
	// Decode and verify structure + 8-byte aligned float64 value.
	pos := 0
	readByte := func() byte {
		b := got[pos]
		pos++
		return b
	}
	readStr := func() string {
		if tag := readByte(); tag != smcString {
			t.Fatalf("expected string tag at %d, got %d", pos-1, tag)
		}
		n := int(readByte())
		s := string(got[pos : pos+n])
		pos += n
		return s
	}
	if readByte() != smcMap || readByte() != 1 {
		t.Fatalf("bad outer map header")
	}
	if k := readStr(); k != "assets/a.png" {
		t.Fatalf("key = %q", k)
	}
	if readByte() != smcList || readByte() != 2 {
		t.Fatalf("bad variant list header")
	}
	// Variant 0 (no dpr)
	if readByte() != smcMap || readByte() != 1 {
		t.Fatalf("bad variant 0 map header")
	}
	if readStr() != "asset" || readStr() != "assets/a.png" {
		t.Fatalf("bad variant 0 entry")
	}
	// Variant 1 (with dpr = 2.0)
	if readByte() != smcMap || readByte() != 2 {
		t.Fatalf("bad variant 1 map header")
	}
	if readStr() != "asset" || readStr() != "assets/2.0x/a.png" {
		t.Fatalf("bad variant 1 asset")
	}
	if readStr() != "dpr" {
		t.Fatalf("expected dpr key")
	}
	if readByte() != smcFloat64 {
		t.Fatalf("expected float64 tag")
	}
	if rem := pos % 8; rem != 0 {
		for range 8 - rem {
			if readByte() != 0 {
				t.Fatalf("expected zero padding before float64")
			}
		}
	}
	bits := binary.NativeEndian.Uint64(got[pos : pos+8])
	pos += 8
	if f := math.Float64frombits(bits); f != 2.0 {
		t.Fatalf("dpr = %v, want 2.0", f)
	}
	if pos != len(got) {
		t.Fatalf("trailing bytes: pos=%d len=%d", pos, len(got))
	}
}

func TestBuildAssetsNativeAndFallbacks(t *testing.T) {
	tmp := t.TempDir()
	sdk := filepath.Join(tmp, "flutter_sdk")
	root := filepath.Join(tmp, "my_app")
	dep := filepath.Join(tmp, "dep_pkg")
	write := func(p, body string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(filepath.Join(sdk, "bin/cache/artifacts/material_fonts/MaterialIcons-Regular.otf"), "MATFONT")
	write(filepath.Join(dep, "pubspec.yaml"), `name: dep_pkg
flutter:
  assets:
    - assets/icon.png
  fonts:
    - family: DepFont
      fonts:
        - asset: fonts/Dep.ttf
`)
	write(filepath.Join(dep, "assets/icon.png"), "DEPICON")
	write(filepath.Join(dep, "fonts/Dep.ttf"), "DEPFONT")
	write(filepath.Join(dep, "lib/shared.txt"), "SHARED")
	write(filepath.Join(dep, "LICENSE"), "MIT License")

	write(filepath.Join(root, "pubspec.yaml"), `name: my_app
dependencies:
  dep_pkg: any
flutter:
  uses-material-design: true
  assets:
    - assets/logo.png
    - assets/dir/
    - packages/dep_pkg/shared.txt
    - path: assets/dev_only.txt
      flavors:
        - dev
  fonts:
    - family: Custom
      fonts:
        - asset: fonts/Custom-BoldItalic.ttf
          weight: 700
          style: italic
`)
	write(filepath.Join(root, "assets/logo.png"), "LOGO1X")
	write(filepath.Join(root, "assets/2.0x/logo.png"), "LOGO2X")
	write(filepath.Join(root, "assets/dir/hello.txt"), "HELLO")
	write(filepath.Join(root, "assets/dev_only.txt"), "DEVONLY")
	write(filepath.Join(root, "fonts/Custom-BoldItalic.ttf"), "CUSTOMFONT")
	write(filepath.Join(root, "LICENSE"), "MIT License")
	write(filepath.Join(root, ".dart_tool/package_config.json"), `{
		"configVersion": 2,
		"packages": [
			{"name": "my_app", "rootUri": "../", "packageUri": "lib/"},
			{"name": "dep_pkg", "rootUri": "../../dep_pkg", "packageUri": "lib/"}
		]
	}`)

	configPath := filepath.Join(root, ".dart_tool/package_config.json")
	allPkgs := packageRoots(configPath)
	closure, ok := transitivePackages(root, "my_app", configPath, allPkgs)
	if !ok {
		t.Fatal("transitivePackages failed")
	}

	env := testrunner.Env{
		FlutterRoot: sdk,
		Version:     map[string]any{"engineRevision": "testrev"},
	}
	if err := buildAssetsNative(context.Background(), env, root, "my_app", allPkgs, closure, "vkey"); err != nil {
		t.Fatalf("buildAssetsNative failed: %v", err)
	}

	bundle := filepath.Join(root, "build", assetsDirName)
	checkFile := func(rel, want string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(bundle, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
		if string(b) != want {
			t.Fatalf("%s = %q, want %q", rel, string(b), want)
		}
	}
	checkFile("assets/logo.png", "LOGO1X")
	checkFile("assets/2.0x/logo.png", "LOGO2X")
	checkFile("assets/dir/hello.txt", "HELLO")
	checkFile("packages/dep_pkg/shared.txt", "SHARED")
	checkFile("packages/dep_pkg/assets/icon.png", "DEPICON")
	checkFile("packages/dep_pkg/fonts/Dep.ttf", "DEPFONT")
	checkFile("fonts/Custom-BoldItalic.ttf", "CUSTOMFONT")
	checkFile("fonts/MaterialIcons-Regular.otf", "MATFONT")
	checkFile(nativeAssetsManifestFile, nativeAssetsEmptyJSON)

	// Flavored asset must NOT be copied for unflavored tester builds.
	if _, err := os.Stat(filepath.Join(bundle, "assets/dev_only.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("flavored asset should not be bundled: %v", err)
	}

	// Verify FontManifest.json.
	fmBytes, err := os.ReadFile(filepath.Join(bundle, fontManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var gotFonts []map[string]any
	if err := json.Unmarshal(fmBytes, &gotFonts); err != nil {
		t.Fatal(err)
	}
	if len(gotFonts) != 3 || gotFonts[0]["family"] != "MaterialIcons" || gotFonts[1]["family"] != "Custom" || gotFonts[2]["family"] != "packages/dep_pkg/DepFont" {
		t.Fatalf("unexpected FontManifest.json: %s", fmBytes)
	}

	// Verify NOTICES.Z is valid gzip and deduplicates identical licenses across packages.
	nzBytes, err := os.ReadFile(filepath.Join(bundle, noticesZFile))
	if err != nil {
		t.Fatal(err)
	}
	gr, err := gzip.NewReader(bytes.NewReader(nzBytes))
	if err != nil {
		t.Fatalf("NOTICES.Z invalid gzip: %v", err)
	}
	decompressed, err := io.ReadAll(gr)
	if err != nil {
		t.Fatal(err)
	}
	_ = gr.Close()
	if string(decompressed) != "dep_pkg\nmy_app\n\nMIT License" {
		t.Fatalf("NOTICES.Z content = %q", string(decompressed))
	}

	// Verify stamp and assetsFresh == true.
	if b, err := os.ReadFile(filepath.Join(root, "build", assetsStamp)); err != nil || string(b) != assetsStampValue(root, "vkey") {
		t.Fatalf("stamp = %q, %v", b, err)
	}
	// Backdate input files slightly so mtime comparison against newly written manifest is unambiguous.
	old := fileTime(-10)
	for _, rel := range []string{"pubspec.yaml", "assets/logo.png", "assets/2.0x/logo.png", "assets/dir/hello.txt", "assets/dev_only.txt", "fonts/Custom-BoldItalic.ttf", ".dart_tool/package_config.json"} {
		p := filepath.Join(root, rel)
		_ = os.Chtimes(p, old, old)
		_ = os.Chtimes(filepath.Dir(p), old, old)
	}
	for _, rel := range []string{"pubspec.yaml", "assets/icon.png", "fonts/Dep.ttf", "lib/shared.txt"} {
		p := filepath.Join(dep, rel)
		_ = os.Chtimes(p, old, old)
		_ = os.Chtimes(filepath.Dir(p), old, old)
	}
	if !assetsFresh(root, "vkey", filepath.Join(tmp, "cache"), sdk) {
		t.Fatal("freshly Go-built asset bundle should be reported fresh")
	}

	// Verify transformers trigger errFallbackToProbe.
	write(filepath.Join(root, "pubspec.yaml"), `name: my_app
flutter:
  assets:
    - path: assets/logo.png
      transformers:
        - package: my_transformer
`)
	if err := buildAssetsNative(context.Background(), env, root, "my_app", allPkgs, closure, "vkey"); !errors.Is(err, errFallbackToProbe) {
		t.Fatalf("transformers should fall back to probe, got %v", err)
	}
	if _, ok := parsePubspecAssetPaths("name: my_app\nflutter:\n  assets:\n    - path: a.png\n      transformers:\n        - package: x\n"); ok {
		t.Fatal("parsePubspecAssetPaths should mark transformers as needing fallback")
	}

	// Verify transitive hook triggers errFallbackToProbe.
	write(filepath.Join(dep, "hook/build.dart"), "void main() {}\n")
	if err := buildAssetsNative(context.Background(), env, root, "my_app", allPkgs, closure, "vkey"); !errors.Is(err, errFallbackToProbe) {
		t.Fatalf("hook/build.dart should fall back to probe, got %v", err)
	}

	// Ensure manifest asset order is deterministic.
	if !reflect.DeepEqual(pubspecAssetPaths("name: x\nflutter: {assets: [a.png, b/], shaders: [s.frag]}\n"), []string{"a.png", "b/", "s.frag"}) {
		t.Fatal("flow map pubspecAssetPaths mismatch")
	}
}

func TestAssetsBuildEdgeCases(t *testing.T) {
	// symbolicPrefix must match the trailing RelativeURI even when it appears in the package name.
	a := resolvedAsset{
		RelativeURI: "img/icon.png",
		EntryPath:   "packages/img/icon.png/img/icon.png",
	}
	if got := a.symbolicPrefix(); got != "packages/img/icon.png/" {
		t.Fatalf("symbolicPrefix = %q, want %q", got, "packages/img/icon.png/")
	}
	b := resolvedAsset{
		RelativeURI: "foo",
		EntryPath:   "packages/foo/foo",
	}
	if got := b.symbolicPrefix(); got != "packages/foo/" {
		t.Fatalf("symbolicPrefix = %q, want %q", got, "packages/foo/")
	}

	// buildNoticesZ must not escape above pkg.RootURI when PackageURI is "." or "./".
	outer := t.TempDir()
	if err := os.WriteFile(filepath.Join(outer, "LICENSE"), []byte("OUTER SECRET LICENSE"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(outer, "my_pkg")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "LICENSE"), []byte("PKG LICENSE"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, pkgURI := range []string{".", "./"} {
		gzBytes, err := buildNoticesZ([]packageEntry{{Name: "my_pkg", RootURI: pkgDir, PackageURI: pkgURI}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		gr, err := gzip.NewReader(bytes.NewReader(gzBytes))
		if err != nil {
			t.Fatal(err)
		}
		text, err := io.ReadAll(gr)
		_ = gr.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(text), "OUTER SECRET LICENSE") || !strings.Contains(string(text), "PKG LICENSE") {
			t.Fatalf("PackageURI=%q escaped root: %q", pkgURI, string(text))
		}
	}

	// assetsFresh must detect edits to #include'd .glsl files not listed in pubspec.yaml.
	root := t.TempDir()
	put := func(rel, content string, offsetSec int) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		ts := fileTime(offsetSec)
		_ = os.Chtimes(p, ts, ts)
		_ = os.Chtimes(filepath.Dir(p), ts, ts)
	}
	put("pubspec.yaml", "name: shader_app\nflutter:\n  shaders:\n    - shaders/main.frag\n", -10)
	put(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"shader_app","rootUri":"../","packageUri":"lib/"}]}`, -10)
	put("shaders/common.glsl", "float f() { return 1.0; }\n", -10)
	put("shaders/main.frag", "#include \"common.glsl\"\nvoid main() {}\n", -10)
	put("build/unit_test_assets/AssetManifest.bin", "bin", 0)
	if err := writeAssetsStamp(root, "vkey"); err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(t.TempDir(), "cache")
	sdk := filepath.Join(t.TempDir(), "sdk")
	if !assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("expected shader bundle to be fresh before include edit")
	}
	put("shaders/common.glsl", "float f() { return 2.0; }\n", 10)
	if assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("expected assetsFresh to return false after editing #include'd .glsl file")
	}
}

func writeTestFiles(t *testing.T, base string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// nativeBuildApp writes tmp/app/.dart_tool/package_config.json for the app and
// the named sibling packages, then runs buildAssetsNative on tmp/app.
func nativeBuildApp(t *testing.T, tmp string, deps ...string) (string, error) {
	t.Helper()
	root := filepath.Join(tmp, "app")
	pkgs := `{"name":"app","rootUri":"../","packageUri":"lib/"}`
	for _, d := range deps {
		pkgs += `,{"name":"` + d + `","rootUri":"../../` + d + `","packageUri":"lib/"}`
	}
	writeTestFiles(t, root, map[string]string{".dart_tool/package_config.json": `{"configVersion":2,"packages":[` + pkgs + `]}`})
	config := filepath.Join(root, ".dart_tool", "package_config.json")
	all := packageRoots(config)
	closure, ok := transitivePackages(root, "app", config, all)
	if !ok {
		t.Fatal("transitivePackages failed")
	}
	env := testrunner.Env{FlutterRoot: filepath.Join(tmp, "sdk"), Version: map[string]any{"engineRevision": "r"}}
	return root, buildAssetsNative(context.Background(), env, root, "app", all, closure, "vkey")
}

func TestNativeAssetsDartUriEncodingVariantsAndOrder(t *testing.T) {
	tmp := t.TempDir()
	writeTestFiles(t, filepath.Join(tmp, "app"), map[string]string{
		"pubspec.yaml": `name: app
flutter:
  assets:
    - assets/logo (1).png
    - assets/a.png
    - assets/é.png
    - assets/z.png
  fonts:
    - family: Open
      fonts:
        - asset: fonts/Open Sans/OpenSans-Regular.ttf
`,
		"assets/logo (1).png":                  "L",
		"assets/a.png":                         "A",
		"assets/img@2x/a.png":                  "A2",
		"assets/é.png":                         "E",
		"assets/z.png":                         "Z",
		"fonts/Open Sans/OpenSans-Regular.ttf": "F",
	})
	root, err := nativeBuildApp(t, tmp)
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(root, "build", assetsDirName)
	for _, rel := range []string{"assets/logo%20(1).png", "assets/img@2x/a.png", "assets/%C3%A9.png", "fonts/Open%20Sans/OpenSans-Regular.ttf"} {
		if _, err := os.Stat(filepath.Join(bundle, rel)); err != nil {
			t.Errorf("missing bundle file %s: %v", rel, err)
		}
	}
	fonts, _ := os.ReadFile(filepath.Join(bundle, fontManifestFile))
	if !strings.Contains(string(fonts), `"asset":"fonts/Open%20Sans/OpenSans-Regular.ttf"`) {
		t.Errorf("FontManifest.json asset not URI-encoded: %s", fonts)
	}
	if dpr, ok := parseAssetScale("assets/img@2x/a.png"); !ok || dpr != 2 {
		t.Errorf("img@2x dpr = %v, %v", dpr, ok)
	}
	bin, _ := os.ReadFile(filepath.Join(bundle, assetsManifest))
	if !strings.Contains(string(bin), "img@2x/a.png") || !strings.Contains(string(bin), "dpr") {
		t.Error("AssetManifest.bin lacks the img@2x variant with a dpr")
	}
	// Sorted by encoded path: "%C3%A9" sorts before "z".
	enc := encodeAssetManifestBin(map[string][]string{"assets/z.png": {"assets/z.png"}, "assets/é.png": {"assets/é.png"}})
	if i, j := strings.Index(string(enc), "é.png"), strings.Index(string(enc), "z.png"); i < 0 || j < 0 || i > j {
		t.Errorf("é.png must precede z.png (idx %d, %d)", i, j)
	}
	if got := escapeURIPath("a b!'()*~é"); got != "a%20b!'()*~%C3%A9" {
		t.Errorf("escapeURIPath = %q", got)
	}
}

func TestNativeAssetsFallbackOnUriNormalizationAndConflicts(t *testing.T) {
	for _, entry := range []string{"assets/100%.png", "assets/a#b.png", "assets/../assets/a.png", "./assets/a.png"} {
		tmp := t.TempDir()
		writeTestFiles(t, filepath.Join(tmp, "app"), map[string]string{
			"pubspec.yaml": "name: app\nflutter:\n  assets:\n    - \"" + entry + "\"\n",
			"assets/a.png": "A",
		})
		if _, err := nativeBuildApp(t, tmp); !errors.Is(err, errFallbackToProbe) {
			t.Errorf("%q: want errFallbackToProbe, got %v", entry, err)
		}
	}

	// Root claims packages/dep/assets/a.png (dep/lib/assets/a.png) while dep
	// bundles its own assets/a.png under the same entry path.
	tmp := t.TempDir()
	writeTestFiles(t, tmp, map[string]string{
		"app/pubspec.yaml":     "name: app\ndependencies:\n  dep: any\nflutter:\n  assets:\n    - packages/dep/assets/a.png\n",
		"dep/pubspec.yaml":     "name: dep\nflutter:\n  assets:\n    - assets/a.png\n",
		"dep/assets/a.png":     "ROOT_OF_DEP",
		"dep/lib/assets/a.png": "LIB_OF_DEP",
	})
	if _, err := nativeBuildApp(t, tmp, "dep"); !errors.Is(err, errFallbackToProbe) {
		t.Fatalf("conflicting entry path: want errFallbackToProbe, got %v", err)
	}
}

func TestParseFlutterManifestFallsBackOnInvalidFontsAndKeys(t *testing.T) {
	font := func(extra string) string {
		return "name: p\nflutter:\n  fonts:\n    - family: F\n      fonts:\n        - asset: f.ttf\n" + extra
	}
	for name, src := range map[string]string{
		"weight":      font("          weight: 450\n"),
		"style":       font("          style: oblique\n"),
		"unknown key": "name: p\nflutter:\n  asets:\n    - a.png\n",
	} {
		if _, err := parseFlutterManifest(src); !errors.Is(err, errFallbackToProbe) {
			t.Errorf("%s: want errFallbackToProbe, got %v", name, err)
		}
	}
	if _, err := parseFlutterManifest(font("          weight: 700\n          style: italic\n")); err != nil {
		t.Errorf("valid font rejected: %v", err)
	}

	tmp := t.TempDir()
	writeTestFiles(t, tmp, map[string]string{
		"app/pubspec.yaml": "name: app\ndependencies:\n  dep: any\n",
		"dep/pubspec.yaml": "name: dep\nflutter:\n  fonts:\n    - family: F\n      fonts:\n        - asset: f.ttf\n          weight: 450\n",
		"dep/f.ttf":        "F",
	})
	if _, err := nativeBuildApp(t, tmp, "dep"); !errors.Is(err, errFallbackToProbe) {
		t.Fatalf("dependency font weight 450: want errFallbackToProbe, got %v", err)
	}
}

func TestAssetsFreshDetectsForeignBundleRewrite(t *testing.T) {
	tmp := t.TempDir()
	writeTestFiles(t, filepath.Join(tmp, "app"), map[string]string{
		"pubspec.yaml": "name: app\nflutter:\n  assets:\n    - assets/a.png\n",
		"assets/a.png": "A",
	})
	root, err := nativeBuildApp(t, tmp)
	if err != nil {
		t.Fatal(err)
	}
	old := fileTime(-60)
	for _, rel := range []string{"pubspec.yaml", "assets/a.png", "assets", ".dart_tool/package_config.json"} {
		_ = os.Chtimes(filepath.Join(root, rel), old, old)
	}
	cache, sdk := filepath.Join(tmp, "cache"), filepath.Join(tmp, "sdk")
	if !assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("fresh native bundle reported stale")
	}
	stamp := filepath.Join(root, "build", assetsStamp)
	if err := os.WriteFile(stamp, []byte("vkey"), 0o644); err != nil {
		t.Fatal(err)
	}
	if assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("a stamp from the pre-versioned builder must rebuild")
	}
	if err := writeAssetsStamp(root, "vkey"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", assetsDirName, assetsManifest), []byte("rewritten by another SDK"), 0o644); err != nil {
		t.Fatal(err)
	}
	if assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("a rewritten AssetManifest.bin must invalidate the stamp")
	}
}

func TestShaderIncludesResolveLikeImpellerc(t *testing.T) {
	root := t.TempDir()
	put := func(rel, body string, offsetSec int) {
		writeTestFiles(t, root, map[string]string{rel: body})
		ts := fileTime(offsetSec)
		_ = os.Chtimes(filepath.Join(root, rel), ts, ts)
		_ = os.Chtimes(filepath.Dir(filepath.Join(root, rel)), ts, ts)
	}
	put("pubspec.yaml", "name: sh\nflutter:\n  shaders:\n    - shaders/main.frag\n", -10)
	put(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"sh","rootUri":"../","packageUri":"lib/"}]}`, -10)
	put("shaders/main.frag", "#include \"lib/a.glsl\"\nvoid main() {}\n", -10)
	put("shaders/lib/a.glsl", "#include \"lib/b.glsl\"\n", -10)
	put("shaders/lib/b.glsl", "float f() { return 1.0; }\n", -10)
	put("build/unit_test_assets/AssetManifest.bin", "bin", 0)
	if err := writeAssetsStamp(root, "vkey"); err != nil {
		t.Fatal(err)
	}
	cache, sdk := filepath.Join(t.TempDir(), "cache"), filepath.Join(t.TempDir(), "sdk")
	if !assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("nested include layout must be fresh when untouched")
	}
	if _, ok := computeShaderCacheKey(root, filepath.Join(root, "shaders/main.frag"), nil); !ok {
		t.Fatal("nested include layout must be cacheable")
	}
	put("shaders/lib/b.glsl", "float f() { return 2.0; }\n", 10)
	if assetsFresh(root, "vkey", cache, sdk) {
		t.Fatal("editing shaders/lib/b.glsl must make the bundle stale")
	}
}

func TestResolveAssetInputPathsFollowsSymlinksDartAssetsAndShaders(t *testing.T) {
	tmp := t.TempDir()
	if canonical, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = canonical
	}
	root := filepath.Join(tmp, "app")
	extDir := filepath.Join(tmp, "external_shared")
	flutterRoot := filepath.Join(tmp, "flutter")

	writeTestFiles(t, extDir, map[string]string{
		"data.txt":      "hello",
		"snippet.dart":  "// dart file used as asset data\n",
		"2.0x/data.txt": "hello2x",
	})
	writeTestFiles(t, root, map[string]string{
		"pubspec.yaml":            "name: app\nflutter:\n  assets:\n    - assets/shared/\n  shaders:\n    - shaders/main.frag\n",
		"shaders/main.frag":       "#include \"inc/helper.glsl\"\nvoid main() {}\n",
		"shaders/inc/helper.glsl": "float helper() { return 1.0; }\n",
	})
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extDir, filepath.Join(root, "assets", "shared")); err != nil {
		t.Fatal(err)
	}
	impPath := impellercPath(flutterRoot)
	if err := os.MkdirAll(filepath.Dir(impPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(impPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stretchShader := filepath.Join(flutterRoot, "packages", "flutter", "lib", "src", "widgets", "shaders", "stretch_effect.frag")
	if err := os.MkdirAll(filepath.Dir(stretchShader), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stretchShader, []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	env := testrunner.Env{FlutterRoot: flutterRoot}
	files, dirs, err := resolveAssetInputPaths(env, root, "app", nil, nil)
	if err != nil {
		t.Fatalf("resolveAssetInputPaths failed: %v", err)
	}
	fileSet := map[string]bool{}
	for _, f := range files {
		fileSet[f] = true
	}
	for _, want := range []string{
		filepath.Join(root, "assets", "shared", "data.txt"),
		filepath.Join(root, "assets", "shared", "snippet.dart"),
		filepath.Join(root, "assets", "shared", "2.0x", "data.txt"),
		filepath.Join(root, "shaders", "main.frag"),
		filepath.Join(root, "shaders", "inc", "helper.glsl"),
		stretchShader,
		impPath,
	} {
		if !fileSet[want] {
			t.Errorf("missing resolved asset input %s in %v", want, files)
		}
	}
	if len(dirs) == 0 {
		t.Fatalf("expected non-empty watched asset dirs")
	}

	// Non-executable impellerc must fail just like buildAssetsNative.
	if err := os.Chmod(impPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := resolveAssetInputPaths(env, root, "app", nil, nil); err == nil && !proc.Windows {
		t.Fatalf("expected error on non-executable impellerc")
	}
	if err := os.Chmod(impPath, 0o755); err != nil {
		t.Fatal(err)
	}

	// Transformer asset construct must return error so result replay is bypassed.
	writeTestFiles(t, root, map[string]string{
		"pubspec.yaml": "name: app\nflutter:\n  assets:\n    - path: assets/shared/data.txt\n      transformers:\n        - package: my_transformer\n",
	})
	if _, _, err := resolveAssetInputPaths(env, root, "app", nil, nil); err == nil {
		t.Fatalf("expected error on asset transformer construct")
	}

	// Shader cache key and asset planner must both hash impellerc bytes and
	// <flutter/...> headers from shader_lib.
	shaderLibHeader := filepath.Join(filepath.Dir(impPath), "shader_lib", "flutter", "runtime_effect.glsl")
	if err := os.MkdirAll(filepath.Dir(shaderLibHeader), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shaderLibHeader, []byte("// v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestFiles(t, root, map[string]string{
		"pubspec.yaml":      "name: app\nflutter:\n  shaders:\n    - shaders/main.frag\n",
		"shaders/main.frag": "#include <flutter/runtime_effect.glsl>\nvoid main() {}\n",
	})
	files2, _, err := resolveAssetInputPaths(env, root, "app", nil, nil)
	if err != nil {
		t.Fatalf("resolveAssetInputPaths with <flutter/...> header failed: %v", err)
	}
	foundHeader := false
	for _, f := range files2 {
		if f == shaderLibHeader {
			foundHeader = true
		}
	}
	if !foundHeader {
		t.Fatalf("expected %s in resolved asset inputs, got %v", shaderLibHeader, files2)
	}
	k1, ok := computeShaderCacheKeyWithCompiler(root, impPath, filepath.Join(root, "shaders", "main.frag"), []string{"--iplr"})
	if !ok {
		t.Fatal("computeShaderCacheKeyWithCompiler failed")
	}
	if err := os.WriteFile(shaderLibHeader, []byte("// v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k2, ok := computeShaderCacheKeyWithCompiler(root, impPath, filepath.Join(root, "shaders", "main.frag"), []string{"--iplr"})
	if !ok || k1 == k2 {
		t.Fatalf("editing shader_lib header must change shader cache key: k1=%s k2=%s ok=%v", k1, k2, ok)
	}
	if err := os.WriteFile(impPath, []byte("#!/bin/sh\n# v2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	k3, ok := computeShaderCacheKeyWithCompiler(root, impPath, filepath.Join(root, "shaders", "main.frag"), []string{"--iplr"})
	if !ok || k2 == k3 {
		t.Fatalf("editing impellerc bytes must change shader cache key: k2=%s k3=%s ok=%v", k2, k3, ok)
	}

	// hashBundleDir detects tampering inside build/unit_test_assets.
	bdir := filepath.Join(tmp, "bundle")
	writeTestFiles(t, bdir, map[string]string{"AssetManifest.bin": "bin", "assets/a.txt": "v1"})
	d1, err := hashBundleDir(bdir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFiles(t, bdir, map[string]string{"assets/a.txt": "v2"})
	d2, err := hashBundleDir(bdir)
	if err != nil || d1 == d2 {
		t.Fatalf("tampering with bundled file must change hashBundleDir: d1=%s d2=%s err=%v", d1, d2, err)
	}

	if proc.Windows {
		return // the rest runs scripts as impellerc
	}

	// compileOrCopyShader must NOT publish into global shader cache if an
	// included header changes during compilation.
	shaderCacheDir := filepath.Join(tmp, "shader-cache")
	mutatingImp := filepath.Join(filepath.Dir(impPath), "impellerc-mut")
	mutScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nprintf '// edited during compile\\n' > %q\nprintf 'compiled' > \"$out\"\n", shaderLibHeader)
	if err := os.WriteFile(mutatingImp, []byte(mutScript), 0o755); err != nil {
		t.Fatal(err)
	}
	dstShader := filepath.Join(tmp, "out.iplr")
	if err := compileOrCopyShader(context.Background(), root, mutatingImp, shaderCacheDir, filepath.Join(root, "shaders", "main.frag"), dstShader); err != nil {
		t.Fatalf("compileOrCopyShader failed: %v", err)
	}
	if entries, err := os.ReadDir(shaderCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("raced shader compile must not publish to global shader cache, found %d entries", len(entries))
	}

	// compileOrCopyShader must NOT publish when an INTERMEDIATE symlink hop in
	// a multi-hop SDK chain (sdk/current -> selectors/active -> versions/v1) is
	// retargeted A -> B -> A during compilation.
	sdkBase := t.TempDir()
	sdkV1 := filepath.Join(sdkBase, "versions", "v1")
	sdkV2 := filepath.Join(sdkBase, "versions", "v2")
	selectorsDir := filepath.Join(sdkBase, "selectors")
	for _, s := range []string{filepath.Join(sdkV1, "bin"), filepath.Join(sdkV2, "bin"), selectorsDir} {
		if err := os.MkdirAll(s, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	activeLink := filepath.Join(selectorsDir, "active")
	if err := os.Symlink(sdkV1, activeLink); err != nil {
		t.Fatal(err)
	}
	sdkLink := filepath.Join(sdkBase, "current")
	if err := os.Symlink(activeLink, sdkLink); err != nil {
		t.Fatal(err)
	}
	sdkImp := filepath.Join(sdkLink, "bin", "impellerc")
	sdkRetargetScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nrm %q\nln -s %q %q\nrm %q\nln -s %q %q\nprintf 'compiled' > \"$out\"\n", activeLink, sdkV2, activeLink, activeLink, sdkV1, activeLink)
	if err := os.WriteFile(filepath.Join(sdkV1, "bin", "impellerc"), []byte(sdkRetargetScript), 0o755); err != nil {
		t.Fatal(err)
	}
	sdkCacheDir := t.TempDir()
	sdkOutDir := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"shaders/plain_main.frag": "void main() {}\n",
	})
	if err := compileOrCopyShader(context.Background(), root, sdkImp, sdkCacheDir, filepath.Join(root, "shaders", "plain_main.frag"), filepath.Join(sdkOutDir, "sdk_out.iplr")); err != nil {
		t.Fatalf("compileOrCopyShader multi-hop sdk symlink retarget failed: %v", err)
	}
	if entries, err := os.ReadDir(sdkCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("intermediate SDK symlink hop retarget during compile must not publish to global shader cache, found %d entries", len(entries))
	}

	// compileOrCopyShader must NOT publish when a dangling higher-priority
	// include symlink's missing target transiently appears and vanishes during
	// compilation while shaders/inc/helper.glsl was the resolved header.
	danglingTargetDir := t.TempDir()
	danglingTarget := filepath.Join(danglingTargetDir, "helper.glsl")
	danglingCacheDir := t.TempDir()
	danglingOutDir := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"shaders/dangling_main.frag": "#include \"inc/helper.glsl\"\nvoid main() {}\n",
		"shaders/inc/helper.glsl":    "float helper() { return 1.0; }\n",
	})
	shadowDir := filepath.Join(root, "inc")
	if err := os.MkdirAll(shadowDir, 0o755); err != nil {
		t.Fatal(err)
	}
	danglingLink := filepath.Join(shadowDir, "helper.glsl")
	if err := os.Symlink(danglingTarget, danglingLink); err != nil {
		t.Fatal(err)
	}
	danglingImp := filepath.Join(filepath.Dir(impPath), "impellerc-dangling")
	danglingScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nprintf 'float helper() { return 9.0; }\\n' > %q\nrm %q\nprintf 'compiled' > \"$out\"\n", danglingTarget, danglingTarget)
	if err := os.WriteFile(danglingImp, []byte(danglingScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := compileOrCopyShader(context.Background(), root, danglingImp, danglingCacheDir, filepath.Join(root, "shaders", "dangling_main.frag"), filepath.Join(danglingOutDir, "dangling_out.iplr")); err != nil {
		t.Fatalf("compileOrCopyShader dangling higher-priority symlink failed: %v", err)
	}
	if entries, err := os.ReadDir(danglingCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("transient materialization of dangling higher-priority symlink target must not publish to global shader cache, found %d entries", len(entries))
	}
	_ = os.Remove(danglingLink)

	// Dangling higher-priority symlink whose target uses ".." AFTER a symlink
	// hop (routes/active/../headers/helper.glsl where active -> sdk/v1/subdir):
	// POSIX resolves it to sdk/v1/headers/helper.glsl, NOT routes/headers.
	dotdotBase := t.TempDir()
	realSubdir := filepath.Join(dotdotBase, "sdk", "v1", "subdir")
	realHeaders := filepath.Join(dotdotBase, "sdk", "v1", "headers")
	routesDir := filepath.Join(dotdotBase, "routes")
	for _, d := range []string{realSubdir, realHeaders, routesDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(realSubdir, filepath.Join(routesDir, "active")); err != nil {
		t.Fatal(err)
	}
	rawDotDotTarget := filepath.Join(routesDir, "active") + string(filepath.Separator) + ".." + string(filepath.Separator) + "headers" + string(filepath.Separator) + "helper.glsl"
	if err := os.Symlink(rawDotDotTarget, danglingLink); err != nil {
		t.Fatal(err)
	}
	realShadowFile := filepath.Join(realHeaders, "helper.glsl")
	dotdotCacheDir := t.TempDir()
	dotdotOutDir := t.TempDir()
	dotdotImp := filepath.Join(filepath.Dir(impPath), "impellerc-dotdot")
	dotdotScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nprintf 'float helper() { return 7.0; }\\n' > %q\nrm %q\nprintf 'compiled' > \"$out\"\n", realShadowFile, realShadowFile)
	if err := os.WriteFile(dotdotImp, []byte(dotdotScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := compileOrCopyShader(context.Background(), root, dotdotImp, dotdotCacheDir, filepath.Join(root, "shaders", "dangling_main.frag"), filepath.Join(dotdotOutDir, "dotdot_out.iplr")); err != nil {
		t.Fatalf("compileOrCopyShader dotdot symlink target failed: %v", err)
	}
	if entries, err := os.ReadDir(dotdotCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("transient header after symlink/.. must not publish to global shader cache, found %d entries", len(entries))
	}
	_ = os.Remove(danglingLink)

	// Successful include lookup with ".." after a symlink hop when BOTH the
	// lexical sibling (routes/headers/helper.glsl) and the POSIX-resolved
	// target (sdk/v1/headers/helper.glsl) exist: lookup, planner, and shader
	// cache MUST hash the POSIX-resolved target (sdk/v1/headers/helper.glsl).
	lexicalHeaders := filepath.Join(routesDir, "headers")
	if err := os.MkdirAll(lexicalHeaders, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lexicalHeaders, "helper.glsl"), []byte("float helper() { return 0.0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realShadowFile, []byte("float helper() { return 1.0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(routesDir, filepath.Join(root, "routes")); err != nil {
		t.Fatal(err)
	}
	bothShader := filepath.Join(root, "shaders", "both_dotdot.frag")
	writeTestFiles(t, root, map[string]string{
		"pubspec.yaml":             "name: app\nflutter:\n  shaders:\n    - shaders/both_dotdot.frag\n",
		"shaders/both_dotdot.frag": "#include \"routes/active/../headers/helper.glsl\"\nvoid main() {}\n",
	})
	bothFiles, _, err := resolveAssetInputPaths(env, root, "app", nil, nil)
	if err != nil {
		t.Fatalf("resolveAssetInputPaths with symlink/.. failed: %v", err)
	}
	evalRealShadow, err := filepath.EvalSymlinks(realShadowFile)
	if err != nil {
		t.Fatal(err)
	}
	foundRealShadow := false
	for _, f := range bothFiles {
		if f == filepath.Clean(evalRealShadow) {
			foundRealShadow = true
		}
	}
	if !foundRealShadow {
		t.Fatalf("expected POSIX-resolved header %s in asset inputs, got %v", evalRealShadow, bothFiles)
	}
	bk1, ok := computeShaderCacheKeyWithCompiler(root, impPath, bothShader, []string{"--iplr"})
	if !ok {
		t.Fatal("computeShaderCacheKeyWithCompiler failed for symlink/.. include")
	}
	if err := os.WriteFile(realShadowFile, []byte("float helper() { return 2.0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bk2, ok := computeShaderCacheKeyWithCompiler(root, impPath, bothShader, []string{"--iplr"})
	if !ok || bk1 == bk2 {
		t.Fatalf("editing POSIX-resolved header after symlink/.. must change shader cache key: bk1=%s bk2=%s ok=%v", bk1, bk2, ok)
	}

	// Direct-plus-alias include: shader includes the real header directly first
	// and then via routes/active/../headers/helper.glsl. Retargeting
	// routes/active A -> B -> A during compilation MUST still be watched and
	// block global shader cache publication.
	altSubdir := filepath.Join(dotdotBase, "sdk", "v2", "subdir")
	altHeaders := filepath.Join(dotdotBase, "sdk", "v2", "headers")
	for _, d := range []string{altSubdir, altHeaders} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(altHeaders, "helper.glsl"), []byte("float helper() { return 99.0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dotdotBase, "sdk"), filepath.Join(root, "sdk")); err != nil {
		t.Fatal(err)
	}
	aliasShader := filepath.Join(root, "shaders", "direct_plus_alias.frag")
	writeTestFiles(t, root, map[string]string{
		"shaders/direct_plus_alias.frag": "#include \"sdk/v1/headers/helper.glsl\"\n#include \"routes/active/../headers/helper.glsl\"\nvoid main() {}\n",
	})
	activeRouteLink := filepath.Join(routesDir, "active")
	aliasCacheDir := t.TempDir()
	aliasOutDir := t.TempDir()
	aliasImp := filepath.Join(filepath.Dir(impPath), "impellerc-alias")
	aliasScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nrm %q\nln -s %q %q\nrm %q\nln -s %q %q\nprintf 'compiled' > \"$out\"\n", activeRouteLink, altSubdir, activeRouteLink, activeRouteLink, realSubdir, activeRouteLink)
	if err := os.WriteFile(aliasImp, []byte(aliasScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := compileOrCopyShader(context.Background(), root, aliasImp, aliasCacheDir, aliasShader, filepath.Join(aliasOutDir, "alias_out.iplr")); err != nil {
		t.Fatalf("compileOrCopyShader direct-plus-alias failed: %v", err)
	}
	if entries, err := os.ReadDir(aliasCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("retargeting symlink alias after direct include must not publish to global shader cache, found %d entries", len(entries))
	}
	_ = os.Remove(filepath.Join(root, "sdk"))
	_ = os.Remove(filepath.Join(root, "routes"))

	// Temporarily swapping an ordinary include directory for a symlink and
	// restoring it during compilation must ALSO prevent global shader cache writes.
	dirSwapCache := t.TempDir()
	dirSwapOut := t.TempDir()
	altIncDir := filepath.Join(tmp, "alt_inc")
	writeTestFiles(t, altIncDir, map[string]string{"helper.glsl": "float helper() { return 9.0; }\n"})
	writeTestFiles(t, root, map[string]string{
		"shaders/swap_main.frag":  "#include \"inc/helper.glsl\"\nvoid main() {}\n",
		"shaders/inc/helper.glsl": "float helper() { return 1.0; }\n",
	})
	incDir := filepath.Join(root, "shaders", "inc")
	incBak := filepath.Join(tmp, "inc_bak")
	swapImp := filepath.Join(filepath.Dir(impPath), "impellerc-dirswap")
	swapScript := fmt.Sprintf("#!/bin/sh\nset -eu\nout=\nfor a in \"$@\"; do\n  case \"$a\" in\n    --sl=*) out=\"${a#--sl=}\" ;;\n  esac\ndone\nmv %q %q\nln -s %q %q\nrm %q\nmv %q %q\nprintf 'compiled' > \"$out\"\n", incDir, incBak, altIncDir, incDir, incDir, incBak, incDir)
	if err := os.WriteFile(swapImp, []byte(swapScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := compileOrCopyShader(context.Background(), root, swapImp, dirSwapCache, filepath.Join(root, "shaders", "swap_main.frag"), filepath.Join(dirSwapOut, "swap_out.iplr")); err != nil {
		t.Fatalf("compileOrCopyShader dir swap failed: %v", err)
	}
	if entries, err := os.ReadDir(dirSwapCache); err == nil && len(entries) > 0 {
		t.Fatalf("include-dir symlink swap during compile must not publish to global shader cache, found %d entries", len(entries))
	}

	// buildAssetsNativeWithDigest computes the bundle digest from stageDir before publish.
	writeTestFiles(t, root, map[string]string{
		"pubspec.yaml": "name: app\nflutter:\n  assets:\n    - assets/shared/\n",
	})
	stagedDigest, err := buildAssetsNativeWithDigest(context.Background(), env, root, "app", nil, nil, "v1", true)
	if err != nil {
		t.Fatalf("buildAssetsNativeWithDigest failed: %v", err)
	}
	publishedDigest, err := hashBundleDir(filepath.Join(root, "build", assetsDirName))
	if err != nil {
		t.Fatal(err)
	}
	if stagedDigest == "" || stagedDigest != publishedDigest {
		t.Fatalf("staged digest %q != published digest %q", stagedDigest, publishedDigest)
	}
}

func TestStretchEffectShaderPathBefore313(t *testing.T) {
	defer sdkver.Set("3.14.4")
	root := t.TempDir()
	sdk := t.TempDir()
	writeTestFiles(t, root, map[string]string{"pubspec.yaml": "name: app\n"})
	writeTestFiles(t, sdk, map[string]string{
		"packages/flutter/lib/src/material/shaders/ink_sparkle.frag":    "ink",
		"packages/flutter/lib/src/material/shaders/stretch_effect.frag": "mat-stretch",
		"packages/flutter/lib/src/widgets/shaders/stretch_effect.frag":  "wid-stretch",
	})
	imp := impellercPath(sdk)
	if err := os.MkdirAll(filepath.Dir(imp), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imp, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := testrunner.Env{FlutterRoot: sdk}

	sdkver.Set("3.12.2")
	plan, err := planNativeAssets(env, root, "app", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantOld := filepath.Join(sdk, "packages/flutter/lib/src/material/shaders/stretch_effect.frag")
	if got := plan.jobsByEntry["shaders/stretch_effect.frag"].srcPath; got != wantOld {
		t.Fatalf("3.12.2 stretch_effect.frag = %q, want %q", got, wantOld)
	}

	sdkver.Set("3.13.7")
	plan, err = planNativeAssets(env, root, "app", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantNew := filepath.Join(sdk, "packages/flutter/lib/src/widgets/shaders/stretch_effect.frag")
	if got := plan.jobsByEntry["shaders/stretch_effect.frag"].srcPath; got != wantNew {
		t.Fatalf("3.13.7 stretch_effect.frag = %q, want %q", got, wantNew)
	}
}
