package testcli

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func fileTime(seconds int) time.Time { return time.Now().Add(time.Duration(seconds) * time.Second) }

func TestParseFlags(t *testing.T) {
	dir := t.TempDir()
	cfg, why := Parse([]string{
		"test/a_test.dart", "--no-pub", "-j4", "--name", "a.b", "--name=c", "--plain-name", "x,y",
		"-t", "a || b", "--exclude-tags=golden", "--fail-fast", "--run-skipped", "--timeout", "2x",
		"--update-goldens", "--test-randomize-ordering-seed", "7", "-r", "json", "--file-reporter", "json:out/e.json",
		"--no-test-assets", "--dartgo-verbose", "--dart-define=A=1", "-DB=2", "test",
	}, dir)
	if why != "" {
		t.Fatalf("handed off: %s", why)
	}
	want := Config{
		Paths: []string{"test/a_test.dart", "test"}, Names: []string{"a.b", "c"}, PlainNames: []string{"x,y"},
		Tags: []string{"a || b"}, ExcludeTags: []string{"golden"}, Jobs: 4, UpdateGoldens: true, FailFast: true, RunSkipped: true,
		Timeout: "2x", Seed: "7", Reporter: "json", FileReporter: "out/e.json", Defines: []string{"A=1", "B=2"},
		Pub: false, TestAssets: false, Verbose: true,
	}
	cfg.Flutter = nil
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got  %+v\nwant %+v", cfg, want)
	}
}

func TestParseDefaultsAndLongForms(t *testing.T) {
	cfg, why := Parse([]string{"--concurrency=3", "--exclude-tags", "golden", "--no-fail-fast"}, t.TempDir())
	if why != "" || cfg.Jobs != 3 || !cfg.Pub || !cfg.TestAssets || cfg.FailFast || !reflect.DeepEqual(cfg.ExcludeTags, []string{"golden"}) {
		t.Fatalf("got %+v, %q", cfg, why)
	}
}

func TestParseHandsOffWhatItCannotReproduce(t *testing.T) {
	for _, args := range [][]string{
		{"--preset", "ci"}, {"-P", "ci"}, {"--no-deprecated-js-interop"}, {"--coverage"}, {"--start-paused", "test/a_test.dart"}, {"--platform=chrome"},
		{"--no-track-widget-creation"},
		{"-d", "linux"}, {"--wasm"}, {"-h"}, {"--help"}, {"--flavor=x"}, {"--total-shards=2"}, {"--total-shards=2", "--shard-index=0"}, {"--shard-index=0"},
		{"-r", "failures-only"}, {"--reporter=nope"}, {"--file-reporter", "expanded:out.txt"}, {"--file-reporter=json:"},
		{"-j", "0"}, {"-j", "x"}, {"--concurrency="}, {"--tags="}, {"--test-randomize-ordering-seed=x"},
		{"test/a_test.dart?line=10"}, {"test/a_test.dart?name=x", "test/b_test.dart"}, {"--pub=false"}, {"-v"}, {"--verbose"}, {"-vj4"}, {"--name"}, {"-N", "x"}, {"--bogus"},
		{"--dart-define-from-file=missing.json"},
	} {
		if _, why := Parse(args, t.TempDir()); why == "" {
			t.Errorf("%v was not handed off", args)
		}
	}
}

func TestParseNewSupportedFlags(t *testing.T) {
	cfg, why := Parse([]string{
		"--suppress-analytics", "--platform=tester",
		"--track-widget-creation", "--no-dds", "--no-color",
		"--total-shards=1", "--shard-index=0", "test/a_test.dart",
	}, t.TempDir())
	if why != "" || cfg.ParseErr != "" {
		t.Fatalf("unexpected handoff=%q parseErr=%q", why, cfg.ParseErr)
	}
}

func TestParseMachineHandsOff(t *testing.T) {
	// flutter's --machine also installs an EventPrinter on stdout.
	if _, why := Parse([]string{"--machine", "test/a_test.dart"}, t.TempDir()); why == "" {
		t.Fatal("--machine was not handed off")
	}
}

func TestParseColorFlagsDoNotForceReporterColor(t *testing.T) {
	base, _ := Parse([]string{"test/a_test.dart"}, t.TempDir())
	for _, f := range []string{"--color", "--no-color"} {
		cfg, why := Parse([]string{f, "test/a_test.dart"}, t.TempDir())
		if why != "" {
			t.Fatalf("%s handed off: %s", f, why)
		}
		cfg.Flutter = base.Flutter
		if !reflect.DeepEqual(cfg, base) {
			t.Errorf("%s changed the config: %+v vs %+v", f, cfg, base)
		}
	}
}

