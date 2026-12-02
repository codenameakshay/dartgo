package testcli

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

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
	script := `#!/bin/sh
test ! -e build/unit_test_assets/AssetManifest.bin || exit 90
if [ "$DARTGO_ASSET_FAIL" = yes ]; then
  echo "asset probe failed" >&2
  exit 1
fi
printf fresh > build/unit_test_assets/AssetManifest.bin
exit 79
`
	if err := os.WriteFile(flutter, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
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
	if b, err := os.ReadFile(stamp); err != nil || string(b) != "same sdk" {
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
	put("app_a/build/unit_test_assets.dartgo", "key", -10)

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
	if b, err := os.ReadFile(filepath.Join(root, "build", assetsStamp)); err != nil || string(b) != "vkey" {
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
	put("build/unit_test_assets.dartgo", "vkey", 0)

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
