package testrunner

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverResolvesSymlinkedRootAndExplicitPath(t *testing.T) {
	base := t.TempDir()
	physical := filepath.Join(base, "physical package")
	if err := os.MkdirAll(filepath.Join(physical, "test"), 0o755); err != nil {
		t.Fatal(err)
	}
	testFile := filepath.Join(physical, "test", "a_test.dart")
	if err := os.WriteFile(testFile, []byte("void main() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "package alias")
	if err := os.Symlink(physical, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	canonical, err := filepath.EvalSymlinks(physical)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(canonical, "test", "a_test.dart")
	files, err := Discover(alias, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != want {
		t.Fatalf("discovery through root alias = %#v, want canonical path %q", files, want)
	}

	explicitAlias := filepath.Join(alias, "test", "a_test.dart")
	files, err = Discover(canonical, []string{explicitAlias})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != explicitAlias {
		t.Fatalf("discovery through explicit path alias = %#v, want caller path %q", files, explicitAlias)
	}
}

func TestGenerateChildEncodesFileImportPathsAndUsesPathRoutes(t *testing.T) {
	path := filepath.Join(string(filepath.Separator), "tmp", "café #50%", "smile-😀_test.dart")
	src, err := GenerateChild([]TestFile{{Path: path}}, false)
	if err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	if !strings.Contains(src, "import '"+uri+"' as ") {
		t.Fatalf("generated import does not encode path as a file URI (%q):\n%s", uri, src)
	}
	if !strings.Contains(src, "case '"+path+"':") || !strings.Contains(src, " as test0;") {
		t.Fatalf("generated route should use the exact path with a synthetic alias:\n%s", src)
	}
}

func TestGenerateChildDoesNotRejectSanitizedRouteCollisions(t *testing.T) {
	files := []TestFile{
		{Path: "/tmp/a-b_test.dart"},
		{Path: "/tmp/a b_test.dart"},
	}
	src, err := GenerateChild(files, false)
	if err != nil {
		t.Fatalf("distinct test files with colliding sanitized names should get distinct routes: %v", err)
	}
	for _, path := range []string{files[0].Path, files[1].Path} {
		if strings.Count(src, "    case '"+path+"':") != 1 {
			t.Fatalf("generated child must include exactly one route for %q:\n%s", path, src)
		}
	}
}

func TestGenerateRootEncodesTestPathsBeforePackageTestParsing(t *testing.T) {
	src := GenerateRoot()
	for _, want := range []string{
		"testPaths.map((String path) => Uri.file(path).toString())",
		"final String name = path;",
		"_channels[path]!",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated root is missing %q", want)
		}
	}
}

func TestSaveTimingsRecoversFromNullRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "timings.json")
	if err := os.WriteFile(path, []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SaveTimings(path, map[string]float64{"a_test.dart": 1.25}); err != nil {
		t.Fatalf("saving over null timings record: %v", err)
	}
	if got := LoadTimings(path); len(got) != 1 || got["a_test.dart"] != 1.25 {
		t.Fatalf("recovered timings = %#v; want the new timing", got)
	}
}

func TestReadPackagesResolvesEncodedPubWorkspaceRootURI(t *testing.T) {
	root := filepath.Join(t.TempDir(), "workspace #1%", "packages", "café")
	configDir := filepath.Join(root, ".dart_tool")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(configDir, "package_config.json")
	if err := os.WriteFile(config, []byte(`{"configVersion":2,"packages":[{"name":"member","rootUri":"../","packageUri":"lib/","languageVersion":"3.0"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	pkgs, err := readPackages(config)
	if err != nil {
		t.Fatal(err)
	}
	got := pkgs[0]["rootUri"].(string)
	want := (&url.URL{Scheme: "file", Path: root + string(filepath.Separator)}).String()
	if got != want {
		t.Fatalf("resolved package root = %q, want %q", got, want)
	}
}

func TestDiscoverDirectoryFileAndOutsideTestPaths(t *testing.T) {
	root := t.TempDir()
	if canonical, err := filepath.EvalSymlinks(root); err == nil {
		root = canonical
	}
	write := func(rel string) string {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("void main() {}"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a := write("test/a_test.dart")
	b := write("test/nested/b_test.dart")
	c := write("tool/c_test.dart")

	files, err := Discover(root, []string{"test/nested"})
	if err != nil || len(files) != 1 || files[0].Path != b {
		t.Fatalf("nested directory discovery = %#v, %v; want only %q", files, err, b)
	}
	files, err = Discover(root, []string{"test/a_test.dart", "tool/c_test.dart"})
	if err != nil || len(files) != 2 || files[0].Path != a || files[1].Path != c {
		t.Fatalf("explicit file discovery = %#v, %v; want %q and %q", files, err, a, c)
	}
}

func TestDiscoverMissingExplicitPathIsRepresentedForRuntime(t *testing.T) {
	root := t.TempDir()
	physical, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, selection := range []string{"test/gone_test.dart", "external/not_present", "test"} {
		files, err := Discover(root, []string{selection})
		if err != nil || len(files) != 1 || files[0].Path != filepath.Join(physical, selection) || !files[0].Missing {
			t.Errorf("missing explicit %q = %#v, %v; want one runtime-reportable missing path", selection, files, err)
		}
	}
}

func TestDiscoverEmptyDefaultTestDirectoryReturnsNoFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "test"), 0o755); err != nil {
		t.Fatal(err)
	}
	if files, err := Discover(root, nil); err != nil || len(files) != 0 {
		t.Fatalf("empty test discovery = %#v, %v; want no files and no discovery error", files, err)
	}
}

func TestDiscoverExplicitSymlinkDirectoryPreservesSpellingAndSkipsChildSymlinkDirs(t *testing.T) {
	base := t.TempDir()
	physical := filepath.Join(base, "physical")
	if err := os.MkdirAll(filepath.Join(physical, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	regular := filepath.Join(physical, "nested", "a_test.dart")
	if err := os.WriteFile(regular, []byte("void main() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(physical, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	childAlias := filepath.Join(alias, "nested", "linked_test.dart")
	if err := os.Symlink(filepath.Join(physical, "nested"), childAlias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	files, err := Discover(base, []string{alias})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(alias, "nested", "a_test.dart")
	if len(files) != 1 || files[0].Path != want {
		t.Fatalf("explicit symlink directory discovery = %#v; want only alias path %q", files, want)
	}
}

func TestFindPackageConfigSearchesWorkspaceAncestors(t *testing.T) {
	root := t.TempDir()
	member := filepath.Join(root, "packages", "member")
	config := filepath.Join(root, ".dart_tool", "package_config.json")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(`{"configVersion":2,"packages":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(member, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindPackageConfig(member)
	if err != nil {
		t.Fatal(err)
	}
	if got != config {
		t.Fatalf("workspace package config = %q; want ancestor config %q", got, config)
	}
}

func TestFindConfigUsesNearestPubspecSentinelForWorkspaceMember(t *testing.T) {
	root := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml")
	write("flutter_test_config.dart")
	write("packages/member/pubspec.yaml")
	write("packages/member/test/flutter_test_config.dart")
	testFile := filepath.Join(root, "packages/member/test/x_test.dart")
	write("packages/member/test/x_test.dart")
	if got := FindConfig(testFile); got != filepath.Join(root, "packages/member/test/flutter_test_config.dart") {
		t.Fatalf("member config = %q; want nearest config within member package", got)
	}
}

func TestUsesFontsFollowsReachableRelativeImportsOutsideTestDirectory(t *testing.T) {
	root := t.TempDir()
	write := func(rel, source string) string {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("pubspec.yaml", "name: package\n")
	write("lib/src/test_fonts.dart", "void register() { FontLoader('test'); }\n")
	testFile := write("test/font_test.dart", "import '../lib/src/test_fonts.dart';\nvoid main() {}\n")

	if !UsesFonts(testFile, filepath.Join(root, "test")) {
		t.Fatal("a reachable relative import outside test/ registers fonts and must isolate the test")
	}
}

func TestUsesFontsFollowsSamePackageImportsAndParts(t *testing.T) {
	root := t.TempDir()
	write := func(rel, source string) string {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	rootURI := (&url.URL{Scheme: "file", Path: root + string(filepath.Separator)}).String()
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"member","rootUri":"`+rootURI+`","packageUri":"lib/","languageVersion":"3.0"}]}`)
	write("lib/src/font_helper.dart", "part 'font_helper_impl.dart';\n")
	write("lib/src/font_helper_impl.dart", "void register() { FontLoader('test'); }\n")
	testFile := write("test/font_test.dart", "import  'package:member/src/font_helper.dart' ;\nvoid main() {}\n")
	if !UsesFonts(testFile, filepath.Join(root, "test")) {
		t.Fatal("same-package package: import and reachable part should count as font use")
	}
}

func TestUsesFontsResolvesDartDirectiveURIs(t *testing.T) {
	root := t.TempDir()
	write := func(rel, source string) string {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"member","rootUri":"../","packageUri":"lib/"}]}`)
	font := write("lib/font helper.dart", "void register() { FontLoader('test'); }")
	write("lib/empty.dart", "")
	fontURI := (&url.URL{Scheme: "file", Path: font}).String()
	for name, source := range map[string]string{
		"relative":    "import '../lib/font%20helper.dart';",
		"package":     "import 'package:member/font%20helper.dart';",
		"file":        "import '" + fontURI + "';",
		"same line":   "import '../lib/empty.dart'; import '../lib/font helper.dart';",
		"comment gap": "import '../lib/empty.dart'; /* split */ import '../lib/font helper.dart';",
	} {
		t.Run(name, func(t *testing.T) {
			testFile := write("test/uses_fonts_test.dart", source)
			if !UsesFonts(testFile, filepath.Join(root, "test")) {
				t.Fatalf("font registration resolved by Dart escaped isolation: %s", source)
			}
		})
	}
}

func TestDiscoverFontGraphCyclesPartsAndMissingImport(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "test"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "test", name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a_test.dart", "import 'a.dart';")
	write("b_test.dart", "import 'b.dart';")
	write("c_test.dart", "import 'missing.dart';")
	write("d_test.dart", "import 'font.dart';")
	write("a.dart", "import 'b.dart';\npart 'font.dart';")
	write("b.dart", "export 'a.dart';\nimport 'missing.dart';")
	write("font.dart", "part of 'a.dart';\nvoid register() { FontLoader('test'); }")
	check := func(wantMissing bool) {
		t.Helper()
		files, err := Discover(root, nil)
		if err != nil || len(files) != 4 || !files[0].Fonts || !files[1].Fonts || files[2].Fonts != wantMissing || !files[3].Fonts {
			t.Fatalf("font discovery = %+v, %v; want fonts in a, b and d, and c=%t", files, err, wantMissing)
		}
	}
	check(false)
	write("missing.dart", "void register() { FontLoader('test'); }")
	check(true)
}

func TestFontScanReusesSharedSourceWithinDiscovery(t *testing.T) {
	root := t.TempDir()
	testDir := filepath.Join(root, "test")
	if err := os.Mkdir(testDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"first.dart":  "import 'shared.dart';",
		"second.dart": "import 'shared.dart';",
		"shared.dart": "void register() { FontLoader('test'); }",
	} {
		if err := os.WriteFile(filepath.Join(testDir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := map[string]*fontScan{}
	if !usesFonts(filepath.Join(testDir, "first.dart"), testDir, nil, cache) {
		t.Fatal("first walk did not detect the shared registration")
	}
	if err := os.Remove(filepath.Join(testDir, "shared.dart")); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(testDir, "second.dart")
	if !usesFonts(second, testDir, nil, cache) || UsesFonts(second, testDir) {
		t.Fatal("shared source must be reused within one discovery but read again on the next")
	}
}

// A listener on stdin in the root isolate would take input meant for the tests.
func TestGenerateRootDoesNotListenOnStdin(t *testing.T) {
	src := GenerateRoot()
	for _, bad := range []string{"stdin.first", "stdin.listen"} {
		if strings.Contains(src, bad) {
			t.Errorf("generated root contains %q", bad)
		}
	}
	if !strings.Contains(src, "stdin.readByteSync()") {
		t.Error("generated root does not read stdin with readByteSync")
	}
}

// The generated files sit in the package and would get its language version; a package
// that allows Dart 2.x cannot compile them without the marker.
func TestGeneratedFilesPinLanguageVersion(t *testing.T) {
	child, err := GenerateChild([]TestFile{{Path: "/p/test/a_test.dart"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{"root": GenerateRoot(), "child": child} {
		if !strings.HasPrefix(src, "// @dart=3.0\n") {
			t.Errorf("%s does not start with a language version marker: %.40q", name, src)
		}
	}
}
