//go:build unix

package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
		{"name": "vector_math", "rootUri": "file:///home/.pub-cache/hosted/pub.dev/vector_math-" + vectorMathVer + "/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "vm_service", "rootUri": "file:///home/.pub-cache/hosted/pub.dev/vm_service-" + vmServiceVer + "/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "test_api", "rootUri": "file:///home/.pub-cache/hosted/pub.dev/test_api-0.7.14/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "stream_channel", "rootUri": "file:///home/.pub-cache/hosted/pub.dev/stream_channel-2.1.4/", "packageUri": "lib/", "languageVersion": "3.0"},
		{"name": "ffi", "rootUri": "file:///home/.pub-cache/hosted/pub.dev/ffi-2.1.4/", "packageUri": "lib/", "languageVersion": "3.0"},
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
	planA := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	planB := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"FLUTTER_BUILD_NAME=2.0.0", "FLUTTER_BUILD_NUMBER=9"}, true, false)
	planA2 := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	if planA == nil || planB == nil || planA2 == nil || planA.full == nil || planA.core == nil {
		t.Fatalf("expected non-nil full and core seed plans")
	}
	if planA.full.keyHex == planB.full.keyHex || planA.core.keyHex == planB.core.keyHex {
		t.Fatalf("FLUTTER_BUILD_NAME/NUMBER must isolate seed keys so const build version values never leak: full (%s vs %s) core (%s vs %s)",
			planA.full.keyHex, planB.full.keyHex, planA.core.keyHex, planB.core.keyHex)
	}
	if planA.full.keyHex != planA2.full.keyHex || planA.core.keyHex != planA2.core.keyHex {
		t.Fatalf("identical defines must produce identical seed keys")
	}

	// Custom user --dart-define must produce a different key.
	planDef := prepareFrameworkSeeds(envA, cfgA, "", mergedA, []string{"API_ENV=prod"}, true, false)
	if planDef.full.keyHex == planA.full.keyHex || planDef.core.keyHex == planA.core.keyHex {
		t.Fatalf("custom --dart-define must change both full and core seed keys")
	}

	// DARTGO_NO_CACHE=1, DARTGO_NO_CACHE=true, or noCache=true disables framework seeds.
	if p := prepareFrameworkSeeds(envA, cfgA, "", mergedA, nil, true, true); p != nil {
		t.Fatalf("expected nil plan with noCache=true")
	}
	for _, val := range []string{"1", "true", "TRUE"} {
		t.Setenv("DARTGO_NO_CACHE", val)
		if p := prepareFrameworkSeeds(envA, cfgA, "", mergedA, nil, true, false); p != nil {
			t.Fatalf("expected nil plan with DARTGO_NO_CACHE=%s", val)
		}
	}
	t.Setenv("DARTGO_NO_CACHE", "")

	// A project with a different vm_service version (flutter_test dep, NOT flutter dep)
	// gets a different Tier 1 (full) key, but shares the exact same Tier 2 (core) key!
	envC, cfgC, _, mergedC := writeFakeFrameworkWorkspace(t, filepath.Join(baseDir, "c"), "15.2.0", "2.4.4")
	envC = envA
	rawC, _ := os.ReadFile(cfgC)
	rewritten := strings.ReplaceAll(string(rawC), filepath.Join(baseDir, "c", "flutter"), envA.FlutterRoot)
	_ = os.WriteFile(cfgC, []byte(rewritten), 0o644)
	planC := prepareFrameworkSeeds(envC, cfgC, "", mergedC, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	if planC.full.keyHex == planA.full.keyHex {
		t.Fatalf("different vm_service must produce different full seed key")
	}
	if planC.core.keyHex != planA.core.keyHex {
		t.Fatalf("different vm_service should still share core (flutter-only) seed key: %s vs %s",
			planC.core.keyHex, planA.core.keyHex)
	}

	// Populate only Tier 2 (core) with content-addressed DillFile and verify fallback.
	if err := os.MkdirAll(planA.core.cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dillFile := "fw-core-" + planA.core.keyHex[:16] + "-deadbeefcafe.dill"
	if err := os.WriteFile(filepath.Join(planA.core.cacheDir, dillFile), []byte("core-dill"), 0o644); err != nil {
		t.Fatal(err)
	}
	metaCore, _ := json.Marshal(frameworkSeedMeta{
		Schema:   frameworkSeedSchemaVersion,
		Key:      planA.core.keyHex,
		DillFile: dillFile,
	})
	if err := os.WriteFile(planA.core.metaPath, metaCore, 0o644); err != nil {
		t.Fatal(err)
	}
	hit, ok := planC.lookup()
	if !ok || hit.spec.tier != "core" || filepath.Base(hit.dillPath) != dillFile {
		t.Fatalf("expected fallback to core tier (%s), got ok=%v tier=%q dill=%q", dillFile, ok, hit.spec.tier, hit.dillPath)
	}
	// Differing FLUTTER_BUILD_NAME (planB) must NOT hit planA's seed.
	if _, ok := planB.lookup(); ok {
		t.Fatalf("expected differing FLUTTER_BUILD_NAME to miss seed cache")
	}

	// Reject path traversal in DillFile.
	badMeta, _ := json.Marshal(frameworkSeedMeta{
		Schema:   frameworkSeedSchemaVersion,
		Key:      planA.core.keyHex,
		DillFile: "../escape.dill",
	})
	if err := os.WriteFile(planA.core.metaPath, badMeta, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := planC.lookup(); ok {
		t.Fatalf("expected path traversal DillFile to be rejected")
	}
}

func TestFrameworkSeedDeclinesLocalPathOverride(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	baseDir := t.TempDir()
	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, baseDir, "15.4.0", "2.4.4")

	// Override vm_service (in flutter_test closure, NOT flutter core) with a local path: dep.
	raw, _ := os.ReadFile(cfg)
	overriddenVM := strings.ReplaceAll(string(raw),
		"file:///home/.pub-cache/hosted/pub.dev/vm_service-15.4.0/",
		"file:///workspace/local_overrides/vm_service/")
	_ = os.WriteFile(cfg, []byte(overriddenVM), 0o644)

	plan := prepareFrameworkSeeds(env, cfg, "", merged, nil, true, false)
	if plan == nil {
		t.Fatalf("expected core tier to remain eligible when only vm_service is overridden")
	}
	if plan.full != nil {
		t.Fatalf("full tier must be declined when flutter_test closure has a local path override")
	}
	if plan.core == nil {
		t.Fatalf("core tier should stay available when flutter closure is immutable")
	}

	// Override vector_math (in flutter core closure) with a local path: dep -> BOTH tiers declined!
	overriddenVec := strings.ReplaceAll(overriddenVM,
		"file:///home/.pub-cache/hosted/pub.dev/vector_math-2.4.4/",
		"file:///workspace/local_overrides/vector_math/")
	_ = os.WriteFile(cfg, []byte(overriddenVec), 0o644)
	if p := prepareFrameworkSeeds(env, cfg, "", merged, nil, true, false); p != nil {
		t.Fatalf("both tiers must be declined when flutter core closure has a local path override")
	}
}

func TestFrameworkSeedEmitCoreWhenFullIsNil(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	baseDir := t.TempDir()
	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, baseDir, "15.4.0", "2.4.4")
	// Force full == nil by overriding vm_service to a local path while keeping flutter core immutable.
	raw, _ := os.ReadFile(cfg)
	_ = os.WriteFile(cfg, []byte(strings.ReplaceAll(string(raw),
		"file:///home/.pub-cache/hosted/pub.dev/vm_service-15.4.0/",
		"file:///workspace/local/vm_service/")), 0o644)

	fakeDart := filepath.Join(baseDir, "fake_dart.sh")
	script := `#!/bin/sh
out=""
for a in "$@"; do
  [ "$prev" = "--output-dill" ] && out="$a"
  prev="$a"
done
while IFS= read -r line; do
  case "$line" in
    compile\ *)
      src="${line#compile }"
      printf 'dill:%s' "$src" > "$out"
      printf 'result k0\nk0\n+%s\nk0 %s 0\n' "$src" "$out"
      ;;
    recompile\ *)
      rest="${line#recompile }"
      src="${rest%% *}"
      key="${rest##* }"
      while IFS= read -r iline; do [ "$iline" = "$key" ] && break; done
      printf 'dill:%s' "$src" > "$out"
      printf 'result %s\n%s\n+%s\n%s %s 0\n' "$key" "$key" "$src" "$key" "$out"
      ;;
    quit) exit 0 ;;
  esac
done
`
	if err := os.WriteFile(fakeDart, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	env.DartAOT = fakeDart

	plan := prepareFrameworkSeeds(env, cfg, "", merged, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	if plan == nil || plan.full != nil || plan.core == nil {
		t.Fatalf("expected full==nil && core!=nil, got %+v", plan)
	}
	work := filepath.Join(baseDir, "work")
	_ = os.MkdirAll(work, 0o755)
	child := filepath.Join(work, "child0.dart")
	_ = os.WriteFile(child, []byte("void main() {}\n"), 0o644)
	rc := newResidentCompiler(env, work, merged, filepath.Join(work, "resident.dill"), nil, true)
	defer rc.close()
	if _, err := rc.compile(context.Background(), child, filepath.Join(work, "child0.dill"), ""); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	plan.emitMissing(context.Background(), rc, work)

	hit, ok := plan.lookup()
	if !ok || hit.spec.tier != "core" {
		t.Fatalf("emitMissing must still emit core tier when full is nil, got ok=%v tier=%q", ok, hit.spec.tier)
	}
}

func TestFrameworkSeedEmitAndAppVersionRefresh(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	baseDir := t.TempDir()
	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, baseDir, "15.4.0", "2.4.4")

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

	if hit, ok := plan1.lookup(); !ok || hit.spec.tier != "full" {
		t.Fatalf("expected full seed after emitMissing, got ok=%v tier=%q", ok, hit.spec.tier)
	}
	if _, ok := plan1.readHit(plan1.core); !ok {
		t.Fatalf("expected core seed after emitMissing")
	}

	// Run 2a: different FLUTTER_BUILD_NAME must NOT reuse Run 1's seed.
	planDiff := prepareFrameworkSeeds(env, cfg, "", merged, []string{"FLUTTER_BUILD_NAME=2.0.0"}, true, false)
	if _, ok := planDiff.lookup(); ok {
		t.Fatalf("expected differing FLUTTER_BUILD_NAME to miss Run 1 seed")
	}

	// Run 2b: matching FLUTTER_BUILD_NAME hits full seed cleanly.
	work2 := filepath.Join(baseDir, "work2")
	_ = os.MkdirAll(work2, 0o755)
	child2 := filepath.Join(work2, "child0.dart")
	_ = os.WriteFile(child2, []byte("void main() {}\n"), 0o644)
	plan2 := prepareFrameworkSeeds(env, cfg, "", merged, []string{"FLUTTER_BUILD_NAME=1.0.0"}, true, false)
	hit2, ok := plan2.lookup()
	if !ok || hit2.spec.tier != "full" {
		t.Fatalf("expected full seed hit on run 2 with matching buildName")
	}
	rc2 := newResidentCompiler(env, work2, merged, filepath.Join(work2, "resident.dill"), []string{"FLUTTER_BUILD_NAME=1.0.0"}, true)
	defer rc2.close()
	out2 := filepath.Join(work2, "child0.dill")
	if _, err := rc2.compile(context.Background(), child2, out2, hit2.dillPath); err != nil {
		t.Fatalf("run 2 seeded compile failed: %v", err)
	}

	logBytes, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	logText := string(logBytes)
	if !strings.Contains(logText, "START init="+hit2.dillPath) {
		t.Fatalf("expected run 2 to initialize from framework seed; log:\n%s", logText)
	}

	// Verify hashFileHexCtx aborts immediately on a canceled context.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := hashFileHexCtx(canceledCtx, hit2.dillPath); err == nil {
		t.Fatalf("expected hashFileHexCtx to fail on canceled context")
	}
}

