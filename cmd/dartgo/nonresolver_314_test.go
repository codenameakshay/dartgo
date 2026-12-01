package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNonResolver314DiagnosticAnchors(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, tc := range []struct{ name, want string }{
		{"duplicate_definition__test_instance_field_getter__DuplicateDefinitionEnumTest", "// file: lib/test.dart\n$ROOT/lib/test.dart\t45\t3\tduplicate_definition\tERROR\t\"The name 'foo' is already defined.\"\t\"Try renaming one of the declarations.\"\t$ROOT/lib/test.dart:26:3:\"The first definition of this name.\"\n"},
		{"inconsistent_language_version_override__test_0_00_000_AAB", "// file: lib/a.dart\n// file: lib/b.dart\n$ROOT/lib/b.dart\t39\t8\tinconsistent_language_version_override\tERROR\t\"Parts must have exactly the same language version override as the library.\"\t-\n// file: lib/c.dart\n"},
		{"inconsistent_language_version_override__test_0_00_000_ABB", "// file: lib/a.dart\n$ROOT/lib/a.dart\t21\t8\tinconsistent_language_version_override\tERROR\t\"Parts must have exactly the same language version override as the library.\"\t-\n// file: lib/b.dart\n// file: lib/c.dart\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			path := filepath.Join("../../testdata/fixtures/diagnostics", tc.name)
			if err := runDiags(&got, "dump", path, sdk, nil, ""); err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Fatalf("got:\n%swant:\n%s", &got, tc.want)
			}
		})
	}
}

func TestDocImportMissingLibrary314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	path := "../../testdata/fixtures/resolution/comment__test_docImport_importPrefix_unqualified_shared_uriDoesNotExist"
	var got bytes.Buffer
	if err := runResolved(&got, "dump", path, sdk, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got.Bytes(), []byte("uri: DirectiveUriWithLibrary\n                  uri: package:test/b.dart\n")) {
		t.Fatalf("missing file must retain its empty library element:\n%s", &got)
	}
}

func TestSamePackageDeprecationV1Ranges314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, tc := range []struct{ name, location string }{
		{"deprecatedConstructor_usedInRedirectingConstructorInitializer", "43\t6"},
		{"deprecatedConstructor_usedInSuperConstructorCall", "61\t7"},
		{"deprecatedConstructor_usedInSuperConstructorCall_implicit", "55\t4"},
		{"deprecatedField_usedInPostfix", "56\t3"},
		{"deprecatedField_usedInPrefix", "58\t3"},
		{"deprecatedNamedConstructor_usedInSuperConstructorCall", "67\t13"},
		{"deprecatedOperator", "75\t5"},
		{"deprecatedOperator_usedInCompoundAssignment", "75\t6"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const rule = "deprecated_member_use_from_same_package"
			path := filepath.Join("../../testdata/fixtures/linter-rules", rule+"__test_"+tc.name)
			var got bytes.Buffer
			if err := runDiags(&got, "dump", path, sdk, nil, rule); err != nil {
				t.Fatal(err)
			}
			want := []byte("$ROOT/lib/test.dart\t" + tc.location + "\t" + rule + "_without_message\t")
			if !bytes.Contains(got.Bytes(), want) || bytes.Count(got.Bytes(), []byte("\tINFO\t")) != 1 {
				t.Fatalf("want one V1 deprecation at %q, got:\n%s", tc.location, &got)
			}
		})
	}
}

func TestToBeDeprecated314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	paths, err := filepath.Glob("../../testdata/fixtures/linter-rules/analyzer_to_be_deprecated_use__*")
	if err != nil || len(paths) == 0 {
		t.Fatalf("fixtures: %d, %v", len(paths), err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			var fixture struct {
				Diagnostics struct {
					Expected map[string][]struct{ Offset, Length int }
				}
			}
			data, err := os.ReadFile(filepath.Join(path, "fixture.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			if err := runDiags(&got, "dump", path, sdk, nil, "analyzer_to_be_deprecated_use"); err != nil {
				t.Fatal(err)
			}
			var actual, want []string
			for _, line := range strings.Split(got.String(), "\n") {
				if columns := strings.Split(line, "\t"); len(columns) >= 4 {
					actual = append(actual, strings.Join(columns[:3], "\t"))
				}
			}
			for file, ds := range fixture.Diagnostics.Expected {
				for _, d := range ds {
					want = append(want, fmt.Sprintf("$ROOT/%s\t%d\t%d", file, d.Offset, d.Length))
				}
			}
			slices.Sort(actual)
			slices.Sort(want)
			if !slices.Equal(actual, want) {
				t.Fatalf("got %v, want %v", actual, want)
			}
		})
	}
}
