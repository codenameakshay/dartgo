package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

var ranInRE = regexp.MustCompile(`\(ran in [0-9.]+s\)`)

func init() { daemonAutoSpawn = false }

func normAnalyzeOutput(s string) string {
	return ranInRE.ReplaceAllString(s, "(ran in Xs)")
}

// setupRealAnalyzeEnv ensures tests use the real Dart SDK from DARTGO_SDK / FLUTTER_ROOT
// and an isolated temporary cache directory, skipping if no matching SDK is available.
func setupRealAnalyzeEnv(t *testing.T) (string, *analyzecache.Store) {
	t.Helper()
	env, err := testrunner.FindEnv()
	if err != nil {
		t.Skipf("no Flutter/Dart SDK: %v", err)
	}
	sdk := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk")
	if v, _ := os.ReadFile(filepath.Join(sdk, "version")); !formatcli.SupportsSDK(strings.TrimSpace(string(v))) {
		t.Skipf("Dart SDK at %s is not %s", sdk, formatcli.SupportedSDKs())
	}
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("DARTGO_NO_CACHE", "")

	store := analyzecache.OpenAt(filepath.Join(cacheDir, "dartgo", "analyze-v1"), version, sdk)
	origOpen := openAnalyzeCache
	t.Cleanup(func() { openAnalyzeCache = origOpen })
	openAnalyzeCache = func(sdkArg string) *analyzecache.Store {
		if analyzecache.Disabled() {
			return nil
		}
		return store
	}
	return sdk, store
}

