package testrunner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitBuildVersionDefines(t *testing.T) {
	other, name, num := splitBuildVersionDefines([]string{
		"FOO=1",
		"FLUTTER_BUILD_NAME=2.3.4",
		"BAR=baz",
		"FLUTTER_BUILD_NUMBER=42",
	})
	if name != "2.3.4" || num != "42" {
		t.Fatalf("got build (%q, %q), want (2.3.4, 42)", name, num)
	}
	if strings.Join(other, ",") != "FOO=1,BAR=baz" {
		t.Fatalf("got other=%v, want [FOO=1 BAR=baz]", other)
	}
}

func writeFakeFrameworkWorkspace(t *testing.T, dir, vmServiceVer, vectorMathVer string) (env Env, projConfig, toolsConfig, mergedConfig string) {
	t.Helper()
	flutterRoot := filepath.Join(dir, "flutter")
	appVer := filepath.Join(flutterRoot, "packages", "flutter", "lib", "src", "services", "app_version.dart")
	if err := os.MkdirAll(filepath.Dir(appVer), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(appVer, []byte("const String? appBuildName = null;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	platDir := filepath.Join(flutterRoot, "plat") + string(filepath.Separator)
	if err := os.MkdirAll(platDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(platDir, "platform_strong.dill"), []byte("plat"), 0o644); err != nil {
		t.Fatal(err)
	}

	env = Env{
		FlutterRoot: flutterRoot,
		DartAOT:     filepath.Join(flutterRoot, "dartaot"),
		Frontend:    filepath.Join(flutterRoot, "frontend.snapshot"),
		PlatformDir: platDir,
		Version:     map[string]any{"frameworkRevision": "abcdef123456", "engineRevision": "123456abcdef"},
	}

	projDir := filepath.Join(dir, "proj")
	dtDir := filepath.Join(projDir, ".dart_tool")
	if err := os.MkdirAll(dtDir, 0o755); err != nil {
		t.Fatal(err)
	}
	projConfig = filepath.Join(dtDir, "package_config.json")
	pkgs := []map[string]any{
		{"name": "flutter", "rootUri": "file://" + filepath.Join(flutterRoot, "packages", "flutter") + "/", "packageUri": "lib/", "languageVersion": "3.7"},
		{"name": "flutter_test", "rootUri": "file://" + filepath.Join(flutterRoot, "packages", "flutter_test") + "/", "packageUri": "lib/", "languageVersion": "3.7"},
		{"name": "vector_math", "rootUri": "file:///pub/vector_math-" + vectorMathVer + "/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "vm_service", "rootUri": "file:///pub/vm_service-" + vmServiceVer + "/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "test_api", "rootUri": "file:///pub/test_api-0.7.14/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "stream_channel", "rootUri": "file:///pub/stream_channel-2.1.4/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "ffi", "rootUri": "file:///pub/ffi-2.1.4/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "my_app", "rootUri": "file://" + projDir + "/", "packageUri": "lib/", "languageVersion": "3.7"},
	}
	cfgBytes, _ := json.Marshal(map[string]any{"configVersion": 2, "packages": pkgs})
	if err := os.WriteFile(projConfig, cfgBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	graphBytes, _ := json.Marshal(map[string]any{
		"configVersion": 1,
		"packages": []map[string]any{
			{"name": "flutter", "dependencies": []string{"vector_math"}},
			{"name": "flutter_test", "dependencies": []string{"flutter", "test_api", "stream_channel", "vm_service"}},
			{"name": "vector_math", "dependencies": []string{}},
			{"name": "vm_service", "dependencies": []string{}},
			{"name": "test_api", "dependencies": []string{"stream_channel"}},
			{"name": "stream_channel", "dependencies": []string{}},
			{"name": "ffi", "dependencies": []string{}},
			{"name": "my_app", "dependencies": []string{"flutter", "flutter_test"}},
		},
	})
	if err := os.WriteFile(filepath.Join(dtDir, "package_graph.json"), graphBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	return env, projConfig, "", projConfig
}

func TestFrameworkSeedKeyIsolationAndFallback(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	baseDir := t.TempDir()
	envA, cfgA, _, mergedA := writeFakeFrameworkWorkspace(t, filepath.Join(baseDir, "a"), "15.4.0", "2.4.4")
	// Project B shares the exact same FlutterRoot/env and deps, differing only in FLUTTER_BUILD_NAME.
	planA := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	planB := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"FLUTTER_BUILD_NAME=2.0.0", "FLUTTER_BUILD_NUMBER=9"}, true, false)
	if planA == nil || planB == nil || planA.full == nil || planA.core == nil {
		t.Fatalf("expected non-nil full and core seed plans")
	}
	if planA.full.keyHex != planB.full.keyHex || planA.core.keyHex != planB.core.keyHex {
		t.Fatalf("FLUTTER_BUILD_NAME/NUMBER should not change seed keys: full (%s vs %s) core (%s vs %s)",
			planA.full.keyHex, planB.full.keyHex, planA.core.keyHex, planB.core.keyHex)
	}

	// Custom user --dart-define must produce a different key.
	planDef := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"API_ENV=prod"}, true, false)
	if planDef.full.keyHex == planA.full.keyHex || planDef.core.keyHex == planA.core.keyHex {
		t.Fatalf("custom --dart-define must change both full and core seed keys")
	}

	// DARTGO_NO_CACHE=1 or noCache=true disables framework seeds.
	if p := prepareFrameworkSeeds(envA, cfgA, "", mergedA, nil, true, true); p != nil {
		t.Fatalf("expected nil plan with noCache=true")
	}
	t.Setenv("DARTGO_NO_CACHE", "1")
	if p := prepareFrameworkSeeds(envA, cfgA, "", mergedA, nil, true, false); p != nil {
		t.Fatalf("expected nil plan with DARTGO_NO_CACHE=1")
	}
	t.Setenv("DARTGO_NO_CACHE", "")

	// A project with a different vm_service version (flutter_test dep, NOT flutter dep)
	// gets a different Tier 1 (full) key, but shares the exact same Tier 2 (core) key!
	envC, cfgC, _, mergedC := writeFakeFrameworkWorkspace(t, filepath.Join(baseDir, "c"), "15.2.0", "2.4.4")
	// Point envC at envA's FlutterRoot so SDK keys match.
	envC = envA
	// Rewrite flutter/flutter_test rootUris in cfgC to match envA's FlutterRoot.
	rawC, _ := os.ReadFile(cfgC)
	rewritten := strings.ReplaceAll(string(rawC), filepath.Join(baseDir, "c", "flutter"), envA.FlutterRoot)
	_ = os.WriteFile(cfgC, []byte(rewritten), 0o644)
	planC := prepareFrameworkSeeds(envC, cfgC, "", mergedC, nil, true, false)
	if planC.full.keyHex == planA.full.keyHex {
		t.Fatalf("different vm_service must produce different full seed key")
	}
	if planC.core.keyHex != planA.core.keyHex {
		t.Fatalf("different vm_service should still share core (flutter-only) seed key: %s vs %s",
			planC.core.keyHex, planA.core.keyHex)
	}

	// Populate only Tier 2 (core) and verify planC falls back cleanly to Tier 2.
	if err := os.MkdirAll(filepath.Dir(planA.core.dillPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(planA.core.dillPath, []byte("core-dill"), 0o644); err != nil {
		t.Fatal(err)
	}
	metaCore, _ := json.Marshal(frameworkSeedMeta{
		Schema:    frameworkSeedSchemaVersion,
		Key:       planA.core.keyHex,
		BuildName: "1.0.0",
	})
	if err := os.WriteFile(planA.core.metaPath, metaCore, 0o644); err != nil {
		t.Fatal(err)
	}
	hit, ok := planC.lookup()
	if !ok || hit.spec.tier != "core" {
		t.Fatalf("expected fallback to core tier, got ok=%v tier=%q", ok, hit.spec.tier)
	}
	// planC has buildName="" while seed had buildName="1.0.0" -> must request app_version.dart refresh.
	if uri := planC.appVersionRefreshURI(hit); !strings.HasSuffix(uri, "/app_version.dart") {
		t.Fatalf("expected app_version.dart refresh URI, got %q", uri)
	}
	// planA has matching buildName="1.0.0" and buildNumber="" -> no refresh needed!
	if uri := planA.appVersionRefreshURI(hit); uri != "" {
		t.Fatalf("expected no refresh when build version matches, got %q", uri)
	}
}

func TestFrameworkSeedEmitAndAppVersionRefresh(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	baseDir := t.TempDir()
	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, baseDir, "15.4.0", "2.4.4")

	// Create a fake dartaotruntime shell script that logs args and stdin commands,
	// and produces valid dill outputs for compile and recompile commands.
	logFile := filepath.Join(baseDir, "fe.log")
	fakeDart := filepath.Join(baseDir, "fake_dart.sh")
	script := `#!/bin/sh
out=""
init=""
for a in "$@"; do
  case "$prev" in
    --output-dill) out="$a" ;;
    --initialize-from-dill) init="$a" ;;
  esac
  prev="$a"
done
printf 'START init=%s\n' "$init" >> "$FE_LOG"
while IFS= read -r line; do
  case "$line" in
    compile\ *)
      src="${line#compile }"
      printf 'CMD compile %s\n' "$src" >> "$FE_LOG"
      printf 'dill:%s' "$src" > "$out"
      printf 'result k0\nk0\n+%s\nk0 %s 0\n' "$src" "$out"
      ;;
    recompile\ *)
      rest="${line#recompile }"
      src="${rest%% *}"
      key="${rest##* }"
      inv=""
      while IFS= read -r iline; do
        [ "$iline" = "$key" ] && break
        inv="$inv $iline"
      done
      printf 'CMD recompile %s inv=%s\n' "$src" "$inv" >> "$FE_LOG"
      printf 'dill:%s:inv:%s' "$src" "$inv" > "$out"
      printf 'result %s\n%s\n+%s\n%s %s 0\n' "$key" "$key" "$src" "$key" "$out"
      ;;
    quit)
      exit 0
      ;;
  esac
done
`
	if err := os.WriteFile(fakeDart, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	env.DartAOT = fakeDart
	t.Setenv("FE_LOG", logFile)

	// Run 1: compile child0 cold, then emitMissing populates both full and core seeds.
	work1 := filepath.Join(baseDir, "work1")
	_ = os.MkdirAll(work1, 0o755)
	child1 := filepath.Join(work1, "child0.dart")
	_ = os.WriteFile(child1, []byte("void main() {}\n"), 0o644)
	plan1 := prepareFrameworkSeeds(env, cfg, "", merged, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)

	rc1 := newResidentCompiler(env, work1, merged, filepath.Join(work1, "resident.dill"), []string{"FLUTTER_BUILD_NAME=1.0.0"}, true)
	defer rc1.close()
	out1 := filepath.Join(work1, "child0.dill")
	if _, err := rc1.compile(context.Background(), child1, out1, ""); err != nil {
		t.Fatalf("run 1 compile failed: %v", err)
	}
	plan1.emitMissing(context.Background(), rc1, work1)

	// Both full and core seeds should now exist on disk.
	if hit, ok := plan1.lookup(); !ok || hit.spec.tier != "full" {
		t.Fatalf("expected full seed after emitMissing, got ok=%v tier=%q", ok, hit.spec.tier)
	}
	if _, ok := plan1.readHit(plan1.core); !ok {
		t.Fatalf("expected core seed after emitMissing")
	}

	// Run 2: different FLUTTER_BUILD_NAME -> hits full seed AND invalidates app_version.dart.
	work2 := filepath.Join(baseDir, "work2")
	_ = os.MkdirAll(work2, 0o755)
	child2 := filepath.Join(work2, "child0.dart")
	_ = os.WriteFile(child2, []byte("void main() {}\n"), 0o644)
	plan2 := prepareFrameworkSeeds(env, cfg, "", merged, []string{"FLUTTER_BUILD_NAME=2.0.0"}, true, false)
	hit2, ok := plan2.lookup()
	if !ok || hit2.spec.tier != "full" {
		t.Fatalf("expected full seed hit on run 2")
	}
	rc2 := newResidentCompiler(env, work2, merged, filepath.Join(work2, "resident.dill"), []string{"FLUTTER_BUILD_NAME=2.0.0"}, true)
	defer rc2.close()
	out2 := filepath.Join(work2, "child0.dill")
	if _, err := rc2.compile(context.Background(), child2, out2, hit2.spec.dillPath); err != nil {
		t.Fatalf("run 2 seeded compile failed: %v", err)
	}
	appVerURI := plan2.appVersionRefreshURI(hit2)
	if appVerURI == "" {
		t.Fatalf("expected appVersionRefreshURI for differing buildName")
	}
	if _, err := rc2.recompileInvalidating(context.Background(), child2, out2, []string{appVerURI}); err != nil {
		t.Fatalf("run 2 app_version recompile failed: %v", err)
	}

	logBytes, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	logText := string(logBytes)
	if !strings.Contains(logText, "START init="+hit2.spec.dillPath) {
		t.Fatalf("expected run 2 to initialize from framework seed; log:\n%s", logText)
	}
	if !strings.Contains(logText, "app_version.dart") {
		t.Fatalf("expected run 2 to invalidate app_version.dart; log:\n%s", logText)
	}
}

func TestEstimateColdWeightPrioritizesGoldenAndDirLoops(t *testing.T) {
	plain := estimateColdWeight("void main() { test('a', () {}); }", 5000)
	golden := estimateColdWeight("void main() { testWidgets('g', (t) async { await expectLater(f, matchesGoldenFile('g.png')); }); }", 800)
	dirLoop := estimateColdWeight("void main() { for (var f in Directory('assets').listSync(recursive: true)) { test('x', () {}); } }", 1200)

	if !(golden > plain) {
		t.Fatalf("expected golden weight (%v) > plain weight (%v)", golden, plain)
	}
	if !(dirLoop > plain) {
		t.Fatalf("expected dirLoop weight (%v) > plain weight (%v)", dirLoop, plain)
	}

	// Weights() uses EstimatedWeight on cold runs, and exact timings when known.
	files := []TestFile{
		{Path: "plain_test.dart", Size: 5000, EstimatedWeight: plain},
		{Path: "dir_test.dart", Size: 1200, EstimatedWeight: dirLoop},
	}
	coldItems := Weights(files, map[string]float64{})
	if coldItems[1].Weight <= coldItems[0].Weight {
		t.Fatalf("cold Weights() should rank dir_test above plain_test: %+v", coldItems)
	}
	warmItems := Weights(files, map[string]float64{"plain_test.dart": 10.0, "dir_test.dart": 0.5})
	if warmItems[0].Weight != 10.0 || warmItems[1].Weight != 0.5 {
		t.Fatalf("warm Weights() must use exact timings: %+v", warmItems)
	}
}
