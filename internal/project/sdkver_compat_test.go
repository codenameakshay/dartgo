package project

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func setSDK(t *testing.T, v string) {
	t.Helper()
	orig := sdkver.String()
	sdkver.Set(v)
	t.Cleanup(func() { sdkver.Set(orig) })
}

func diagnoseYAML(t *testing.T, files map[string]string, mainFile string) (*Options, []*diag.Diagnostic) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeFile(t, filepath.Join(dir, name), content)
	}
	sf := NewSourceFactory(NewBasicWorkspace(&Packages{}, dir), nil)
	opts, _, ds := NewOptionsSession().Diagnose(sf, dir, filepath.Join(dir, mainFile))
	return opts, ds
}

func hasDiag(ds []*diag.Diagnostic, code string, substr string) bool {
	return slices.ContainsFunc(ds, func(d *diag.Diagnostic) bool {
		return (d.Code.Name == code || d.Code.Unique() == code) && (substr == "" || strings.Contains(d.Message, substr))
	})
}

func TestOptionsIncludeChainVsHandled(t *testing.T) {
	// root -> [a, b], a -> base (strict-casts: true) then overrides strict-casts: false,
	// b -> base (strict-casts: true).
	// With handled set (< 3.14): b skips base, so a's strict-casts: false wins.
	// With includeChain (>= 3.14): b re-applies base, so base's strict-casts: true wins.
	files := map[string]string{
		"analysis_options.yaml": "include:\n  - a.yaml\n  - b.yaml\n",
		"a.yaml":                "include: base.yaml\nanalyzer:\n  language:\n    strict-casts: false\n",
		"b.yaml":                "include: base.yaml\n",
		"base.yaml":             "analyzer:\n  language:\n    strict-casts: true\n",
	}
	setSDK(t, "3.13.7")
	opts313, _ := diagnoseYAML(t, files, "analysis_options.yaml")
	if opts313.StrictCasts {
		t.Fatalf("3.13.7: expected handled set (StrictCasts=false), got true")
	}

	setSDK(t, "3.14.4")
	opts314, _ := diagnoseYAML(t, files, "analysis_options.yaml")
	if !opts314.StrictCasts {
		t.Fatalf("3.14.4: expected includeChain (StrictCasts=true), got false")
	}
}

func TestOptionsDiamondIncludeCycleWarningBefore312(t *testing.T) {
	// Second-level diamond triggers Dart 3.11.1's unpopped includeChain bug
	// (top-level include clears includeChain in 3.11.1).
	files := map[string]string{
		"analysis_options.yaml": "include: mid.yaml\n",
		"mid.yaml":              "include:\n  - a.yaml\n  - b.yaml\n",
		"a.yaml":                "include: base.yaml\n",
		"b.yaml":                "include: base.yaml\n",
		"base.yaml":             "analyzer: {}\n",
	}
	setSDK(t, "3.11.1")
	_, ds311 := diagnoseYAML(t, files, "analysis_options.yaml")
	if !hasDiag(ds311, "included_file_warning", "recursively") {
		t.Fatalf("3.11.1: expected spurious recursive included_file_warning, got %+v", ds311)
	}

	setSDK(t, "3.12.2")
	_, ds312 := diagnoseYAML(t, files, "analysis_options.yaml")
	if hasDiag(ds312, "included_file_warning", "recursively") {
		t.Fatalf("3.12.2: unexpected recursive included_file_warning: %+v", ds312)
	}
}

func TestOptionsPluginsInInnerOptions(t *testing.T) {
	files := map[string]string{
		"sub/analysis_options.yaml": "plugins:\n  my_plugin: ^1.0.0\n",
	}
	setSDK(t, "3.13.7")
	_, ds313 := diagnoseYAML(t, files, "sub/analysis_options.yaml")
	if !hasDiag(ds313, "plugins_in_inner_options", "root of a pub workspace") {
		t.Fatalf("3.13.7: expected plugins_in_inner_options, got %+v", ds313)
	}

	setSDK(t, "3.14.4")
	_, ds314 := diagnoseYAML(t, files, "sub/analysis_options.yaml")
	if hasDiag(ds314, "plugins_in_inner_options", "") {
		t.Fatalf("3.14.4: unexpected plugins_in_inner_options: %+v", ds314)
	}
}

func TestOptionsDeprecatedPluginsGate(t *testing.T) {
	files := map[string]string{
		"analysis_options.yaml": "analyzer:\n  plugins:\n    - foo\n",
	}
	setSDK(t, "3.13.1")
	_, dsOld := diagnoseYAML(t, files, "analysis_options.yaml")
	if hasDiag(dsOld, "analysis_options_deprecated_plugins", "") {
		t.Fatalf("3.13.1: unexpected analysis_options_deprecated_plugins: %+v", dsOld)
	}

	setSDK(t, "3.13.2")
	_, dsNew := diagnoseYAML(t, files, "analysis_options.yaml")
	if !hasDiag(dsNew, "analysis_options_deprecated_plugins", "") {
		t.Fatalf("3.13.2: expected analysis_options_deprecated_plugins, got %+v", dsNew)
	}
}

