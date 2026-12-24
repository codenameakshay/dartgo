package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
)

// editProject is a package analyzed by one worker with a cache, as consecutive
// `dartgo analyze` runs are.
type editProject struct {
	t      *testing.T
	root   string
	sdk    string
	store  *analyzecache.Store
	worker *workerState
}

func newEditProject(t *testing.T, root, sdk string) *editProject {
	p := &editProject{t: t, root: root, sdk: sdk, store: analyzecache.OpenAt(t.TempDir(), "test", sdk), worker: newWorkerState()}
	p.store.UseHashes(p.worker.hashes)
	return p
}

func analyzeLines(root, sdk string, store *analyzecache.Store, worker *workerState) string {
	items, err := collectAnalyzeLocal([]string{root}, sdk, true, store, worker)
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n") // the rest can be a stack trace
		return "error: " + first
	}
	sortFinal(items)
	var b strings.Builder
	for _, it := range items {
		rel, _ := filepath.Rel(root, it.file)
		fmt.Fprintf(&b, "%s:%d:%d %d %s %q\n", rel, it.line, it.column, severityLevel(it.severity), it.code, it.message)
	}
	return b.String()
}

// check compares the worker's result with a cold run of the same files, and returns how
// many libraries the worker analyzed.
func (p *editProject) check(name string) (analyzed int64, out string) {
	p.t.Helper()
	before := p.store.Stats.LibMisses.Load()
	warm := analyzeLines(p.root, p.sdk, p.store, p.worker)
	analyzed = p.store.Stats.LibMisses.Load() - before
	if cold := analyzeLines(p.root, p.sdk, nil, nil); warm != cold {
		p.t.Errorf("%s: the worker's result differs from a cold run\nworker:\n%s\ncold:\n%s", name, warm, cold)
	}
	return analyzed, warm
}

