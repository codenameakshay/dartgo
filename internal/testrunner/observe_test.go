//go:build unix

package testrunner

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeRecord(t *testing.T, dir, name string, lines ...[3]string) {
	t.Helper()
	var b strings.Builder
	for _, l := range lines {
		j, _ := json.Marshal(l)
		b.Write(j)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadObservedLeavesOutIncompleteRecords(t *testing.T) {
	dir := t.TempDir()
	suite := func(p string) [3]string { return [3]string{"suite", "", p} }
	writeRecord(t, dir, "1", suite("/a"), [3]string{"c", "f", "/x"}, [3]string{"x", "", "network"})
	writeRecord(t, dir, "2", suite("/twice"))
	writeRecord(t, dir, "3", suite("/twice"))
	writeRecord(t, dir, "4", [3]string{"c", "f", "/no-header"})
	if err := os.WriteFile(filepath.Join(dir, "5"), []byte("[\"suite\",\"\",\"/cut\"]\n[\"c\",\"f\""), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readObserved(dir)
	if len(got) != 1 || got["/a"] == nil || len(got["/a"].records) != 1 || len(got["/a"].taints) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestObservationsNoticeChanges(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	in := func(p string) string { return filepath.Join(dir, p) }
	write := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(in(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(in(p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("d/a.txt", "one")
	write("d/sub/b.txt", "two")
	if err := os.Symlink("sub", in("d/link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("..", in("d/sub/up")); err != nil { // a loop
		t.Fatal(err)
	}
	settle()
	idx := loadFileIndex("")
	for name, tc := range map[string]struct {
		kind, path   string
		change, undo func()
		noticed      bool
	}{
		"content":              {obsContent, "d/a.txt", func() { write("d/a.txt", "new") }, func() { write("d/a.txt", "one") }, true},
		"content, only exists": {obsExists, "d/a.txt", func() { write("d/a.txt", "new") }, func() { write("d/a.txt", "one") }, false},
		"removed":              {obsExists, "d/a.txt", func() { os.Remove(in("d/a.txt")) }, func() { write("d/a.txt", "one") }, true},
		"appeared":             {obsExists, "d/none", func() { write("d/none", "") }, func() { os.Remove(in("d/none")) }, true},
		"new name":             {obsList, "d", func() { write("d/none", "") }, func() { os.Remove(in("d/none")) }, true},
		"new name below":       {obsTree, "d", func() { write("d/sub/none", "") }, func() { os.Remove(in("d/sub/none")) }, true},
		"below, only the list": {obsList, "d", func() { write("d/sub/none", "") }, func() { os.Remove(in("d/sub/none")) }, false},
		"other link target": {obsExists, "d/link", func() { os.Remove(in("d/link")); os.Symlink("a.txt", in("d/link")) },
			func() { os.Remove(in("d/link")); os.Symlink("sub", in("d/link")) }, true},
	} {
		before, ok := observe(idx, tc.kind, in(tc.path), time.Time{})
		if !ok {
			t.Fatalf("%s: not observed", name)
		}
		obs := []observation{{tc.kind, in(tc.path), before}}
		tc.change()
		if holds(idx, obs) == tc.noticed {
			t.Errorf("%s: noticed %v, want %v", name, !tc.noticed, tc.noticed)
		}
		tc.undo()
		if !holds(idx, obs) {
			t.Errorf("%s: does not hold after the change was undone", name)
		}
	}

	st, err := os.Stat(in("d/a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	obs := observation{Kind: obsStat, Path: in("d/a.txt")}
	obs.Digest, _ = observe(idx, obs.Kind, obs.Path, time.Time{})
	if err := os.Chtimes(obs.Path, time.Now(), st.ModTime().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if holds(idx, []observation{obs}) {
		t.Error("a new modification time was not noticed")
	}
}

// What a test wrote itself, or something changed while it ran, must not be stored.
func TestObservedResolveRejectsWhatChangedDuringTheRun(t *testing.T) {
	dir := t.TempDir()
	old, fresh := filepath.Join(dir, "old"), filepath.Join(dir, "fresh")
	if err := os.WriteFile(old, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(dir, "linkdir")
	if err := os.Mkdir(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "target")
	if err := os.Symlink(target, filepath.Join(linkDir, "sym")); err != nil {
		t.Fatal(err)
	}
	settle()
	start := time.Now()
	settle()
	if err := os.WriteFile(fresh, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	freshLink := filepath.Join(dir, "fresh_link")
	if err := os.Symlink(old, freshLink); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("appeared"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		r    observedPath
		want bool
	}{
		{observedPath{obsContent, "f", old}, true},
		{observedPath{obsContent, "f", fresh}, false},
		{observedPath{obsStat, "f", fresh}, false},
		{observedPath{obsExists, "f", fresh}, false},
		{observedPath{obsExists, "d", dir}, true},
		{observedPath{obsExists, "l", freshLink}, false},
		{observedPath{obsExists, "-", fresh}, false},
		{observedPath{obsExists, "f", filepath.Join(dir, "gone")}, false},
		{observedPath{obsList, "d", dir}, false},     // fresh appeared in it
		{observedPath{obsList, "d", linkDir}, false}, // symlink target appeared during run
		{observedPath{obsExists, "?", "/dev/null"}, false},
	} {
		if _, changed := (&observed{records: []observedPath{tc.r}}).resolve(loadFileIndex(""), start); (changed == "") != tc.want {
			t.Errorf("%v: changed %q, want resolved %v", tc.r, changed, tc.want)
		}
	}
}

// The path leads to a settled file before and after, but not to the one the test read.
func TestObservedResolveRejectsAFolderReplacedDuringTheRun(t *testing.T) {
	replace := map[string]func(dir string) error{
		"nothing": func(string) error { return nil },
		"a file beside it": func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "one", "new"), nil, 0o644)
		},
		"folder metadata only": func(dir string) error {
			return os.Chmod(filepath.Join(dir, "one"), 0o750)
		},
		"a link": func(dir string) error {
			os.Remove(filepath.Join(dir, "link"))
			return os.Symlink("two", filepath.Join(dir, "link"))
		},
		"the folder behind the link": func(dir string) error {
			if err := os.Rename(filepath.Join(dir, "one"), filepath.Join(dir, "old")); err != nil {
				return err
			}
			return os.Rename(filepath.Join(dir, "two"), filepath.Join(dir, "one"))
		},
		"the folder replaced and modified": func(dir string) error {
			if err := os.Rename(filepath.Join(dir, "one"), filepath.Join(dir, "old")); err != nil {
				return err
			}
			if err := os.Rename(filepath.Join(dir, "two"), filepath.Join(dir, "one")); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "one", "new"), nil, 0o644)
		},
	}
	for name, change := range replace {
		dir := t.TempDir()
		for _, d := range []string{"one", "two"} {
			if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, d, "f"), []byte(d), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink("one", filepath.Join(dir, "link")); err != nil {
			t.Fatal(err)
		}
		settle()
		start := time.Now()
		settle()
		if err := change(dir); err != nil {
			t.Fatal(err)
		}
		want := name == "nothing" || name == "a file beside it" || name == "folder metadata only"
		o := &observed{records: []observedPath{{obsContent, "f", filepath.Join(dir, "link", "f")}}}
		if _, changed := o.resolve(loadFileIndex(""), start); (changed == "") != want {
			t.Errorf("%s: changed %q, want resolved %v", name, changed, want)
		}
	}
}

func TestObservedResolveChecksWayForBrokenLinksAndAbsentPaths(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"one", "two"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("target", filepath.Join(dir, d, "sym")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "one", "target"), []byte("good"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("one", filepath.Join(dir, "cur")); err != nil {
		t.Fatal(err)
	}
	settle()
	start := time.Now()
	settle()

	// Unchanged broken symlink and absent path still resolve cleanly.
	brokenStable := &observed{records: []observedPath{{obsExists, "l", filepath.Join(dir, "two", "sym")}}}
	if _, changed := brokenStable.resolve(loadFileIndex(""), start); changed != "" {
		t.Errorf("unchanged broken symlink rejected: %q", changed)
	}
	absentStable := &observed{records: []observedPath{{obsExists, "-", filepath.Join(dir, "cur", "missing")}}}
	if _, changed := absentStable.resolve(loadFileIndex(""), start); changed != "" {
		t.Errorf("unchanged absent path rejected: %q", changed)
	}

	// Retarget cur -> two so cur/sym turns from a working symlink into a settled broken symlink,
	// and cur/missing stays absent behind a link that changed during the run.
	if err := os.Remove(filepath.Join(dir, "cur")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("two", filepath.Join(dir, "cur")); err != nil {
		t.Fatal(err)
	}
	brokenSwapped := &observed{records: []observedPath{{obsContent, "l", filepath.Join(dir, "cur", "sym")}}}
	if _, changed := brokenSwapped.resolve(loadFileIndex(""), start); changed == "" {
		t.Error("symlink turned broken by replaced ancestor was accepted")
	}
	absentSwapped := &observed{records: []observedPath{{obsExists, "-", filepath.Join(dir, "cur", "missing")}}}
	if _, changed := absentSwapped.resolve(loadFileIndex(""), start); changed == "" {
		t.Error("absent path behind replaced ancestor link was accepted")
	}

	// Listing a settled directory that contains a symlink to a target behind a replaced link
	// must also be rejected when the target turned broken.
	listDir := filepath.Join(dir, "list")
	if err := os.Mkdir(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "cur", "target"), filepath.Join(listDir, "entry")); err != nil {
		t.Fatal(err)
	}
	settle()
	start2 := time.Now()
	settle()
	if err := os.Remove(filepath.Join(dir, "cur")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("one", filepath.Join(dir, "cur")); err != nil {
		t.Fatal(err)
	}
	listed := &observed{records: []observedPath{{obsList, "d", listDir}}}
	if _, changed := listed.resolve(loadFileIndex(""), start2); changed == "" {
		t.Error("obsList accepted a directory containing a symlink whose ancestor link changed")
	}
}

func TestWayCheckerDeduplicatesSharedAncestors(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b", "c")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const nFiles = 500
	records := make([]observedPath, nFiles)
	for i := range nFiles {
		p := filepath.Join(dir, "f"+strconv.Itoa(i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		records[i] = observedPath{obsContent, "f", p}
	}
	settle()
	start := time.Now()
	settle()

	wc := newWayChecker(start)
	for _, r := range records {
		target, allowMissing := wayCheckTarget(r.path, r.state)
		if wc.changed(target, allowMissing) {
			t.Fatalf("unexpected wayChanged for %s", r.path)
		}
	}
	if len(wc.nodes) > 32 {
		t.Errorf("wayChecker statted %d paths for %d sibling files, want shared ancestors cached", len(wc.nodes), nFiles)
	}
	if _, changed := (&observed{records: records}).resolve(loadFileIndex(""), start); changed != "" {
		t.Errorf("resolve failed on %d unchanged files: %q", nFiles, changed)
	}
}

func TestObservedInputsFollowsSymlinksAndAbsentAncestors(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	in := func(p string) string { return filepath.Join(dir, p) }
	for _, d := range []string{"real/sub", "ext/nested", "list"} {
		if err := os.MkdirAll(in(d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(in("real"), in("tree_link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(in("ext"), in("real/sub/ext_link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(in("real"), in("ext/nested/loop")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(in("missing_target"), in("list/broken")); err != nil {
		t.Fatal(err)
	}

	got := observedInputs([]observation{
		{Kind: obsTree, Path: in("tree_link")},
		{Kind: obsList, Path: in("list")},
		{Kind: obsExists, Path: in("real/does/not/exist")},
	})
	for _, want := range []string{
		in("tree_link"),
		in("tree_link/sub"),
		in("tree_link/sub/ext_link"),
		in("tree_link/sub/ext_link/nested"),
		in("list"),
		in("list/broken"),
		in("real/does/not/exist"),
		in("real"),
	} {
		if !slices.Contains(got, want) {
			t.Errorf("observedInputs missing %s; got %q", want, got)
		}
	}
}

func TestObserveTempDistinguishesEmptyFromUnset(t *testing.T) {
	idx := loadFileIndex("")
	t.Setenv("TMPDIR", "")
	os.Unsetenv("TMPDIR")
	unset, ok := observe(idx, obsTemp, "", time.Time{})
	if !ok {
		t.Fatal("observe obsTemp failed")
	}
	t.Setenv("TMPDIR", "")
	empty, ok := observe(idx, obsTemp, "", time.Time{})
	if !ok {
		t.Fatal("observe obsTemp failed")
	}
	if unset == empty {
		t.Error("obsTemp did not distinguish unset TMPDIR from empty TMPDIR")
	}
}

// A test file that opens files is stored with a clean record and never without one.
func TestResultCacheStoresFileAccessOnlyWithACleanRecord(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "import 'dart:io';\nvoid main() { File('../data.txt'); }\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	data := filepath.Join(filepath.Dir(fx.root), "data.txt")
	if err := os.WriteFile(data, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	test := filepath.Join(fx.root, "test", "a_test.dart")
	tester := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin", "cache", "artifacts", "engine", HostEngineDir(runtime.GOOS, runtime.GOARCH), "flutter_tester")
	orig, err := os.ReadFile(tester)
	if err != nil {
		t.Fatal(err)
	}
	// useRecord makes the fake tester write what an observer would.
	useRecord := func(lines ...string) {
		t.Helper()
		script := strings.Replace(string(orig), "\n", "\ncat > \"$DARTGO_OBSERVE_DIR/r\" <<'EOF'\n"+strings.Join(lines, "\n")+"\nEOF\n", 1)
		if err := os.WriteFile(tester, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	header, read := `["suite","","`+test+`"]`, `["c","f","`+data+`"]`
	for _, tc := range []struct {
		name  string
		lines []string
		want  int // testers of the second run
	}{
		{"clean", []string{header, read}, 0},
		{"network", []string{header, read, `["x","","network"]`}, 1},
		{"isolate", []string{header, read, `["x","","isolate"]`}, 1},
		{"no header", []string{read}, 1},
	} {
		useRecord(tc.lines...)
		resultCacheTesters(t, fx.root, nil)
		if got := resultCacheTesters(t, fx.root, nil); got != tc.want {
			t.Errorf("%s: %d testers in the second run, want %d", tc.name, got, tc.want)
		}
	}
	useRecord(header, read)
	resultCacheTesters(t, fx.root, nil)
	if err := os.WriteFile(data, []byte("2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resultCacheTesters(t, fx.root, nil); got != 1 {
		t.Errorf("%d testers after the file changed, want 1", got)
	}
}

func TestResultCacheKeyHoldsNamedEnvironmentVariables(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() { Platform.environment['MODE_X']; }\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	for _, tc := range []struct {
		value string
		want  int
	}{{"a", 1}, {"a", 0}, {"b", 1}, {"a", 0}} {
		t.Setenv("MODE_X", tc.value)
		if got := resultCacheTesters(t, fx.root, nil); got != tc.want {
			t.Errorf("MODE_X=%s: %d testers, want %d", tc.value, got, tc.want)
		}
	}
}

func TestResultCacheKeyHoldsNativeAssetInputs(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	source := filepath.Join(filepath.Dir(fx.root), "lib.c")
	native := func(o *Options) {
		o.HasNativeAssets = true
		o.ResolveNativeInputs = func() ([]string, []string, error) { return []string{source}, []string{"CC_X"}, nil }
	}
	for _, tc := range []struct {
		source, env string
		want        int
	}{{"1", "a", 1}, {"1", "a", 0}, {"2", "a", 1}, {"2", "b", 1}, {"2", "b", 0}} {
		if b, err := os.ReadFile(source); err != nil || string(b) != tc.source {
			if err := os.WriteFile(source, []byte(tc.source), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("CC_X", tc.env)
		if got := resultCacheTesters(t, fx.root, native); got != tc.want {
			t.Errorf("source %s, env %s: %d testers, want %d", tc.source, tc.env, got, tc.want)
		}
	}
}

func TestResultCacheRefusesEmptyNativeInputs(t *testing.T) {
	fx := newFakeRunFixture(t, map[string]string{"a_test.dart": "void main() {}\n"})
	t.Setenv("DARTGO_NO_CACHE", "")
	emptyNative := func(o *Options) {
		o.HasNativeAssets = true
		o.ResolveNativeInputs = func() ([]string, []string, error) { return nil, nil, nil }
	}
	if got := resultCacheTesters(t, fx.root, emptyNative); got != 1 {
		t.Fatalf("first run: %d testers, want 1", got)
	}
	if got := resultCacheTesters(t, fx.root, emptyNative); got != 1 {
		t.Errorf("second run with empty native inputs: %d testers, want 1", got)
	}
}

// observeDart runs body, the code of an async function, with the real observer and returns
// what it recorded. It needs a Flutter SDK.
func observeDart(t *testing.T, body string) *observed {
	t.Helper()
	env, err := FindEnv()
	if err != nil {
		t.Skip("no Flutter SDK: ", err)
	}
	dir := t.TempDir()
	records := filepath.Join(dir, "records")
	if err := os.Mkdir(records, 0o755); err != nil {
		t.Fatal(err)
	}
	imports, open, closing, decls := observerParts(true)
	src := "import 'dart:async';\nimport 'dart:convert';\nimport 'dart:isolate';\n" + imports +
		"Future<void> main() => " + open + "() async {\n" + body + "\n}()" + closing + ";\n" + decls
	src = strings.Replace(src, "_observe(path,", "_observe('/a_test.dart',", 1)
	file := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(env.dartBinary(), file)
	cmd.Env = append(os.Environ(), observeDirEnv+"="+records)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := readObserved(records)["/a_test.dart"]
	if got == nil {
		t.Fatal("no record")
	}
	return got
}

// Code that replaces HttpOverrides, as an app's library can, still connects under the
// observer's eyes, also when the connection is secure or fails.
func TestObserverSeesConnectionsWithoutItsHttpOverrides(t *testing.T) {
	got := observeDart(t, `
  io.HttpOverrides.global = null;
  try {
    await io.HttpClient().getUrl(Uri.parse('https://127.0.0.1:1/'));
  } catch (_) {}`)
	if !slices.Contains(got.taints, "network") {
		t.Errorf("taints %q lack network", got.taints)
	}
	if got := observeDart(t, "await Future<int>.value(1).then((int x) => x);"); len(got.taints) != 0 {
		t.Errorf("taints %q without a connection", got.taints)
	}
}