func TestOptionsExcludeGates(t *testing.T) {
	nonList := map[string]string{
		"analysis_options.yaml": "analyzer:\n  exclude: lib/a.dart\n",
	}
	setSDK(t, "3.12.2")
	_, ds312 := diagnoseYAML(t, nonList, "analysis_options.yaml")
	if len(ds312) != 0 {
		t.Fatalf("3.12.2: expected no exclude validation diagnostic, got %+v", ds312)
	}
	setSDK(t, "3.13.7")
	_, ds313 := diagnoseYAML(t, nonList, "analysis_options.yaml")
	if !hasDiag(ds313, "invalid_section_format", "exclude") {
		t.Fatalf("3.13.7: expected invalid_section_format for exclude, got %+v", ds313)
	}

	absGlob := map[string]string{
		"analysis_options.yaml": "analyzer:\n  exclude:\n    - /abs/path.dart\n",
	}
	setSDK(t, "3.13.7")
	_, dsAbs313 := diagnoseYAML(t, absGlob, "analysis_options.yaml")
	if hasDiag(dsAbs313, "exclude_invalid_glob", "") {
		t.Fatalf("3.13.7: unexpected exclude_invalid_glob: %+v", dsAbs313)
	}
	setSDK(t, "3.14.4")
	_, dsAbs314 := diagnoseYAML(t, absGlob, "analysis_options.yaml")
	if !hasDiag(dsAbs314, "exclude_invalid_glob", "/abs/path.dart") {
		t.Fatalf("3.14.4: expected exclude_invalid_glob, got %+v", dsAbs314)
	}
}

func TestOptionsErrorsAndOptionalChecksBefore313(t *testing.T) {
	files := map[string]string{
		"analysis_options.yaml": "analyzer:\n  errors:\n    dead_code: include\n    unused_import: [bad]\n  optional-checks: [bad]\n",
	}
	setSDK(t, "3.12.2")
	_, ds312 := diagnoseYAML(t, files, "analysis_options.yaml")
	if hasDiag(ds312, "unsupported_option_with_legal_values", "include") {
		t.Fatalf("3.12.2: 'include' should be accepted in errors:, got %+v", ds312)
	}
	if !hasDiag(ds312, "invalid_section_format", "enable-experiment") {
		t.Fatalf("3.12.2: expected enable-experiment sectionName quirk, got %+v", ds312)
	}

	setSDK(t, "3.13.7")
	_, ds313 := diagnoseYAML(t, files, "analysis_options.yaml")
	if !hasDiag(ds313, "unsupported_option_with_legal_values", "include") {
		t.Fatalf("3.13.7: expected 'include' to be rejected in errors:, got %+v", ds313)
	}
	if !hasDiag(ds313, "invalid_section_format", "errors") || !hasDiag(ds313, "invalid_section_format", "optional-checks") {
		t.Fatalf("3.13.7: expected errors/optional-checks sectionNames, got %+v", ds313)
	}

	// strong-mode declaration-casts and non-scalar language value
	sm := map[string]string{
		"analysis_options.yaml": "analyzer:\n  strong-mode:\n    declaration-casts: true\n  language:\n    strict-casts: [true]\n",
	}
	setSDK(t, "3.12.2")
	_, dsSM312 := diagnoseYAML(t, sm, "analysis_options.yaml")
	if !hasDiag(dsSM312, "unsupported_value", "strong-mode") {
		t.Fatalf("3.12.2: expected unsupported_value for declaration-casts, got %+v", dsSM312)
	}
	if hasDiag(dsSM312, "invalid_section_format", "strict-casts") {
		t.Fatalf("3.12.2: non-scalar strict-casts should be ignored, got %+v", dsSM312)
	}
	setSDK(t, "3.13.7")
	_, dsSM313 := diagnoseYAML(t, sm, "analysis_options.yaml")
	if !hasDiag(dsSM313, "unsupported_option_with_legal_values", "declaration-casts") {
		t.Fatalf("3.13.7: expected unsupported_option_with_legal_values for declaration-casts, got %+v", dsSM313)
	}
	if !hasDiag(dsSM313, "invalid_section_format", "strict-casts") {
		t.Fatalf("3.13.7: expected invalid_section_format for strict-casts, got %+v", dsSM313)
	}
}