func (p *editProject) write(rel, text string) {
	p.t.Helper()
	path := filepath.Join(p.root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *editProject) replace(rel, old, new string) {
	p.t.Helper()
	b, err := os.ReadFile(filepath.Join(p.root, rel))
	if err != nil {
		p.t.Fatal(err)
	}
	if strings.Count(string(b), old) != 1 {
		p.t.Fatalf("%s has %d of %q, want one", rel, strings.Count(string(b), old), old)
	}
	p.write(rel, strings.Replace(string(b), old, new, 1))
}

var editFixture = map[string]string{
	"pubspec.yaml":                   "name: a\nenvironment:\n  sdk: ^3.0.0\n",
	"pubspec.lock":                   "packages: {}\n",
	".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"a","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"}]}`,
	"analysis_options.yaml":          "linter:\n  rules:\n    - prefer_const_constructors\n    - annotate_overrides\n    - avoid_print\n",
	"lib/base.dart": `import 'dart:async';
part 'base_part.dart';

/// Doc of limit.
const limit = 3;
const divisor = 1;

@Deprecated('use other')
void old() {}

class Base {
  const Base(this.n);
  final int n;
  int get size {
    return n;
  }
  Future<int> later() async => size;
  void close() {}
}

class Sub extends Base {
  const Sub(super.n);
  @override
  void close() {
    super.close();
  }
}

mixin Closer on Base {
  void shut() {
    print('x');
  }
}
`,
	"lib/base_part.dart": "part of 'base.dart';\n\nint fromPart() {\n  return 1;\n}\n",
	"lib/user.dart": `import 'base.dart';

class User extends Base {
  const User() : super(limit);
  int get size => 2;
}

var made = User();
String text = made.size;
const check = limit ~/ divisor;
int part = fromPart();
void run() {
  old();
  switch (limit) {
    case 3:
      print(made.later());
  }
}
`,
	"lib/far.dart":   "import 'user.dart';\n\nfinal int far = made.n;\nfinal String farText = made.n;\n",
	"lib/alone.dart": "void alone() {\n  int unused = 1;\n}\n",
}

// TestAnalyzeEditsMatchColdRun edits a package in every way that matters to the keys the
// worker reuses results by, and wants what a cold run prints after each edit. An edit
// that importers cannot see must also leave them alone.
func TestAnalyzeEditsMatchColdRun(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := newEditProject(t, root, sdk)
	for rel, text := range editFixture {
		p.write(rel, text)
	}
	const all = 4
	if n, out := p.check("first run"); n != all || !strings.Contains(out, "user.dart") || !strings.Contains(out, "far.dart") {
		t.Fatalf("first run analyzed %d libraries, want %d with diagnostics in user.dart and far.dart:\n%s", n, all, out)
	}
	steps := []struct {
		name string
		edit func()
		// want is the number of libraries analyzed, or -1 for any.
		want int64
		// changes: the edit changes what is printed.
		changes bool
	}{
		{"nothing", func() {}, 0, false},
		{"comment that moves every offset", func() { p.replace("lib/base.dart", "import 'dart:async';", "// moved\n\nimport 'dart:async';") }, 1, false},
		{"body", func() { p.replace("lib/base.dart", "    return n;", "    final twice = n * 2;\n    return twice - n;") }, 1, false},
		{"expression body", func() { p.replace("lib/base.dart", "async => size;", "async => size + 1;") }, 1, false},
		{"body with a super call", func() { p.replace("lib/base.dart", "    super.close();\n", "    super.close();\n    super.later();\n") }, 1, false},
		{"super call gone", func() { p.replace("lib/base.dart", "    super.close();\n    super.later();\n", "    super.later();\n") }, 3, false},
		{"diagnostic in a body", func() {
			p.replace("lib/base.dart", "=> size + 1;\n  void close() {}", "=> size + 1;\n  void close() {\n    int nope = 1;\n  }")
		}, 1, true},
		{"body of a part", func() { p.replace("lib/base_part.dart", "return 1;", "return 1 + 1;") }, 1, false},
		{"user after its import moved", func() { p.replace("lib/user.dart", "print(made.later());", "made.later();") }, 1, true},
		{"new super call in a mixin body", func() { p.replace("lib/base.dart", "print('x');", "super.close();") }, 3, true},
		{"new public member", func() { p.replace("lib/base.dart", "mixin Closer", "void more() {}\n\nmixin Closer") }, 3, false},
		{"changed return type", func() { p.replace("lib/base.dart", "int get size {", "num get size {") }, 3, true},
		{"changed field type", func() { p.replace("lib/base.dart", "final int n;", "final String n;") }, 3, true},
		{"field type back", func() { p.replace("lib/base.dart", "final String n;", "final int n;") }, 0, true},
		{"changed deprecation message", func() { p.replace("lib/base.dart", "use other", "use another") }, 3, false},
		{"changed doc comment", func() { p.replace("lib/base.dart", "/// Doc of limit.", "/// Doc of the limit.") }, 3, false},
		{"changed const value", func() { p.replace("lib/base.dart", "const divisor = 1;", "const divisor = 0;") }, 3, true},
		// check does not evaluate now, and that is reported where a constant says.
		{"comment under an invalid constant", func() { p.replace("lib/base.dart", "// moved", "// moved\n// again") }, 2, false},
		{"const value back", func() { p.replace("lib/base.dart", "const divisor = 0;", "const divisor = 1;") }, -1, true},
		{"text that does not scan", func() { p.replace("lib/base_part.dart", "return 1 + 1;", "return 'open;") }, 3, true},
		{"text that scans again", func() { p.replace("lib/base_part.dart", "return 'open;", "return 1 + 1;") }, 0, true},
		{"member of a part", func() { p.replace("lib/base_part.dart", "int fromPart()", "String fromPart()") }, 3, true},
		{"deleted import", func() { p.replace("lib/user.dart", "import 'base.dart';\n", "") }, 2, true},
		{"import back", func() { p.replace("lib/user.dart", "class User", "import 'base.dart';\n\nclass User") }, 1, true},
		{"new file", func() { p.write("lib/new.dart", "import 'base.dart';\nint fresh = Base(1);\n") }, 1, true},
		{"deleted file", func() { os.Remove(filepath.Join(root, "lib/user.dart")) }, -1, true},
		{"file back", func() { p.write("lib/user.dart", editFixture["lib/user.dart"]) }, -1, true},
		{"changed options", func() { p.replace("analysis_options.yaml", "    - avoid_print\n", "    - always_specify_types\n") }, 5, true},
		{"changed error processors", func() {
			p.replace("analysis_options.yaml", "linter:", "analyzer:\n  errors:\n    unused_local_variable: ignore\nlinter:")
		}, -1, true},
		{"language version comment", func() { p.replace("lib/base.dart", "// moved", "// @dart = 2.19\n// moved") }, -1, true},
	}
	_, last := p.check("before the edits")
	for _, step := range steps {
		step.edit()
		n, out := p.check(step.name)
		if step.want >= 0 && n != step.want {
			t.Errorf("%s: analyzed %d libraries, want %d", step.name, n, step.want)
		}
		if changed := messages(out) != messages(last); changed != step.changes {
			t.Errorf("%s: changed the messages: %v, want %v\nbefore:\n%s\nafter:\n%s", step.name, changed, step.changes, last, out)
		}
		last = out
	}
	if p.worker.links.Reused() == 0 {
		t.Error("the worker reused no linked cycle")
	}
}

// messages is out without the positions.
func messages(out string) string {
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		file, rest, _ := strings.Cut(l, ":")
		_, rest, _ = strings.Cut(rest, " ")
		lines[i] = file + " " + rest
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// An evaluated position can point into the library that declares the constant. The worker
// must not keep it past an edit there, also when the result came from the disk.
func TestAnalyzeEvaluatedPositionFromDisk(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := newEditProject(t, root, sdk)
	for rel, text := range editFixture {
		p.write(rel, text)
	}
	p.write("lib/half.dart", "// The error is reported at the argument below.\nclass Half {\n  const Half(dynamic n) : this.of(n ~/ 2);\n  const Half.of(int n);\n}\n")
	p.write("lib/user.dart", "import 'half.dart';\n\nconst bad = Half('x');\n")
	if _, out := p.check("first worker"); !strings.Contains(out, "user.dart:4:") {
		t.Fatalf("no diagnostic of user.dart at an offset past its end:\n%s", out)
	}
	p.worker = newWorkerState()
	p.store.UseHashes(p.worker.hashes)
	if n, _ := p.check("second worker"); n != 0 {
		t.Fatalf("the second worker analyzed %d libraries, want all from the disk", n)
	}
	p.replace("lib/half.dart", "class Half {", "// moved\nclass Half {")
	p.check("comment above the constructor")
}

// A library reports on a file it names in a part directive also when that file is not its
// part, and so not among its dependencies.
func TestAnalyzeEditOfWronglyNamedPart(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := newEditProject(t, root, sdk)
	for _, rel := range []string{"pubspec.yaml", "pubspec.lock", ".dart_tool/package_config.json"} {
		p.write(rel, editFixture[rel])
	}
	p.write("lib/whole.dart", "library whole;\npart 'piece.dart';\n")
	for _, step := range []struct{ text, want string }{
		{"part of 'other.dart';\n", "not 'package:a/piece.dart'"},
		{"int piece = 1;\n", "part_of_non_part"},
		{"part of one;\n", "not 'one'"},
		{"part of two;\n", "not 'two'"},
	} {
		p.write("lib/piece.dart", step.text)
		if _, out := p.check(step.text); !strings.Contains(out, step.want) {
			t.Errorf("%q: want %q in\n%s", step.text, step.want, out)
		}
	}
}

// TestAnalyzeWorkerReuse changes files between and during the requests of one worker in
// ways that a stat, or a graph kept from the last request, could miss.
func TestAnalyzeWorkerReuse(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := newEditProject(t, filepath.Join(dir, "app"), sdk)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for rel, text := range editFixture {
		p.write(rel, text)
	}
	config := func(dep string) {
		p.write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"a","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"},{"name":"dep","rootUri":"../../`+dep+`","packageUri":"lib/","languageVersion":"3.0"}]}`)
	}
	config("dep1")
	for dep, typ := range map[string]string{"dep1": "int", "dep2": "String"} {
		p.write("../"+dep+"/pubspec.yaml", "name: dep\nenvironment:\n  sdk: ^3.0.0\n")
		p.write("../"+dep+"/lib/dep.dart", "import 'more.dart';\n"+typ+" dep() => throw more;\n")
		p.write("../"+dep+"/lib/more.dart", "const more = 1;\n")
	}
	p.write("lib/deps.dart", "import 'package:dep/dep.dart';\nint d = dep();\n")
	p.write("../real/one.dart", "int linked() => 1;\n")
	p.write("../real/two.dart", "bool linked() => true;\n")
	link := filepath.Join(p.root, "lib/linked.dart")
	must(os.Symlink("../../real/one.dart", link))
	p.write("lib/uselink.dart", "import 'linked.dart';\nint l = linked();\n")
	p.write("lib/a/x.dart", "int x() => 1;\n")
	p.write("lib/b/x.dart", "String x() => '';\n")
	p.write("lib/usex.dart", "import 'a/x.dart';\nint y = x();\n")
	p.check("first run")

	path := func(rel string) string { return filepath.Join(p.root, rel) }
	_, last := p.check("settled")
	for _, step := range []struct {
		name string
		edit func()
		same bool // the output does not change
	}{
		{"file replaced by a rename", func() {
			p.write("new.txt", "String x() => '';\n")
			must(os.Rename(path("new.txt"), path("lib/a/x.dart")))
		}, false},
		{"folders swapped", func() {
			p.write("lib/a/x.dart", "bool x() => true;\n")
			p.check("before the swap")
			must(os.Rename(path("lib/a"), path("lib/c")))
			must(os.Rename(path("lib/b"), path("lib/a")))
			must(os.Rename(path("lib/c"), path("lib/b")))
		}, true},
		{"folder swapped with old times", func() {
			old := time.Now().Add(-time.Hour)
			p.write("../spare/x.dart", "int x() => 1;\n")
			must(os.Chtimes(path("../spare/x.dart"), old, old))
			must(os.Rename(path("lib/a"), path("../away")))
			must(os.Rename(path("../spare"), path("lib/a")))
		}, false},
		{"link to another file", func() {
			must(os.Remove(link))
			must(os.Symlink("../../real/two.dart", link))
		}, false},
		{"target of a link", func() { p.write("../real/two.dart", "int linked() => 2;\n") }, false},
		{"path dependency", func() { p.write("../dep1/lib/dep.dart", "import 'more.dart';\nString dep() => throw more;\n") }, false},
		{"path dependency back", func() { p.write("../dep1/lib/dep.dart", "import 'more.dart';\nint dep() => throw more;\n") }, false},
		{"another package config", func() { config("dep2") }, false},
		{"file of a path dependency gone", func() { must(os.Remove(path("../dep2/lib/dep.dart"))) }, false},
		{"file of a path dependency back", func() { p.write("../dep2/lib/dep.dart", "int dep() => 1;\n") }, false},
		{"import of a missing file", func() { p.write("lib/usex.dart", "import 'later.dart';\nint y = x();\n") }, false},
		{"the file appears", func() { p.write("lib/later.dart", "import 'usex.dart';\nint x() => y;\n") }, false},
		{"cycle through a new import", func() {
			p.write("lib/a/x.dart", "import '../usex.dart';\nString z = y;\n")
			p.write("lib/later.dart", "import 'a/x.dart';\nexport 'a/x.dart';\nint x() => z;\n")
		}, false},
		{"cycle gone", func() { p.write("lib/later.dart", "int x() => 1;\n") }, false},
		{"new part", func() {
			p.write("lib/later.dart", "part 'later_part.dart';\n")
			p.write("lib/later_part.dart", "part of 'later.dart';\nint x() => '';\n")
		}, false},
		{"a panic in discovery", func() {
			afterLocateDiagsHook = func() { panic("test") }
			defer func() { afterLocateDiagsHook = nil }()
			p.write("analysis_options.yaml", "linter:\n  rules:\n    - avoid_print\n    - prefer_single_quotes\n")
			if out := analyzeLines(p.root, sdk, p.store, p.worker); !strings.Contains(out, "error: ") {
				t.Errorf("no error from a request that panicked: %s", out)
			}
		}, false},
	} {
		step.edit()
		_, out := p.check(step.name)
		if (out == last) != step.same {
			t.Errorf("%s: same output %v, want %v:\n%s", step.name, out == last, step.same, out)
		}
		last = out
	}

	// Two writes in one clock tick leave the same times.
	for i := range 20 {
		p.write("lib/later_part.dart", "part of 'later.dart';\nint x() => '';\n")
		analyzeLines(p.root, sdk, p.store, p.worker)
		p.write("lib/later_part.dart", fmt.Sprintf("part of 'later.dart';\nint x() => %d0;\n", i%10))
		p.check("second write")
	}

	// Edits while requests run must not outlive them.
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-time.After(time.Duration(i%7) * time.Millisecond):
			}
			os.WriteFile(path("lib/later_part.dart"), []byte([]string{"part of 'later.dart';\nint x() => '';\n", "part of 'later.dart';\nString x() => '';\n"}[i%2]), 0o644)
			os.WriteFile(path("lib/extra.dart"), []byte("int extra = '';\n"), 0o644)
			if i%3 == 0 {
				os.Remove(path("lib/extra.dart"))
			}
		}
	}()
	for range 15 {
		analyzeLines(p.root, sdk, p.store, p.worker)
	}
	close(stop)
	<-done
	p.check("after edits during requests")

	// Another project in the same worker, and the first again.
	other := &editProject{t: t, root: filepath.Join(dir, "dep1"), sdk: sdk, store: p.store, worker: p.worker}
	other.check("second project")
	other.write("lib/more.dart", "const String more = 1;\n")
	other.check("edit in the second project")
	config("dep1")
	p.check("first project after the second")
	other.check("second project again")
}

// After `flutter pub upgrade` the worker must keep the new version of a package linked,
// not link it and what imports it again in every request.
func TestWorkerReusesLinksAfterPackageMoves(t *testing.T) {
	sdk, _ := setupRealAnalyzeEnv(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := newEditProject(t, filepath.Join(root, "app"), sdk)
	config := func(dep string) {
		p.write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[`+
			`{"name":"app","rootUri":"..","packageUri":"lib/","languageVersion":"3.0"},`+
			`{"name":"mid","rootUri":"../../mid","packageUri":"lib/","languageVersion":"3.0"},`+
			`{"name":"dep","rootUri":"../../`+dep+`","packageUri":"lib/","languageVersion":"3.0"}]}`)
	}
	p.write("../dep-1/lib/dep.dart", "int dep() => 1;\n")
	p.write("../dep-2/lib/dep.dart", "String dep() => '';\n")
	p.write("../mid/lib/mid.dart", "import 'package:dep/dep.dart';\nfinal mid = dep();\n")
	p.write("pubspec.yaml", "name: app\nenvironment:\n  sdk: ^3.0.0\ndependencies:\n  dep: any\n  mid: any\n")
	p.write("lib/a.dart", "import 'package:mid/mid.dart';\nint a = mid;\n")
	config("dep-1")
	edits := 0
	reused := func() int {
		t.Helper()
		edits++
		p.write("lib/a.dart", fmt.Sprintf("import 'package:mid/mid.dart';\nint a = mid;\nint b%d = 1;\n", edits))
		before := p.worker.links.Reused()
		p.check(fmt.Sprintf("edit %d", edits))
		return p.worker.links.Reused() - before
	}
	p.check("start")
	want := reused()
	config("dep-2")
	if _, out := p.check("upgrade"); !strings.Contains(out, "invalid_assignment") {
		t.Fatalf("the upgrade changed nothing:\n%s", out)
	}
	if got := reused(); got != want || want == 0 {
		t.Fatalf("an edit after the upgrade reused %d linked cycles, want %d as before it", got, want)
	}
}
