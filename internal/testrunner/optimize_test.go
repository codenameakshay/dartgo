//go:build unix

package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPlanJobsSortsGloballyByDescendingWeightIncludingSolo(t *testing.T) {
	chunks := [][]Item{
		{
			{Path: "c0_small_normal.dart", Weight: 2},
			{Path: "c0_heavy_solo.dart", Weight: 20, Solo: true},
		},
		{
			{Path: "c1_med_normal.dart", Weight: 10},
			{Path: "c1_tiny_solo.dart", Weight: 1, Solo: true},
		},
	}
	jobs := PlanJobs(chunks, 2, 0)
	if len(jobs) != 4 {
		t.Fatalf("got %d jobs, want 4: %+v", len(jobs), jobs)
	}
	wantOrder := []string{"c0_heavy_solo.dart", "c1_med_normal.dart", "c0_small_normal.dart", "c1_tiny_solo.dart"}
	for i, want := range wantOrder {
		if len(jobs[i].Files) != 1 || jobs[i].Files[0] != want {
			t.Fatalf("job[%d] = %+v, want %q (full order: %+v)", i, jobs[i], want, jobs)
		}
	}
	if !jobs[0].Solo || jobs[1].Solo || jobs[2].Solo || !jobs[3].Solo {
		t.Fatalf("Solo flags wrong: %+v", jobs)
	}
}