func runAnalyzeCapture(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	t.Chdir(dir)
	time.Sleep(25 * time.Millisecond) // a run does not cache files written just before it
	var stdout, stderr bytes.Buffer
	code := runAnalyze(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func assertMatchesUncached(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	code, out, errOut := runAnalyzeCapture(t, dir, args...)

	prev := os.Getenv("DARTGO_NO_CACHE")
	t.Setenv("DARTGO_NO_CACHE", "1")
	uCode, uOut, uErr := runAnalyzeCapture(t, dir, args...)
	t.Setenv("DARTGO_NO_CACHE", prev)

	if code != uCode || normAnalyzeOutput(out) != normAnalyzeOutput(uOut) || normAnalyzeOutput(errOut) != normAnalyzeOutput(uErr) {
		t.Fatalf("cached vs uncached mismatch:\ncached:   exit=%d out=%q err=%q\nuncached: exit=%d out=%q err=%q",
			code, out, errOut, uCode, uOut, uErr)
	}
	return code, out, errOut
}

func writePkgConfig(t *testing.T, root string, pkgs []map[string]string) {
	t.Helper()
	cfg := map[string]any{
		"configVersion": 2,
		"packages":      pkgs,
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".dart_tool", "package_config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeCacheWholeContextAndInvalidations(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	// Create a local path dependency alongside the main package.
	ws := t.TempDir()
	localDep := filepath.Join(ws, "local_dep")
	mainPkg := filepath.Join(ws, "app")
	for rel, content := range map[string]string{
		"local_dep/pubspec.yaml":       "name: local_dep\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"local_dep/lib/dep.dart":       "int depValue() => 1;\n",
		"local_dep/lib/base_opts.yaml": "linter:\n  rules:\n    - prefer_final_locals\n",
		"app/pubspec.yaml":             "name: app\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\ndependencies:\n  local_dep:\n    path: ../local_dep\nflutter:\n  assets:\n    - assets/logo.png\n",
		"app/pubspec.lock":             "# lock v1\n",
		"app/assets/logo.png":          "png",
		"app/local_inc.yaml":           "linter:\n  rules: []\n",
		"app/analysis_options.yaml":    "include:\n  - package:local_dep/base_opts.yaml\n  - local_inc.yaml\n",
		"app/lib/main.dart":            "import 'package:local_dep/dep.dart';\nint run() {\n  final x = depValue();\n  return x;\n}\n",
		"app/lib/fix_data.yaml":        "version: 1\ntransforms: []\n",
	} {
		full := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writePkgConfig(t, mainPkg, []map[string]string{
		{"name": "app", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
		{"name": "local_dep", "rootUri": "../../local_dep", "packageUri": "lib/", "languageVersion": "3.13"},
	})

	args := []string{"--no-pub"}

	// 1. Cold miss -> writes cache.
	code, out1, err1 := assertMatchesUncached(t, mainPkg, args...)
	if code != 0 || !strings.Contains(out1, "No issues found!") || err1 != "" {
		t.Fatalf("cold run unexpected: exit=%d out=%q err=%q", code, out1, err1)
	}
	if store.Stats.ContextMisses.Load() != 1 || store.Stats.ContextHits.Load() != 0 {
		t.Fatalf("expected 1 miss / 0 hits after cold run, got %d / %d", store.Stats.ContextMisses.Load(), store.Stats.ContextHits.Load())
	}

	// 2. Warm hit -> exact match, including --write output.
	writePath := filepath.Join(t.TempDir(), "out.txt")
	code, out2, err2 := runAnalyzeCapture(t, mainPkg, "--no-pub", "--write", writePath)
	if code != 0 || normAnalyzeOutput(out2) != normAnalyzeOutput(out1) || err2 != "" {
		t.Fatalf("warm hit mismatch: exit=%d out=%q err=%q", code, out2, err2)
	}
	if store.Stats.ContextHits.Load() != 1 {
		t.Fatalf("expected ContextHits=1, got %d", store.Stats.ContextHits.Load())
	}
	if b, err := os.ReadFile(writePath); err != nil || len(b) != 0 {
		t.Fatalf("--write on clean hit: err=%v data=%q", err, string(b))
	}

	// 3. Edit .dart file keeping exact same byte length & mtime -> invalidates!
	mainDart := filepath.Join(mainPkg, "lib", "main.dart")
	origMain, _ := os.ReadFile(mainDart)
	stBefore, _ := os.Stat(mainDart)
	// Replace "final" (5 bytes) with "var  " (5 bytes) -> triggers prefer_final_locals!
	editedMain := strings.Replace(string(origMain), "final", "var  ", 1)
	if len(editedMain) != len(origMain) {
		t.Fatalf("test bug: lengths differ %d vs %d", len(editedMain), len(origMain))
	}
	if err := os.WriteFile(mainDart, []byte(editedMain), 0644); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(mainDart, stBefore.ModTime(), stBefore.ModTime())

	code, out3, err3 := assertMatchesUncached(t, mainPkg, "--no-pub", "--write", writePath)
	if code != 1 || !strings.Contains(out3, "prefer_final_locals") || !strings.Contains(err3, "1 issue found.") {
		t.Fatalf("expected prefer_final_locals after edit: exit=%d out=%q err=%q", code, out3, err3)
	}
	// Warm hit with issues AND --write!
	writePath2 := filepath.Join(t.TempDir(), "out2.txt")
	hitsBefore := store.Stats.ContextHits.Load()
	code, out3Warm, err3Warm := runAnalyzeCapture(t, mainPkg, "--no-pub", "--write", writePath2)
	if store.Stats.ContextHits.Load() != hitsBefore+1 {
		t.Fatal("expected warm hit after edited run")
	}
	if code != 1 || normAnalyzeOutput(out3Warm) != normAnalyzeOutput(out3) || normAnalyzeOutput(err3Warm) != normAnalyzeOutput(err3) {
		t.Fatalf("warm hit with issues differed: exit=%d out=%q err=%q", code, out3Warm, err3Warm)
	}
	w1, _ := os.ReadFile(writePath)
	w2, _ := os.ReadFile(writePath2)
	if string(w1) != string(w2) || !strings.Contains(string(w2), "prefer_final_locals") && !strings.Contains(string(w2), "[info]") {
		t.Fatalf("--write differed on warm hit: %q vs %q", string(w1), string(w2))
	}
	// Restore main.dart.
	_ = os.WriteFile(mainDart, origMain, 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restore, got exit=%d", code)
	}

	// 4. Add a new .dart file -> invalidates!
	extraDart := filepath.Join(mainPkg, "lib", "extra.dart")
	if err := os.WriteFile(extraDart, []byte("import 'dart:async';\nvoid g() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, outAdd, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outAdd, "unused_import") {
		t.Fatalf("expected unused_import after adding file: exit=%d out=%q", code, outAdd)
	}

	// 5. Delete the added .dart file -> invalidates!
	if err := os.Remove(extraDart); err != nil {
		t.Fatal(err)
	}
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after deleting file, got exit=%d", code)
	}

	// 6. Edit transitively included package options file -> invalidates!
	depOpts := filepath.Join(localDep, "lib", "base_opts.yaml")
	_ = os.WriteFile(mainDart, []byte(editedMain), 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 1 {
		t.Fatalf("expected prefer_final_locals before editing included opts, got %d", code)
	}
	// Disable prefer_final_locals in package:local_dep/base_opts.yaml!
	_ = os.WriteFile(depOpts, []byte("linter:\n  rules: []\n"), 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after disabling rule in included package options, got %d", code)
	}
	// Re-enable via local included options file!
	localInc := filepath.Join(mainPkg, "local_inc.yaml")
	_ = os.WriteFile(localInc, []byte("linter:\n  rules:\n    - prefer_final_locals\n"), 0644)
	code, outLocalInc, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outLocalInc, "prefer_final_locals") {
		t.Fatalf("expected prefer_final_locals after editing local_inc.yaml: exit=%d out=%q", code, outLocalInc)
	}
	// Restore clean state.
	_ = os.WriteFile(mainDart, origMain, 0644)
	_ = os.WriteFile(localInc, []byte("linter:\n  rules: []\n"), 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after options restore, got %d", code)
	}

	// 7. Edit local path dependency .dart file (change return type int -> String) -> invalidates!
	depDart := filepath.Join(localDep, "lib", "dep.dart")
	origDep, _ := os.ReadFile(depDart)
	_ = os.WriteFile(depDart, []byte("String depValue() => 'oops';\n"), 0644)
	code, outDep, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outDep, "return_of_invalid_type") {
		t.Fatalf("expected return_of_invalid_type after editing local path dep: exit=%d out=%q", code, outDep)
	}
	_ = os.WriteFile(depDart, origDep, 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restoring dep.dart, got %d", code)
	}

	// 8. Edit pubspec.yaml -> invalidates!
	pubspecPath := filepath.Join(mainPkg, "pubspec.yaml")
	origPubspec, _ := os.ReadFile(pubspecPath)
	_ = os.WriteFile(pubspecPath, append(append([]byte(nil), origPubspec...), []byte("author: legacy\n")...), 0644)
	code, outPub, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outPub, "deprecated_field") {
		t.Fatalf("expected deprecated_field after editing pubspec.yaml: exit=%d out=%q", code, outPub)
	}
	_ = os.WriteFile(pubspecPath, origPubspec, 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restoring pubspec.yaml, got %d", code)
	}

	// 9. Delete asset referenced in pubspec.yaml -> invalidates!
	assetPath := filepath.Join(mainPkg, "assets", "logo.png")
	_ = os.Remove(assetPath)
	code, outAsset, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outAsset, "asset_does_not_exist") {
		t.Fatalf("expected asset_does_not_exist after deleting asset: exit=%d out=%q", code, outAsset)
	}
	_ = os.WriteFile(assetPath, []byte("png"), 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restoring asset, got %d", code)
	}

	// 10. Edit pubspec.lock -> invalidates whole-context cache!
	missesBefore := store.Stats.ContextMisses.Load()
	_ = os.WriteFile(filepath.Join(mainPkg, "pubspec.lock"), []byte("# lock v2\n"), 0644)
	code, _, _ = runAnalyzeCapture(t, mainPkg, args...)
	if code != 0 || store.Stats.ContextMisses.Load() != missesBefore+1 {
		t.Fatalf("expected context miss after pubspec.lock edit (exit=%d, misses=%d)", code, store.Stats.ContextMisses.Load())
	}

	// 11. Edit .dart_tool/package_config.json (remove local_dep) -> invalidates!
	writePkgConfig(t, mainPkg, []map[string]string{
		{"name": "app", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
	})
	code, outPkgCfg, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outPkgCfg, "uri_does_not_exist") {
		t.Fatalf("expected uri_does_not_exist after editing package_config.json: exit=%d out=%q", code, outPkgCfg)
	}
	writePkgConfig(t, mainPkg, []map[string]string{
		{"name": "app", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
		{"name": "local_dep", "rootUri": "../../local_dep", "packageUri": "lib/", "languageVersion": "3.13"},
	})
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restoring package_config.json, got %d", code)
	}

	// 12. Edit lib/fix_data.yaml -> invalidates!
	fixDataPath := filepath.Join(mainPkg, "lib", "fix_data.yaml")
	_ = os.WriteFile(fixDataPath, []byte("version: 2\ntransforms: []\n"), 0644)
	code, outFix, _ := assertMatchesUncached(t, mainPkg, args...)
	if code != 1 || !strings.Contains(outFix, "unsupported_version") {
		t.Fatalf("expected unsupported_version after editing fix_data.yaml: exit=%d out=%q", code, outFix)
	}
	_ = os.WriteFile(fixDataPath, []byte("version: 1\ntransforms: []\n"), 0644)
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean after restoring fix_data.yaml, got %d", code)
	}

	// 13. DARTGO_NO_CACHE=1 bypasses cache completely.
	hitsBefore = store.Stats.ContextHits.Load()
	missesBefore = store.Stats.ContextMisses.Load()
	t.Setenv("DARTGO_NO_CACHE", "1")
	code, _, _ = runAnalyzeCapture(t, mainPkg, args...)
	if code != 0 || store.Stats.ContextHits.Load() != hitsBefore || store.Stats.ContextMisses.Load() != missesBefore {
		t.Fatalf("DARTGO_NO_CACHE=1 should not touch cache store")
	}
	t.Setenv("DARTGO_NO_CACHE", "")

	// 14. Corrupt cache files on disk -> recovers cleanly.
	ctxDir := filepath.Join(os.Getenv("XDG_CACHE_HOME"), "dartgo", "analyze-v1", "ctx")
	corrupted := 0
	_ = filepath.Walk(ctxDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(path, ".bin") {
			_ = os.WriteFile(path, []byte("not-a-valid-cache"), 0644)
			corrupted++
		}
		return nil
	})
	if corrupted == 0 {
		t.Fatal("expected at least one context cache file to corrupt")
	}
	code, _, _ = assertMatchesUncached(t, mainPkg, args...)
	if code != 0 {
		t.Fatalf("expected clean recovery from corrupt cache file, got exit=%d", code)
	}
}

