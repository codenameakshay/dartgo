//go:build unix

package testcli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/dircache"
	"github.com/codenameakshay/dartgo/internal/testrunner"
)

// hookFlutter is a flutter whose `test` does what the real one does for a package with a build
// hook: it writes the library, native_assets.json with absolute paths, the bundle and the
// records of the hook runner. It counts its runs in $DARTGO_PROBES.
const hookFlutter = `#!/bin/sh
set -e
echo run >> "$DARTGO_PROBES"
root=$(pwd -P)
sleep "${DARTGO_PROBE_SLEEP:-0}"
na=build/native_assets/$HOOK_OS
mkdir -p $na build/unit_test_assets
cp "$HOOK_LIB" $na/libadd.so
printf '{"format-version":[1,0,0],"native-assets":{"x":{"package:native_add/a.dart":["absolute","%s/%s/libadd.so"]}}}' "$root" "$na" > $na/native_assets.json
if [ -n "$HOOK_LIST" ]; then echo "$HOOK_LIST" | sed "s|ROOT|$root|g" > $na/native_assets.json; fi
cp $na/native_assets.json build/unit_test_assets/NativeAssetsManifest.json
printf probe > build/unit_test_assets/AssetManifest.bin
rec=.dart_tool/hooks_runner/native_add/1
mkdir -p $rec
add=$(cd ../native_add && pwd -P)
echo '{"config":{}}' > $rec/input.json
echo "{\"assets\":[{\"type\":\"${HOOK_ASSET_TYPE:-code_assets/code}\"}]}" > $rec/output.json
echo "$rec/hook.dill: $add/hook/build.dart" > $rec/hook.dill.d
echo "{\"file_system\":[{\"path\":\"$root/.dart_tool/package_config.json\"}]}" > $rec/hook.dependencies_hash_file.json
echo "{\"file_system\":[{\"path\":\"$add/src/add.c\"},{\"path\":\"$(cd .. && pwd -P)/shared/mul.c\"}],\"environment\":[{\"key\":\"PATH\"}]}" > $rec/dependencies.dependencies_hash_file.json
exit 79
`

type hookFixture struct {
	t      *testing.T
	env    testrunner.Env
	probes string // the file that counts the probes
}

func newHookFixture(t *testing.T) *hookFixture {
	t.Helper()
	sdk := t.TempDir()
	f := &hookFixture{t: t, probes: filepath.Join(sdk, "probes"), env: testrunner.Env{
		FlutterRoot: sdk, Version: map[string]any{"frameworkRevision": "f", "engineRevision": "e"},
	}}
	writeTestFile(t, filepath.Join(sdk, "bin/flutter"), hookFlutter)
	if err := os.Chmod(filepath.Join(sdk, "bin/flutter"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(sdk, "bin/cache/dart-sdk/version"), "3.14.0\n")
	// A real program stands for the library, because the cache reads what it loads.
	lib, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOOK_LIB", lib)
	t.Setenv("HOOK_OS", flutterHostOS())
	t.Setenv("DARTGO_PROBES", f.probes)
	t.Setenv("DARTGO_NATIVE_ASSETS_CACHE", t.TempDir())
	t.Setenv("DARTGO_NO_NATIVE_ASSETS_CACHE", "")
	return f
}

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(path, old, old)
}

// worktree makes a checkout of the app and returns the folder of its package.
func (f *hookFixture) worktree() string {
	f.t.Helper()
	dir := f.t.TempDir()
	for path, body := range map[string]string{
		"app/pubspec.yaml":                    "name: app\ndependencies:\n  native_add:\n    path: ../native_add\n",
		"app/.dart_tool/package_config.json":  `{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/"},{"name":"native_add","rootUri":"../../native_add","packageUri":"lib/"}]}`,
		"native_add/pubspec.yaml":             "name: native_add\nversion: 1.0.0\n",
		"native_add/hook/build.dart":          "void main() {}\n",
		".git":                                "gitdir: elsewhere\n",
		"shared/mul.c":                        "int mul(int a, int b) { return a * b; }\n", // in no package
		"native_add/src/add.c":                "int add(int a, int b) { return a + b; }\n",
		"native_add/lib/native_add.dart":      "",
		"app/test/a_test.dart":                "void main() {}\n",
		"app/.dart_tool/package_graph.json":   `{"configVersion":1,"packages":[{"name":"app","dependencies":["native_add"]},{"name":"native_add","dependencies":[]}]}`,
		"app/.dart_tool/unrelated/leave.this": "",
	} {
		writeTestFile(f.t, filepath.Join(dir, path), body)
	}
	return filepath.Join(dir, "app")
}

