package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestFinalYAMLSeverityProcessors(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root, err := filepath.Abs("../../testdata/fixtures/yamldiags/options_processors")
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := runDiags(&got, "final", root, sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"   info • The URI 'absent.yaml' included in '" + filepath.Join(root, "analysis_options.yaml") + "' can't be found when analyzing '" + root + "' • analysis_options.yaml:1:10 • include_file_not_found",
		"  error • The asset file 'missing.png' doesn't exist. Try creating the file or fixing the path to the file • pubspec.yaml:3:12 • asset_does_not_exist",
		"3 issues found.",
	} {
		if !strings.Contains(got.String(), line+"\n") {
			t.Errorf("missing %q in\n%s", line, got.String())
		}
	}
	if strings.Contains(got.String(), " • undefined_lint\n") {
		t.Errorf("ignored lint diagnostic leaked:\n%s", got.String())
	}
}

func TestFinalPubspecKeepsSecondBOMInColumns(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	var out bytes.Buffer
	if err := runDiags(&out, "final", "../../testdata/fixtures/yamldiags/pub_review_bom", sdk, nil, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), " • pubspec.yaml:1:9 • name_not_string\n") {
		t.Fatalf("the second BOM occupies a column:\n%s", &out)
	}
}

func TestFinalOrderUsesUTF16(t *testing.T) {
	// U+1F600 starts with a high surrogate below U+E000 in UTF-16.
	items := []finalItem{
		{file: "pubspec.yaml", message: "\ue000"},
		{file: "pubspec.yaml", message: "😀"},
		{file: "\ue000/pubspec.yaml"},
		{file: "😀/pubspec.yaml"},
	}
	sortFinal(items)
	if items[0].message != "😀" || items[2].file != "😀/pubspec.yaml" {
		t.Fatalf("wrong final order: %+v", items)
	}
}
