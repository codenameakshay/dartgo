package testrunner

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
	}
	for _, src := range hermetic {
		if sourceIsNonHermetic(src) {
			t.Errorf("expected hermetic for %q", src)
		}
	}

	nonHermetic := []string{
		`final x = Platform.environment['HOME'];`,
		`final x = Platform.environment.containsKey('CI');`,
		`final x = Platform.environment;`,
		`Process.run('echo', ['hi']);`,
		`Socket.connect('localhost', 80);`,
		`RawSocket.connect('localhost', 80);`,
		`HttpServer.bind(InternetAddress.loopbackIPv4, 0);`,
		`ServerSocket.bind('127.0.0.1', 0);`,
		`WebSocket.connect('ws://localhost:8080');`,
		`final c = HttpClient();`,
	}
	for _, src := range nonHermetic {
		if !sourceIsNonHermetic(src) {
			t.Errorf("expected non-hermetic for %q", src)
		}
	}
}

func TestResultEntryCodecAndCorruptionRecovery(t *testing.T) {
	orig := cachedSuiteResult{
		Duration: 1.234,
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

func TestResultCacheEndToEndHitPartialAndInvalidation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")

	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "import '../lib/helper.dart';\nvoid main() {}\n",
		"b_test.dart": "void main() {}\n",
	})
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
		var out, errOut, jsonW bytes.Buffer
		assetsCalled := 0
		opts := Options{
			Root:      fx.root,
			Jobs:      2,
			ChunkSize: 10,
			Out:       &out,
			Err:       &errOut,
			JSON:      []io.Writer{&jsonW},
			Reporter:  "expanded",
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

	// 1. Cold run executes both files and populates result cache.
	rep1, out1, _, assets1 := run(nil)
	if !rep1.OK() || rep1.Testers == 0 || assets1 != 1 {
		t.Fatalf("cold run: ok=%v testers=%d assets=%d", rep1.OK(), rep1.Testers, assets1)
	}
	compilesAfterCold := fx.compileCalls(t)

	// 2. Warm 100% cache hit: 0 compiles, 0 testers, 0 EnsureAssets calls, identical normalized results!
	rep2, out2, _, assets2 := run(nil)
	if !rep2.OK() || rep2.Testers != 0 || assets2 != 0 {
		t.Fatalf("warm hit should run 0 testers and 0 EnsureAssets: ok=%v testers=%d assets=%d", rep2.OK(), rep2.Testers, assets2)
	}
	if fx.compileCalls(t) != compilesAfterCold {
		t.Fatalf("warm hit compiled again: %d vs %d", fx.compileCalls(t), compilesAfterCold)
	}
	if strings.Join(Normalize(rep1.Results), "\n") != strings.Join(Normalize(rep2.Results), "\n") {
		t.Fatalf("normalized results differ:\ncold=%v\nwarm=%v", Normalize(rep1.Results), Normalize(rep2.Results))
	}
	if !strings.Contains(out1, "All tests passed!") || !strings.Contains(out2, "All tests passed!") {
		t.Fatalf("expected passing expanded output:\n%s\n%s", out1, out2)
	}

	// 3. Different reporter (github) still hits the exact same cache entry!
	repGH, outGH, _, assetsGH := run(func(o *Options) { o.Reporter = "github" })
	if !repGH.OK() || repGH.Testers != 0 || assetsGH != 0 {
		t.Fatalf("github reporter should hit result cache: ok=%v testers=%d assets=%d out=%s", repGH.OK(), repGH.Testers, assetsGH, outGH)
	}

	// 4. Transitive library edit (lib/helper.dart) invalidates ONLY a_test.dart (partial cache hit!).
	if err := os.WriteFile(helperPath, []byte("const v = 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repPartial, _, _, assetsPartial := run(nil)
	if !repPartial.OK() || repPartial.Testers != 1 || assetsPartial != 1 {
		t.Fatalf("partial hit should run 1 tester for dirty a_test.dart: ok=%v testers=%d assets=%d", repPartial.OK(), repPartial.Testers, assetsPartial)
	}
	if len(Normalize(repPartial.Results)) != len(Normalize(rep1.Results)) {
		t.Fatalf("partial hit lost cached results: got %v, want %v", Normalize(repPartial.Results), Normalize(rep1.Results))
	}

	// 5. Next run is a 100% hit again.
	repWarm2, _, _, assetsWarm2 := run(nil)
	if !repWarm2.OK() || repWarm2.Testers != 0 || assetsWarm2 != 0 {
		t.Fatalf("post-partial warm hit failed: testers=%d assets=%d", repWarm2.Testers, assetsWarm2)
	}

	// 6. Non-.dart fixture edit invalidates the cache.
	if err := os.WriteFile(fixtureFile, []byte(`{"a":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repFix, _, _, _ := run(nil)
	if !repFix.OK() || repFix.Testers == 0 {
		t.Fatalf("fixture edit must invalidate cache, got testers=%d", repFix.Testers)
	}

	// 7. --dart-define change invalidates the cache.
	repDef, _, _, _ := run(func(o *Options) { o.Defines = []string{"ENV=staging"} })
	if !repDef.OK() || repDef.Testers == 0 {
		t.Fatalf("--dart-define change must invalidate cache, got testers=%d", repDef.Testers)
	}

	// 8. Bypass flags (NoCache, UpdateGoldens, SeedRandom, FailFast, HasNativeAssets, DARTGO_NO_CACHE=1).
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

	// 9. Non-hermetic test file is never cached.
	nhPath := filepath.Join(fx.root, "test", "nh_test.dart")
	if err := os.WriteFile(nhPath, []byte("import 'dart:io';\nvoid main() { Process.runSync('true', []); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repNH1, _, _, _ := run(func(o *Options) { o.Paths = []string{"test/nh_test.dart"} })
	repNH2, _, _, _ := run(func(o *Options) { o.Paths = []string{"test/nh_test.dart"} })
	if !repNH1.OK() || !repNH2.OK() || repNH1.Testers == 0 || repNH2.Testers == 0 {
		t.Fatalf("non-hermetic test must never be cached: testers=(%d, %d)", repNH1.Testers, repNH2.Testers)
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
	pruneResultCache(dir, 2, 1000)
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
library foo;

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
		var out, errOut bytes.Buffer
		rep, err := Run(context.Background(), Options{
			Root:      fx.root,
			Jobs:      1,
			ChunkSize: 10,
			Out:       &out,
			Err:       &errOut,
			Reporter:  "expanded",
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
