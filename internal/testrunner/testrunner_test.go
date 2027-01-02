package testrunner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
)

func TestPlanJobsCoversEveryFileOnceAndIsolatesSolo(t *testing.T) {
	items := []Item{
		{Path: "a", Weight: 10}, {Path: "b", Weight: 9}, {Path: "c", Weight: 5},
		{Path: "d", Weight: 4}, {Path: "e", Weight: 3}, {Path: "f", Weight: 1, Solo: true},
	}
	jobs := PlanJobs([][]Item{items[:3], items[3:]}, 2, 0)
	seen := map[string]int{}
	for _, j := range jobs {
		for _, f := range j.Files {
			seen[f]++
			if f == "f" && len(j.Files) != 1 {
				t.Fatalf("solo file shares a job: %v", j.Files)
			}
			if (f == "a" || f == "b" || f == "c") != (j.Chunk == 0) {
				t.Fatalf("%s in chunk %d", f, j.Chunk)
			}
		}
	}
	if len(seen) != len(items) {
		t.Fatalf("files lost: %v", seen)
	}
	for f, n := range seen {
		if n != 1 {
			t.Fatalf("%s scheduled %d times", f, n)
		}
	}
	for i := 1; i < len(jobs); i++ {
		if jobs[i].Chunk < jobs[i-1].Chunk {
			t.Fatalf("queue is not in chunk order: %v", jobs)
		}
	}
}

func TestPlanJobsKeepsZeroDurationFilesInNonemptyJobs(t *testing.T) {
	files := []Item{{Path: "a"}, {Path: "b"}, {Path: "c"}}
	maxInt := int(^uint(0) >> 1)
	chunks := SplitChunks(files, maxInt)
	if len(chunks) != 1 {
		t.Fatalf("chunk size above file count: %v", chunks)
	}
	jobs := PlanJobs(chunks, 2, maxInt)
	if len(jobs) != 2 || len(jobs[0].Files) == 0 || len(jobs[1].Files) == 0 {
		t.Fatalf("scheduler created an empty tester job: %+v", jobs)
	}
}

func TestPlanJobsBoundsJobSizeAndOrdersHeaviestFirst(t *testing.T) {
	var items []Item
	for i := 0; i < 45; i++ {
		items = append(items, Item{Path: fmt.Sprintf("f%02d", i), Weight: float64(i + 1)})
	}
	jobs := PlanJobs([][]Item{items}, 1, 20)
	if len(jobs) != 3 {
		t.Fatalf("got %d jobs, want 3 for 45 files at 20 per job", len(jobs))
	}
	total := 0
	for _, j := range jobs {
		if len(j.Files) > 20 {
			t.Fatalf("job holds %d files", len(j.Files))
		}
		total += len(j.Files)
	}
	if total != 45 {
		t.Fatalf("%d files planned", total)
	}
	if jobs[0].Files[0] != "f44" {
		t.Fatalf("heaviest file is not first: %v", jobs[0].Files[:3])
	}
	one := PlanJobs([][]Item{{{Path: "s", Weight: 1}, {Path: "l", Weight: 9}, {Path: "m", Weight: 5}}}, 1, 0)
	if len(one) != 1 || !reflect.DeepEqual(one[0].Files, []string{"l", "m", "s"}) {
		t.Fatalf("got %v", one)
	}
}

func TestSplitChunksKeepsPathOrderAndBalancesSizes(t *testing.T) {
	var items []Item
	for _, p := range []string{"e", "a", "d", "b", "c"} {
		items = append(items, Item{Path: p})
	}
	got := SplitChunks(items, 2)
	var paths [][]string
	for _, c := range got {
		var ps []string
		for _, it := range c {
			ps = append(ps, it.Path)
		}
		paths = append(paths, ps)
	}
	if !reflect.DeepEqual(paths, [][]string{{"a"}, {"b", "c"}, {"d", "e"}}) {
		t.Fatalf("got %v", paths)
	}
	if len(SplitChunks(items, 0)) != 1 || SplitChunks(nil, 5) != nil {
		t.Fatal("size 0 must keep one chunk and no items none")
	}
}

func TestWeightsPreferTimingsAndScaleUnknownSizes(t *testing.T) {
	files := []TestFile{{Path: "a", Size: 100, Fonts: true}, {Path: "b", Size: 200}, {Path: "c", Size: 50}}
	items := Weights(files, map[string]float64{"a": 4, "b": 8})
	want := []float64{4, 8, 2}
	for i, it := range items {
		if it.Weight != want[i] {
			t.Fatalf("item %d weight %v want %v", i, it.Weight, want[i])
		}
	}
	if !items[0].Solo || items[1].Solo {
		t.Fatalf("solo flags wrong: %+v", items)
	}
	if items = Weights(files, nil); items[1].Weight != 200 {
		t.Fatalf("no timings should weigh by bytes: %+v", items)
	}
}