func TestParsePathQuerySelectors(t *testing.T) {
	cfg, why := Parse([]string{"test/a_test.dart?name=foo&name=bar"}, t.TempDir())
	if why != "" {
		t.Fatalf("handed off: %s", why)
	}
	if !reflect.DeepEqual(cfg.Paths, []string{"test/a_test.dart"}) ||
		!reflect.DeepEqual(cfg.Names, []string{"foo", "bar"}) {
		t.Fatalf("got %+v", cfg)
	}
	// Multiple paths sharing identical query are translated.
	cfg, why = Parse([]string{"test/a_test.dart?name=ok", "test/b_test.dart?name=ok"}, t.TempDir())
	if why != "" || !reflect.DeepEqual(cfg.Paths, []string{"test/a_test.dart", "test/b_test.dart"}) ||
		!reflect.DeepEqual(cfg.Names, []string{"ok"}) {
		t.Fatalf("got %+v, %q", cfg, why)
	}
	// Differing queries, directory query, line/col, or unknown query keys hand off.
	for _, args := range [][]string{
		{"test/a_test.dart?name=a", "test/b_test.dart?name=b"},
		{"test/a_test.dart", "test/b_test.dart?name=b"},
		{"test/?name=a"},
		{"test/a_test.dart?line=12&col=3"},
		{"test/a_test.dart?unknown=1"},
		{"test/a_test.dart?plain-name=x"},
		{"test/a_test.dart?name=x&full-name=y"},
		{"test/a_test.dart?full-name=x&full-name=y"},
	} {
		if _, why := Parse(args, t.TempDir()); why == "" {
			t.Errorf("%v should have handed off", args)
		}
	}
}

func TestParseDartgoFlagErrorsDoNotHandOff(t *testing.T) {
	for _, args := range [][]string{
		{"--dartgo-batch=abc"},
		{"--dartgo-batch=-1"},
		{"--dartgo-batch"},
		{"--dartgo-chunk=nope"},
		{"--dartgo-idle-timeout=nope"},
		{"--dartgo-tester-concurrency=-1"},
		{"--dartgo-verbose=true"},
		{"--dartgo-results"},
	} {
		cfg, why := Parse(args, t.TempDir())
		if cfg.ParseErr == "" || why != "" {
			t.Errorf("%v: want ParseErr and no handoff, got ParseErr=%q why=%q", args, cfg.ParseErr, why)
		}
	}
}

func TestParseKeepsOriginalArgumentsMinusDartgoFlags(t *testing.T) {
	cfg, why := Parse([]string{"--dartgo-results", "r.tsv", "--dartgo-no-cache", "--dartgo-result-cache", "test/a_test.dart", "--dartgo-idle-timeout=5s", "-j2"}, t.TempDir())
	if why != "" || cfg.Results != "r.tsv" || !cfg.NoCache || !cfg.ResultCache || cfg.IdleTimeout.Seconds() != 5 {
		t.Fatalf("got %+v, %q", cfg, why)
	}
	if want := []string{"test/a_test.dart", "-j2"}; !reflect.DeepEqual(cfg.Flutter, want) {
		t.Fatalf("flutter args %v, want %v", cfg.Flutter, want)
	}
}

func TestParseDoubleDashEndsOptions(t *testing.T) {
	cfg, why := Parse([]string{"--", "-odd_test.dart"}, t.TempDir())
	if why != "" || !reflect.DeepEqual(cfg.Paths, []string{"-odd_test.dart"}) {
		t.Fatalf("got %+v, %q", cfg, why)
	}
}

func TestHandOffPreservesOptionValuesAndPaths(t *testing.T) {
	for _, tc := range []struct{ args, want []string }{
		{[]string{"--dartgo-compile-only", "--coverage", "test/a_test.dart"}, []string{"--coverage", "test/a_test.dart"}},
		{[]string{"--coverage", "--", "--dartgo-results", "test/a_test.dart"}, []string{"--coverage", "--", "--dartgo-results", "test/a_test.dart"}},
		{[]string{"--name", "--dartgo-compile-only", "--coverage"}, []string{"--name", "--dartgo-compile-only", "--coverage"}},
		{[]string{"-d", "--dartgo-batch", "--dartgo-compile-only"}, []string{"-d", "--dartgo-batch"}},
		{[]string{"--DartDefines", "--dartgo-batch", "--dartgo-compile-only"}, []string{"--DartDefines", "--dartgo-batch"}},
		{[]string{"--dartgo-unknown", "test/a_test.dart"}, []string{"--dartgo-unknown", "test/a_test.dart"}},
	} {
		cfg, why := Parse(tc.args, t.TempDir())
		if why == "" || !reflect.DeepEqual(cfg.Flutter, tc.want) {
			t.Errorf("%q: got argv %q and reason %q; want %q on hand-off", tc.args, cfg.Flutter, why, tc.want)
		}
	}
}

