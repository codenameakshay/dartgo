//go:build unix

package testrunner

import (
	"context"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestFileIndexSkipsAFileThatCanStillChangeUnnoticed(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(f, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := loadFileIndex("")
	if _, ok := idx.statOrHash(f, false); !ok || len(idx.entries) != 0 {
		t.Fatalf("ok %v, %d entries for a file of the current clock tick", ok, len(idx.entries))
	}
	settle()
	if _, ok := idx.statOrHash(f, false); !ok || len(idx.entries) != 1 {
		t.Fatalf("ok %v, %d entries for a settled file", ok, len(idx.entries))
	}
}

func TestDartTestConfigTreeFollowsPresetIncludes(t *testing.T) {
	dir := t.TempDir()
	local, shared := filepath.Join(dir, "app", "dart_test.yaml"), filepath.Join(dir, "shared.yaml")
	os.Mkdir(filepath.Dir(local), 0o755)
	for p, text := range map[string]string{local: "presets:\n  ci:\n    include: ../shared.yaml\n", shared: "timeout: 2x\n"} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wc := newWatchedCollector()
	if !hashDartTestConfigTree(sha256.New(), loadFileIndex(""), local, map[string]bool{}, wc) || !wc.seenFile[shared] {
		t.Errorf("watched %v lack %s", wc.files, shared)
	}
}

// resultCacheTesters runs the package and returns how many testers it started.
func resultCacheTesters(t *testing.T, root string, change func(*Options)) int {
	t.Helper()
	settle()
	opts := Options{Root: root, Jobs: 1, ChunkSize: 10, ResultCache: true, Reporter: "expanded"}
	if change != nil {
		change(&opts)
	}
	rep, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return rep.Testers
}

func TestResultCacheFollowsTheSystemTimeZone(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("TZ", "")
	os.Unsetenv("TZ")
	old := localtimePath
	defer func() { localtimePath = old }()
	localtimePath = filepath.Join(t.TempDir(), "localtime")
	for i, zone := range []string{"UTC", "UTC", "IST", "IST"} {
		if b, _ := os.ReadFile(localtimePath); string(b) != zone {
			if err := os.WriteFile(localtimePath, []byte(zone), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got, want := resultCacheTesters(t, fx.root, nil), 1-i%2; got != want {
			t.Errorf("run %d in %s started %d testers, want %d", i+1, zone, got, want)
		}
	}
}

func TestResultCacheStoresWhenBuildIsALink(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	build, disk := filepath.Join(fx.root, "build"), filepath.Join(t.TempDir(), "build")
	if err := os.Rename(build, disk); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(disk, build); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{1, 0} {
		if got := resultCacheTesters(t, fx.root, nil); got != want {
			t.Errorf("run %d started %d testers, want %d", i+1, got, want)
		}
	}
}

// The first run in a checkout creates build/ and .dart_tool/ in the package folder, which is
// an input itself when an asset lies directly in it.
func TestResultCacheStoresTheFirstRunWithAnAssetInTheRoot(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	parent := filepath.Dir(fx.root)
	if err := os.Rename(filepath.Join(fx.root, ".dart_tool"), filepath.Join(parent, ".dart_tool")); err != nil {
		t.Fatal(err)
	}
	config := `{"configVersion":2,"packages":[{"name":"app","rootUri":"../app","packageUri":"lib/","languageVersion":"3.0"}]}`
	if err := os.WriteFile(filepath.Join(parent, ".dart_tool", "package_config.json"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(fx.root, "build")); err != nil {
		t.Fatal(err)
	}
	asset := filepath.Join(fx.root, ".env")
	if err := os.WriteFile(asset, []byte("A=1"), 0o644); err != nil {
		t.Fatal(err)
	}
	edit := false
	withAsset := func(o *Options) {
		o.ResolveAssetInputs = func() ([]string, []string, bool) { return []string{asset}, []string{fx.root}, true }
		o.EnsureAssets = func(context.Context) error {
			if edit {
				time.Sleep(time.Millisecond)
				if err := os.WriteFile(asset, []byte("A=2"), 0o644); err != nil {
					return err
				}
			}
			return os.MkdirAll(filepath.Join(fx.root, "build", "unit_test_assets"), 0o755)
		}
	}
	for i, want := range []int{1, 0} {
		if got := resultCacheTesters(t, fx.root, withAsset); got != want {
			t.Errorf("run %d started %d testers, want %d", i+1, got, want)
		}
	}
	// An asset edited while the bundle is built must still keep the result from being stored.
	if err := os.WriteFile(asset, []byte("A=3"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(fx.root, "build")); err != nil {
		t.Fatal(err)
	}
	edit = true
	resultCacheTesters(t, fx.root, withAsset)
	edit = false
	if got := resultCacheTesters(t, fx.root, withAsset); got != 1 {
		t.Errorf("the run an asset was edited in was stored: %d testers", got)
	}
}

func TestSourceFlagsFindsFileAccess(t *testing.T) {
	const opens, fixed, network, blind = fileFlagOpensFiles, fileFlagOpensFiles | fileFlagFixedPath, fileFlagNetwork, fileFlagBlind
	for src, want := range map[string]uint8{
		`final f = File(path);`:                                                                      opens,
		`final f = io.File (path);`:                                                                  opens,
		`final d = Directory.systemTemp;`:                                                            opens,
		`final s = FileStat.statSync(path);`:                                                         opens,
		`final s = "${File(path).readAsStringSync()}"`:                                               opens,
		`final f = File('$dir/a.txt');`:                                                              opens,
		`final f = File("""${dir}/a.txt""");`:                                                        opens,
		`final f = File('lib/a.dart');`:                                                              fixed,
		`final f = File( /* c */ "../a.txt");`:                                                       fixed,
		`final f = File(r'$a.txt');`:                                                                 fixed,
		`final d = Directory('lib/$name');`:                                                          fixed,
		`final d = Directory.current;`:                                                               fixed,
		`final b = FileStat.statSync('tool/a.dart');`:                                                fixed,
		`final f = File.new /* c */ ('tool/a.dart');`:                                                fixed,
		`Directory.systemTemp.createTempSync('a');`:                                                  opens,
		`final l = DynamicLibrary.open('build/a.so');`:                                               fixed | blind,
		`final l = DynamicLibrary.open('ole32.dll');`:                                                0,
		`final l = DynamicLibrary . open( "A.DLL", );`:                                               0,
		`final l = ffi.DynamicLibrary.open('ole32.dll');`:                                            0,
		`final l = ffi.DynamicLibrary.open('a.so');`:                                                 fixed | blind,
		`final l = DynamicLibrary /* c */ . /* c */ open /* c */ ( /* c */ 'ole32.dll' /* c */ , );`: 0,
		`final l = DynamicLibrary.open('ole32.dll')..lookup('f');`:                                   0,
		`final l = DynamicLibrary..toString();`:                                                      fixed | blind,
		`final l = DynamicLibrary.open('build/a.dll');`:                                              fixed | blind,
		`final l = DynamicLibrary.open(r'build\a.dll');`:                                             fixed | blind,
		`final l = DynamicLibrary.open(r'ole32.dll');`:                                               fixed | blind,
		`final l = DynamicLibrary.open('''ole32.dll''');`:                                            fixed | blind,
		`final l = DynamicLibrary.open("""ole32.dll""");`:                                            fixed | blind,
		`final l = DynamicLibrary.open('$name.dll');`:                                                fixed | blind,
		`final l = DynamicLibrary.open('a\x2fb.dll');`:                                               fixed | blind,
		"final l = DynamicLibrary.open(\"a.so\x00.dll\");":                                           fixed | blind,
		"final l = DynamicLibrary.open(\"a\rb.dll\");":                                               fixed | blind,
		`final l = DynamicLibrary.open('.dll');`:                                                     fixed | blind,
		`final l = DynamicLibrary.open('.hidden.dll');`:                                              fixed | blind,
		`final l = DynamicLibrary.open('a.dll' '/../b.so');`:                                         fixed | blind,
		`final l = DynamicLibrary.open('a.dll', extra);`:                                             fixed | blind,
		`final l = DynamicLibrary.openCustom('ole32.dll');`:                                          fixed | blind,
		`final l = DynamicLibrary.open(mac ? a : 'a.dll');`:                                          fixed | blind,
		`final l = DynamicLibrary.open('a.so');`:                                                     fixed | blind,
		`final l = DynamicLibrary.open`:                                                              fixed | blind,
		`final l = DynamicLibrary.`:                                                                  fixed | blind,
		`final l = DynamicLibrary.open(`:                                                             fixed | blind,
		`final l = DynamicLibrary.open('`:                                                            fixed | blind,
		`final l = DynamicLibrary.open('ole32.dll'`:                                                  fixed | blind,
		`final l = DynamicLibrary.open('ole32.dll',`:                                                 fixed | blind,
		`final l = DynamicLibrary.process();`:                                                        fixed | blind,
		`DynamicLibrary.open('ole32.dll'); File('a.txt');`:                                           fixed,
		`DynamicLibrary.open('ole32.dll'); HttpClient();`:                                            network,
		`DynamicLibrary.open('ole32.dll'); Process.runSync('ls', []);`:                               fileFlagNonHermetic,
		`DynamicLibrary.open('ole32.dll'); DynamicLibrary.open('a.so');`:                             fixed | blind,
		`final c = HttpClient();`:                                                                    network,
		`Socket.connect('localhost', 80);`:                                                           network,
		`WebSocket.connect('ws://localhost:8080');`:                                                  network,
		`IOOverrides.runZoned(f);`:                                                                   blind,
		`HttpOverrides.global = null;`:                                                               blind,
		`Zone . root.run(f);`:                                                                        fileFlagBlindTest,
		`ImmutableBuffer.fromFilePath(path);`:                                                        opens | fileFlagBlindTest,
		`ImmutableBuffer.fromFilePath('build/a.png');`:                                               fixed | fileFlagBlindTest | blind,
		`final f = File.fromRawPath(p);`:                                                             opens | blind,
		`Zone.current.run(f);`:                                                                       0,
		`File? f; List<File> all = [];`:                                                              0,
		`final f = MyFile('a.txt'); // File('a.txt')`:                                                0,
		`final s = "File('a.txt')";`:                                                                 0,
		`final f = File(`:                                                                            opens,
		`final f = File(r`:                                                                           opens,
	} {
		if got := sourceFlags(src); got != want {
			t.Errorf("sourceFlags(%q) = %b, want %b", src, got, want)
		}
	}
	if flags, env := scanSource(`DynamicLibrary.open('ole32.dll'); Platform.environment['FOO'];`); flags != 0 || !slices.Equal(env, []string{"FOO"}) {
		t.Errorf("scanSource after Windows DynamicLibrary: flags=%b env=%v, want 0 [FOO]", flags, env)
	}
}

func TestFileIndexRejectsOldMagic(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(f, []byte("import 'dart:ffi';\nfinal l = DynamicLibrary.open('ole32.dll');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settle()
	idxPath := filepath.Join(dir, fileIndexName)
	idx := loadFileIndex(idxPath)
	if _, ok := idx.statOrHash(f, true); !ok {
		t.Fatal("statOrHash failed")
	}
	idx.save()
	raw, err := os.ReadFile(idxPath)
	if err != nil {
		t.Fatal(err)
	}
	raw[3] = '4' // simulate a DGF4 index from before the magic bump
	if err := os.WriteFile(idxPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if old := loadFileIndex(idxPath); len(old.entries) != 0 {
		t.Fatalf("DGF4 index loaded %d entries, want 0", len(old.entries))
	}
}

func TestResultCacheInvalidatesOnDLLInPackageRoot(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{
		"a_test.dart": "import 'package:app/ffi.dart';\nvoid main() { ole; }\n",
	})
	t.Setenv("DARTGO_NO_CACHE", "")
	libFile := filepath.Join(fx.root, "lib", "ffi.dart")
	if err := os.MkdirAll(filepath.Dir(libFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(libFile, []byte("import 'dart:ffi';\nfinal ole = DynamicLibrary.open('ole32.dll');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resultCacheTesters(t, fx.root, nil); got != 1 {
		t.Fatalf("first run started %d testers, want 1", got)
	}
	if got := resultCacheTesters(t, fx.root, nil); got != 0 {
		t.Fatalf("second run started %d testers, want 0", got)
	}
	dll := filepath.Join(fx.root, "ole32.dll")
	if err := os.WriteFile(dll, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resultCacheTesters(t, fx.root, nil); got != 1 {
		t.Fatalf("run after adding ole32.dll started %d testers, want 1", got)
	}
	if err := os.WriteFile(dll, []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resultCacheTesters(t, fx.root, nil); got != 1 {
		t.Fatalf("run after editing ole32.dll started %d testers, want 1", got)
	}
}

func TestAppLibraryIsTrustedWithItsBlindSpots(t *testing.T) {
	for flags, want := range map[uint8][2]access{ // in lib/, elsewhere
		fileFlagBlind:     {accessBlind, accessBlind},
		fileFlagBlindTest: {0, accessBlind},
	} {
		if got := [2]access{accessFor(flags, true), accessFor(flags, false)}; got != want {
			t.Errorf("flags %b: %v, want %v", flags, got, want)
		}
	}
}

func TestBlindFileAPIsRejectedWithoutDartIO(t *testing.T) {
	for name, tc := range map[string]struct {
		files map[string]string
		want  bool // key accepted
	}{
		"ImmutableBuffer literal in test": {
			files: map[string]string{"test/a_test.dart": "import 'dart:ui';\nvoid main() { ImmutableBuffer.fromFilePath('../a.png'); }\n"},
			want:  false,
		},
		"ImmutableBuffer dynamic in test": {
			files: map[string]string{"test/a_test.dart": "import 'dart:ui';\nvoid main() { final p = '../a.png'; ImmutableBuffer.fromFilePath(p); }\n"},
			want:  false,
		},
		"ImmutableBuffer dynamic in lib": {
			files: map[string]string{
				"lib/img.dart":     "import 'dart:ui';\nFuture<void> f(String p) async { await ImmutableBuffer.fromFilePath(p); }\n",
				"test/a_test.dart": "import 'package:app/img.dart';\nvoid main() { f('a'); }\n",
			},
			want: true,
		},
		"ImmutableBuffer literal in lib": {
			files: map[string]string{
				"lib/img.dart":     "import 'dart:ui';\nFuture<void> f() async { await ImmutableBuffer.fromFilePath('build/a.png'); }\n",
				"test/a_test.dart": "import 'package:app/img.dart';\nvoid main() { f(); }\n",
			},
			want: false,
		},
		"DynamicLibrary in local lib": {
			files: map[string]string{
				"lib/ffi.dart":     "import 'dart:ffi';\nObject open(String p) => DynamicLibrary.open(p);\n",
				"test/a_test.dart": "import 'package:app/ffi.dart';\nvoid main() { open('a.dylib'); }\n",
			},
			want: false,
		},
		"DynamicLibrary of Windows in local lib": {
			files: map[string]string{
				"lib/ffi.dart":     "import 'dart:ffi';\nfinal ole = DynamicLibrary.open('ole32.dll');\n",
				"test/a_test.dart": "import 'package:app/ffi.dart';\nvoid main() {}\n",
			},
			want: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if real, err := filepath.EvalSymlinks(root); err == nil {
				root = real
			}
			cfgDir := filepath.Join(root, ".dart_tool")
			if err := os.MkdirAll(cfgDir, 0o755); err != nil {
				t.Fatal(err)
			}
			cfg := filepath.Join(cfgDir, "package_config.json")
			if err := os.WriteFile(cfg, []byte(`{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/"}]}`), 0o644); err != nil {
				t.Fatal(err)
			}
			for rel, body := range tc.files {
				p := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			imports, err := mergedPackageImportMap(root, "")
			if err != nil {
				t.Fatal(err)
			}
			d := newDartClosureHasher(loadFileIndex(""), imports, root, localPathDepRoots(cfg, root, ""))
			_, ok := d.testFileKey([32]byte{}, TestFile{Path: filepath.Join(root, "test/a_test.dart")})
			if ok != tc.want {
				t.Errorf("ok = %v, want %v", ok, tc.want)
			}
		})
	}
}

// A test that can read a file the key does not cover must run every time when no observer
// recorded what it read. The fake testers have none.
func TestResultCacheRunsTestsThatCanReadUntrackedFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("DARTGO_RESULT_CACHE", "")

	rerun := []string{"direct", "reexport", "helper", "outside", "fixture_lib"}
	fx := newFakeRunFixture(t, map[string]string{
		"direct_test.dart":      "import 'dart:io';\nvoid main() { read(); }\n",
		"reexport_test.dart":    "import 'package:universal_io/io.dart';\nvoid main() { File(path); }\n",
		"helper_test.dart":      "import 'helper.dart';\nvoid main() {}\n",
		"helper.dart":           "import 'dart:io';\n",
		"outside_test.dart":     "import '../../shared.dart';\nvoid main() {}\n",
		"fixture_lib_test.dart": "import '../lib/fixture.dart';\nvoid main() {}\n",
		"app_test.dart":         "import '../lib/store.dart';\nvoid main() {}\n",
		"plain_test.dart":       "void main() {}\n",
	})
	for path, src := range map[string]string{
		"../shared.dart":   "import 'dart:io';\n",
		"lib/fixture.dart": "import 'dart:io';\nString read() => File('tool/data.dart').readAsStringSync();\n",
		"lib/store.dart":   "import 'dart:io';\nString read(String p) => File(p).readAsStringSync();\n",
	} {
		path = filepath.Join(fx.root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(name string) int {
		t.Helper()
		settle()
		rep, err := Run(context.Background(), Options{
			Root: fx.root, Jobs: 1, ResultCache: true, Out: io.Discard, Err: io.Discard,
			Reporter: "expanded", Paths: []string{"test/" + name + "_test.dart"},
			EnsureAssets: func(context.Context) error { return nil },
		})
		if err != nil || !rep.OK() {
			t.Fatalf("%s: err=%v", name, err)
		}
		return rep.Testers
	}
	for _, name := range append(rerun, "app", "plain") {
		first, second := run(name), run(name)
		if want := slices.Contains(rerun, name); first == 0 || (second != 0) != want {
			t.Errorf("%s: testers %d, then %d; want it to run again: %v", name, first, second, want)
		}
	}
}

// Where a file lies decides which rule it gets, also when packages are laid out unusually.
func TestFileAccessRuleFollowsThePackageLayout(t *testing.T) {
	const opens, fixed = "import 'dart:io';\n", "import 'dart:io';\nfinal f = File('tool/a.dart');\n"
	for name, tc := range map[string]struct {
		packages string
		files    map[string]string
		test     string
		want     bool
	}{
		"app library": {`{"name":"app","rootUri":"../","packageUri":"lib/"}`,
			map[string]string{"app/test/a_test.dart": "import 'package:app/a.dart';\n", "app/lib/a.dart": opens}, "app/test/a_test.dart", true},
		"test in lib": {`{"name":"app","rootUri":"../","packageUri":"lib/"}`,
			map[string]string{"app/lib/a_test.dart": opens}, "app/lib/a_test.dart", false},
		"empty packageUri": {`{"name":"app","rootUri":"../","packageUri":""}`,
			map[string]string{"app/test/a_test.dart": "import 'helper.dart';\n", "app/test/helper.dart": opens}, "app/test/a_test.dart", false},
		"package in the lib of another": {`{"name":"app","rootUri":"../","packageUri":"lib/"},{"name":"outer","rootUri":"../../","packageUri":"./"}`,
			map[string]string{"app/test/a_test.dart": "import 'helper.dart';\n", "app/test/helper.dart": opens}, "app/test/a_test.dart", false},
		"dependency behind a link": {`{"name":"app","rootUri":"../","packageUri":"lib/"},{"name":"dep","rootUri":"../../link","packageUri":"lib/"}`,
			map[string]string{"app/test/a_test.dart": "import 'package:dep/a.dart';\n", "dep/lib/a.dart": fixed}, "app/test/a_test.dart", false},
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(dir, "app")
			config := filepath.Join(root, ".dart_tool", "package_config.json")
			tc.files["app/.dart_tool/package_config.json"] = `{"configVersion":2,"packages":[` + tc.packages + `]}`
			for path, text := range tc.files {
				path = filepath.Join(dir, path)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink("dep", filepath.Join(dir, "link")); err != nil {
				t.Fatal(err)
			}
			imports, err := mergedPackageImportMap(root, "")
			if err != nil {
				t.Fatal(err)
			}
			d := newDartClosureHasher(loadFileIndex(""), imports, root, localPathDepRoots(config, root, ""))
			key, ok := d.testFileKey([32]byte{}, TestFile{Path: filepath.Join(dir, tc.test)})
			if !ok || key.observed == tc.want {
				t.Errorf("ok %v, needs a record: %v, want %v", ok, key.observed, !tc.want)
			}
		})
	}
}

// Only a package of the pub cache is trusted, not every checkout below a folder named hosted.
func TestLocalPathDepsBelowAFolderNamedHosted(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dep, pub := filepath.Join(base, "hosted", "dep"), filepath.Join(base, "cache", "hosted", "pub.dev", "a-1.2.3+4")
	config := filepath.Join(base, "hosted", "app", ".dart_tool", "package_config.json")
	for _, dir := range []string{dep, pub, filepath.Dir(config)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	text := `{"configVersion":2,"packages":[{"name":"dep","rootUri":"../../dep"},{"name":"a","rootUri":"file://` + pub + `"}]}`
	if err := os.WriteFile(config, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := localPathDepRoots(config, filepath.Join(base, "hosted", "app"), ""); !slices.Equal(got, []string{dep}) {
		t.Errorf("local packages %q, want %q", got, dep)
	}
}

func TestLocalPathDepRootsCustomPubCacheAndHostedVersionName(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// A local path dependency under a folder named "hosted" whose own folder name looks like a
	// version (not hosted/<host>/<pkg>-<ver>) must still be treated as a local path dependency.
	localVer := filepath.Join(base, "hosted", "dep-1.2.3")
	// A custom-named pub cache (PUB_CACHE unset) with hosted and git deps (git listed first).
	pubHosted := filepath.Join(base, "my_cache", "hosted", "pub.dev", "a-1.2.3+4")
	pubGit := filepath.Join(base, "my_cache", "git", "gpkg-0123456789abcdef0123456789abcdef01234567")
	pubGitSub := filepath.Join(base, "solo_cache", "git", "mono-fedcba9876543210fedcba9876543210fedcba98", "packages", "sub")
	// A relative PUB_CACHE containing a non-standard directory layout.
	relCachePkg := filepath.Join(base, "rel_cache", "custom", "relpkg")
	appDir := filepath.Join(base, "hosted", "app")
	config := filepath.Join(appDir, ".dart_tool", "package_config.json")
	for _, dir := range []string{localVer, pubHosted, pubGit, pubGitSub, relCachePkg, filepath.Dir(config)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	text := `{"configVersion":2,"packages":[` +
		`{"name":"dep","rootUri":"../../dep-1.2.3"},` +
		`{"name":"gpkg","rootUri":"file://` + pubGit + `"},` +
		`{"name":"sub","rootUri":"file://` + pubGitSub + `"},` +
		`{"name":"relpkg","rootUri":"file://` + relCachePkg + `"},` +
		`{"name":"a","rootUri":"file://` + pubHosted + `"}` +
		`]}`
	if err := os.WriteFile(config, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	t.Setenv("PUB_CACHE", "rel_cache")
	if got := localPathDepRoots(config, appDir, ""); !slices.Equal(got, []string{localVer}) {
		t.Errorf("local packages %q, want %q", got, []string{localVer})
	}
}