func TestSourceRegistersFonts(t *testing.T) {
	for src, want := range map[string]bool{
		"final l = FontLoader('x');":               true,
		"final l = FontLoader /* reason */ ('x');": true,
		"final l = FontLoader \n('x');":            true,
		"await loadFontFromList(bytes);":           true,
		"void main() { test('a', () {}); }":        false,
		"// FontLoader without a call":             false,
	} {
		if got := SourceRegistersFonts(src); got != want {
			t.Errorf("%q: got %v want %v", src, got, want)
		}
	}
}

func TestUsesFontsFollowsRelativeImportsUnderTest(t *testing.T) {
	root := t.TempDir()
	write := func(rel, src string) string {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(src), 0o644)
		return p
	}
	write("pubspec.yaml", "name: x\n")
	write("test/helpers/fonts.dart", "void f() { FontLoader('m'); }")
	direct := write("test/direct_test.dart", "void main() { loadFontFromList(b); }")
	viaHelper := write("test/sub/helper_test.dart", "import '../helpers/fonts.dart';\nvoid main() {}")
	clean := write("test/clean_test.dart", "import 'package:flutter_test/flutter_test.dart';\nvoid main() {}")
	testDir := filepath.Join(root, "test")
	for p, want := range map[string]bool{direct: true, viaHelper: true, clean: false} {
		if got := UsesFonts(p, testDir); got != want {
			t.Errorf("%s: got %v want %v", filepath.Base(p), got, want)
		}
	}
	write("test/flutter_test_config.dart", "Future<void> testExecutable(f) async { FontLoader('c'); }")
	if !UsesFonts(clean, testDir) {
		t.Error("a config that registers fonts must isolate every file it wraps")
	}
	if got := FindConfig(clean); got != filepath.Join(root, "test", "flutter_test_config.dart") {
		t.Errorf("config: %s", got)
	}
}

func TestFindConfigStopsAtPubspec(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "pkg", "test"), 0o755)
	os.WriteFile(filepath.Join(root, "flutter_test_config.dart"), nil, 0o644)
	os.WriteFile(filepath.Join(root, "pkg", "pubspec.yaml"), nil, 0o644)
	if got := FindConfig(filepath.Join(root, "pkg", "test", "a_test.dart")); got != "" {
		t.Fatalf("scan crossed the package root: %s", got)
	}
}

func events(lines ...string) []byte { return []byte(strings.Join(lines, "\n") + "\n") }

func feed(s *ShardState, lines ...string) {
	for _, l := range lines {
		s.Feed([]byte(l))
	}
}

const (
	suiteA  = `{"suite":{"id":0,"platform":"vm","path":"/p/a_test.dart"},"type":"suite","time":10}`
	loadA   = `{"test":{"id":1,"name":"loading /p/a_test.dart","suiteID":0},"type":"testStart","time":10}`
	loadAok = `{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":20}`
	groupA  = `{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":2},"type":"group","time":21}`
	t1A     = `{"test":{"id":3,"name":"one","suiteID":0},"type":"testStart","time":22}`
	t1Aok   = `{"testID":3,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":30}`
	t2A     = `{"test":{"id":4,"name":"two","suiteID":0},"type":"testStart","time":31}`
	t2Afail = `{"testID":4,"result":"failure","skipped":false,"hidden":false,"type":"testDone","time":50}`
	errA    = `{"testID":4,"error":"Expected: 1","stackTrace":"st","isFailure":true,"type":"error","time":49}`
	prA     = `{"testID":4,"message":"hello","messageType":"print","type":"print","time":48}`
)

func TestShardStateCompletionAndResults(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A)
	if got := s.CompleteFiles(); len(got) != 0 {
		t.Fatalf("file complete with a test still running: %v", got)
	}
	feed(s, prA, errA, t2Afail, `{"success":false,"type":"done","time":60}`)
	done := s.CompleteFiles()
	if d, ok := done["/p/a_test.dart"]; !ok || d != 0.04 {
		t.Fatalf("complete files: %v", done)
	}
	if !s.Finished() {
		t.Fatal("done event not seen")
	}
	rs := s.Results(done)
	var failing TestResult
	for _, r := range rs {
		if r.Failed() {
			failing = r
		}
	}
	if failing.Name != "two" || len(failing.Errors) != 1 || failing.Errors[0].Message != "Expected: 1" || !reflect.DeepEqual(failing.Prints, []string{"hello"}) {
		t.Fatalf("failing result: %+v", failing)
	}
	if c := s.Counts(); c.Passed != 1 || c.Failed != 1 || c.Files != 1 {
		t.Fatalf("counts %+v", c)
	}
	if got := Normalize(rs); !reflect.DeepEqual(got, []string{
		"/p/a_test.dart\tone\tsuccess\tfalse", "/p/a_test.dart\ttwo\tfailure\tfalse"}) {
		t.Fatalf("normalize: %q", got)
	}
}

