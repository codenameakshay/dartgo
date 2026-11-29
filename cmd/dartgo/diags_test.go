package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

func writeDiagsFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestVerifierPanicDoesNotFailOtherLibraries(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"a.dart":      "part 'a_part.dart';\n",
		"a_part.dart": "part of 'a.dart';\n",
		"empty.dart":  "",
		"z.dart":      "library other;\nimport 'missing.dart';\n",
	})
	part := filepath.Join(dir, "a_part.dart")
	libanalyzer.Register(libanalyzer.Step{
		Name: "TestPanic", Order: libanalyzer.OrderErrorVerifier,
		File: func(_ *libanalyzer.Library, f *libanalyzer.File) {
			if f.Path == part {
				panic("verifier failed")
			}
		},
	})

	var got bytes.Buffer
	err := runDiags(&got, "dump", dir, sdk, nil, false)
	if err == nil || !strings.Contains(err.Error(), part) || !strings.Contains(err.Error(), "TestPanic: verifier failed") {
		t.Fatalf("error = %v, want part path and verifier failure", err)
	}
	output := got.String()
	if strings.Contains(output, "// file: a") || !strings.Contains(output, "// file: empty.dart\n") ||
		!strings.Contains(output, "// file: z.dart\n") || !strings.Contains(output, "\turi_does_not_exist\tERROR\t") {
		t.Fatalf("expected successful libraries only, got:\n%s", output)
	}
}

func TestCannotIgnoreDiagnostics(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"base.yaml": "analyzer:\n  cannot-ignore: [UNDEFINED_IDENTIFIER]\n",
		"analysis_options.yaml": "include: base.yaml\nanalyzer:\n" +
			"  errors:\n    unused_local_variable: error\n  cannot-ignore: [error]\n",
		"test.dart": "// ignore_for_file: UNUSED_LOCAL_VARIABLE\n" +
			"void f() {\n  final unused = 1;\n" +
			"  print(missing); // ignore: UNDEFINED_IDENTIFIER\n}\n",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	output := got.String()
	if strings.Count(output, "\tunignorable_ignore\t") != 2 ||
		!strings.Contains(output, "\tunused_local_variable\tWARNING\t") ||
		!strings.Contains(output, "\tundefined_identifier\tERROR\t") {
		t.Fatalf("expected two rejected ignores and both diagnostics, got:\n%s", output)
	}
}

func TestDuplicatePartAfterNestedInclude(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "analyzer:\n  enable-experiment: [enhanced-parts]\n",
		"a.dart":                "part 'b.dart';\npart 'c.dart';\n",
		"b.dart":                "part of 'a.dart';\npart 'c.dart';\n",
		"c.dart":                "part of 'b.dart';\n",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	output := got.String()
	if !strings.Contains(output, "$ROOT/a.dart\t20\t8\tduplicate_part\tERROR\t") ||
		strings.Contains(output, "\tpart_of_different_library\t") {
		t.Fatalf("second include must see the part parsed through b.dart, got:\n%s", output)
	}
}

func TestDuplicatePartDoesNotShiftFollowingScopes(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "analyzer:\n  enable-experiment: [enhanced-parts]\n",
		"a.dart":                "part 'b.dart';\npart 'b.dart';\npart 'c.dart';\n",
		"b.dart":                "part of 'a.dart';\n",
		"c.dart":                "part of 'a.dart';\nimport 'dart:math';\nfinal x = pi;\n",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.String(), "\tunused_import\t") ||
		!strings.Contains(got.String(), "\tduplicate_part\t") {
		t.Fatalf("only the duplicate should be diagnosed, got:\n%s", &got)
	}
}

func TestDoWhileWithNestedBreak(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"test.dart": "void f(bool b) {\n  do {\n    if (b) { break; }\n" +
			"    return;\n  } while (b);\n  print('after');\n}\n",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	if output := got.String(); strings.Count(output, "\tdead_code\t") != 1 ||
		!strings.Contains(output, "\t60\t12\tdead_code\t") {
		t.Fatalf("only the while condition should be dead, got:\n%s", output)
	}
}

func TestDiagnosticOrderingUsesUTF16(t *testing.T) {
	const supplementary, bmp = "😀", "\ue000"
	ds := []*diagnostic.Diagnostic{
		{Code: diagnostic.DeadCode, Message: bmp},
		{Code: diagnostic.DeadCode, Message: supplementary},
	}
	got := diagsDump("test.dart", ds, func(s string) string { return s })
	if strings.Index(got, supplementary) > strings.Index(got, bmp) {
		t.Fatalf("dump is not in Dart's UTF-16 message order:\n%s", got)
	}
	var final bytes.Buffer
	if err := writeFinal(&final, []finalItem{
		{file: bmp, message: "BMP"},
		{file: supplementary, severity: diagnostic.SeverityError, message: "error"},
		{file: supplementary, severity: diagnostic.SeverityInfo, message: "info"},
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(final.String(), "   info • info • "+supplementary) {
		t.Fatalf("final should sort by UTF-16 path, then info before error:\n%s", &final)
	}
}

func TestIllegalLanguageVersionAfterScriptTag(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"test.dart": "#!/usr/bin/env dart\n// @dart = 2.9\nvoid main() {}\n",
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.String(), "$ROOT/test.dart\t20\t14\tillegal_language_version_override\tERROR\t") {
		t.Fatalf("expected the invalid version comment after the script tag to be diagnosed:\n%s", &got)
	}
}

func TestDuplicateRecordFieldContextLength(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{"test.dart": "final x = (é: 1, é: 2);\n"})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.String(), "$ROOT/test.dart:11:1:\"The first \"") {
		t.Fatalf("wrong context range on Unicode field:\n%s", &got)
	}
}
