//go:build unix

package testrunner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

type graphPkg struct {
	Name         string   `json:"name"`
	Dependencies []string `json:"dependencies"`
}

func hosted(name, version string) map[string]any {
	return map[string]any{"name": name, "rootUri": "file:///cache/hosted/pub.dev/" + name + "-" + version, "packageUri": "lib/"}
}

func conflictFixture(t *testing.T) (root, projectConfig, toolsConfig string) {
	t.Helper()
	dir := t.TempDir()
	toolsConfig = filepath.Join(dir, "tools", ".dart_tool", "package_config.json")
	writeJSON(t, toolsConfig, map[string]any{"configVersion": 2, "packages": []any{
		hosted("test_core", "0.6.20"), hosted("analyzer", "14.3.0"), hosted("crypto", "3.0.7"),
		hosted("vm_service", "15.3.0"), hosted("xml", "6.6.1"), hosted("ffi", "2.1.0"), hosted("stream_channel", "2.1.4"),
	}})
	writeJSON(t, filepath.Join(dir, "tools", ".dart_tool", "package_graph.json"), map[string]any{"packages": []graphPkg{
		{Name: "test_core", Dependencies: []string{"analyzer", "vm_service"}},
		{Name: "analyzer", Dependencies: []string{"crypto"}},
	}})
	root = filepath.Join(dir, "app")
	projectConfig = filepath.Join(root, ".dart_tool", "package_config.json")
	writeJSON(t, projectConfig, map[string]any{"configVersion": 2, "packages": []any{
		hosted("analyzer", "8.4.0"), hosted("crypto", "3.0.8"), hosted("vm_service", "15.4.0"),
		hosted("xml", "7.0.1"), hosted("lint_builder", "1.0.0"), hosted("http", "1.0.0"),
		map[string]any{"name": "app", "rootUri": "../", "packageUri": "lib/"},
	}})
	writeJSON(t, filepath.Join(root, ".dart_tool", "package_graph.json"), map[string]any{"packages": []graphPkg{
		{Name: "app", Dependencies: []string{"http", "crypto"}},
		{Name: "lint_builder", Dependencies: []string{"analyzer"}},
		{Name: "http", Dependencies: []string{"crypto"}},
	}})
	return root, projectConfig, toolsConfig
}