func TestShardStateLoadFailureCompletesFile(t *testing.T) {
	s := NewShardState()
	// Stock's reporter makes a failed load visible, unlike a successful load.
	feed(s, suiteA, loadA, `{"testID":1,"result":"error","skipped":false,"hidden":false,"type":"testDone","time":20}`)
	if _, ok := s.CompleteFiles()["/p/a_test.dart"]; !ok {
		t.Fatal("a file that failed to load is finished")
	}
	if rs := s.Results(nil); len(rs) != 1 || !rs[0].Failed() || rs[0].Hidden {
		t.Fatalf("results %+v", rs)
	}
}

func TestShardStateIgnoresGarbageAndKeepsUnfinishedOut(t *testing.T) {
	s := NewShardState()
	s.Feed([]byte("not json"))
	s.Feed([]byte(`{"type":"testDone","testID":99}`))
	feed(s, suiteA, loadA, loadAok, groupA, t1A)
	if len(s.CompleteFiles()) != 0 || s.Finished() {
		t.Fatal("unfinished shard looks complete")
	}
	if rs := s.Results(map[string]float64{}); len(rs) != 0 {
		t.Fatalf("results of unfinished files leaked: %+v", rs)
	}
}

func TestMergeAcrossShardsKeepsTestIDsApart(t *testing.T) {
	a, b := NewShardState(), NewShardState()
	feed(a, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A, t2Afail)
	feed(b, strings.ReplaceAll(suiteA, "a_test", "b_test"), strings.ReplaceAll(loadA, "a_test", "b_test"), loadAok,
		strings.ReplaceAll(groupA, `"testCount":2`, `"testCount":1`), t1A, t1Aok)
	all := append(a.Results(nil), b.Results(nil)...)
	n := Normalize(all)
	if len(n) != 3 || !strings.HasPrefix(n[0], "/p/a_test.dart") || !strings.HasPrefix(n[2], "/p/b_test.dart") {
		t.Fatalf("merged: %q", n)
	}
}

