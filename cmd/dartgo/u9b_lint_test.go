package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/lint"
)

func TestAnalyzeAllU9bOptionsSupported(t *testing.T) {
	names := lintUnitRuleNames(t, "lint_u9b")
	if len(names) != 131 {
		t.Fatalf("got %d rules, want the 131-rule U9b batch", len(names))
	}
	for _, name := range names {
		if name == "remove_deprecations_in_breaking_version" {
			name = "remove_deprecations_in_breaking_versions"
		}
		if !lint.Ported(name) {
			t.Errorf("%s would still trigger handoff", name)
		}
	}
}

func TestLintUnreachableFromMainAcrossParts(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [unreachable_from_main]\n",
		"main.dart":             "part 'helpers.dart';\nvoid main() { _start(); }\n",
		"helpers.dart":          "part of 'main.dart';\nvoid _start() => used();\nvoid used() {}\nvoid unused() {}\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "unreachable_from_main"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); strings.Count(text, "\tunreachable_from_main\t") != 1 ||
		!strings.Contains(text, "Unreachable member 'unused'") {
		t.Fatalf("want only the unused public declaration:\n%s", text)
	}
}

func TestLintImplementationImportInOrphanPart(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := filepath.Join("..", "..", "testdata", "fixtures", "linter-rules", "implementation_imports__test_inPartFile")
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "implementation_imports"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "$ROOT/lib/test.dart\t26\t42\timplementation_imports\t") {
		t.Fatalf("missing diagnostic for orphan part's implementation import:\n%s", &out)
	}
}

func TestLintDependencyNamesUseYamlScalarText(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"test","rootUri":"../","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"pubspec.yaml":                   "name: test\ndependencies:\n  123: any\n",
		"analysis_options.yaml":          "linter:\n  rules: [depend_on_referenced_packages]\n",
		"lib/main.dart":                  "import 'package:123/a.dart';\nimport 'package:456/a.dart';\n",
	})
	var out bytes.Buffer
	if err := runDiags(&out, "dump", root, sdk, nil, "depend_on_referenced_packages"); err != nil {
		t.Fatal(err)
	}
	if text := out.String(); strings.Count(text, "\tdepend_on_referenced_packages\t") != 1 ||
		!strings.Contains(text, "'456'") {
		t.Fatalf("expected only the undeclared dependency:\n%s", text)
	}
}