func (f *hookFixture) cache(app string) *nativeCache {
	config := filepath.Join(app, ".dart_tool", "package_config.json")
	pkgs := packageRoots(config)
	closure, _ := transitivePackages(app, "app", config, pkgs)
	return openNativeCache(f.env, app, config, pkgs, closure)
}

// build runs the step that makes the assets, and returns what it printed.
func (f *hookFixture) build(app string) (string, error) {
	config := filepath.Join(app, ".dart_tool", "package_config.json")
	pkgs := packageRoots(config)
	closure, _ := transitivePackages(app, "app", config, pkgs)
	var out bytes.Buffer
	_, err := buildAssetsWithDigest(context.Background(), f.env, filepath.Join(f.env.FlutterRoot, "bin/flutter"), app, "app", pkgs, closure, "vkey", true, &out, false)
	return out.String(), err
}

// run is build that must work, and returns the number of `flutter test` runs so far.
func (f *hookFixture) run(app string) int {
	f.t.Helper()
	out, err := f.build(app)
	if err != nil {
		f.t.Fatalf("%v\n%s", err, out)
	}
	b, _ := os.ReadFile(f.probes)
	list, err := os.ReadFile(filepath.Join(app, "build", "unit_test_assets", "NativeAssetsManifest.json"))
	lib := filepath.Join(dircache.RealPath(app), nativeInstallRel(), "libadd.so")
	if err != nil || !strings.Contains(string(list), string(jsonPath(lib))) {
		f.t.Fatalf("NativeAssetsManifest.json does not name %s: %s %v", lib, list, err)
	}
	if _, err := os.Stat(lib); err != nil {
		f.t.Fatal(err)
	}
	return strings.Count(string(b), "run")
}