func TestMergeChildPackageConfigPreservesProjectPackages(t *testing.T) {
	dir := t.TempDir()
	proj := filepath.Join(dir, "app", ".dart_tool", "package_config.json")
	tools := filepath.Join(dir, "tools", ".dart_tool", "package_config.json")
	out := filepath.Join(dir, "out", "package_config.json")
	for _, p := range []string{proj, tools} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON := func(p string, v any) {
		b, _ := json.Marshal(v)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk := func(name, root string) map[string]any {
		return map[string]any{"name": name, "rootUri": root, "packageUri": "lib/", "languageVersion": "3.0"}
	}
	writeJSON(proj, map[string]any{"configVersion": 2, "packages": []any{
		pk("app", "../"),
		pk("_fe_analyzer_shared", "file:///c/hosted/pub.dev/_fe_analyzer_shared-80.0.0/"),
		pk("vm_service", "file:///c/hosted/pub.dev/vm_service-14.0.0/"),
	}})
	writeJSON(tools, map[string]any{"configVersion": 2, "packages": []any{
		pk("_fe_analyzer_shared", "file:///c/hosted/pub.dev/_fe_analyzer_shared-99.0.0/"),
		pk("vm_service", "file:///c/hosted/pub.dev/vm_service-15.0.0/"),
		pk("ffi", "file:///c/hosted/pub.dev/ffi-2.2.0/"),
	}})
	if err := mergeChildPackageConfig(proj, tools, out); err != nil {
		t.Fatal(err)
	}
	var got struct{ Packages []map[string]string }
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	roots := map[string]string{}
	for _, p := range got.Packages {
		roots[p["name"]] = p["rootUri"]
	}
	if roots["_fe_analyzer_shared"] != "file:///c/hosted/pub.dev/_fe_analyzer_shared-80.0.0/" {
		t.Fatalf("project _fe_analyzer_shared was overwritten: %v", roots)
	}
	if roots["vm_service"] != "file:///c/hosted/pub.dev/vm_service-14.0.0/" {
		t.Fatalf("project vm_service was overwritten: %v", roots)
	}
	if roots["ffi"] != "file:///c/hosted/pub.dev/ffi-2.2.0/" {
		t.Fatalf("missing ffi was not appended from tools: %v", roots)
	}
}

func TestDepCacheValidatesAndInvalidatesOnSourceEdit(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "lib.dart")
	if err := os.WriteFile(srcFile, []byte("const x = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cachedDill := filepath.Join(dir, "cache", "child0.dill-abcd")
	if err := os.MkdirAll(filepath.Dir(cachedDill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachedDill, []byte("dill-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: srcFile}).String()
	saveDepManifest(cachedDill, "key1", "entry1", []string{uri}, "", time.Time{})

	if !verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache should hit when all files and keys match")
	}
	if verifyDepCache(cachedDill, "key2", "entry1") {
		t.Fatal("dep cache must miss on key mismatch")
	}
	if verifyDepCache(cachedDill, "key1", "entry2") {
		t.Fatal("dep cache must miss on entrypoint hash mismatch")
	}
	// Editing file content (size/mtime) must invalidate.
	if err := os.WriteFile(srcFile, []byte("const x = 222;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache must miss after dependency edit")
	}
	// Re-save and verify deletion invalidates.
	saveDepManifest(cachedDill, "key1", "entry1", []string{uri}, "", time.Time{})
	if !verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache should hit after re-save")
	}
	if err := os.Remove(srcFile); err != nil {
		t.Fatal(err)
	}
	if verifyDepCache(cachedDill, "key1", "entry1") {
		t.Fatal("dep cache must miss after dependency removal")
	}
}

func TestCompileRootDropsTrackWidgetCreationAndCachesGlobally(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake frontend uses a POSIX shell")
	}
	root := t.TempDir()
	cacheHome := filepath.Join(root, "xdg-cache")
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	t.Setenv("HOME", root)

	logPath := filepath.Join(root, "root-frontend.log")
	sdkDir := t.TempDir()
	depFile := filepath.Join(sdkDir, "dep.dart")
	if err := os.WriteFile(depFile, []byte("void dep() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	depURI := (&url.URL{Scheme: "file", Path: depFile}).String()

	fakeFS := filepath.Join(root, "fake-fs")
	script := fmt.Sprintf(`#!/bin/sh
set -eu
dill=
twc=0
while [ "$#" -gt 0 ]; do
  arg=$1; shift
  case "$arg" in
    --output-dill) dill=$1; shift ;;
    --track-widget-creation) twc=1 ;;
  esac
done
printf 'call twc=%%s\n' "$twc" >> %q
printf 'dill-data' > "$dill"
printf 'result k1\nk1\n+%s\nk1 %%s 0\n' "$dill"
`, logPath, depURI)
	if err := os.WriteFile(fakeFS, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	toolsPC := filepath.Join(root, "tools_pc.json")
	if err := os.WriteFile(toolsPC, []byte(`{"configVersion":2,"packages":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	rootSrc := filepath.Join(root, "root.dart")
	if err := os.WriteFile(rootSrc, []byte("// @dart=3.0\nvoid main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := Env{DartAOT: fakeFS, Frontend: "fs.snap", PlatformDir: root, Version: map[string]any{"frameworkRevision": "abc"}}

	p1, err := env.compileRoot(context.Background(), root, filepath.Join(root, "fallback"), toolsPC, rootSrc)
	if err != nil {
		t.Fatalf("first compileRoot: %v", err)
	}
	p2, err := env.compileRoot(context.Background(), root, filepath.Join(root, "fallback"), toolsPC, rootSrc)
	if err != nil {
		t.Fatalf("second compileRoot: %v", err)
	}
	if p1 != p2 {
		t.Fatalf("second compileRoot did not reuse global cache path: %q vs %q", p1, p2)
	}
	logBytes, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(logBytes)), "\n")
	if len(lines) != 1 || lines[0] != "call twc=0" {
		t.Fatalf("expected exactly 1 compile with twc=0 (second call 0ms cache hit), got %q", lines)
	}
}

func TestResidentCompilerReusesSingleProcessAcrossChunks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake resident uses a POSIX shell")
	}
	root := t.TempDir()
	startLog := filepath.Join(root, "starts.log")
	depFile := filepath.Join(root, "shared.dart")
	if err := os.WriteFile(depFile, []byte("const shared = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	depURI := (&url.URL{Scheme: "file", Path: depFile}).String()

	fakeResident := filepath.Join(root, "fake-resident")
	script := fmt.Sprintf(`#!/bin/sh
set -eu
dill=
while [ "$#" -gt 0 ]; do
  arg=$1; shift
  case "$arg" in
    --output-dill) dill=$1; shift ;;
  esac
done
printf 'start\n' >> %q
while IFS= read -r line; do
  case "$line" in
    compile\ *)
      printf 'dill-chunk' > "$dill"
      printf 'result b1\nb1\n+%s\nb1 %%s 0\n' "$dill"
      ;;
    recompile\ *)
      key=$(printf '%%s' "$line" | awk '{print $3}')
      while IFS= read -r sub; do
        [ "$sub" = "$key" ] && break
      done
      printf 'dill-chunk' > "$dill"
      printf 'result b2\nb2\n+%s\nb2 %%s 0\n' "$dill"
      ;;
    quit)
      exit 0
      ;;
  esac
done
`, startLog, depURI, depURI)
	if err := os.WriteFile(fakeResident, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	pc := filepath.Join(root, "package_config.json")
	if err := os.WriteFile(pc, []byte(`{"configVersion":2,"packages":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := Env{DartAOT: fakeResident, Frontend: "fs.snap", PlatformDir: root, Version: map[string]any{}}
	rc := newResidentCompiler(env, root, pc, filepath.Join(root, "resident.dill"), nil, true)
	defer rc.close()

	for i := range 3 {
		src := filepath.Join(root, fmt.Sprintf("child%d.dart", i))
		out := filepath.Join(root, fmt.Sprintf("child%d.dill", i))
		if err := os.WriteFile(src, []byte("void main() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		deps, err := rc.compile(context.Background(), src, out, "")
		if err != nil {
			t.Fatalf("chunk %d compile: %v", i, err)
		}
		if len(deps) != 1 || deps[0] != depURI {
			t.Fatalf("chunk %d deps = %v, want [%s]", i, deps, depURI)
		}
		if _, err := os.Stat(out); err != nil {
			t.Fatalf("chunk %d output dill missing: %v", i, err)
		}
	}
	starts, err := os.ReadFile(startLog)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(strings.Split(strings.TrimSpace(string(starts)), "\n")); n != 1 {
		t.Fatalf("expected 1 resident frontend_server start for 3 chunks, got %d", n)
	}
}

func TestImplicatedTestFilesAndEmitCompileFailure(t *testing.T) {
	root := "/app"
	members := []TestFile{
		{Path: "/app/test/good_test.dart"},
		{Path: "/app/test/bad_rel_test.dart"},
		{Path: "/app/test/bad_abs_test.dart"},
	}
	diag := "test/bad_rel_test.dart:4:3: Error: Undefined name 'x'.\n/app/test/bad_abs_test.dart:9:1: Error: Expected ';'.\n"
	got := implicatedTestFiles(root, members, diag)
	want := []TestFile{members[1], members[2]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("implicatedTestFiles = %+v, want %+v", got, want)
	}

	var jsonOut, liveOut bytes.Buffer
	r := &runner{
		opts:      Options{Root: root, Out: &liveOut, Err: &bytes.Buffer{}, Reporter: "expanded"},
		startedAt: time.Now(),
		merger:    NewJSONMerger(&jsonOut),
		live:      newLiveReporter(&liveOut, "expanded", true, "", nil),
		timing:    map[string]float64{},
	}
	r.emitCompileFailure(cachedCompileFailure{
		Path:        "/app/test/bad_rel_test.dart",
		Diagnostics: "test/bad_rel_test.dart:4:3: Error: Undefined name 'x'.",
	})
	if r.report.OK() {
		t.Fatal("report should not be OK after compile failure")
	}
	if err := r.merger.Finish(r.report.OK(), 10); err != nil {
		t.Fatal(err)
	}
	r.live.Finish(&r.report)

	wantNorm := []string{"/app/test/bad_rel_test.dart\tloading /app/test/bad_rel_test.dart\terror\tfalse"}
	if norm := Normalize(r.report.Results); !reflect.DeepEqual(norm, wantNorm) {
		t.Fatalf("Normalize(report) = %v, want %v", norm, wantNorm)
	}
	st := NewShardState()
	if err := st.ReadEventsStrict(bytes.NewReader(jsonOut.Bytes())); err != nil {
		t.Fatalf("merged JSON events invalid: %v\n%s", err, jsonOut.String())
	}
	if norm := Normalize(st.Results(nil)); !reflect.DeepEqual(norm, wantNorm) {
		t.Fatalf("Normalize(json) = %v, want %v", norm, wantNorm)
	}
	if !strings.Contains(liveOut.String(), `Compilation failed for testPath=/app/test/bad_rel_test.dart:`) {
		t.Fatalf("live output missing stock compilation error header:\n%s", liveOut.String())
	}
}

func TestSoloControlServerStartWaitStopAndSemaphore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tester uses a POSIX shell")
	}
	dir := t.TempDir()
	tester := writeTester(t, "sleep 30\n")
	r := &runner{
		opts:   Options{Root: dir, Err: &bytes.Buffer{}},
		env:    Env{Tester: tester},
		dir:    dir,
		pc:     filepath.Join(dir, "pc.json"),
		timing: map[string]float64{},
	}
	sem := make(chan struct{}, 1)
	dill := filepath.Join(dir, "child0.dill")
	sc, err := newSoloControlServer(context.Background(), r, map[string]string{"/p/a_test.dart": dill}, sem)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.close()

	resp, err := http.Post(sc.baseURL+"/start", "application/json",
		strings.NewReader(`{"token":"1","path":"/p/a_test.dart","wsUrl":"ws://127.0.0.1:1/ws/1"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("/start failed: resp=%v err=%v", resp, err)
	}
	resp.Body.Close()

	// Semaphore of capacity 1 must be held while child 1 is running.
	select {
	case sem <- struct{}{}:
		t.Fatal("semaphore was not held by running solo tester")
	default:
	}

	stopResp, err := http.Post(sc.baseURL+"/stop", "application/json", strings.NewReader(`{"token":"1"}`))
	if err != nil || stopResp.StatusCode != http.StatusOK {
		t.Fatalf("/stop failed: resp=%v err=%v", stopResp, err)
	}
	stopResp.Body.Close()

	// Semaphore must be released after /stop completes.
	select {
	case sem <- struct{}{}:
		<-sem
	case <-time.After(2 * time.Second):
		t.Fatal("semaphore was not released after /stop")
	}
	if r.report.Testers != 1 {
		t.Fatalf("report.Testers = %d, want 1", r.report.Testers)
	}
}

func TestImplicatedTestFilesMatchesFileURIAndSpaces(t *testing.T) {
	root := "/my app"
	members := []TestFile{
		{Path: "/my app/test/good_test.dart"},
		{Path: "/my app/test/with space_test.dart"},
		{Path: "/my app/test/uri_test.dart"},
	}
	diag := "test/with space_test.dart:4:3: Error: Undefined name 'x'.\n" +
		"file:///my%20app/test/uri_test.dart:9:1: Error: Expected ';'.\n" +
		"package:foo/bar.dart:1:1: Error: Ignored.\n"
	got := implicatedTestFiles(root, members, diag)
	want := []TestFile{members[1], members[2]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("implicatedTestFiles = %+v, want %+v", got, want)
	}
	ext := extractDiagPaths(root, "file:///other%20pkg/lib/a.dart:2:1: Error: boom.\n")
	if !reflect.DeepEqual(ext, []string{"/other pkg/lib/a.dart"}) {
		t.Fatalf("extractDiagPaths = %+v, want [/other pkg/lib/a.dart]", ext)
	}
}

func TestPackageDartSnapshotTracksLocalPathDeps(t *testing.T) {
	base := t.TempDir()
	appDir := filepath.Join(base, "app")
	depDir := filepath.Join(base, "shared_dep")
	pubCacheDir := filepath.Join(base, ".pub-cache", "hosted", "pub.dev", "pkg-1.0.0")
	for _, d := range []string{filepath.Join(appDir, ".dart_tool"), filepath.Join(depDir, "lib"), filepath.Join(pubCacheDir, "lib")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pcPath := filepath.Join(appDir, ".dart_tool", "package_config.json")
	pc := fmt.Sprintf(`{"configVersion":2,"packages":[
		{"name":"app","rootUri":"../","packageUri":"lib/"},
		{"name":"shared_dep","rootUri":"../../shared_dep","packageUri":"lib/"},
		{"name":"hosted_pkg","rootUri":%q,"packageUri":"lib/"}
	]}`, (&url.URL{Scheme: "file", Path: pubCacheDir}).String())
	if err := os.WriteFile(pcPath, []byte(pc), 0o644); err != nil {
		t.Fatal(err)
	}
	depFile := filepath.Join(depDir, "lib", "shared.dart")
	if err := os.WriteFile(depFile, []byte("int x = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	depRoots := localPathDepRoots(pcPath, appDir, "")
	if len(depRoots) != 1 || filepath.Base(depRoots[0]) != "shared_dep" {
		t.Fatalf("localPathDepRoots = %v, want [shared_dep]", depRoots)
	}
	snap1 := packageDartSnapshot(appDir, depRoots, nil)
	if err := os.WriteFile(depFile, []byte("int x = 222;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap2 := packageDartSnapshot(appDir, depRoots, nil)
	if snap1 == snap2 {
		t.Fatal("packageDartSnapshot did not invalidate after editing local path dependency")
	}
}

func TestResidentCompilerDoesNotRetryGenuineDartDiagWithSeed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake resident uses a POSIX shell")
	}
	root := t.TempDir()
	startLog := filepath.Join(root, "starts.log")
	seed := filepath.Join(root, "seed.dill")
	if err := os.WriteFile(seed, []byte("seed"), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeResident := filepath.Join(root, "fake-resident")
	script := fmt.Sprintf(`#!/bin/sh
set -eu
dill=
while [ "$#" -gt 0 ]; do
  arg=$1; shift
  case "$arg" in
    --output-dill) dill=$1; shift ;;
  esac
done
printf 'start\n' >> %q
while IFS= read -r line; do
  case "$line" in
    compile\ *)
      printf 'result b1\ntest/bad_test.dart:1:1: Error: Undefined name.\nb1\nb1 %%s 1\n' "$dill"
      ;;
    quit)
      exit 0
      ;;
  esac
done
`, startLog)
	if err := os.WriteFile(fakeResident, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	pc := filepath.Join(root, "package_config.json")
	if err := os.WriteFile(pc, []byte(`{"configVersion":2,"packages":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "bad.dart")
	if err := os.WriteFile(src, []byte("void main() { nope; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := Env{DartAOT: fakeResident, Frontend: "fs.snap", PlatformDir: root, Version: map[string]any{}}
	rc := newResidentCompiler(env, root, pc, filepath.Join(root, "resident.dill"), nil, true)
	defer rc.close()
	if _, err := rc.compile(context.Background(), src, "", seed); err == nil {
		t.Fatal("expected compile error")
	}
	starts, err := os.ReadFile(startLog)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(strings.Split(strings.TrimSpace(string(starts)), "\n")); n != 1 {
		t.Fatalf("expected 1 start (no cold retry on genuine Dart Error: diagnostic), got %d", n)
	}
}