func TestNoCacheBypassesChunkRootAndErrorCaches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
		"b_test.dart": "// BROKEN\nvoid main() {}\n",
	})
	run := func(noCache bool) {
		t.Helper()
		var out, errOut bytes.Buffer
		_, err := Run(context.Background(), Options{
			Root:      fx.root,
			Jobs:      1,
			ChunkSize: 1,
			NoCache:   noCache,
			Out:       &out,
			Err:       &errOut,
			Reporter:  "expanded",
		})
		if err != nil {
			t.Fatalf("Run(noCache=%v) error: %v", noCache, err)
		}
	}

	// Run 1 with caching populates root.dill, chunk0 dill, and chunk1 error cache.
	run(false)
	afterFresh := fx.compileCalls(t)
	if afterFresh < 2 {
		t.Fatalf("expected >= 2 frontend spawns on fresh run (root + resident), got %d", afterFresh)
	}

	// Run 2 with caching enabled should hit all caches (0 frontend spawns).
	run(false)
	if got := fx.compileCalls(t); got != afterFresh {
		t.Fatalf("warm cached run spawned frontend again: %d vs %d", got, afterFresh)
	}

	// Run 3 with NoCache: true must bypass ALL caches (root + chunk0 + chunk1).
	run(true)
	afterNoCache := fx.compileCalls(t)
	if afterNoCache-afterFresh < 2 {
		t.Fatalf("NoCache=true must bypass root, chunk, and error caches: got %d new spawns, want >= 2", afterNoCache-afterFresh)
	}

	// Run 4 with DARTGO_NO_CACHE=true must also bypass ALL caches.
	t.Setenv("DARTGO_NO_CACHE", "true")
	run(false)
	afterEnvNoCache := fx.compileCalls(t)
	if afterEnvNoCache-afterNoCache < 2 {
		t.Fatalf("DARTGO_NO_CACHE=true must bypass root, chunk, and error caches: got %d new spawns, want >= 2", afterEnvNoCache-afterNoCache)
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

func TestUniqueWorkDillIsPrivateAndCleansUpSidecars(t *testing.T) {
	dir := t.TempDir()
	p1, c1 := uniqueWorkDill(dir, ".resident")
	p2, c2 := uniqueWorkDill(dir, ".resident")
	defer c1()
	defer c2()
	if p1 == p2 {
		t.Fatalf("expected distinct work dill paths, both were %s", p1)
	}
	for _, extra := range []string{p1 + ".incremental.dill", p1 + ".seed.dill"} {
		if err := os.WriteFile(extra, []byte("sidecar"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c1()
	for _, gone := range []string{p1, p1 + ".incremental.dill", p1 + ".seed.dill"} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed by cleanup, err=%v", gone, err)
		}
	}
	if _, err := os.Stat(p2); err != nil {
		t.Fatalf("cleanup of p1 must not touch p2 (%s): %v", p2, err)
	}
}

func TestCopyFileAtomicCtxAndMoveDillCtxRespectCancellation(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.dill")
	payload := bytes.Repeat([]byte("abcd"), 128<<10) // 512 KiB (> 1 chunk)
	if err := os.WriteFile(src, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	dstCopy := filepath.Join(dir, "copy.dill")
	if err := copyFileAtomicCtx(canceled, src, dstCopy); err == nil {
		t.Fatalf("expected copyFileAtomicCtx to fail on canceled context")
	}
	if _, err := os.Stat(dstCopy); !os.IsNotExist(err) {
		t.Fatalf("expected no dstCopy on canceled copy, err=%v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".dill-tmp-") {
			t.Fatalf("leaked temp file after canceled copy: %s", e.Name())
		}
	}

	dstMove := filepath.Join(dir, "move.dill")
	if err := moveDillCtx(canceled, src, dstMove); err == nil {
		t.Fatalf("expected moveDillCtx to fail on canceled context")
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("canceled moveDillCtx should leave src intact: %v", err)
	}

	if err := copyFileAtomicCtx(context.Background(), src, dstCopy); err != nil {
		t.Fatalf("copyFileAtomicCtx active context failed: %v", err)
	}
	got, err := os.ReadFile(dstCopy)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("copied payload mismatch: got %d bytes, want %d", len(got), len(payload))
	}

	if err := moveDillCtx(context.Background(), src, dstMove); err != nil {
		t.Fatalf("moveDillCtx active context failed: %v", err)
	}
	if _, err := os.Stat(dstMove); err != nil {
		t.Fatalf("expected dstMove after moveDillCtx: %v", err)
	}
}

type cancelAfterFirstChunkReader struct {
	cancel context.CancelFunc
	reads  int
}

func (r *cancelAfterFirstChunkReader) Read(p []byte) (int, error) {
	r.reads++
	for i := range p {
		p[i] = 'x'
	}
	if r.reads == 1 {
		r.cancel()
		return len(p), nil
	}
	if r.reads >= 4 {
		return 0, io.EOF
	}
	return len(p), nil
}

func TestCopyReaderAtomicCtxCancelsAfterFirstChunk(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rd := &cancelAfterFirstChunkReader{cancel: cancel}
	dst := filepath.Join(dir, "mid-cancel.dill")
	err := copyReaderAtomicCtx(ctx, rd, dst)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if rd.reads != 1 {
		t.Fatalf("expected copy loop to stop after 1 chunk upon cancel, got %d reads", rd.reads)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("expected no dst file after mid-copy cancel, err=%v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".dill-tmp-") {
			t.Fatalf("leaked temp file after mid-copy cancel: %s", e.Name())
		}
	}
}

func TestPrepareSourcesPreservesActiveWorkDir(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
	})

	genDir := GeneratedDir(fx.root)
	activeRunDir := filepath.Join(genDir, workDirName, "run-active")
	staleRunDir := filepath.Join(genDir, workDirName, "run-stale")
	for _, d := range []string{activeRunDir, staleRunDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	activeArtifact := filepath.Join(activeRunDir, ".resident-123.dill")
	if err := os.WriteFile(activeArtifact, []byte("in-flight"), 0o644); err != nil {
		t.Fatal(err)
	}
	staleArtifact := filepath.Join(staleRunDir, ".resident-old.dill")
	if err := os.WriteFile(staleArtifact, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-3 * time.Hour)
	if err := os.Chtimes(staleRunDir, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	topStale := filepath.Join(genDir, "stray.dill")
	if err := os.WriteFile(topStale, []byte("stray"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if _, err := Run(context.Background(), Options{
		Root:     fx.root,
		Jobs:     1,
		Out:      &out,
		Err:      &errOut,
		Reporter: "expanded",
	}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if _, err := os.Stat(activeArtifact); err != nil {
		t.Fatalf("concurrent run startup sweep deleted active work artifact: %v", err)
	}
	if _, err := os.Stat(staleArtifact); err != nil {
		t.Fatalf("concurrent run startup sweep must not prune work directories by mtime: %v", err)
	}
	if _, err := os.Stat(topStale); !os.IsNotExist(err) {
		t.Fatalf("expected top-level stray file to be swept, err=%v", err)
	}
}

func TestFrameworkSeedDeclinesMissingFlutterVersion(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, t.TempDir(), "15.4.0", "2.4.4")
	env.Version = nil
	if plan := prepareFrameworkSeeds(env, cfg, "", merged, nil, true, false); plan != nil {
		t.Fatalf("expected nil framework seed plan when flutter.version.json metadata is absent, got %+v", plan)
	}
}

func TestCompileAndFrameworkSeedKeysIsolateAcrossSDKChanges(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	base := t.TempDir()
	env, cfg, _, merged := writeFakeFrameworkWorkspace(t, base, "15.4.0", "2.4.4")
	sdkVerPath := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk", "version")
	engineVerPath := filepath.Join(env.FlutterRoot, "bin", "internal", "engine.version")
	for p, body := range map[string]string{
		sdkVerPath:    "3.14.0\n",
		engineVerPath: "engine-3501\n",
		env.DartAOT:   "aot-v1",
		env.Frontend:  "fe-v1",
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	envNoVer := env
	envNoVer.Version = nil

	keys := func() (compileKey string, fp [32]byte, seedKey string) {
		t.Helper()
		var err error
		compileKey, err = compileKeyHex(envNoVer, merged, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		fp, err = compileFingerprint(envNoVer, merged, nil)
		if err != nil {
			t.Fatal(err)
		}
		plan := prepareFrameworkSeeds(env, cfg, "", merged, nil, true, false)
		if plan == nil || plan.full == nil {
			t.Fatal("expected full framework seed plan")
		}
		return compileKey, fp, plan.full.keyHex
	}

	k0, fp0, s0 := keys()

	if err := os.WriteFile(sdkVerPath, []byte("3.14.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k1, fp1, s1 := keys()
	if k1 == k0 || fp1 == fp0 || s1 == s0 {
		t.Fatalf("dart-sdk/version change must change compileKey (%v), compileFingerprint (%v), and frameworkSeedKey (%v)", k1 != k0, fp1 != fp0, s1 != s0)
	}

	if err := os.WriteFile(engineVerPath, []byte("engine-3504\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k2, fp2, s2 := keys()
	if k2 == k1 || fp2 == fp1 || s2 == s1 {
		t.Fatalf("bin/internal/engine.version change must change compileKey (%v), compileFingerprint (%v), and frameworkSeedKey (%v)", k2 != k1, fp2 != fp1, s2 != s1)
	}

	if err := os.WriteFile(env.Frontend, []byte("fe-v2-longer"), 0o644); err != nil {
		t.Fatal(err)
	}
	k3, fp3, s3 := keys()
	if k3 == k2 || fp3 == fp2 || s3 == s2 {
		t.Fatalf("frontend snapshot change must change compileKey (%v), compileFingerprint (%v), and frameworkSeedKey (%v)", k3 != k2, fp3 != fp2, s3 != s2)
	}

	linkRoot := filepath.Join(base, "flutter-link")
	altRoot := filepath.Join(base, "flutter-alt")
	if err := os.MkdirAll(altRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(env.FlutterRoot, linkRoot); err != nil {
		t.Fatal(err)
	}
	envLink := envNoVer
	envLink.FlutterRoot = linkRoot
	kLink1, err := compileKeyHex(envLink, merged, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	fpLink1, err := compileFingerprint(envLink, merged, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(linkRoot); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(altRoot, linkRoot); err != nil {
		t.Fatal(err)
	}
	kLink2, err := compileKeyHex(envLink, merged, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	fpLink2, err := compileFingerprint(envLink, merged, nil)
	if err != nil {
		t.Fatal(err)
	}
	if kLink1 == kLink2 || fpLink1 == fpLink2 {
		t.Fatalf("FLUTTER_ROOT symlink retarget must change compileKey (%v) and compileFingerprint (%v)", kLink1 != kLink2, fpLink1 != fpLink2)
	}
}

func TestSDKCacheIdentitySurvivesUnpackingTheSameSDK(t *testing.T) {
	tester := filepath.Join(t.TempDir(), "flutter_tester")
	mtime := time.Unix(1_700_000_000, 0)
	unpack := func(body string) string {
		if err := os.WriteFile(tester, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(tester, mtime, mtime); err != nil {
			t.Fatal(err)
		}
		return sdkCacheIdentity(Env{Tester: tester})
	}
	first := unpack("engine")
	time.Sleep(20 * time.Millisecond) // a new ctime
	if again := unpack("engine"); again != first {
		t.Errorf("identity changed for the same SDK: %q, then %q", first, again)
	}
	if other := unpack("new engine"); other == first {
		t.Error("identity did not change for another engine")
	}
}