func TestFlutterArgumentSyntax(t *testing.T) {
	cfg, why := Parse([]string{"--no-pub=true", "-t=slow", "-D=KEY=val"}, t.TempDir())
	if why != "" || cfg.Pub || !reflect.DeepEqual(cfg.Tags, []string{"=slow"}) || !reflect.DeepEqual(cfg.Defines, []string{"=KEY=val"}) {
		t.Fatalf("got %+v, %q", cfg, why)
	}
	for _, args := range [][]string{
		{"-j=2"}, {"--reporter=invalid", "--reporter=json"}, {"--name=two\nlines"},
		{"test/a_test.dart:42"}, {"test/*_test.dart"}, {"test/[ab]_test.dart"},
	} {
		if _, why := Parse(args, t.TempDir()); why == "" {
			t.Errorf("%q was not handed off", args)
		}
	}
}

func TestRandomSeedIsResolvedOnce(t *testing.T) {
	cfg, why := Parse([]string{"--test-randomize-ordering-seed=random"}, t.TempDir())
	if _, err := strconv.ParseUint(cfg.Seed, 10, 32); why != "" || err != nil {
		t.Fatalf("got %+v, %q", cfg, why)
	}
}

func TestDartDefineFromFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.json", `{"B": "two", "A": true, "N": 3}`)
	write("b.json", `{"B": "override"}`)
	cfg, why := Parse([]string{"--dart-define-from-file=a.json", "--dart-define-from-file", "b.json", "--dart-define=A=cli"}, dir)
	if why != "" {
		t.Fatalf("handed off: %s", why)
	}
	if want := []string{"B=override", "A=true", "N=3", "A=cli"}; !reflect.DeepEqual(cfg.Defines, want) {
		t.Fatalf("defines %v, want %v", cfg.Defines, want)
	}
	write("env.env", "# comment\nA=1 # trailing\nQUOTED=\"hello # world\"\nSINGLE='a=b'\nBACK=`tick`\nEMPTY=\n")
	write("frac.json", `{"F": 1.5, "Z": 0.0, "E": 1e5}`)
	cfg, why = Parse([]string{"--dart-define-from-file=env.env", "--dart-define-from-file=frac.json"}, dir)
	if why != "" {
		t.Fatalf(".env + float JSON handed off: %s", why)
	}
	if want := []string{"A=1", "QUOTED=hello # world", "SINGLE=a=b", "BACK=tick", "EMPTY=", "F=1.5", "Z=0.0", "E=100000.0"}; !reflect.DeepEqual(cfg.Defines, want) {
		t.Fatalf("defines %v, want %v", cfg.Defines, want)
	}
	write("multiline.env", "A=\"\"\"multi\n")
	write("bad.env", "not a valid line\n")
	write("nest.json", `{"M": {"a": 1}}`)
	write("trailing.json", `{"A": true} junk`)
	write("overflow.json", `{"A": 9223372036854775808}`)
	for _, f := range []string{"multiline.env", "bad.env", "nest.json", "trailing.json", "overflow.json"} {
		if _, why := Parse([]string{"--dart-define-from-file", f}, dir); why == "" {
			t.Errorf("%s was not handed off", f)
		}
	}
}

