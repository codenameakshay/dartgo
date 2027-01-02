package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func TestRecoveryDiffers(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	file := func(codes ...*diagnostic.Code) *diagsFile {
		r := &diagsFile{}
		for _, c := range codes {
			r.diagnostics = append(r.diagnostics, &diagnostic.Diagnostic{Code: c})
		}
		return r
	}
	differs := file(diagnostic.UnusedImport.DiagnosticCode(), diagnostic.InvalidReferenceToThis.DiagnosticCode())
	same := file(diagnostic.UnusedImport.DiagnosticCode(), diagnostic.InvalidAssignment.DiagnosticCode())
	for _, c := range []struct {
		sdk  string
		file *diagsFile
		want string
	}{
		{"3.14.4", differs, ""},
		{"3.13.7", differs, "invalid_reference_to_this"},
		{"3.11.0", differs, "invalid_reference_to_this"},
		{"3.11.0", same, ""},
	} {
		sdkver.Set(c.sdk)
		if got := recoveryDiffers(c.file); got != c.want {
			t.Errorf("%s: %q, want %q", c.sdk, got, c.want)
		}
	}
}

// On an SDK before 3.14, a compile-time error outside older_errors.go must still trigger
// olderSDKError when silenced with // ignore: (including on repeated runs with the
// per-library cache and with explicit path targets), while upgrading a warning to error
// in analysis_options.yaml must not hand off by mistake.
func TestOlderSDKSilencedErrorHandsOff(t *testing.T) {
	sdk := dartSDK("")
	if !project.IsFile(filepath.Join(sdk, "version")) {
		t.Skip("no Dart SDK")
	}
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	sdkver.Set("3.12.2")

	makePkg := func(files map[string]string) string {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
			t.Fatal(err)
		}
		files["pubspec.yaml"] = "name: a\nenvironment:\n  sdk: ^3.11.0\n"
		for rel, content := range files {
			full := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}

	// // ignore: assignment_to_method removes assignment_to_method from post-ignore
	// diagnostics, leaving undefined_operator (which is in older_errors.go). Recovery
	// differs on Dart 3.12 (no undefined_operator), so both cold and cached repeated
	// runs, and explicit file targets, must return olderSDKError.
	ignoredPkg := makePkg(map[string]string{
		"lib/a.dart": "class A { void foo() {} }\nvoid f(A a) {\n  // ignore: assignment_to_method\n  (a).foo += 1;\n}\n",
	})
	store := analyzecache.OpenAt(t.TempDir(), "test", sdk)
	for _, targets := range [][]string{
		{ignoredPkg},
		{ignoredPkg},
		{filepath.Join(ignoredPkg, "lib", "a.dart")},
	} {
		_, err := collectAnalyzeLocal(targets, sdk, true, store, nil)
		var older *olderSDKError
		if !errors.As(err, &older) || older.code != "assignment_to_method" {
			t.Fatalf("targets %v: got err=%v, want olderSDKError(assignment_to_method)", targets, err)
		}
	}

	// analysis_options.yaml errors: assignment_to_method: ignore must also hand off.
	optIgnoredPkg := makePkg(map[string]string{
		"analysis_options.yaml": "analyzer:\n  errors:\n    assignment_to_method: ignore\n",
		"lib/a.dart":            "class A { void foo() {} }\nvoid f(A a) {\n  (a).foo += 1;\n}\n",
	})
	_, err := collectAnalyzeLocal([]string{optIgnoredPkg}, sdk, true, store, nil)
	var older *olderSDKError
	if !errors.As(err, &older) || older.code != "assignment_to_method" {
		t.Fatalf("options-ignored error: got err=%v, want olderSDKError(assignment_to_method)", err)
	}

	// Upgrading a warning to error (or ignoring a warning) must not trigger olderSDKError.
	warnPkg := makePkg(map[string]string{
		"analysis_options.yaml": "analyzer:\n  errors:\n    unused_import: error\n",
		"lib/a.dart":            "import 'dart:math';\nvoid f() {}\n",
	})
	items, err := collectAnalyzeLocal([]string{warnPkg}, sdk, true, store, nil)
	if err != nil {
		t.Fatalf("upgraded warning handed off: %v", err)
	}
	if len(items) != 1 || items[0].code != "unused_import" || items[0].severity != diagnostic.SeverityError {
		t.Fatalf("upgraded warning items = %+v", items)
	}
}

// Incomplete code with an unnamed class must not panic in method_invocation_resolver
// or property_element_resolver, and must not report undefined_method for '<null>'.
func TestUnnamedClassIncompleteCode(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"setter_call", "set x(int v) {}\nclass {\n  void f() {\n    x();\n  }\n}\n", "missing_identifier"},
		{"undefined_call", "class {\n  void f() {\n    y();\n  }\n}\n", "missing_identifier"},
		{"dot_shorthand", "class {\n  void f() {\n    var t = this;\n    t = .foo;\n  }\n}\n", "missing_identifier"},
	}
	for _, v := range []string{"3.14.4", "3.13.7", "3.11.1"} {
		sdkver.Set(v)
		for _, tc := range cases {
			got := dumpDiags(t, tc.src)
			if !strings.Contains(got, tc.want) {
				t.Errorf("%s %s: missing %q in %s", v, tc.name, tc.want, got)
			}
			if strings.Contains(got, "undefined_method") {
				t.Errorf("%s %s: unexpected undefined_method in %s", v, tc.name, got)
			}
		}
	}
}