func TestConflictPackagesNamesIncompatibleRunnerPackages(t *testing.T) {
	_, projectConfig, toolsConfig := conflictFixture(t)
	got, err := conflictPackages(projectConfig, toolsConfig)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]bool{"analyzer": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMarkConflictsFollowsLocalFilesAndPackageGraph(t *testing.T) {
	root, projectConfig, toolsConfig := conflictFixture(t)
	writeFile(t, filepath.Join(root, "lib", "lints.dart"), "import 'package:lint_builder/lint_builder.dart';\n")
	writeFile(t, filepath.Join(root, "lib", "plain.dart"), "import 'package:http/http.dart';\nimport 'package:crypto/crypto.dart';\n")
	files := []TestFile{
		{Path: filepath.Join(root, "test", "direct_test.dart")},
		{Path: filepath.Join(root, "test", "local_test.dart")},
		{Path: filepath.Join(root, "test", "plain_test.dart")},
	}
	writeFile(t, files[0].Path, "import 'package:analyzer/dart/ast/ast.dart';\n")
	writeFile(t, files[1].Path, "import 'package:app/lints.dart';\n")
	writeFile(t, files[2].Path, "import 'package:app/plain.dart';\nimport 'package:vm_service/vm_service.dart';\n")
	conflicts, err := conflictPackages(projectConfig, toolsConfig)
	if err != nil {
		t.Fatal(err)
	}
	markConflicts(files, root, conflicts, reachingPackages(projectConfig, conflicts))
	for i, want := range []bool{true, true, false} {
		if files[i].Conflicts != want {
			t.Errorf("%s: Conflicts = %v, want %v", filepath.Base(files[i].Path), files[i].Conflicts, want)
		}
	}
}

func TestSplitChunksKeepsConflictFilesApart(t *testing.T) {
	items := []Item{
		{Path: "a"}, {Path: "b", Solo: true, Conflict: true}, {Path: "c"},
		{Path: "d", Solo: true}, {Path: "e", Solo: true, Conflict: true},
	}
	chunks := SplitChunks(items, 2)
	for _, chunk := range chunks {
		conflict := chunk[0].Conflict
		for _, it := range chunk {
			if it.Conflict != conflict {
				t.Fatalf("chunk mixes conflict and plain files: %+v", chunk)
			}
		}
	}
	var n int
	for _, chunk := range chunks {
		n += len(chunk)
	}
	if n != len(items) {
		t.Fatalf("got %d files, want %d", n, len(items))
	}
}

func TestWeightsRunsConflictFilesSolo(t *testing.T) {
	items := Weights([]TestFile{{Path: "a", Size: 1, Conflicts: true}, {Path: "b", Size: 1}}, nil)
	if !items[0].Solo || !items[0].Conflict || items[1].Solo || items[1].Conflict {
		t.Fatalf("got %+v", items)
	}
}

func TestConflictAbortMatchesTheVMMessage(t *testing.T) {
	log := filepath.Join(t.TempDir(), "tester.log")
	writeFile(t, log, "../../../flutter/third_party/dart/runtime/vm/object.cc: 5178: error: Unable to use class Library:'package:_fe_analyzer_shared/src/base/errors.dart' Class: DiagnosticCodeWithExpectedTypes which is not loaded yet.\n")
	if !conflictAbort(log) {
		t.Fatal("missed the abort")
	}
	writeFile(t, log, "Some other crash\n")
	if conflictAbort(log) {
		t.Fatal("matched an unrelated crash")
	}
}

func TestMarkConflictsFollowsLibrariesOfDependentPackages(t *testing.T) {
	root, projectConfig, toolsConfig := conflictFixture(t)
	mocks := filepath.Join(filepath.Dir(root), "mocks")
	writeJSON(t, projectConfig, map[string]any{"configVersion": 2, "packages": []any{
		hosted("analyzer", "8.4.0"),
		map[string]any{"name": "mocks", "rootUri": "file://" + mocks + "/", "packageUri": "lib/"},
		map[string]any{"name": "app", "rootUri": "../", "packageUri": "lib/"},
	}})
	writeJSON(t, filepath.Join(root, ".dart_tool", "package_graph.json"), map[string]any{"packages": []graphPkg{
		{Name: "app", Dependencies: []string{}},
		{Name: "mocks", Dependencies: []string{"analyzer"}},
	}})
	writeFile(t, filepath.Join(mocks, "lib", "mocks.dart"), "export 'src/mock.dart';\n")
	writeFile(t, filepath.Join(mocks, "lib", "src", "mock.dart"), "import 'package:meta/meta.dart';\n")
	writeFile(t, filepath.Join(mocks, "lib", "builder.dart"), "import 'src/build.dart';\n")
	writeFile(t, filepath.Join(mocks, "lib", "src", "build.dart"), "import 'package:analyzer/dart/ast/ast.dart';\n")
	files := []TestFile{
		{Path: filepath.Join(root, "test", "runtime_test.dart")},
		{Path: filepath.Join(root, "test", "builder_test.dart")},
	}
	writeFile(t, files[0].Path, "import 'package:mocks/mocks.dart';\n")
	writeFile(t, files[1].Path, "import 'package:mocks/builder.dart';\n")
	conflicts, err := conflictPackages(projectConfig, toolsConfig)
	if err != nil {
		t.Fatal(err)
	}
	markConflicts(files, root, conflicts, reachingPackages(projectConfig, conflicts))
	for i, want := range []bool{false, true} {
		if files[i].Conflicts != want {
			t.Errorf("%s: Conflicts = %v, want %v", filepath.Base(files[i].Path), files[i].Conflicts, want)
		}
	}
}

func TestMarkConflictsWithThePubCacheInsideTheProject(t *testing.T) {
	root, projectConfig, toolsConfig := conflictFixture(t)
	analyzer := filepath.Join(root, ".pub-cache", "hosted", "pub.dev", "analyzer-8.4.0")
	writeJSON(t, projectConfig, map[string]any{"configVersion": 2, "packages": []any{
		map[string]any{"name": "analyzer", "rootUri": "file://" + analyzer + "/", "packageUri": "lib/"},
		map[string]any{"name": "app", "rootUri": "../", "packageUri": "lib/"},
	}})
	writeFile(t, filepath.Join(analyzer, "lib", "dart", "ast", "ast.dart"), "export 'package:analyzer/src/ast.dart';\n")
	files := []TestFile{{Path: filepath.Join(root, "test", "direct_test.dart")}}
	writeFile(t, files[0].Path, "import 'package:analyzer/dart/ast/ast.dart';\n")
	conflicts, err := conflictPackages(projectConfig, toolsConfig)
	if err != nil {
		t.Fatal(err)
	}
	markConflicts(files, root, conflicts, reachingPackages(projectConfig, conflicts))
	if !files[0].Conflicts {
		t.Fatal("missed a conflict package that lives under the project root")
	}
}

func rootlessTester(t *testing.T) (tester, calls string) {
	t.Helper()
	calls = filepath.Join(t.TempDir(), "calls")
	return writeTester(t, fmt.Sprintf(`
if [ -n "${DARTGO_SOLO_CTRL:-}" ]; then echo host >> %[1]q; exit 1; fi
echo root >> %[1]q
echo "error: Unable to use class Library:'package:a/a.dart' Class: A which is not loaded yet."
exit 255
`, calls)), calls
}

func testerCalls(t *testing.T, calls string) []string {
	t.Helper()
	b, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

func TestSoloRerunsOfConflictFilesStayOutOfRoot(t *testing.T) {
	tester, calls := rootlessTester(t)
	r := runtimeRunner(t, tester)
	files := []string{"/p/a_test.dart", "/p/b_test.dart"}
	r.fileByPath = map[string]TestFile{files[0]: {Path: files[0], Conflicts: true}, files[1]: {Path: files[1], Conflicts: true}}
	r.runSoloGroup(context.Background(), files, map[string]string{files[0]: r.dills[0], files[1]: r.dills[0]}, nil, true)
	if got := testerCalls(t, calls); !reflect.DeepEqual(got, []string{"host", "host", "host"}) {
		t.Fatalf("tester calls = %v, want three solo hosts and no root", got)
	}
	for _, f := range files {
		if !hasCrash(r.report.Results, f) {
			t.Errorf("no crash result for %s: %+v", f, r.report.Results)
		}
	}
}

func TestConflictAbortFallbackKeepsItsFilesOutOfRoot(t *testing.T) {
	tester, calls := rootlessTester(t)
	r := runtimeRunner(t, tester)
	files := []string{"/p/a_test.dart", "/p/b_test.dart"}
	r.runJobWithSem(context.Background(), Job{Files: files}, true, nil)
	if got := testerCalls(t, calls); !reflect.DeepEqual(got, []string{"root", "host", "host", "host"}) {
		t.Fatalf("tester calls = %v, want one root tester, then solo hosts only", got)
	}
	for _, f := range files {
		if !hasCrash(r.report.Results, f) {
			t.Errorf("no crash result for %s: %+v", f, r.report.Results)
		}
	}
}

func hasCrash(results []TestResult, file string) bool {
	for _, res := range results {
		if res.File == file && res.Name == "(tester crashed)" {
			return true
		}
	}
	return false
}