func TestPubGetNeeded(t *testing.T) {
	root := t.TempDir()
	if !pubGetNeeded(root, "3.50.1") {
		t.Fatal("missing package config must need pub get")
	}
	if err := os.MkdirAll(filepath.Join(root, ".dart_tool"), 0755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		".dart_tool/package_config.json": `{"generator":"pub","packages":[]}`,
		".dart_tool/version":             "3.50.1",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	old := resolutionUpToDate
	t.Cleanup(func() { resolutionUpToDate = old })
	calls := 0
	fresh := true
	resolutionUpToDate = func(dir string) bool {
		calls++
		if dir != root {
			t.Fatalf("resolution directory = %q", dir)
		}
		return fresh
	}
	if pubGetNeeded(root, "3.50.1") || calls != 1 {
		t.Fatal("must ask pub, not compare timestamps")
	}
	fresh = false
	if !pubGetNeeded(root, "3.50.1") {
		t.Fatal("stale resolution must run pub get")
	}
	calls = 0
	if !pubGetNeeded(root, "3.50.2") || calls != 0 {
		t.Fatal("version mismatch must run pub get")
	}
	if err := os.WriteFile(filepath.Join(root, ".dart_tool/package_config.json"), []byte(`{"generator":"melos"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if pubGetNeeded(root, "3.50.1") {
		t.Fatal("third-party generator must be left alone")
	}
	// Flutter 3.50.1 ignores malformed workspace refs and uses the local config.
	if err := os.MkdirAll(filepath.Join(root, ".dart_tool/pub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".dart_tool/pub/workspace_ref.json"), []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	if pubGetNeeded(root, "3.50.1") {
		t.Fatal("malformed ref must fall back to local config")
	}
}

func TestPubGetNeededBefore314(t *testing.T) {
	defer sdkver.Set("3.14.4")
	sdkver.Set("3.13.7")
	old := resolutionUpToDate
	t.Cleanup(func() { resolutionUpToDate = old })
	resolutionUpToDate = func(string) bool {
		t.Fatal("Flutter < 3.48 must compare timestamps, not run dart pub")
		return false
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".dart_tool", "pub"), 0o755); err != nil {
		t.Fatal(err)
	}
	older := time.Now().Add(-time.Hour)
	newer := time.Now()
	write := func(rel, body string, mtime time.Time) {
		p := filepath.Join(root, rel)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	write(".dart_tool/package_config.json", `{"generator":"pub","packages":[]}`, newer)
	write(".dart_tool/version", "3.47.8", newer)
	write("pubspec.lock", "", newer)
	write("pubspec.yaml", "name: x\n", older)
	if pubGetNeeded(root, "3.47.8") {
		t.Fatal("fresh timestamps must skip pub get")
	}
	write("pubspec.yaml", "name: x\n", newer.Add(time.Second))
	if !pubGetNeeded(root, "3.47.8") {
		t.Fatal("newer pubspec.yaml must trigger pub get")
	}
	write("pubspec.yaml", "name: x\n", older)
	// Malformed workspace_ref.json forces pub get before Flutter 3.50.
	write(".dart_tool/pub/workspace_ref.json", "{", newer)
	if !pubGetNeeded(root, "3.47.8") {
		t.Fatal("malformed workspace_ref.json must need pub get before 3.50")
	}
	// Valid workspace_ref.json pointing to a directory (no package_config.json appended) forces pub get.
	ws := filepath.Join(root, "ws")
	if err := os.MkdirAll(filepath.Join(ws, ".dart_tool"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("ws/.dart_tool/package_config.json", `{"generator":"pub","packages":[]}`, newer)
	write("ws/.dart_tool/version", "3.47.8", newer)
	write("ws/pubspec.lock", "", newer)
	write(".dart_tool/pub/workspace_ref.json", `{"workspaceRoot":"../../ws"}`, newer)
	if !pubGetNeeded(root, "3.47.8") {
		t.Fatal("directory workspaceRoot must need pub get before 3.50")
	}
}

func TestPubGetNeededOnInvalidCacheMetadata(t *testing.T) {
	for _, tc := range []struct{ config, ref string }{
		{`null`, ""},
		{"{\"generator\":\"\xff\"}", ""},
		{`{"generator":"melos","packages":[]}`, `{"workspaceRoot":""}`},
	} {
		root := t.TempDir()
		for path, content := range map[string]string{
			".dart_tool/package_config.json":    tc.config,
			".dart_tool/pub/workspace_ref.json": tc.ref,
			".dart_tool/version":                "3.50.1",
			"pubspec.lock":                      "",
			"pubspec.yaml":                      "name: x\n",
		} {
			if path == ".dart_tool/pub/workspace_ref.json" && content == "" {
				continue
			}
			file := filepath.Join(root, path)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			if path == "pubspec.yaml" {
				old := time.Now().Add(-time.Hour)
				if err := os.Chtimes(file, old, old); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !PubGetNeeded(root, "3.50.1") {
			t.Errorf("cannot skip Flutter prep with config %q, ref %q", tc.config, tc.ref)
		}
	}
}

func TestPubGetNeededRequiresLockFileAndKnownFlutterVersion(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		lockDir       bool
	}{
		{"lock directory", "3.50.1", true},
		{"unknown Flutter version", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, ".dart_tool"), 0755); err != nil {
				t.Fatal(err)
			}
			for path, content := range map[string]string{
				"pubspec.yaml":                   "name: x\n",
				".dart_tool/package_config.json": `{"generator":"pub","packages":[]}`,
				".dart_tool/version":             tc.version,
			} {
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			lock := filepath.Join(root, "pubspec.lock")
			var err error
			if tc.lockDir {
				err = os.Mkdir(lock, 0755)
			} else {
				err = os.WriteFile(lock, nil, 0644)
			}
			if err != nil {
				t.Fatal(err)
			}
			old := time.Now().Add(-time.Hour)
			if err := os.Chtimes(filepath.Join(root, "pubspec.yaml"), old, old); err != nil {
				t.Fatal(err)
			}
			if !PubGetNeeded(root, tc.version) {
				t.Fatal("incomplete cache metadata must not skip Flutter pub get")
			}
		})
	}
}

func TestPubGetNeededWithAbsoluteWorkspaceReference(t *testing.T) {
	root := t.TempDir()
	workspace := t.TempDir()
	if err := os.Mkdir(filepath.Join(workspace, ".dart_tool"), 0755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(workspace, ".dart_tool", "package_config.json")
	if err := os.WriteFile(config, []byte(`{"generator":"melos","packages":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	ref := filepath.Join(root, ".dart_tool", "pub", "workspace_ref.json")
	if err := os.MkdirAll(filepath.Dir(ref), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ref, []byte(`{"workspaceRoot":`+strconv.Quote(workspace)+`}`), 0644); err != nil {
		t.Fatal(err)
	}
	if PubGetNeeded(root, "3.50.1") {
		t.Fatal("Flutter skips pub for the third-party workspace package config")
	}
	if err := os.WriteFile(ref, []byte(`{"WorkspaceRoot":`+strconv.Quote(workspace)+`}`), 0644); err != nil {
		t.Fatal(err)
	}
	if !PubGetNeeded(root, "3.50.1") {
		t.Fatal("Flutter ignores a workspace reference with the wrong key case")
	}
}

func TestPubspecAssetPaths(t *testing.T) {
	got := pubspecAssetPaths(`name: x
dependencies:
  flutter:
    sdk: flutter
flutter:
  uses-material-design: true
  assets:
    - assets/a.png
    - assets/dir/
    - path: assets/flavored/
      flavors:
        - dev
    - "assets/quoted.png"  # note
  fonts:
    - family: Roboto
      fonts:
        - asset: fonts/R.ttf
          weight: 700
  shaders:
    - shaders/x.frag
other:
  assets:
    - not/here
`)
	want := []string{"assets/a.png", "assets/dir/", "assets/flavored/", "assets/quoted.png", "fonts/R.ttf", "shaders/x.frag"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	flow := pubspecAssetPaths("flutter:\n  assets: [a/, b.png]\n")
	if !reflect.DeepEqual(flow, []string{"a/", "b.png"}) {
		t.Fatalf("flow list: %v", flow)
	}
}

func TestAssetsFresh(t *testing.T) {
	root := t.TempDir()
	put := func(rel, body string, age int) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		at := fileTime(age)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		old := fileTime(-100)
		_ = os.Chtimes(filepath.Dir(p), old, old)
	}
	put("pubspec.yaml", "name: x\nflutter:\n  assets:\n    - assets/\n", -100)
	put("pubspec.lock", "", -100)
	put(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"x","rootUri":"../","packageUri":"lib/"}]}`, -100)
	put("assets/a.txt", "a", -100)
	put("build/unit_test_assets/AssetManifest.bin", "m", -10)
	if err := writeAssetsStamp(root, "key"); err != nil {
		t.Fatal(err)
	}
	cache, sdk := filepath.Join(root, "cache"), filepath.Join(root, "sdk")
	if !assetsFresh(root, "key", cache, sdk) {
		t.Fatal("up to date assets were rebuilt")
	}
	if assetsFresh(root, "other", cache, sdk) {
		t.Fatal("a different Flutter build must rebuild")
	}
	put("assets/a.txt", "changed", 0)
	if assetsFresh(root, "key", cache, sdk) {
		t.Fatal("a changed asset must rebuild")
	}
	put("assets/a.txt", "a", -100)
	put("assets/new.txt", "n", 0)
	if assetsFresh(root, "key", cache, sdk) {
		t.Fatal("a new asset in a listed directory must rebuild")
	}
	os.Remove(filepath.Join(root, "assets", "new.txt"))
	put("assets/.keep", "", -100)
	_ = os.Chtimes(filepath.Join(root, "assets"), fileTime(-100), fileTime(-100))
	if !assetsFresh(root, "key", cache, sdk) {
		t.Fatal("assets should be fresh again")
	}
	put("pubspec.yaml", "name: x\nflutter:\n  assets:\n    - assets/\n", 0)
	if assetsFresh(root, "key", cache, sdk) {
		t.Fatal("a changed pubspec must rebuild")
	}
	for _, manifest := range []string{
		"name: x\nflutter: {assets: [assets/]}\n",
		"name: x\nflutter:\n  assets: [\n    assets/a.txt,\n  ]\n",
	} {
		put("pubspec.yaml", manifest, -100)
		if !assetsFresh(root, "key", cache, sdk) {
			t.Fatalf("YAML parser should handle flow asset declaration: %q", manifest)
		}
	}
	for _, manifest := range []string{
		"name: x\nflutter: [invalid\n",
		"name: x\nflutter:\n  assets:\n    - path: assets/a.txt\n      transformers:\n        - package: foo\n",
	} {
		put("pubspec.yaml", manifest, -100)
		if assetsFresh(root, "key", cache, sdk) {
			t.Fatalf("invalid or transformer asset declaration must not be marked fresh: %q", manifest)
		}
	}
	put("pubspec.yaml", "name: x\nflutter:\n  assets:\n    - assets/\n", -100)
	put("build/test_cache/flavor.txt", "another_flavor", -100)
	if assetsFresh(root, "key", cache, sdk) {
		t.Fatal("the unflavored run reused another flavor's bundle")
	}
	if err := os.Remove(filepath.Join(root, "build", "test_cache", "flavor.txt")); err != nil {
		t.Fatal(err)
	}
	if !assetsFresh(root, "key", cache, sdk) {
		t.Fatal("an unflavored bundle should be reusable again")
	}
	put("hook/build.dart", "void main() {}", -100)
	if assetsFresh(root, "key", cache, sdk) {
		t.Fatal("Flutter must revalidate inputs for native hooks")
	}
}

func TestParseGitHubWithJSONFileReporterAndSeed(t *testing.T) {
	cfg, why := Parse([]string{"-r", "github", "--file-reporter=json:events.json", "--test-randomize-ordering-seed=7"}, t.TempDir())
	if why != "" || cfg.Reporter != "github" || cfg.FileReporter != "events.json" || cfg.Seed != "7" {
		t.Fatalf("got %+v, handoff %q", cfg, why)
	}
}

func TestRepeatableTagSelectors(t *testing.T) {
	cfg, why := Parse([]string{"-t", "a || b", "--tags=c", "-x", "golden", "--exclude-tags=slow"}, t.TempDir())
	if why != "" || !reflect.DeepEqual(cfg.Tags, []string{"a || b", "c"}) ||
		!reflect.DeepEqual(cfg.ExcludeTags, []string{"golden", "slow"}) {
		t.Fatalf("got %+v, %q", cfg, why)
	}
}

func TestPubResolutionUsesFlutterSDK(t *testing.T) {
	if proc.Windows {
		t.Skip("a script cannot stand in for dart.exe")
	}
	// Resolved, as the code resolves the flutter binary (macOS temp dirs are symlinks).
	sdk, _ := filepath.EvalSymlinks(t.TempDir())
	flutter := filepath.Join(sdk, "bin", "flutter")
	dart := filepath.Join(sdk, "bin", "cache", "dart-sdk", "bin", "dart")
	for _, path := range []string{flutter, dart} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(flutter, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.EvalSymlinks(t.TempDir())
	script := "#!/bin/sh\n" +
		"[ \"$FLUTTER_ROOT\" = " + strconv.Quote(sdk) + " ] || exit 1\n" +
		"[ \"$PWD\" = " + strconv.Quote(root) + " ] || exit 1\n" +
		"[ \"$*\" = " + strconv.Quote("pub --suppress-analytics --directory "+root+" check-resolution-up-to-date") + " ]\n"
	if err := os.WriteFile(dart, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLUTTER_ROOT", sdk)
	if !resolutionUpToDate(root) {
		t.Fatal("must use Flutter's Dart and pub resolution command")
	}
	if err := os.WriteFile(dart, []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if resolutionUpToDate(root) {
		t.Fatal("failed resolution check must require pub get")
	}
}