func TestNativeCacheServesOtherWorktrees(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	if n := f.run(a); n != 1 {
		t.Fatalf("first run: %d probes, want 1", n)
	}
	if n := f.run(b); n != 1 {
		t.Fatalf("a second worktree ran the probe (%d)", n)
	}
	// Flutter's hook runner keeps its records here. Without them stock Flutter runs each hook
	// again, so a hit must not need stock Flutter at all.
	if _, err := os.Stat(filepath.Join(b, ".dart_tool", "hooks_runner")); !os.IsNotExist(err) {
		t.Errorf("a hook ran in the second worktree: %v", err)
	}
	if n := f.run(a); n != 1 {
		t.Fatalf("a repeat ran the probe (%d)", n)
	}
	lib := filepath.Join(b, nativeInstallRel(), "libadd.so")
	before, _ := os.Stat(lib)
	f.run(b)
	if after, _ := os.Stat(lib); !os.SameFile(before, after) {
		t.Error("a repeat replaced a library that was right, which fails on Windows while it is loaded")
	}

	// A damaged library is put back.
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n := f.run(b); n != 1 {
		t.Fatalf("%d probes", n)
	}
	if st, _ := os.Stat(lib); st.Size() != before.Size() {
		t.Error("the damaged library stayed")
	}

	// So is the bundle when a pubspec changed, without flutter test.
	writeTestFile(t, filepath.Join(b, "a.txt"), "A")
	if err := os.WriteFile(filepath.Join(b, "pubspec.yaml"), []byte("name: app\nflutter:\n  assets: [a.txt]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n := f.run(b); n != 1 {
		t.Fatalf("%d probes after an asset was added", n)
	}
	if got, _ := os.ReadFile(filepath.Join(b, "build/unit_test_assets/a.txt")); string(got) != "A" {
		t.Error("the new asset is not in the bundle")
	}

	t.Setenv("DARTGO_NO_NATIVE_ASSETS_CACHE", "1")
	if n := f.run(b); n != 2 {
		t.Fatalf("%d probes with the cache off, want 2", n)
	}
}

func TestNativeCacheKey(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	base := f.cache(a).key
	if got := f.cache(b).key; got != base {
		t.Fatal("two worktrees with the same files have different keys")
	}
	pkg := filepath.Join(filepath.Dir(b), "native_add")
	change := func(name string, edit func()) {
		t.Helper()
		edit()
		if got := f.cache(b).key; got == base {
			t.Errorf("%s did not change the key", name)
		}
	}
	change("an edited hook", func() { writeTestFile(t, filepath.Join(pkg, "hook/build.dart"), "void main() { }\n") })
	writeTestFile(t, filepath.Join(pkg, "hook/build.dart"), "void main() {}\n")
	change("a file next to the hook", func() { writeTestFile(t, filepath.Join(pkg, "hook/more.dart"), "") })
	os.Remove(filepath.Join(pkg, "hook/more.dart"))
	change("another version", func() { writeTestFile(t, filepath.Join(pkg, "pubspec.yaml"), "name: native_add\nversion: 1.0.1\n") })
	writeTestFile(t, filepath.Join(pkg, "pubspec.yaml"), "name: native_add\nversion: 1.0.0\n")
	change("a setting for hooks", func() {
		writeTestFile(t, filepath.Join(b, "pubspec.yaml"), "name: app\nhooks:\n  user_defines:\n    native_add: {debug: true}\n")
	})
	writeTestFile(t, filepath.Join(b, "pubspec.yaml"), "name: app\nversion: 2.0.0\n")
	if got := f.cache(b).key; got != base {
		t.Error("a change of the app that no hook sees changed the key")
	}
	change("an environment variable", func() { t.Setenv("CARGO_HOME", "/elsewhere") })
	t.Setenv("TMPDIR", "/other") // on its own, a folder for temporary files does not matter
	os.Unsetenv("CARGO_HOME")
	if got := f.cache(b).key; got != base {
		t.Error("TMPDIR changed the key")
	}
	change("another Flutter", func() { f.env.Version["engineRevision"] = "e2" })
}

// The key has only the hooks. The entry has the sources they read.
func TestNativeCacheSeesSourcesOfPathDependencies(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	f.run(a)
	src := filepath.Join(filepath.Dir(b), "native_add/src/add.c")
	writeTestFile(t, src, "int add(int a, int b) { return b + a; }\n")
	if f.cache(b).lookup() != nil {
		t.Fatal("the entry holds after a C source changed")
	}
	if n := f.run(b); n != 2 {
		t.Fatalf("%d probes after a C source changed, want 2", n)
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	if f.cache(b).lookup() != nil {
		t.Fatal("the entry holds after a C source was deleted")
	}
}

func TestNativeCacheRefusesWhatItCannotMove(t *testing.T) {
	f := newHookFixture(t)
	t.Setenv("HOOK_ASSET_TYPE", "data_assets/data")
	app := f.worktree()
	f.run(app)
	out, err := f.build(app)
	if err != nil || !strings.Contains(out, "not cached: a build hook made an asset of type data_assets/data") {
		t.Fatalf("%v\n%s", err, out)
	}
	t.Setenv("HOOK_ASSET_TYPE", "")
	if runtime.GOOS != "windows" {
		if err := loadsNothingFrom(os.Getenv("HOOK_LIB"), []string{app, "/usr", "/System"}); runtime.GOOS == "darwin" && err == nil {
			t.Error("a library that loads others from the checkout passed")
		}
		if err := loadsNothingFrom(os.Getenv("HOOK_LIB"), []string{app}); err != nil {
			t.Error(err)
		}
	}
	// A broken entry is no entry.
	if f.run(app) != 3 || f.cache(app).lookup() == nil {
		t.Fatal("no entry after a build without data assets")
	}
	lib := filepath.Join(f.cache(app).entryDir(), "libadd.so")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n := f.run(f.worktree()); n != 4 {
		t.Fatalf("%d probes with a damaged entry, want 4", n)
	}
}

// The source is next to the packages, in none of them. The path of the first worktree must not
// stand for it.
func TestNativeCacheSeesSourcesOutsidePackages(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	f.run(a)
	writeTestFile(t, filepath.Join(a, "../shared/mul.c"), "// changed in the first worktree\n")
	if f.cache(b).lookup() == nil {
		t.Fatal("a change in the first worktree matters in the second")
	}
	writeTestFile(t, filepath.Join(b, "../shared/mul.c"), "// changed in the second worktree\n")
	if f.cache(b).lookup() != nil {
		t.Fatal("the entry holds after the source changed")
	}
}

func TestNativeCacheRefusesPathsOfTheCheckout(t *testing.T) {
	f := newHookFixture(t)
	na := "ROOT/" + filepath.ToSlash(nativeInstallRel())
	for name, tc := range map[string]struct{ list, want string }{
		"a file of a path dependency": {`{"native-assets":{"x":{"a":["absolute","` + na + `/libadd.so"],"b":["absolute","ROOT/../native_add/pre.so"]}}}`, "names a file outside its folder"},
		"a library that is not there": {`{"native-assets":{"x":{"a":["absolute","` + na + `/libadd.so"],"b":["absolute","` + na + `/libgone.so"]}}}`, "names a library that is not there"},
		"a name that begins the same": {`{"native-assets":{"x":{"a":["absolute","` + na + `/libadd.so.2"]}}}`, "names a library that is not there"},
	} {
		t.Setenv("HOOK_LIST", tc.list)
		app := f.worktree()
		if out, err := f.build(app); err != nil || !strings.Contains(out, tc.want) {
			t.Errorf("%s: %v\n%s\nwant %q", name, err, out, tc.want)
		}
		if f.cache(app).lookup() != nil {
			t.Errorf("%s: an entry was made", name)
		}
	}
}

func TestNativeCacheLocalRoots(t *testing.T) {
	f := newHookFixture(t)
	t.Setenv("PUB_CACHE", "/pub")
	c := f.cache(f.worktree())
	c.pkgs = append(c.pkgs, packageEntry{Name: "io", RootURI: "/pub/hosted/io"}, packageEntry{Name: "flutter", RootURI: filepath.Join(f.env.FlutterRoot, "packages/flutter")})
	// The package is a member of a pub workspace in the folder above.
	c.config = filepath.Join(filepath.Dir(c.root), ".dart_tool", "package_config.json")
	roots := c.localRoots()
	for _, want := range []string{c.root, filepath.Dir(c.root), filepath.Join(filepath.Dir(c.root), "native_add")} {
		if !slices.Contains(roots, want) || !slices.Contains(roots, dircache.RealPath(want)) {
			t.Errorf("%s is not in %v", want, roots)
		}
	}
	for _, r := range roots {
		if strings.HasPrefix(r, "/pub") || strings.Contains(r, "packages/flutter") {
			t.Errorf("%s is the same in all checkouts", r)
		}
	}
}

func TestNativeCacheEntryWithoutAHash(t *testing.T) {
	f := newHookFixture(t)
	app := f.worktree()
	f.run(app)
	meta := filepath.Join(f.cache(app).entryDir(), nativeEntryFile)
	b, err := os.ReadFile(meta)
	if err != nil {
		t.Fatal(err)
	}
	var e nativeEntry
	if err := json.Unmarshal(b, &e); err != nil {
		t.Fatal(err)
	}
	e.Files["libadd.so"] = "" // what an unreadable file hashes to
	if b, err = json.Marshal(e); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(meta, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if f.cache(app).lookup() != nil {
		t.Error("the entry holds")
	}
}

// Flutter has to make a bundle with transformers. The libraries still come from the cache, so
// nobody has to wait for the lock on them.
func TestNativeCacheWithABundleOnlyFlutterCanMake(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	f.run(a)
	writeTestFile(t, filepath.Join(b, "a.txt"), "A")
	writeTestFile(t, filepath.Join(b, "pubspec.yaml"), "name: app\nflutter:\n  assets:\n    - path: a.txt\n      transformers:\n        - package: x\n")
	unlock, ok := dircache.TryLock(f.cache(b).entryDir() + ".lock")
	if !ok {
		t.Fatal("no lock")
	}
	defer unlock()
	done := make(chan string, 1)
	go func() {
		out, err := f.build(b)
		done <- fmt.Sprintf("%s%v", out, err)
	}()
	select {
	case out := <-done:
		if n := strings.Count(out, "falling back to flutter asset probe"); n != 1 || !strings.HasSuffix(out, "<nil>") {
			t.Errorf("fell back %d times:\n%s", n, out)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the run waits for the lock")
	}
	if n, _ := os.ReadFile(f.probes); strings.Count(string(n), "run") != 2 {
		t.Errorf("probes: %q, want one for each worktree", n)
	}
}

func TestNativeCacheConcurrentWorktreesBuildOnce(t *testing.T) {
	f := newHookFixture(t)
	t.Setenv("DARTGO_PROBE_SLEEP", "0.3")
	apps := make([]string, 6)
	for i := range apps {
		apps[i] = f.worktree()
	}
	var wg sync.WaitGroup
	errs := make([]error, len(apps))
	for i, app := range apps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if out, err := f.build(app); err != nil {
				errs[i] = fmt.Errorf("%w\n%s", err, out)
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	for _, app := range apps {
		if n := f.run(app); n != 1 {
			t.Fatalf("%d probes for %d worktrees, want 1", n, len(apps))
		}
	}
}

// The opt-in result cache needs to know what the libraries were built from, also in a
// worktree where no hook ever ran.
func TestNativeCacheKnowsTheInputsOfAnotherWorktree(t *testing.T) {
	f := newHookFixture(t)
	a, b := f.worktree(), f.worktree()
	if paths, _ := f.cache(b).inputs(); paths != nil {
		t.Fatalf("inputs without an entry: %v", paths)
	}
	f.run(a)
	paths, names := f.cache(b).inputs()
	want := filepath.Join(filepath.Dir(b), "native_add", "src", "add.c")
	if got := strings.Join(paths, "\n"); !strings.Contains(got, want) || strings.Contains(got, filepath.Dir(a)) {
		t.Errorf("inputs = %s\nwant %s and nothing from the first worktree", got, want)
	}
	if !strings.Contains(strings.Join(names, " "), "PATH") {
		t.Errorf("variables = %v, want PATH", names)
	}
}
