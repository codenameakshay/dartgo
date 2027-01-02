package project

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOptionsIncludesMergeAndCycle(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.yaml"), "include: [b.yaml, missing.yaml]\nanalyzer:\n  exclude: [x/**]\n  errors:\n    unused_import: ignore\n    dead_code: info\nlinter:\n  rules:\n    avoid_print: false\n    camel_case_types: true\n")
	writeFile(t, dir+"/b.yaml", "include: a.yaml\nanalyzer:\n  exclude: [y/**, x/**]\n  errors:\n    dead_code: error\n  language:\n    strict-casts: true\nlinter:\n  rules:\n    - avoid_print\n    - annotate_overrides\n    - no_such_lint_rule\nformatter:\n  page_width: 100\n")
	sf := NewSourceFactory(NewBasicWorkspace(&Packages{}, dir), nil)
	o := NewOptionsSession().Parse(sf, filepath.Join(dir, "a.yaml"))
	if want := []string{"annotate_overrides", "camel_case_types"}; !reflect.DeepEqual(o.LintRules, want) {
		t.Errorf("lint rules %v, want %v", o.LintRules, want)
	}
	if want := []string{"y/**", "x/**"}; !reflect.DeepEqual(o.Excludes, want) {
		t.Errorf("excludes %v, want %v", o.Excludes, want)
	}
	if want := []ErrorProc{{"dead_code", "info"}, {"unused_import", ""}}; !reflect.DeepEqual(o.ErrorProcessors, want) {
		t.Errorf("error processors %v, want %v", o.ErrorProcessors, want)
	}
	if !o.StrictCasts || o.StrictRawTypes || o.PageWidth != 100 || !o.Lint {
		t.Errorf("options %+v", o)
	}
}

func TestOptionsUnreadableAndMalformed(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/bad.yaml", "a: [unclosed\n\tx\n")
	sf := NewSourceFactory(NewBasicWorkspace(&Packages{}, dir), nil)
	for _, f := range []string{dir + "/bad.yaml", dir + "/missing.yaml"} {
		if o := NewOptionsSession().Parse(sf, f); o.Lint || len(o.Excludes) != 0 {
			t.Errorf("%s: %+v", f, o)
		}
	}
}

func TestOptionsGroupedLintOverridesRespectOriginalCaseOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "analysis_options.yaml")
	writeFile(t, path, "linter:\n  rules:\n    avoid_print: false\n    AVOID_PRINT: true\n    grouped:\n      avoid_print: false\n")
	sf := NewSourceFactory(NewBasicWorkspace(&Packages{}, dir), nil)
	o := NewOptionsSession().Parse(sf, path)
	if !reflect.DeepEqual(o.LintRules, []string{"avoid_print"}) {
		t.Fatalf("enabled lint rules = %v, want [avoid_print]", o.LintRules)
	}
}

func TestOptionsDeepIncludeChain(t *testing.T) {
	dir := t.TempDir()
	const length = 4096
	name := func(i int) string { return fmt.Sprintf("options-%d.yaml", i) }
	for i := 0; i < length-1; i++ {
		writeFile(t, filepath.Join(dir, name(i)), "include: "+name(i+1)+"\n")
	}
	writeFile(t, filepath.Join(dir, name(length-1)), "formatter: {page_width: 94}\n")
	sf := NewSourceFactory(NewBasicWorkspace(&Packages{}, dir), nil)
	if got := NewOptionsSession().Parse(sf, filepath.Join(dir, name(0))).PageWidth; got != 94 {
		t.Fatalf("page width = %d, want 94 from the end of the chain", got)
	}
}

func TestLocateWorkspaceMember(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/pubspec.yaml", "name: root\nworkspace:\n  - pkgs/a\n")
	writeFile(t, dir+"/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"a","rootUri":"../pkgs/a","packageUri":"lib/"}]}`)
	writeFile(t, dir+"/pkgs/a/pubspec.yaml", "name: a\nresolution: workspace\n")
	writeFile(t, dir+"/pkgs/a/lib/a.dart", "")
	dir, _ = filepath.EvalSymlinks(dir)
	member := filepath.Join(dir, "pkgs", "a")
	roots := Locate(member)
	if len(roots) != 1 || roots[0].Root != dir || !reflect.DeepEqual(roots[0].Included, []string{member}) {
		t.Fatalf("%+v", roots)
	}
	if got := roots[0].AnalyzedFiles(); !reflect.DeepEqual(got, []string{filepath.Join(member, "lib", "a.dart"), filepath.Join(member, "pubspec.yaml")}) {
		t.Fatalf("%v", got)
	}
}