func TestAnalyzePerLibraryIncrementalCache(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	root := t.TempDir()
	for rel, content := range map[string]string{
		"pubspec.yaml": "name: inc_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/a.dart":   "int a() => 1;\n",
		"lib/b.dart":   "int b() => 2;\n",
		"lib/c.dart":   "import 'b.dart';\nint c() => b() + 1;\n",
	} {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writePkgConfig(t, root, []map[string]string{
		{"name": "inc_pkg", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
	})

	// 1. Cold run: all 3 libraries miss and populate per-library cache.
	code, _, _ := assertMatchesUncached(t, root, "--no-pub")
	if code != 0 {
		t.Fatalf("cold run failed with exit=%d", code)
	}
	if store.Stats.LibMisses.Load() != 3 || store.Stats.LibHits.Load() != 0 {
		t.Fatalf("cold run lib stats = %d hits / %d misses, want 0 / 3", store.Stats.LibHits.Load(), store.Stats.LibMisses.Load())
	}

	// 2. Edit leaf library c.dart -> a.dart and b.dart HIT per-library cache, only c.dart misses!
	cPath := filepath.Join(root, "lib", "c.dart")
	_ = os.WriteFile(cPath, []byte("import 'b.dart';\nString c() => b();\n"), 0644)
	libHitsBefore := store.Stats.LibHits.Load()
	libMissesBefore := store.Stats.LibMisses.Load()
	code, out, _ := assertMatchesUncached(t, root, "--no-pub")
	if code != 1 || !strings.Contains(out, "return_of_invalid_type") {
		t.Fatalf("expected return_of_invalid_type on c.dart edit: exit=%d out=%q", code, out)
	}
	if gotHits, gotMisses := store.Stats.LibHits.Load()-libHitsBefore, store.Stats.LibMisses.Load()-libMissesBefore; gotHits != 2 || gotMisses != 1 {
		t.Fatalf("leaf edit lib stats = %d hits / %d misses, want 2 / 1", gotHits, gotMisses)
	}

	// 3. Edit b.dart (imported by c.dart) -> a.dart HITS, b.dart and c.dart BOTH miss!
	bPath := filepath.Join(root, "lib", "b.dart")
	_ = os.WriteFile(bPath, []byte("String b() => 'now-string';\n"), 0644)
	libHitsBefore = store.Stats.LibHits.Load()
	libMissesBefore = store.Stats.LibMisses.Load()
	code, _, _ = assertMatchesUncached(t, root, "--no-pub")
	if code != 0 {
		t.Fatalf("expected clean after b.dart returns String matching c.dart, got exit=%d", code)
	}
	if gotHits, gotMisses := store.Stats.LibHits.Load()-libHitsBefore, store.Stats.LibMisses.Load()-libMissesBefore; gotHits != 1 || gotMisses != 2 {
		t.Fatalf("dep edit lib stats = %d hits / %d misses, want 1 / 2", gotHits, gotMisses)
	}
}

func TestAnalyzePerLibraryCacheInvalidatesOnImportedFileDepPubspecEdit(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	ws := t.TempDir()
	appDir := filepath.Join(ws, "app")
	sibDir := filepath.Join(ws, "sibling")
	for rel, content := range map[string]string{
		"sibling/pubspec.yaml": "name: sibling_a\n",
		"sibling/dep.dart":     "int sibVal() => 1;\n",
		"app/pubspec.yaml":     "name: app_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"app/lib/main.dart":    "import '../../sibling/dep.dart';\nint run() => sibVal();\n",
	} {
		full := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Cold run populates per-library cache for app/lib/main.dart.
	code, _, _ := assertMatchesUncached(t, appDir, "--no-pub")
	if code != 0 {
		t.Fatalf("cold run failed with exit=%d", code)
	}

	// Mutate sibling/pubspec.yaml AND touch app/pubspec.lock (forcing a whole-context
	// miss so the per-library cache runs). main.dart MUST miss per-library cache
	// because its relative file: dep's nearest pubspec.yaml changed!
	if err := os.WriteFile(filepath.Join(sibDir, "pubspec.yaml"), []byte("name: sibling_b\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "pubspec.lock"), []byte("# bump\n"), 0644); err != nil {
		t.Fatal(err)
	}

	missesBefore := store.Stats.LibMisses.Load()
	hitsBefore := store.Stats.LibHits.Load()
	code, _, _ = assertMatchesUncached(t, appDir, "--no-pub")
	if code != 0 {
		t.Fatalf("run after sibling pubspec edit failed with exit=%d", code)
	}
	if store.Stats.LibMisses.Load() != missesBefore+1 || store.Stats.LibHits.Load() != hitsBefore {
		t.Fatalf("expected per-library cache miss on relative file: dep pubspec change (hits=%d misses=%d)",
			store.Stats.LibHits.Load()-hitsBefore, store.Stats.LibMisses.Load()-missesBefore)
	}
}

func TestAnalyzeMidRunEditDoesNotPoisonContextCache(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	root := t.TempDir()
	for rel, content := range map[string]string{
		"pubspec.yaml": "name: midrun_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/a.dart":   "int ok() => 1;\n",
	} {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	aPath := filepath.Join(root, "lib", "a.dart")

	// Inject a mid-run edit inside analyzeContext: analysis reads the old clean
	// file, then an edit introduces a compile error before SaveContext runs.
	origAnalyzeContext := analyzeContext
	injected := false
	analyzeContext = func(s *diagsSession, dr diagsRoot) (map[string]*diagsFile, error) {
		res, err := origAnalyzeContext(s, dr)
		if !injected {
			injected = true
			if werr := os.WriteFile(aPath, []byte("int ok() => 'broken';\n"), 0644); werr != nil {
				t.Errorf("mid-run edit failed: %v", werr)
			}
		}
		return res, err
	}
	defer func() { analyzeContext = origAnalyzeContext }()

	// First run observes the clean pre-edit content; SaveContextWithSnapshot MUST
	// detect the mid-run edit and refuse to cache the stale clean result under
	// the new broken file's hash.
	code, _, _ := runAnalyzeCapture(t, root, "--no-pub")
	if code != 0 {
		t.Fatalf("first run (pre-edit content) exit=%d, want 0", code)
	}
	if !injected {
		t.Fatalf("expected mid-run edit hook to execute")
	}

	// Next run MUST NOT get a stale whole-context cache hit and MUST report the error.
	ctxHitsBefore := store.Stats.ContextHits.Load()
	code, out, _ := assertMatchesUncached(t, root, "--no-pub")
	if store.Stats.ContextHits.Load() != ctxHitsBefore {
		t.Fatalf("mid-run edit poisoned whole-context cache (got spurious context hit)")
	}
	if code != 1 || !strings.Contains(out, "return_of_invalid_type") {
		t.Fatalf("expected return_of_invalid_type after mid-run edit, got exit=%d out=%q", code, out)
	}
}

func TestAnalyzePerLibraryCacheParityWithUpstreamConstAndAnnotations(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	root := t.TempDir()
	for rel, content := range map[string]string{
		"pubspec.yaml": "name: parity_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/defs.dart": `class Tag {
  const Tag(this.label, {this.count = 1});
  final String label;
  final int count;
}

const defaultList = <int>[1, 2];

class Base {
  const Base({this.x = 10, this.tags = defaultList}) : assert(x > 0);
  final int x;
  final List<int> tags;
}

@Deprecated('use modern')
int legacy([int v = 42]) => v;

@Tag('alpha', count: 3)
int tagged([Base b = const Base()]) => b.x;
`,
		"lib/use.dart": `import 'defs.dart';

int run() {
  const b = Base();
  return b.x + tagged();
}
`,
	} {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	writePkgConfig(t, root, []map[string]string{
		{"name": "parity_pkg", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.14"},
	})
	// 1. Cold run populates per-library cache for both defs.dart and use.dart.
	code, _, _ := assertMatchesUncached(t, root, "--no-pub")
	if code != 0 {
		t.Fatalf("cold run exit=%d, want 0", code)
	}

	// 2. Edit ONLY downstream use.dart so upstream defs.dart hits the per-library
	// cache (not body-resolved) while use.dart misses and exercises upstream const
	// defaults, const constructors, and annotations. Must match DARTGO_NO_CACHE=1
	// byte-for-byte on both clean and diagnostic cases.
	usePath := filepath.Join(root, "lib", "use.dart")
	if err := os.WriteFile(usePath, []byte(`import 'defs.dart';

int run() {
  const bad = Base(x: 0);
  const t = Tag('beta');
  return bad.x + t.count + legacy() + tagged();
}
`), 0644); err != nil {
		t.Fatal(err)
	}
	hitsBefore := store.Stats.LibHits.Load()
	missesBefore := store.Stats.LibMisses.Load()
	code, out, _ := assertMatchesUncached(t, root, "--no-pub")
	if code != 1 || !strings.Contains(out, "const_eval_throws_exception") {
		t.Fatalf("expected const_eval_throws_exception on downstream edit, got exit=%d out=%q", code, out)
	}
	if store.Stats.LibHits.Load()-hitsBefore != 1 || store.Stats.LibMisses.Load()-missesBefore != 1 {
		t.Fatalf("expected 1 upstream lib hit and 1 downstream lib miss, got %d / %d",
			store.Stats.LibHits.Load()-hitsBefore, store.Stats.LibMisses.Load()-missesBefore)
	}

	// 3. Also test upstream library with an invalid const default parameter value
	// hitting cache while downstream misses.
	defsPath := filepath.Join(root, "lib", "defs.dart")
	if err := os.WriteFile(defsPath, []byte(`int nonConst() => 1;
class C {
  const C([this.v = 1]);
  final int v;
}
int withBadDefault([int x = nonConst()]) => x;
`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(usePath, []byte("import 'defs.dart';\nint run() => withBadDefault();\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Populate cache for broken defs.dart + use.dart.
	_, _, _ = assertMatchesUncached(t, root, "--no-pub")

	// Edit ONLY downstream use.dart -> defs.dart hits cache, use.dart misses;
	// assertMatchesUncached checks exact parity with DARTGO_NO_CACHE=1.
	if err := os.WriteFile(usePath, []byte("import 'defs.dart';\nint run() => const C().v + withBadDefault();\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hitsBefore = store.Stats.LibHits.Load()
	missesBefore = store.Stats.LibMisses.Load()
	_, _, _ = assertMatchesUncached(t, root, "--no-pub")
	if store.Stats.LibHits.Load()-hitsBefore != 1 || store.Stats.LibMisses.Load()-missesBefore != 1 {
		t.Fatalf("expected 1 upstream lib hit and 1 downstream lib miss on bad-default parity test, got %d / %d",
			store.Stats.LibHits.Load()-hitsBefore, store.Stats.LibMisses.Load()-missesBefore)
	}
}

func TestAnalyzeMidDiscoveryFileAddDoesNotPoisonContextCache(t *testing.T) {
	_, store := setupRealAnalyzeEnv(t)

	root := t.TempDir()
	for rel, content := range map[string]string{
		"pubspec.yaml": "name: middisc_pkg\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/a.dart":   "int ok() => 1;\n",
	} {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Simulate creating an erroring lib/b.dart AFTER locateDiags listed lib/
	// but BEFORE SnapshotContext hashes lib/.
	bPath := filepath.Join(root, "lib", "b.dart")
	injected := false
	afterLocateDiagsHook = func() {
		if !injected {
			injected = true
			if err := os.WriteFile(bPath, []byte("int bad() => 'oops';\n"), 0644); err != nil {
				t.Errorf("mid-discovery write failed: %v", err)
			}
		}
	}
	defer func() { afterLocateDiagsHook = nil }()

	// First run analyzed only lib/a.dart (clean), so SnapshotContext MUST notice
	// lib/ was modified at/after discoveryStart and skip saving the context cache.
	code, _, _ := runAnalyzeCapture(t, root, "--no-pub")
	if code != 0 {
		t.Fatalf("first run (pre-b.dart discovery) exit=%d, want 0", code)
	}
	if !injected {
		t.Fatalf("expected mid-discovery hook to run")
	}

	// Next run MUST NOT get a stale context hit hiding lib/b.dart's error.
	ctxHitsBefore := store.Stats.ContextHits.Load()
	code, out, _ := assertMatchesUncached(t, root, "--no-pub")
	if store.Stats.ContextHits.Load() != ctxHitsBefore {
		t.Fatalf("mid-discovery file creation poisoned whole-context cache")
	}
	if code != 1 || !strings.Contains(out, "return_of_invalid_type") {
		t.Fatalf("expected return_of_invalid_type on lib/b.dart, got exit=%d out=%q", code, out)
	}
}
