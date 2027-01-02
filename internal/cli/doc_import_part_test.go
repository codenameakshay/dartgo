package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/formatcli"
)

func TestDocImportInPartFile314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, tc := range []struct{ name, partOf, uri string }{
		{"uri", "'repro.dart'", "dart:math"},
		{"name", "repro", "dart:math"},
		{"unresolved", "'repro.dart'", "absent.dart"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeDiagsFixture(t, map[string]string{
				"lib/repro.dart": "library repro;\npart 'part.dart';\n",
				"lib/part.dart":  "/// @docImport '" + tc.uri + "';\npart of " + tc.partOf + ";\n",
			})
			var got bytes.Buffer
			if err := runDiags(&got, "dump", dir, sdk, nil, ""); err != nil {
				t.Fatal(err)
			}
			want := "// file: lib/part.dart\n$ROOT/lib/part.dart\t15\t" + strconv.Itoa(len(tc.uri)+2) + "\tdoc_import_in_part_file\tWARNING\t\"Doc imports in part files require the 'enhanced-parts' language feature.\"\t\"Try moving the doc import to the library file.\"\n// file: lib/repro.dart\n"
			if got.String() != want {
				t.Fatalf("got:\n%swant:\n%s", &got, want)
			}
		})
	}
}

func TestAnalyzePartDocumentationScope314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	// The analyzer only takes its fast path on the pinned SDK.
	if v, _ := os.ReadFile(filepath.Join(sdk, "version")); !formatcli.SupportsSDK(strings.TrimSpace(string(v))) {
		t.Skipf("Dart SDK %s is not in supported versions %s", strings.TrimSpace(string(v)), formatcli.SupportedSDKs())
	}
	mockAnalyzeFlutter(t, nil)
	mockSDK := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin", "cache", "dart-sdk")
	if err := os.RemoveAll(mockSDK); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sdk, mockSDK); err != nil {
		t.Fatal(err)
	}
	root := writeDiagsFixture(t, map[string]string{
		"analysis_options.yaml": "linter:\n  rules: [comment_references]\n",
		"lib/repro.dart":        "/// @docImport 'a.dart' as p;\nlibrary;\npart 'part.dart';\n",
		"lib/a.dart":            "class A {}\n",
		"lib/part.dart":         "part of 'repro.dart';\n\n/// Links [p], [p.A], and [p.Missing].\nvoid f() {}\n",
	})
	t.Chdir(root)
	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--no-pub", "--no-preamble"}, &stdout, &stderr)
	want := "   info • The referenced name isn't visible in scope. Try adding an import for the referenced name • lib/part.dart:3:28 • comment_references\n"
	if code != 1 || stdout.String() != want+"\n" || !strings.HasPrefix(stderr.String(), "1 issue found.") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestIncrementImplicitArgument314(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	for _, suffix := range []string{"contextTypeDouble", "notAssignable"} {
		t.Run(suffix, func(t *testing.T) {
			path := "../../testdata/fixtures/diagnostics/argument_type_not_assignable__test_incrementAndDecrement_implicitArgument_" + suffix
			var got bytes.Buffer
			if err := runDiags(&got, "dump", path, sdk, nil, ""); err != nil {
				t.Fatal(err)
			}
			want := "// file: lib/test.dart\n"
			if suffix == "notAssignable" {
				for _, offset := range []int{97, 104, 112, 119} {
					want += "$ROOT/lib/test.dart\t" + strconv.Itoa(offset) + "\t2\targument_type_not_assignable\tERROR\t\"The argument type 'int' can't be assigned to the parameter type 'String'. \"\t-\n"
				}
			}
			if got.String() != want {
				t.Fatalf("got:\n%swant:\n%s", &got, want)
			}
		})
	}
}