func TestOptionsPluginsSectionGates(t *testing.T) {
	files := map[string]string{
		"analysis_options.yaml": "plugins:\n  p:\n    hosted: https://example.com\n    git: https://example.com/p.git\n    bogus: 123\n    diagnostics:\n      bad: nope\n  bad: [1, 2]\n  dependency_overrides:\n    dep: ^1.0.0\n",
	}
	for _, sdk := range []string{"3.11.1", "3.12.2"} {
		setSDK(t, sdk)
		_, ds := diagnoseYAML(t, files, "analysis_options.yaml")
		if len(ds) != 0 {
			t.Fatalf("%s: expected plugin entries to be skipped (YamlScalar key check), got %+v", sdk, ds)
		}
	}

	setSDK(t, "3.13.7")
	_, ds313 := diagnoseYAML(t, files, "analysis_options.yaml")
	if !hasDiag(ds313, "unsupported_option_with_legal_values", "'bogus'") ||
		!hasDiag(ds313, "unsupported_option_with_legal_values", "'nope'") ||
		!hasDiag(ds313, "invalid_section_format", "plugins/bad") {
		t.Fatalf("3.13.7: expected bogus, nope, and plugins/bad diagnostics, got %+v", ds313)
	}
}

func TestOptionsExperimentsPerSDK(t *testing.T) {
	cases := []struct {
		sdk, flag, wantCode, wantSub string
	}{
		{"3.11.1", "dot-shorthands", "", ""},
		{"3.12.2", "dot-shorthands", "invalid_option", "no longer required"},
		{"3.12.2", "private-named-parameters", "", ""},
		{"3.13.7", "private-named-parameters", "invalid_option", "no longer required"},
		{"3.12.2", "this-promotion", "unsupported_option_without_values", "this-promotion"},
		{"3.13.7", "this-promotion", "", ""},
		{"3.13.7", "single-combinators", "unsupported_option_without_values", "single-combinators"},
		{"3.14.4", "single-combinators", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.sdk+"_"+tc.flag, func(t *testing.T) {
			setSDK(t, tc.sdk)
			_, ds := diagnoseYAML(t, map[string]string{
				"analysis_options.yaml": "analyzer:\n  enable-experiment:\n    - " + tc.flag + "\n",
			}, "analysis_options.yaml")
			if tc.wantCode == "" {
				if len(ds) != 0 {
					t.Fatalf("expected no diagnostics, got %+v", ds)
				}
			} else if !hasDiag(ds, tc.wantCode, tc.wantSub) {
				t.Fatalf("expected %s containing %q, got %+v", tc.wantCode, tc.wantSub, ds)
			}
		})
	}
}

func TestOptionsDeprecatedLintRulesBefore313(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "pubspec.yaml"), "name: sample\nenvironment:\n  sdk: ^3.13.0\n")
	writeFile(t, filepath.Join(dir, ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[{"name":"sample","rootUri":"..","packageUri":"lib/"}]}`)
	writeFile(t, filepath.Join(dir, "analysis_options.yaml"), "linter:\n  rules:\n    - avoid_private_typedef_functions\n    - one_member_abstracts\n    - unnecessary_await_in_return\n")
	ws := CreateWorkspace(dir, "")
	sf := NewSourceFactory(ws, nil)

	setSDK(t, "3.12.2")
	_, _, ds312 := NewOptionsSession().Diagnose(sf, dir, filepath.Join(dir, "analysis_options.yaml"))
	if hasDiag(ds312, "deprecated_lint", "") {
		t.Fatalf("3.12.2: unexpected deprecated_lint: %+v", ds312)
	}

	setSDK(t, "3.13.7")
	_, _, ds313 := NewOptionsSession().Diagnose(sf, dir, filepath.Join(dir, "analysis_options.yaml"))
	var got []string
	for _, d := range ds313 {
		if d.Code.Name == "deprecated_lint" {
			got = append(got, d.Message)
		}
	}
	if len(got) != 3 {
		t.Fatalf("3.13.7: expected 3 deprecated_lint warnings, got %v (all: %+v)", got, ds313)
	}
}

func TestOptionsLintRulesPerSDK(t *testing.T) {
	for _, tc := range []struct {
		sdk  string
		rule string
		want bool
	}{
		{"3.11.1", "simple_directive_paths", false},
		{"3.12.2", "simple_directive_paths", true},
		{"3.12.2", "empty_container_bodies", false},
		{"3.13.7", "empty_container_bodies", true},
		{"3.13.7", "future_sync_value", false},
		{"3.14.4", "future_sync_value", true},
	} {
		setSDK(t, tc.sdk)
		if got := slices.ContainsFunc(slices.Collect(LintRules()), func(r string) bool { return r == tc.rule }); got != tc.want {
			t.Errorf("%s %s: got %v, want %v", tc.sdk, tc.rule, got, tc.want)
		}
	}
	setSDK(t, "3.11.1")
	if !reflect.DeepEqual(diagnosticNames()["simple_directive_paths"], false) {
		t.Errorf("diagnosticNames did not reflect 3.11.1")
	}
	setSDK(t, "3.12.2")
	if !diagnosticNames()["simple_directive_paths"] {
		t.Errorf("diagnosticNames did not refresh for 3.12.2")
	}
}
