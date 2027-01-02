//go:build unix

package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// settle waits until files written before it are too old to have been written during the
// run that follows.
func settle() { time.Sleep(2 * clockMargin) }

func TestSourceIsNonHermetic(t *testing.T) {
	hermetic := []string{
		`void main() { test('ok', () {}); }`,
		`final x = Platform.environment.containsKey('FLUTTER_TEST');`,
		`final x = Platform.environment.containsKey("FLUTTER_TEST");`,
		`final x = Platform.environment['FLUTTER_TEST'];`,
		`final x = Platform.environment["FLUTTER_TEST"];`,
		`final x = Platform.environment.containsKey(
  'FLUTTER_TEST',
);`,
		`final y = myProcess.run(); final z = CustomSocket.connect();`,
		`// Process.run('echo', []); Platform.environment['HOME'];`,
		`final s = "HttpClient() Platform.environment";`,
		`final s = r"${Platform.environment['MODE']}";`,
		`final s = "${Platform.environment['FLUTTER_TEST']}";`,
		// The key holds these variables, and the observer sees sockets.
		`final x = Platform.environment['HOME'];`,
		`final x = Platform.environment.containsKey('CI');`,
		`final c = HttpClient(); Socket.connect('localhost', 80);`,
		`HttpServer.bind(InternetAddress.loopbackIPv4, 0);`,
		`typedef Start = Future<Process> Function(String); typedef F = File;`,
		`typedef`,
		`typedef Pair = (int, Process);`,
		`typedef Box = List<Process>;`,
		`typedef Foo = int // Process` + "\n;",
		`final x = obj.typedef ?? Process;`,
		`final typedef = x ?? Process;`,
		`final s = '${obj.typedef}' ?? Process;`,
		`final my_typedef = Process;`,
		`typedef A = Process`,
		`typedef A<T`,
		`typedef A = /* unterminated Process`,
		"typedef é = Process;",
		"typedef Shell = \u00a0Process;",
	}
	for _, src := range hermetic {
		if sourceIsNonHermetic(src) {
			t.Errorf("expected hermetic for %q", src)
		}
	}

	nonHermetic := []string{
		`final x = Platform . environment[name];`,
		`final x = Platform /* c */ . environment;`,
		`final s = "${Platform.environment[r'$A']}";`,
		`final x = Platform.environment['A$b'];`,
		`final x = Platform.environment['A' 'B'];`,
		`final x = Platform.environment.containsKey(name);`,
		`final s = 'res=${Process.runSync("id", [])}';`,
		`final x = Platform.environment;`,
		`Process.run('echo', ['hi']);`,
		`Process . run('echo', ['hi']);`,
		`RawSocket` + "\n" + `.connect('localhost', 80);`,
		`SecureSocket.connect('localhost', 443);`,
		`HttpServer.bindSecure(host, 0, context);`,
		`InternetAddress.lookup('example.com');`,
		`NetworkInterface.list();`,
		`Isolate.spawnUri(uri, [], port);`,
		`typedef Shell = Process;`,
		`typedef Os = io.Platform ;`,
		`typedef Shell = Process /* comment */;`,
		`typedef Shell = Process // comment` + "\n;",
		`typedef Shell = /* ; */ Process;`,
		`typedef Shell = // ;` + "\nProcess;",
		`typedef Shell = Process?;`,
		`typedef Shell<T extends Map<String, List<int>>> = io . /* c */ Process /* c */ ? ;`,
		`typedef Shell<@Deprecated('>') T> = Process;`,
		`typedef Shell = /* café */ Process;`,
	}
	for _, src := range nonHermetic {
		if !sourceIsNonHermetic(src) {
			t.Errorf("expected non-hermetic for %q", src)
		}
	}

	// Typedefs to observed or blind classes must still carry their flags.
	for _, tc := range []struct {
		src  string
		want uint8
	}{
		{`typedef F = File;`, fileFlagOpensFiles | fileFlagFixedPath},
		{`typedef S = Socket;`, fileFlagNetwork},
		{`typedef Z = Zone;`, fileFlagBlindTest},
	} {
		if got := sourceFlags(tc.src); got&tc.want != tc.want || got&fileFlagNonHermetic != 0 {
			t.Errorf("sourceFlags(%q) = %b, want bits %b without nonHermetic", tc.src, got, tc.want)
		}
	}
}

func TestResultEntryCodecAndCorruptionRecovery(t *testing.T) {
	orig := cachedSuiteResult{
		Duration:   1.234,
		StartEvent: []byte(`{"protocolVersion":"0.1.1","runnerVersion":"1.25.0","pid":123,"type":"start","time":0}`),
		Events: [][]byte{
			[]byte(`{"type":"suite","suite":{"id":0,"path":"/a/test/x_test.dart"},"time":1}`),
			[]byte(`{"type":"testStart","test":{"id":1,"name":"ok","suiteID":0,"groupIDs":[0]},"time":2}`),
			[]byte(`{"type":"testDone","testID":1,"result":"success","skipped":false,"hidden":false,"time":3}`),
		},
	}
	raw := encodeResultEntry(orig)
	got, ok := decodeResultEntry(raw)
	if !ok {
		t.Fatal("decodeResultEntry failed on valid payload")
	}
	if !bytes.Equal(got.StartEvent, orig.StartEvent) {
		t.Fatalf("startEvent mismatch: %q vs %q", got.StartEvent, orig.StartEvent)
	}
	if len(got.Events) != len(orig.Events) {
		t.Fatalf("got %d events, want %d", len(got.Events), len(orig.Events))
	}
	for i := range orig.Events {
		if !bytes.Equal(got.Events[i], orig.Events[i]) {
			t.Fatalf("event %d mismatch: %q vs %q", i, got.Events[i], orig.Events[i])
		}
	}

	// Corrupt byte -> graceful miss.
	corrupt := append([]byte(nil), raw...)
	corrupt[len(corrupt)-1] ^= 0xff
	if _, ok := decodeResultEntry(corrupt); ok {
		t.Fatal("expected corrupt payload to fail CRC check")
	}
	// Truncated -> graceful miss.
	if _, ok := decodeResultEntry(raw[:10]); ok {
		t.Fatal("expected truncated payload to fail")
	}
}

func TestFileIndexPersistenceAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "sample.dart")
	if err := os.WriteFile(f, []byte("import 'other.dart';\nvoid main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	idxPath := filepath.Join(dir, "file-index.bin")
	idx := loadFileIndex(idxPath)
	e1, ok := idx.statOrHash(f, true)
	if !ok || len(e1.Directives) != 1 || e1.Directives[0] != "other.dart" {
		t.Fatalf("unexpected entry %+v ok=%v", e1, ok)
	}
	idx.save()

	// Reload from disk and verify exact entry is reused.
	idx2 := loadFileIndex(idxPath)
	e2, ok := idx2.statOrHash(f, true)
	if !ok || e2.SHA256 != e1.SHA256 || len(e2.Directives) != 1 {
		t.Fatalf("reloaded index mismatch: %+v vs %+v", e2, e1)
	}

	// Binary fingerprint mismatch must discard and rebuild the index.
	idxMismatch := loadFileIndexWithFingerprint(idxPath, "different-binary-version")
	if len(idxMismatch.entries) != 0 {
		t.Fatalf("expected empty index on binary fingerprint mismatch, got %d entries", len(idxMismatch.entries))
	}

	// Mutate content and verify SHA-256 updates.
	if err := os.WriteFile(f, []byte("import 'other.dart';\nvoid main() { print(1); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e3, ok := idx2.statOrHash(f, true)
	if !ok || e3.SHA256 == e1.SHA256 {
		t.Fatalf("expected hash to change after edit")
	}

	// Corrupt index file recovers gracefully.
	if err := os.WriteFile(idxPath, []byte("corrupt-data-12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx3 := loadFileIndex(idxPath)
	if len(idx3.entries) != 0 {
		t.Fatalf("expected empty index on corrupt file, got %d entries", len(idx3.entries))
	}
}

func verifyJSONReplayTimelineAndHeader(t *testing.T, rawJSON string, wantRunnerVersion string, maxReplayTime int64) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(rawJSON), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 JSON events, got %d:\n%s", len(lines), rawJSON)
	}
	var prevTime int64 = -1
	var doneTime int64 = -1
	sawStart := false
	sawDone := false
	for i, line := range lines {
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		var e map[string]any
		if err := dec.Decode(&e); err != nil {
			t.Fatalf("invalid JSON at line %d: %v", i, err)
		}
		typ, _ := e["type"].(string)
		ts, hasTime := asInt(e["time"])
		if !hasTime {
			t.Fatalf("event %d (%s) missing time: %s", i, typ, line)
		}
		if int64(ts) < 0 {
			t.Fatalf("event %d (%s) has negative time %d", i, typ, ts)
		}
		if maxReplayTime > 0 && int64(ts) > maxReplayTime {
			t.Fatalf("event %d (%s) time=%d exceeds rebased max=%d (cold timestamp leaked!)\n%s", i, typ, ts, maxReplayTime, rawJSON)
		}
		if typ == "start" {
			sawStart = true
			if wantRunnerVersion != "" {
				rv, _ := e["runnerVersion"].(string)
				if rv != wantRunnerVersion {
					t.Fatalf("start runnerVersion = %v, want %q (line: %s)", e["runnerVersion"], wantRunnerVersion, line)
				}
			}
		}
		if typ == "done" {
			sawDone = true
			doneTime = int64(ts)
		}
		if int64(ts) < prevTime {
			t.Fatalf("non-monotonic JSON timeline at event %d (%s): time=%d < prev=%d\n%s", i, typ, ts, prevTime, rawJSON)
		}
		prevTime = int64(ts)
	}
	if !sawStart || !sawDone {
		t.Fatalf("missing start (%v) or done (%v) in JSON stream", sawStart, sawDone)
	}
	if doneTime < prevTime {
		t.Fatalf("done.time (%d) < max event time (%d)", doneTime, prevTime)
	}
}

func verifyJSONStartHeaderAndCachedSuiteTime(t *testing.T, rawJSON, wantRunnerVersion, cachedPath string, maxCachedTime int64) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(rawJSON), "\n")
	sawStart := false
	cachedSuiteID := -1
	sawCachedDone := false
	for i, line := range lines {
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		var e map[string]any
		if err := dec.Decode(&e); err != nil {
			t.Fatalf("invalid JSON at line %d: %v", i, err)
		}
		typ, _ := e["type"].(string)
		if typ == "start" {
			sawStart = true
			rv, _ := e["runnerVersion"].(string)
			if rv != wantRunnerVersion {
				t.Fatalf("start runnerVersion = %v, want %q", e["runnerVersion"], wantRunnerVersion)
			}
		}
		if typ == "suite" {
			if suite, ok := e["suite"].(map[string]any); ok {
				if p, _ := suite["path"].(string); p == cachedPath {
					if id, ok := asInt(suite["id"]); ok {
						cachedSuiteID = id
					}
					if ts, ok := asInt(e["time"]); !ok || int64(ts) > maxCachedTime {
						t.Fatalf("cached suite event time=%d > max=%d (cold timestamp leaked!)", ts, maxCachedTime)
					}
				}
			}
		}
		if typ == "testDone" && cachedSuiteID >= 0 {
			if ts, ok := asInt(e["time"]); ok && int64(ts) <= maxCachedTime {
				sawCachedDone = true
			}
		}
	}
	if !sawStart {
		t.Fatalf("missing start event in mixed JSON stream")
	}
	if cachedSuiteID < 0 || !sawCachedDone {
		t.Fatalf("expected rebased cached suite events for %s in mixed JSON stream:\n%s", cachedPath, rawJSON)
	}
}

func TestResultCacheOptInHitPartialInvalidationAndJSONTimeline(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_RESULT_CACHE", "")
	t.Setenv("TZ", "UTC")

	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "import '../lib/helper.dart';\nvoid main() {}\n",
		"b_test.dart": "void main() {}\n",
	})
	// Rewrite fake flutter_tester to emit a non-null runnerVersion and cold
	// event timestamp (2000ms) so warm replay verifies both start header
	// preservation and rebased monotonic timestamps.
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	testerScript := `#!/bin/sh
set -eu
events="${DARTGO_TEST_SPEC%.spec.json}.events.jsonl"
: > "$events"
printf '{"protocolVersion":"0.1.1","runnerVersion":"1.25.0-fake","pid":1,"type":"start","time":0}\n' >> "$events"
sid=0
tid=1
for p in $(tr ',"[]{}' '\n' < "$DARTGO_TEST_SPEC" | grep '\.dart$'); do
  gid=$((tid + 1))
  test_id=$((tid + 2))
  printf '{"suite":{"id":%d,"platform":"vm","path":"%s"},"type":"suite","time":500}\n' "$sid" "$p" >> "$events"
  printf '{"test":{"id":%d,"name":"loading %s","suiteID":%d,"groupIDs":[]},"type":"testStart","time":600}\n' "$tid" "$p" "$sid" >> "$events"
  printf '{"testID":%d,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":700}\n' "$tid" >> "$events"
  printf '{"group":{"id":%d,"suiteID":%d,"parentID":null,"name":"","testCount":1},"type":"group","time":800}\n' "$gid" "$sid" >> "$events"
  printf '{"test":{"id":%d,"name":"passes","suiteID":%d,"groupIDs":[%d]},"type":"testStart","time":1000}\n' "$test_id" "$sid" "$gid" >> "$events"
  printf '{"testID":%d,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":2000}\n' "$test_id" >> "$events"
  sid=$((sid + 10))
  tid=$((tid + 10))
done
printf '{"success":true,"type":"done","time":2001}\n' >> "$events"
`
	if err := os.WriteFile(env.Tester, []byte(testerScript), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(fx.root, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	helperPath := filepath.Join(fx.root, "lib", "helper.dart")
	if err := os.WriteFile(helperPath, []byte("const v = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fixtureFile := filepath.Join(fx.root, "test", "fixture.json")
	if err := os.WriteFile(fixtureFile, []byte(`{"a":1}`), 0o644); err != nil {
		t.Fatal(err)
	}

	run := func(modify func(*Options)) (*Report, string, string, int) {
		t.Helper()
		settle()
		var out, errOut, jsonW bytes.Buffer
		assetsCalled := 0
		opts := Options{
			Root:        fx.root,
			Jobs:        2,
			ChunkSize:   10,
			ResultCache: true,
			Out:         &out,
			Err:         &errOut,
			JSON:        []io.Writer{&jsonW},
			Reporter:    "expanded",
			EnsureAssets: func(context.Context) error {
				assetsCalled++
				return nil
			},
		}
		if modify != nil {
			modify(&opts)
		}
		rep, err := Run(context.Background(), opts)
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		st := NewShardState()
		if err := st.ReadEventsStrict(bytes.NewReader(jsonW.Bytes())); err != nil {
			t.Fatalf("invalid merged JSON: %v\n%s", err, jsonW.String())
		}
		return rep, out.String(), jsonW.String(), assetsCalled
	}

	// 0. Default (ResultCache=false, DARTGO_RESULT_CACHE unset) must NOT use result cache.
	repDefault1, _, _, _ := run(func(o *Options) { o.ResultCache = false })
	repDefault2, _, _, _ := run(func(o *Options) { o.ResultCache = false })
	if !repDefault1.OK() || !repDefault2.OK() || repDefault1.Testers == 0 || repDefault2.Testers == 0 {
		t.Fatalf("default runs must not replay results: testers=(%d, %d)", repDefault1.Testers, repDefault2.Testers)
	}

	// 1. Opt-in cold run executes both files and populates result cache.
	rep1, out1, _, assets1 := run(nil)
	if !rep1.OK() || rep1.Testers == 0 || assets1 != 1 {
		t.Fatalf("cold run: ok=%v testers=%d assets=%d", rep1.OK(), rep1.Testers, assets1)
	}
	compilesAfterCold := fx.compileCalls(t)

	// 2. Warm 100% cache hit: 0 compiles, 0 testers, 0 EnsureAssets calls,
	//    preserved runnerVersion, monotonic rebased timestamps (< 500ms, NOT cold 2000ms)!
	rep2, out2, json2, assets2 := run(nil)
	if !rep2.OK() || rep2.Testers != 0 || assets2 != 0 {
		t.Fatalf("warm hit should run 0 testers and 0 EnsureAssets: ok=%v testers=%d assets=%d", rep2.OK(), rep2.Testers, assets2)
	}
	if fx.compileCalls(t) != compilesAfterCold {
		t.Fatalf("warm hit compiled again: %d vs %d", fx.compileCalls(t), compilesAfterCold)
	}
	verifyJSONReplayTimelineAndHeader(t, json2, "1.25.0-fake", 500)
	// A caller that wants to remember the run gets everything it depends on.
	if len(rep1.CachedInputs) != 0 {
		t.Fatal("a run that started testers must not list cached inputs")
	}
	for _, p := range []string{
		filepath.Join(fx.root, "test", "a_test.dart"), filepath.Join(fx.root, "test", "b_test.dart"),
		helperPath, fixtureFile, filepath.Join(fx.root, "test"), filepath.Join(fx.root, "lib"),
		filepath.Join(fx.root, "pubspec.yaml"), filepath.Join(fx.root, "dart_test.yaml"), env.Tester,
	} {
		if !slices.Contains(rep2.CachedInputs, p) {
			t.Errorf("cached inputs lack %s", p)
		}
	}
	if !rep2.CachedInputsCurrent() {
		t.Error("unchanged inputs are reported as changed")
	}
	// Replace a folder by one with older files, which no file time after the run gives away.
	old := helperPath[:len(helperPath)-len("/helper.dart")]
	if err := os.Rename(old, old+"2"); err != nil {
		t.Fatal(err)
	}
	if rep2.CachedInputsCurrent() {
		t.Error("a removed folder is not noticed")
	}
	if err := os.Rename(old+"2", old); err != nil {
		t.Fatal(err)
	}
	if strings.Join(Normalize(rep1.Results), "\n") != strings.Join(Normalize(rep2.Results), "\n") {
		t.Fatalf("normalized results differ:\ncold=%v\nwarm=%v", Normalize(rep1.Results), Normalize(rep2.Results))
	}
	if !strings.Contains(out1, "All tests passed!") || !strings.Contains(out2, "All tests passed!") {
		t.Fatalf("expected passing expanded output:\n%s\n%s", out1, out2)
	}

	// 2b. DARTGO_RESULT_CACHE=1 also enables opt-in replay.
	t.Setenv("DARTGO_RESULT_CACHE", "1")
	repEnv, _, _, _ := run(func(o *Options) { o.ResultCache = false })
	if !repEnv.OK() || repEnv.Testers != 0 {
		t.Fatalf("DARTGO_RESULT_CACHE=1 should hit result cache, got testers=%d", repEnv.Testers)
	}
	t.Setenv("DARTGO_RESULT_CACHE", "")

	// 3. Different reporter (github) still hits the exact same cache entry!
	repGH, outGH, _, assetsGH := run(func(o *Options) { o.Reporter = "github" })
	if !repGH.OK() || repGH.Testers != 0 || assetsGH != 0 {
		t.Fatalf("github reporter should hit result cache: ok=%v testers=%d assets=%d out=%s", repGH.OK(), repGH.Testers, assetsGH, outGH)
	}

	// 4. Transitive library edit (lib/helper.dart) invalidates ONLY a_test.dart (mixed hit!).
	if err := os.WriteFile(helperPath, []byte("const v = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repPartial, _, jsonPartial, assetsPartial := run(nil)
	if !repPartial.OK() || repPartial.Testers != 1 || assetsPartial != 1 {
		t.Fatalf("partial hit should run 1 tester for dirty a_test.dart: ok=%v testers=%d assets=%d", repPartial.OK(), repPartial.Testers, assetsPartial)
	}
	verifyJSONStartHeaderAndCachedSuiteTime(t, jsonPartial, "1.25.0-fake", filepath.Join(fx.root, "test", "b_test.dart"), 500)
	if len(repPartial.CachedInputs) != 0 {
		t.Fatal("a partial hit must not list cached inputs")
	}
	if len(Normalize(repPartial.Results)) != len(Normalize(rep1.Results)) {
		t.Fatalf("partial hit lost cached results: got %v, want %v", Normalize(repPartial.Results), Normalize(rep1.Results))
	}

	// 5. Next run is a 100% hit again.
	repWarm2, _, _, assetsWarm2 := run(nil)
	if !repWarm2.OK() || repWarm2.Testers != 0 || assetsWarm2 != 0 {
		t.Fatalf("post-partial warm hit failed: testers=%d assets=%d", repWarm2.Testers, assetsWarm2)
	}

	// 6. TZ change invalidates cache.
	t.Setenv("TZ", "America/New_York")
	repTZ, _, _, _ := run(nil)
	if !repTZ.OK() || repTZ.Testers == 0 {
		t.Fatalf("TZ change must invalidate cache, got testers=%d", repTZ.Testers)
	}
	t.Setenv("TZ", "UTC")

	// 7. IdleTimeout change invalidates cache.
	repIdle, _, _, _ := run(func(o *Options) { o.IdleTimeout = 100 * time.Millisecond })
	if !repIdle.OK() || repIdle.Testers == 0 {
		t.Fatalf("IdleTimeout change must invalidate cache, got testers=%d", repIdle.Testers)
	}

	// 8. Unresolvable Flutter assets (ResolveAssetInputs returning ok=false) bypasses replay.
	repNoRes, _, _, _ := run(func(o *Options) {
		o.ResolveAssetInputs = func() ([]string, []string, bool) { return nil, nil, false }
	})
	if !repNoRes.OK() || repNoRes.Testers == 0 {
		t.Fatalf("ResolveAssetInputs ok=false must bypass result cache, got testers=%d", repNoRes.Testers)
	}

	// 9. Non-.dart fixture edit invalidates cache.
	if err := os.WriteFile(fixtureFile, []byte(`{"a":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repFix, _, _, _ := run(nil)
	if !repFix.OK() || repFix.Testers == 0 {
		t.Fatalf("fixture edit must invalidate cache, got testers=%d", repFix.Testers)
	}

	// 10. --dart-define change invalidates cache.
	repDef, _, _, _ := run(func(o *Options) { o.Defines = []string{"ENV=staging"} })
	if !repDef.OK() || repDef.Testers == 0 {
		t.Fatalf("--dart-define change must invalidate cache, got testers=%d", repDef.Testers)
	}

	// 11. Bypass flags (NoCache, UpdateGoldens, SeedRandom, FailFast, HasNativeAssets).
	for _, tc := range []struct {
		name string
		mod  func(*Options)
	}{
		{"NoCache", func(o *Options) { o.NoCache = true }},
		{"UpdateGoldens", func(o *Options) { o.UpdateGoldens = true }},
		{"SeedRandom", func(o *Options) { o.Seed = "123"; o.SeedRandom = true }},
		{"FailFast", func(o *Options) { o.FailFast = true }},
		{"HasNativeAssets", func(o *Options) { o.HasNativeAssets = true }},
	} {
		repB, _, _, _ := run(tc.mod)
		if !repB.OK() || repB.Testers == 0 {
			t.Fatalf("%s must bypass result cache, got testers=%d", tc.name, repB.Testers)
		}
	}

	// 12. Non-hermetic test file is never cached.
	nhPath := filepath.Join(fx.root, "test", "nh_test.dart")
	if err := os.WriteFile(nhPath, []byte("import 'dart:io';\nvoid main() { Process . runSync('true', []); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repNH1, _, _, _ := run(func(o *Options) { o.Paths = []string{"test/nh_test.dart"} })
	repNH2, _, _, _ := run(func(o *Options) { o.Paths = []string{"test/nh_test.dart"} })
	if !repNH1.OK() || !repNH2.OK() || repNH1.Testers == 0 || repNH2.Testers == 0 {
		t.Fatalf("non-hermetic test must never be cached: testers=(%d, %d)", repNH1.Testers, repNH2.Testers)
	}
}

func TestResultCacheDetectsMidRunABAEdit(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a_test.dart")
	if err := os.WriteFile(f, []byte("void main() { fail(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Backdate file so it is strictly older than sessionStart.
	old := time.Now().Add(-5 * time.Second)
	if err := os.Chtimes(f, old, old); err != nil {
		t.Fatal(err)
	}

	idx := loadFileIndex(filepath.Join(dir, "idx.bin"))
	ent, ok := idx.statOrHash(f, true)
	if !ok {
		t.Fatal("statOrHash failed")
	}
	settle()
	storeStart := time.Now()
	wf := []watchedFile{{path: f, size: ent.Size, mtimeNs: ent.MtimeNs, ctimeNs: ent.CtimeNs, ino: ent.Ino}}
	if !verifyWatchedUnchanged(storeStart, wf, nil) {
		t.Fatal("expected untouched file to pass verifyWatchedUnchanged")
	}

	// Perform an A -> B -> A edit and even restore the original mtime via Chtimes.
	// ctime advances and cannot be rolled back, so verifyWatchedUnchanged MUST reject!
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(f, []byte("void main() { pass(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte("void main() { fail(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(f, old, old); err != nil {
		t.Fatal(err)
	}
	if verifyWatchedUnchanged(storeStart, wf, nil) {
		t.Fatal("A->B->A mid-run edit (even with restored mtime) must be rejected by verifyWatchedUnchanged")
	}
}

func TestResultCacheInvalidatesOnHostedPubCacheEditAndNonExecutableTester(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_RESULT_CACHE", "")

	fx := newFakeRunFixture(t, map[string]string{
		"pkg_test.dart": "import 'package:hosted_helper/helper.dart';\nvoid main() {}\n",
	})

	// Place hosted_helper under a .pub-cache/hosted/pub.dev path and wire it into package_config.json.
	hostedLib := filepath.Join(t.TempDir(), ".pub-cache", "hosted", "pub.dev", "hosted_helper-1.0.0", "lib")
	if err := os.MkdirAll(hostedLib, 0o755); err != nil {
		t.Fatal(err)
	}
	hostedFile := filepath.Join(hostedLib, "helper.dart")
	if err := os.WriteFile(hostedFile, []byte("const h = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgCfgPath := filepath.Join(fx.root, ".dart_tool", "package_config.json")
	cfgBytes, err := os.ReadFile(pkgCfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatal(err)
	}
	pkgs := cfg["packages"].([]any)
	pkgs = append(pkgs, map[string]any{
		"name":       "hosted_helper",
		"rootUri":    "file://" + filepath.Dir(hostedLib),
		"packageUri": "lib/",
	})
	cfg["packages"] = pkgs
	updatedCfg, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pkgCfgPath, updatedCfg, 0o644); err != nil {
		t.Fatal(err)
	}

	run := func() *Report {
		t.Helper()
		settle()
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:        fx.root,
			Jobs:        1,
			ChunkSize:   10,
			ResultCache: true,
			Out:         &out,
			Err:         &errOut,
			Reporter:    "expanded",
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}

	if rep := run(); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("cold run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	if rep := run(); !rep.OK() || rep.Testers != 0 {
		t.Fatalf("warm run expected cache hit, got testers=%d", rep.Testers)
	}

	// In-place edit to hosted pub-cache file MUST invalidate the cache!
	if err := os.WriteFile(hostedFile, []byte("const h = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rep := run(); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("in-place edit to hosted pub-cache file must invalidate cache, got testers=%d", rep.Testers)
	}

	// Non-executable flutter_tester must cause openResultCache to bypass replay.
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(env.Tester, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(env.Tester, 0o755)
	sess := openResultCache(env, Options{Root: fx.root, ResultCache: true}, GeneratedDir(fx.root), pkgCfgPath, nil, []TestFile{{Path: filepath.Join(fx.root, "test", "pkg_test.dart")}})
	if sess != nil {
		t.Fatalf("expected openResultCache to return nil when flutter_tester is not executable")
	}
}

func TestSymlinkedDartTestYAMLResolvesIncludeLexically(t *testing.T) {
	tmp := t.TempDir()
	sharedDir := filepath.Join(tmp, "shared")
	pkgDir := filepath.Join(tmp, "pkg")
	if err := os.MkdirAll(sharedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pkgDir, ".config"), 0o755); err != nil {
		t.Fatal(err)
	}
	sharedYAML := filepath.Join(sharedDir, "base.yaml")
	if err := os.WriteFile(sharedYAML, []byte("include: .config/options.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgInclude := filepath.Join(pkgDir, ".config", "options.yaml")
	if err := os.WriteFile(pkgInclude, []byte("tags:\n  fast: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgYAML := filepath.Join(pkgDir, "dart_test.yaml")
	if err := os.Symlink(sharedYAML, pkgYAML); err != nil {
		t.Fatal(err)
	}

	hashTree := func() []byte {
		var buf bytes.Buffer
		idx := loadFileIndex(filepath.Join(tmp, "idx.bin"))
		wc := newWatchedCollector()
		if !hashDartTestConfigTree(&buf, idx, pkgYAML, map[string]bool{}, wc) {
			t.Fatal("hashDartTestConfigTree returned false")
		}
		return buf.Bytes()
	}

	h1 := hashTree()
	if err := os.WriteFile(pkgInclude, []byte("tags:\n  slow: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2 := hashTree()
	if bytes.Equal(h1, h2) {
		t.Fatal("editing package-local .config/options.yaml included via symlinked dart_test.yaml must change hash")
	}
}

func TestPruneResultCacheEvictsOldestEntries(t *testing.T) {
	dir := t.TempDir()
	b0 := filepath.Join(dir, "aa")
	if err := os.MkdirAll(b0, 0o755); err != nil {
		t.Fatal(err)
	}
	names := []string{"a1.bin", "a2.bin", "a3.bin", "a4.bin"}
	baseTime := time.Unix(1_700_000_000, 0)
	for i, name := range names {
		p := filepath.Join(b0, name)
		if err := os.WriteFile(p, bytes.Repeat([]byte{'x'}, 100), 0o644); err != nil {
			t.Fatal(err)
		}
		ts := baseTime.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	staleTmp := filepath.Join(b0, "stale.bin.tmp-12345")
	if err := os.WriteFile(staleTmp, []byte("partial"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTmpTime := time.Now().Add(-10 * time.Minute)
	if err := os.Chtimes(staleTmp, oldTmpTime, oldTmpTime); err != nil {
		t.Fatal(err)
	}
	pruneResultCache(dir, 2, 1000)
	if _, err := os.Stat(staleTmp); !os.IsNotExist(err) {
		t.Fatalf("expected stale .tmp-* file to be pruned")
	}
	for _, oldName := range []string{"a1.bin", "a2.bin"} {
		if _, err := os.Stat(filepath.Join(b0, oldName)); !os.IsNotExist(err) {
			t.Fatalf("expected oldest entry %s to be pruned", oldName)
		}
	}
	for _, keepName := range []string{"a3.bin", "a4.bin"} {
		if _, err := os.Stat(filepath.Join(b0, keepName)); err != nil {
			t.Fatalf("expected newer entry %s to remain: %v", keepName, err)
		}
	}
}

func TestExtractDirectiveURIsWithAnnotations(t *testing.T) {
	src := `
@TestOn('vm')
library /* ; */ foo;

@deprecated import 'a.dart';
@TestOn('vm') import 'b.dart' if (dart.library.io) 'c.dart' as io;
@pragma('vm:prefer-inline') export 'd.dart';
@deprecated part 'e.dart';

void main() {}
`
	got := extractDirectiveURIs(src)
	want := []string{"a.dart", "b.dart", "c.dart", "d.dart", "e.dart"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("extractDirectiveURIs = %v, want %v", got, want)
	}
}

func TestResultCacheHostedDirAndAnnotatedImportInvalidation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_RESULT_CACHE", "")

	fx := newFakeRunFixture(t, map[string]string{
		"hosted_test.dart": "@deprecated import '../lib/hosted/client.dart';\nvoid main() {}\n",
	})
	hostedDir := filepath.Join(fx.root, "lib", "hosted")
	if err := os.MkdirAll(hostedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	clientFile := filepath.Join(hostedDir, "client.dart")
	if err := os.WriteFile(clientFile, []byte("const ver = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	run := func() *Report {
		t.Helper()
		settle()
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:        fx.root,
			Jobs:        1,
			ChunkSize:   10,
			ResultCache: true,
			Out:         &out,
			Err:         &errOut,
			Reporter:    "expanded",
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}

	if rep := run(); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("cold run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	if rep := run(); !rep.OK() || rep.Testers != 0 {
		t.Fatalf("warm run expected cache hit, got testers=%d", rep.Testers)
	}

	// Edit lib/hosted/client.dart (reached via @deprecated import AND inside a
	// user directory named "hosted") -> MUST invalidate result cache!
	if err := os.WriteFile(clientFile, []byte("const ver = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rep := run(); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("edit to @deprecated-imported lib/hosted/client.dart must invalidate cache, got testers=%d", rep.Testers)
	}
}

func TestTestrunnerModifiedAtOrAfterAllowsForTheClockTick(t *testing.T) {
	start := time.Unix(1000, 500_000_000)
	if !modifiedAtOrAfter(start.Add(-4*time.Millisecond), start) {
		t.Error("a file time one clock tick before the start must count as after it")
	}
	if modifiedAtOrAfter(start.Add(-time.Second+time.Millisecond), start) {
		t.Error("a file written well before the start must not count")
	}
}

// In CI every run is the first one in its checkout: it creates build/ and must still store.
func TestResultCacheStoresWhenAssetsAreBuiltInAFreshCheckout(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	settle()
	for i, wantTesters := range []int{1, 0} {
		rep, err := Run(context.Background(), Options{
			Root: fx.root, Jobs: 1, ChunkSize: 10, ResultCache: true, Reporter: "expanded",
			EnsureAssets: func(context.Context) error {
				bundle := filepath.Join(fx.root, "build", "unit_test_assets")
				if wantTesters == 0 {
					return nil
				}
				if err := os.RemoveAll(filepath.Join(fx.root, "build")); err != nil {
					return err
				}
				if err := os.MkdirAll(bundle, 0o755); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(bundle, "AssetManifest.bin"), []byte("x"), 0o644)
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if rep.Testers != wantTesters {
			t.Fatalf("run %d started %d testers, want %d", i+1, rep.Testers, wantTesters)
		}
	}
}

func TestMaybePruneResultCacheThrottled(t *testing.T) {
	dir := t.TempDir()
	b0 := filepath.Join(dir, "aa")
	if err := os.MkdirAll(b0, 0o755); err != nil {
		t.Fatal(err)
	}
	// First call writes .last-prune stamp.
	maybePruneResultCache(dir)
	stamp := filepath.Join(dir, resultLastPruneStamp)
	st1, err := os.Stat(stamp)
	if err != nil {
		t.Fatalf("expected .last-prune stamp: %v", err)
	}
	// Second immediate call is throttled and leaves stamp untouched.
	time.Sleep(15 * time.Millisecond)
	maybePruneResultCache(dir)
	st2, err := os.Stat(stamp)
	if err != nil {
		t.Fatal(err)
	}
	if !st1.ModTime().Equal(st2.ModTime()) {
		t.Fatalf("expected second maybePruneResultCache call to be throttled")
	}
}

func TestFailingFileExtraDepsSkipsUnresolvedImports(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"missing_import_test.dart": "import 'package:nonexistent_pkg/x.dart';\nvoid main() {}\n",
		"valid_import_test.dart":   "import '../lib/local.dart';\nvoid main() {}\n",
	})
	if err := os.MkdirAll(filepath.Join(fx.root, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fx.root, "lib", "local.dart"), []byte("const x = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	r := &runner{
		opts: Options{Root: fx.root},
		env:  env,
	}
	if _, ok := r.failingFileExtraDeps(filepath.Join(fx.root, "test", "missing_import_test.dart")); ok {
		t.Fatal("expected unresolved package import to reject single-file error caching")
	}
	if _, ok := r.failingFileExtraDeps(filepath.Join(fx.root, "test", "valid_import_test.dart")); !ok {
		t.Fatal("expected resolved local import to allow single-file error caching")
	}

	// Hidden-directory local import is skipped by packageDartSnapshot's walk
	// and MUST be returned in ExtraPaths so edits invalidate the error cache.
	hiddenDir := filepath.Join(fx.root, ".hidden")
	if err := os.MkdirAll(hiddenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hiddenFile := filepath.Join(hiddenDir, "answer.dart")
	if err := os.WriteFile(hiddenFile, []byte("const ans = 42;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hiddenTest := filepath.Join(fx.root, "test", "hidden_import_test.dart")
	if err := os.WriteFile(hiddenTest, []byte("import '../.hidden/answer.dart';\nvoid main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	extra, ok := r.failingFileExtraDeps(hiddenTest)
	if !ok {
		t.Fatal("expected hidden-dir local import to resolve cleanly")
	}
	foundHidden := false
	for _, p := range extra {
		if p == hiddenFile {
			foundHidden = true
		}
	}
	if !foundHidden {
		t.Fatalf("expected %s in ExtraPaths, got %v", hiddenFile, extra)
	}

	// Chunk-level errorPartitionCache must ALSO include .hidden/answer.dart so
	// editing it invalidates tryLoadErrorPartitionCache (not just per-file cache).
	cacheDir := filepath.Join(fx.root, ".dart_tool", "dartgo_test", "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunkItems := []Item{{Path: hiddenTest}}
	failures := []cachedCompileFailure{{Path: hiddenTest, Diagnostics: "test/hidden_import_test.dart:2:1: Error: Undefined name 'answer'"}}
	r.saveErrorPartitionCache(cacheDir, 0, "k1234567890abcdef", "entry1", nil, failures, time.Time{})
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 0, "k1234567890abcdef", "entry1", chunkItems, "", ""); !hit {
		t.Fatal("expected chunk errorPartitionCache hit before editing .hidden/answer.dart")
	}
	if err := os.WriteFile(hiddenFile, []byte("const ans = 43;\nconst answer = 43;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 0, "k1234567890abcdef", "entry1", chunkItems, "", ""); hit {
		t.Fatal("editing .hidden/answer.dart must invalidate chunk errorPartitionCache")
	}

	// Pre-upgrade unversioned (schema=0) chunk error record must be rejected.
	legacyJSON := `{"key":"k1234567890abcdef","entrypointHash":"entry1","pkgSnapshot":"` + packageDartSnapshot(fx.root, nil, nil) + `","goodPaths":[],"failures":[{"path":"` + hiddenTest + `","diagnostics":"old"}]}`
	if err := os.WriteFile(errorCachePath(cacheDir, 0, "k1234567890abcdef"), []byte(legacyJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 0, "k1234567890abcdef", "entry1", chunkItems, "", ""); hit {
		t.Fatal("legacy schema=0 errorPartitionCache record must be rejected on upgrade")
	}

	// Symlinked directory import (lib/link/answer.dart -> external dir) is not
	// walked by packageDartSnapshot and MUST be added to ExtraPaths so editing
	// the external target invalidates both chunk and per-file error caches.
	extDir := t.TempDir()
	extTarget := filepath.Join(extDir, "answer.dart")
	if err := os.WriteFile(extTarget, []byte("const ans = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extDir, filepath.Join(fx.root, "lib", "link")); err != nil {
		t.Fatal(err)
	}
	symTest := filepath.Join(fx.root, "test", "sym_import_test.dart")
	if err := os.WriteFile(symTest, []byte("import '../lib/link/answer.dart';\nvoid main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	symItems := []Item{{Path: symTest}}
	symFailures := []cachedCompileFailure{{Path: symTest, Diagnostics: "test/sym_import_test.dart:2:1: Error: Undefined name 'answer'"}}
	r.saveErrorPartitionCache(cacheDir, 1, "k2234567890abcdef", "entry2", nil, symFailures, time.Time{})
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 1, "k2234567890abcdef", "entry2", symItems, "", ""); !hit {
		t.Fatal("expected symlink-import error cache hit before editing external target")
	}
	if err := os.WriteFile(extTarget, []byte("const ans = 1;\nconst answer = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 1, "k2234567890abcdef", "entry2", symItems, "", ""); hit {
		t.Fatal("editing symlinked external target must invalidate chunk and per-file error caches")
	}

	// Retargeting lib/link to a DIFFERENT directory whose answer.dart has the
	// EXACT SAME size and mtime must ALSO invalidate both chunk and per-file caches!
	r.saveErrorPartitionCache(cacheDir, 2, "k3234567890abcdef", "entry3", nil, symFailures, time.Time{})
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 2, "k3234567890abcdef", "entry3", symItems, "", ""); !hit {
		t.Fatal("expected hit before retargeting lib/link")
	}
	stOld, err := os.Stat(extTarget)
	if err != nil {
		t.Fatal(err)
	}
	extDir2 := t.TempDir()
	extTarget2 := filepath.Join(extDir2, "answer.dart")
	// Exact same length as extTarget ("const ans = 1;\nconst answer = 2;\n" = 33 bytes).
	if err := os.WriteFile(extTarget2, []byte("const ans = 9;\nconst answer = 9;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(extTarget2, stOld.ModTime(), stOld.ModTime()); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(fx.root, "lib", "link")
	if err := os.Remove(linkPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extDir2, linkPath); err != nil {
		t.Fatal(err)
	}
	if _, hit := r.tryLoadErrorPartitionCache(cacheDir, 2, "k3234567890abcdef", "entry3", symItems, "", ""); hit {
		t.Fatal("retargeting lib/link to same-size same-mtime file must invalidate chunk and per-file error caches")
	}
}

func TestSharedSymlinkGlobalAndLocalDartTestYAML(t *testing.T) {
	tmp := t.TempDir()
	sharedDir := filepath.Join(tmp, "shared")
	globalDir := filepath.Join(tmp, "home")
	pkgDir := filepath.Join(tmp, "pkg")
	for _, d := range []string{sharedDir, globalDir, filepath.Join(pkgDir, ".config")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sharedYAML := filepath.Join(sharedDir, "base.yaml")
	if err := os.WriteFile(sharedYAML, []byte("include: .config/options.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	globalYAML := filepath.Join(globalDir, ".dart_test.yaml")
	localYAML := filepath.Join(pkgDir, "dart_test.yaml")
	if err := os.Symlink(sharedYAML, globalYAML); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sharedYAML, localYAML); err != nil {
		t.Fatal(err)
	}
	pkgInclude := filepath.Join(pkgDir, ".config", "options.yaml")
	if err := os.WriteFile(pkgInclude, []byte("tags:\n  a: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	hashBoth := func() []byte {
		var buf bytes.Buffer
		idx := loadFileIndex(filepath.Join(tmp, "idx.bin"))
		wc := newWatchedCollector()
		if !hashDartTestConfigTree(&buf, idx, globalYAML, map[string]bool{}, wc) {
			t.Fatal("global hash failed")
		}
		if !hashDartTestConfigTree(&buf, idx, localYAML, map[string]bool{}, wc) {
			t.Fatal("local hash failed")
		}
		return buf.Bytes()
	}

	h1 := hashBoth()
	if err := os.WriteFile(pkgInclude, []byte("tags:\n  b: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2 := hashBoth()
	if bytes.Equal(h1, h2) {
		t.Fatal("shared symlink between global and local dart_test.yaml must not suppress local include")
	}
}

func TestResultCacheHashesRunnerHarnessAndHandlesInProjectJSONFileReporter(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_RESULT_CACHE", "")

	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
	})
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}

	// Wire a real test_core package into flutter_tools/package_config.json (used
	// by GenerateRoot() even though a_test.dart never imports test_core).
	testCoreLib := filepath.Join(t.TempDir(), "test_core", "lib")
	if err := os.MkdirAll(filepath.Join(testCoreLib, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	execFile := filepath.Join(testCoreLib, "src", "executable.dart")
	platFile := filepath.Join(testCoreLib, "src", "platform.dart")
	if err := os.WriteFile(execFile, []byte("Future<void> main(List<String> args) async {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(platFile, []byte("void registerPlatformPlugin(Object a, Object b) {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	toolsPC := filepath.Join(env.FlutterRoot, "packages", "flutter_tools", ".dart_tool", "package_config.json")
	toolsCfg := `{"configVersion":2,"packages":[{"name":"test_core","rootUri":"file://` + filepath.Dir(testCoreLib) + `","packageUri":"lib/"}]}`
	if err := os.WriteFile(toolsPC, []byte(toolsCfg), 0o644); err != nil {
		t.Fatal(err)
	}

	// Simulate --file-reporter json:report.json inside the project root.
	reportPath := filepath.Join(fx.root, "report.json")
	runWithFileReporter := func(onEnsure func()) *Report {
		t.Helper()
		f, err := os.Create(reportPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		WaitClockTick() // as testcli.Run does
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:              fx.root,
			Jobs:              1,
			ChunkSize:         10,
			ResultCache:       true,
			Out:               &out,
			Err:               &errOut,
			JSON:              []io.Writer{f},
			IgnoreOutputPaths: []string{reportPath},
			Reporter:          "expanded",
			EnsureAssets: func(context.Context) error {
				if onEnsure != nil {
					onEnsure()
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}

	if rep := runWithFileReporter(nil); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("cold run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	// Warm run MUST hit despite in-project report.json being written during cold run!
	if rep := runWithFileReporter(nil); !rep.OK() || rep.Testers != 0 {
		t.Fatalf("warm run with in-project --file-reporter must hit cache, got testers=%d", rep.Testers)
	}

	// Editing test_core/src/executable.dart (runner harness dep) MUST invalidate!
	if err := os.WriteFile(execFile, []byte("Future<void> main(List<String> args) async { print(1); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rep := runWithFileReporter(nil); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("edit to test_core runner harness must invalidate cache, got testers=%d", rep.Testers)
	}

	// Mutating a resolved asset source during EnsureAssets must prevent storing!
	assetSrc := filepath.Join(t.TempDir(), "ext_asset.txt")
	if err := os.WriteFile(assetSrc, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-5 * time.Second)
	if err := os.Chtimes(assetSrc, old, old); err != nil {
		t.Fatal(err)
	}
	runWithAssetRace := func(mutateDuringEnsure bool) *Report {
		t.Helper()
		settle()
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:        fx.root,
			Jobs:        1,
			ChunkSize:   10,
			ResultCache: true,
			Out:         &out,
			Err:         &errOut,
			Reporter:    "expanded",
			ResolveAssetInputs: func() ([]string, []string, bool) {
				return []string{assetSrc}, []string{filepath.Dir(assetSrc)}, true
			},
			EnsureAssets: func(context.Context) error {
				if mutateDuringEnsure {
					time.Sleep(10 * time.Millisecond)
					_ = os.WriteFile(assetSrc, []byte("v2"), 0o644)
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}
	// Run with mid-EnsureAssets edit: must NOT publish under v2's key!
	if rep := runWithAssetRace(true); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("race run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	// Next run sees v2 and MUST NOT get a stale hit from the raced run!
	if rep := runWithAssetRace(false); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("post-race run must miss cache (raced run must not have stored), got testers=%d", rep.Testers)
	}

	// Adding a brand-new asset variant between lookup and post-EnsureAssets
	// snapshot (even when preAssetDirs didn't watch the variant dir) must also
	// disable storing via preAssetHash != snap.assetHash.
	variantDir := t.TempDir()
	baseAsset := filepath.Join(variantDir, "logo.png")
	newVariant := filepath.Join(variantDir, "logo2x.png")
	if err := os.WriteFile(baseAsset, []byte("1x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(baseAsset, old, old); err != nil {
		t.Fatal(err)
	}
	includeVariant := false
	runVariantRace := func(addDuringEnsure bool) *Report {
		t.Helper()
		settle()
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:        fx.root,
			Jobs:        1,
			ChunkSize:   10,
			ResultCache: true,
			Out:         &out,
			Err:         &errOut,
			Reporter:    "expanded",
			ResolveAssetInputs: func() ([]string, []string, bool) {
				if includeVariant {
					return []string{baseAsset, newVariant}, nil, true
				}
				return []string{baseAsset}, nil, true
			},
			EnsureAssets: func(context.Context) error {
				if addDuringEnsure {
					_ = os.WriteFile(newVariant, []byte("2x"), 0o644)
					includeVariant = true
				}
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}
	if rep := runVariantRace(true); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("variant race run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	if rep := runVariantRace(false); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("new variant added during EnsureAssets must not publish under new variant key, got testers=%d", rep.Testers)
	}

	// ExpectedBundleDigest mismatch (bundle mutated between EnsureAssets
	// verification and refreshStoreSnapshot) must disable storing.
	runBundleMismatch := func(wantDigest string) *Report {
		t.Helper()
		settle()
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:                 fx.root,
			Jobs:                 1,
			ChunkSize:            10,
			ResultCache:          true,
			Out:                  &out,
			Err:                  &errOut,
			Reporter:             "expanded",
			ExpectedBundleDigest: func() string { return wantDigest },
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		return rep
	}
	if rep := runBundleMismatch("mismatched-bundle-digest"); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("mismatch run failed: ok=%v testers=%d", rep.OK(), rep.Testers)
	}
	// Because the prior run's store was disabled by the bundle digest mismatch,
	// a subsequent normal run must still miss (no poisoned cache entry stored).
	if rep := runBundleMismatch("still-mismatched"); !rep.OK() || rep.Testers == 0 {
		t.Fatalf("post-mismatch run must miss cache, got testers=%d", rep.Testers)
	}
}

func TestResultCacheKeyChangesAcrossDartSDKVersion(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "void main() {}\n",
	})
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	sdkVer := filepath.Join(env.FlutterRoot, "bin", "cache", "dart-sdk", "version")
	engineVer := filepath.Join(env.FlutterRoot, "bin", "internal", "engine.version")
	if err := os.MkdirAll(filepath.Dir(engineVer), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sdkVer, []byte("3.14.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(engineVer, []byte("eng-1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pc, err := FindPackageConfig(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{Root: fx.root, AppName: "app"}
	snap1, err := computeRunBaseHash(env, opts, pc, nil, loadFileIndex(""))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sdkVer, []byte("3.14.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap2, err := computeRunBaseHash(env, opts, pc, nil, loadFileIndex(""))
	if err != nil {
		t.Fatal(err)
	}
	if snap1.hash == snap2.hash {
		t.Fatal("computeRunBaseHash must change when dart-sdk/version changes")
	}
	if err := os.WriteFile(engineVer, []byte("eng-2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap3, err := computeRunBaseHash(env, opts, pc, nil, loadFileIndex(""))
	if err != nil {
		t.Fatal(err)
	}
	if snap2.hash == snap3.hash {
		t.Fatal("computeRunBaseHash must change when bin/internal/engine.version changes")
	}
}

// A test can read FLUTTER_ROOT, which is the resolved folder of the SDK, not the link to it.
func TestResultCacheKeyChangesWhenTheFlutterLinkMoves(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	env, err := FindEnv()
	if err != nil {
		t.Fatal(err)
	}
	pc, err := FindPackageConfig(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "flutter")
	hash := func(target string) [32]byte {
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		env := env
		env.FlutterRoot = link
		snap, err := computeRunBaseHash(env, Options{Root: fx.root, AppName: "app"}, pc, nil, loadFileIndex(""))
		if err != nil {
			t.Fatal(err)
		}
		return snap.hash
	}
	if a, b := t.TempDir(), t.TempDir(); hash(a) == hash(b) {
		t.Fatal("computeRunBaseHash must change when the link to the Flutter SDK moves")
	}
}

func TestScanSourceAndKeyTreatFlutterRootLikeFlutterTest(t *testing.T) {
	for _, src := range []string{
		`final r = Platform.environment['FLUTTER_ROOT'];`,
		`final r = Platform.environment["FLUTTER_ROOT"];`,
		`final r = Platform.environment.containsKey('FLUTTER_ROOT');`,
	} {
		if flags, env := scanSource(src); flags != 0 || len(env) != 0 {
			t.Errorf("scanSource(%q) = (flags=%b, env=%v), want (0, nil)", src, flags, env)
		}
	}

	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "import 'dart:io';\nvoid main() { Platform.environment['FLUTTER_ROOT']; }\n",
	})
	root := os.Getenv("FLUTTER_ROOT")
	if err := os.WriteFile(filepath.Join(root, "bin", "flutter"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	pc, err := FindPackageConfig(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	tf := TestFile{Path: filepath.Join(fx.root, "test", "a_test.dart")}
	keyFor := func(flutterRoot, pathPrefix string) suiteKey {
		t.Helper()
		t.Setenv("FLUTTER_ROOT", flutterRoot)
		t.Setenv("PATH", pathPrefix+string(filepath.ListSeparator)+os.Getenv("PATH"))
		env, err := FindEnv()
		if err != nil {
			t.Fatal(err)
		}
		idx := loadFileIndex("")
		snap, err := computeRunBaseHash(env, Options{Root: fx.root, AppName: "app"}, pc, nil, idx)
		if err != nil {
			t.Fatal(err)
		}
		pkgImports, err := mergedPackageImportMap(fx.root, env.FlutterRoot)
		if err != nil {
			t.Fatal(err)
		}
		closure := newDartClosureHasher(idx, pkgImports, fx.root, localPathDepRoots(pc, fx.root, env.FlutterRoot))
		k, ok := closure.testFileKey(snap.hash, tf)
		if !ok {
			t.Fatal("testFileKey rejected FLUTTER_ROOT test")
		}
		return k
	}
	kPath := keyFor("", filepath.Join(root, "bin"))
	kEnv := keyFor(root, "")
	if kPath.env || kEnv.env {
		t.Fatalf("FLUTTER_ROOT should not mark suiteKey.env: path=%v env=%v", kPath.env, kEnv.env)
	}
	if kPath.hex != kEnv.hex {
		t.Fatalf("suiteKey differed between PATH (%s) and FLUTTER_ROOT (%s) for the same SDK", kPath.hex, kEnv.hex)
	}
}

// A tester crash fails the run even when the files pass on their own afterwards. Storing
// those passes would make the next run succeed without running anything.
func TestResultCacheDoesNotStoreARerunAfterACrash(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n", "b_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	tester := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin", "cache", "artifacts", "engine", HostEngineDir(runtime.GOOS, runtime.GOARCH), "flutter_tester")
	script, err := os.ReadFile(tester)
	if err != nil {
		t.Fatal(err)
	}
	crash := "\nif grep -q a_test \"$DARTGO_TEST_SPEC\" && grep -q b_test \"$DARTGO_TEST_SPEC\"; then exit 3; fi\n"
	if err := os.WriteFile(tester, []byte(strings.Replace(string(script), "\n", crash, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	for run := 1; run <= 2; run++ {
		settle()
		rep, err := Run(context.Background(), Options{Root: fx.root, Jobs: 1, ChunkSize: 10, Batch: 10, ResultCache: true, Reporter: "expanded"})
		if err != nil {
			t.Fatal(err)
		}
		if rep.OK() || rep.Testers != 3 {
			t.Errorf("run %d: OK %v with %d testers, want a failed run with 3", run, rep.OK(), rep.Testers)
		}
	}
}

// Files that a checkout or an archive wrote in the same clock tick can have the same size and
// times. Moving one into the place of the other must still be noticed.
func TestFileIndexTellsApartFilesOfTheSameTick(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a", "data.dart"), filepath.Join(dir, "b", "data.dart")
	sameTimes := func() bool {
		for _, f := range []string{a, b} {
			if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
				t.Fatal(err)
			}
			_ = os.Remove(f)
		}
		for f, text := range map[string]string{a: "one", b: "two"} {
			if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		x, _ := StatFileStamp(a)
		y, _ := StatFileStamp(b)
		return x.MtimeNs == y.MtimeNs && x.CtimeNs == y.CtimeNs
	}
	for try := 0; !sameTimes(); try++ {
		if try == 1000 {
			t.Skip("this file system keeps exact times")
		}
	}
	settle()
	idx := loadFileIndex("")
	before, ok := idx.statOrHash(a, true)
	if !ok {
		t.Fatal("not hashed")
	}
	stamp, _ := StatFileStamp(a)
	dill := filepath.Join(dir, "a.dill")
	if err := os.WriteFile(dill, []byte("dill"), 0o644); err != nil {
		t.Fatal(err)
	}
	saveDepManifest(dill, "key", "entry", []string{"file://" + a}, "", time.Time{})
	if !verifyDepCache(dill, "key", "entry") {
		t.Fatal("an unchanged source was not accepted")
	}
	if err := os.Rename(filepath.Dir(a), filepath.Join(dir, "old")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Dir(b), filepath.Dir(a)); err != nil {
		t.Fatal(err)
	}
	if after, ok := idx.statOrHash(a, true); !ok || after.SHA256 == before.SHA256 {
		t.Error("the index returned the hash of the file that was moved away")
	}
	if FileStampsUnchangedSince(time.Now(), []FileStamp{stamp}) {
		t.Error("the stamp accepted another file")
	}
	if verifyDepCache(dill, "key", "entry") {
		t.Error("the compiled program of the file that was moved away was accepted")
	}
}

// A dep manifest written by an older dartgo has no "ino" field. On platforms that track
// inodes, verifyDepCache must treat it as a miss so a fresh manifest with inodes is written.
func TestVerifyDepCacheRejectsLegacyManifestWithoutIno(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("inode check is unix-only")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "a.dart")
	dill := filepath.Join(dir, "a.dill")
	if err := os.WriteFile(src, []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dill, []byte("dill"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := json.Marshal(map[string]any{
		"key":            "key",
		"entrypointHash": "entry",
		"files": []map[string]any{{
			"path":    src,
			"size":    st.Size(),
			"mtimeNs": st.ModTime().UnixNano(),
			"ctimeNs": ctimeNs(st),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(depManifestPath(dill), legacy, 0o644); err != nil {
		t.Fatal(err)
	}
	if verifyDepCache(dill, "key", "entry") {
		t.Error("verifyDepCache accepted a legacy manifest without ino")
	}
}

func TestPathStampChecksInode(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("inode check is unix-only")
	}
	dir := t.TempDir()
	settle()
	stamp, ok := StatPathStamp(dir)
	if !ok || stamp.Ino == 0 {
		t.Fatalf("StatPathStamp(%s) = (%+v, %v), want non-zero Ino", dir, stamp, ok)
	}
	if !PathStampsUnchangedSince(time.Now(), []PathStamp{stamp}) {
		t.Fatal("unchanged directory rejected by PathStampsUnchangedSince")
	}
	stamp.Ino++
	if PathStampsUnchangedSince(time.Now(), []PathStamp{stamp}) {
		t.Error("PathStampsUnchangedSince accepted a different inode")
	}
}