func TestReadEvents(t *testing.T) {
	s := NewShardState()
	if err := s.ReadEvents(strings.NewReader(string(events(suiteA, loadA, loadAok, groupA, t1A, t1Aok)))); err != nil {
		t.Fatal(err)
	}
	if c := s.Counts(); c.Passed != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestGenerateChildWrapsConfigOncePerFile(t *testing.T) {
	dir := "/p/test"
	if proc.Windows {
		dir = "C:" + dir
	}
	src, err := GenerateChild([]TestFile{
		{Path: dir + "/a_test.dart", Config: dir + "/flutter_test_config.dart"},
		{Path: dir + "/b_test.dart", Config: dir + "/flutter_test_config.dart"},
		{Path: dir + "/c_test.dart"},
	}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(src, "import '"+project.FileURL(dir+"/flutter_test_config.dart").String()+"'"); n != 1 {
		t.Fatalf("config imported %d times", n)
	}
	for _, want := range []string{"cfg0.testExecutable(test0.main)", "cfg0.testExecutable(test1.main)",
		"createChannelAndConnect('" + dir + "/c_test.dart', route, test2.main)", "autoUpdateGoldenFiles = true"} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestMergePackageConfigAbsolutizesAndPicksNewerClosure(t *testing.T) {
	dir := t.TempDir()
	proj := filepath.Join(dir, "app", ".dart_tool")
	tools := filepath.Join(dir, "tools", ".dart_tool")
	os.MkdirAll(proj, 0o755)
	os.MkdirAll(tools, 0o755)
	write := func(p string, v any) {
		b, _ := json.Marshal(v)
		os.WriteFile(p, b, 0o644)
	}
	pk := func(name, root string) map[string]any {
		return map[string]any{"name": name, "rootUri": root, "packageUri": "lib/", "languageVersion": "3.0"}
	}
	write(filepath.Join(proj, "package_config.json"), map[string]any{"configVersion": 2, "packages": []any{
		pk("app", "../"), pk("analyzer", "file:///c/hosted/pub.dev/analyzer-7.7.1"),
		pk("meta", "file:///c/hosted/pub.dev/meta-1.19.0"), pk("other", "file:///c/hosted/pub.dev/other-1.0.0")}})
	write(filepath.Join(tools, "package_config.json"), map[string]any{"configVersion": 2, "packages": []any{
		pk("analyzer", "file:///c/hosted/pub.dev/analyzer-10.1.0"), pk("meta", "file:///c/hosted/pub.dev/meta-1.18.3"),
		pk("other", "file:///c/hosted/pub.dev/other-2.0.0"), pk("test_core", "file:///c/hosted/pub.dev/test_core-0.6.20")}})
	write(filepath.Join(tools, "package_graph.json"), map[string]any{"packages": []any{
		map[string]any{"name": "test_core", "dependencies": []string{"analyzer", "meta"}},
		map[string]any{"name": "analyzer", "dependencies": []string{}}, map[string]any{"name": "meta", "dependencies": []string{}}}})
	out := filepath.Join(dir, "out", "package_config.json")
	replaced, err := MergePackageConfig(filepath.Join(proj, "package_config.json"), filepath.Join(tools, "package_config.json"), out)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replaced, []string{"analyzer"}) {
		t.Fatalf("replaced %v", replaced)
	}
	var got struct{ Packages []map[string]string }
	b, _ := os.ReadFile(out)
	json.Unmarshal(b, &got)
	roots := map[string]string{}
	var names []string
	for _, p := range got.Packages {
		roots[p["name"]] = p["rootUri"]
		names = append(names, p["name"])
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("not sorted: %v", names)
	}
	want := map[string]string{
		"app":       project.FileURL(filepath.Join(dir, "app")).String() + "/",
		"analyzer":  "file:///c/hosted/pub.dev/analyzer-10.1.0/",
		"meta":      "file:///c/hosted/pub.dev/meta-1.19.0/",
		"other":     "file:///c/hosted/pub.dev/other-1.0.0/",
		"test_core": "file:///c/hosted/pub.dev/test_core-0.6.20/",
	}
	if !reflect.DeepEqual(roots, want) {
		t.Fatalf("roots\n got %v\nwant %v", roots, want)
	}
}

func TestParseFrontendOutput(t *testing.T) {
	out := "result abc\nlib/a.dart:1:1: Error: boom\nabc /tmp/x.dill 1\n"
	diag, n, ok := parseFrontendOutput(out)
	if !ok || n != 1 || !strings.Contains(diag, "boom") {
		t.Fatalf("%q %d %v", diag, n, ok)
	}
	if _, n, ok = parseFrontendOutput("result k\nk /tmp/x.dill 0\n"); !ok || n != 0 {
		t.Fatal("clean output misparsed")
	}
}

func TestTimingsRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "timings.json")
	if err := SaveTimings(p, map[string]float64{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if err := SaveTimings(p, map[string]float64{"b": 2}); err != nil {
		t.Fatal(err)
	}
	if got := LoadTimings(p); !reflect.DeepEqual(got, map[string]float64{"a": 1, "b": 2}) {
		t.Fatal(got)
	}
}

func TestCheckSelectionHandsOffUnreadableTestFiles(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"a_test.dart", "void main() {}\n", ""},
		{"._a_test.dart", "void main() {}\n", "macOS metadata"},
		{"utf16_test.dart", "\xff\xfev\x00o\x00i\x00d\x00", "not valid UTF-8"},
	} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "test"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "test", tc.name), []byte(tc.src), 0o644); err != nil {
			t.Fatal(err)
		}
		err := CheckSelection(root, nil)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: CheckSelection = %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestCheckSelectionExplicitAppleDoubleValidUTF8RunsNatively(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "test"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "test", "._explicit_test.dart"), []byte("void main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "test", "._binary_test.dart"), []byte{0x00, 0x05, 0x16, 0x07, 0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckSelection(root, []string{"test/._explicit_test.dart"}); err != nil {
		t.Fatalf("explicit valid-UTF-8 ._ file should run natively, got: %v", err)
	}
	if err := CheckSelection(root, []string{"test/._binary_test.dart"}); err == nil || !strings.Contains(err.Error(), "not valid UTF-8") {
		t.Fatalf("explicit binary ._ file should hand off for invalid UTF-8, got: %v", err)
	}
	for _, args := range [][]string{
		{"test"},
		{"test/._explicit_test.dart", "test"},
	} {
		if err := CheckSelection(root, args); err == nil || !strings.Contains(err.Error(), "macOS metadata") {
			t.Fatalf("args %v: directory-discovered ._ file must hand off as macOS metadata, got: %v", args, err)
		}
	}
}
