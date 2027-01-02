package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// A linked constant whose initializer has an implicitly const creation in the branch that is
// not taken is still constant (dio's kIsWeb).
func TestLinkedConstantInUntakenBranch(t *testing.T) {
	got, want := dumpDiags(t, "const web = bool.hasEnvironment('x') ? bool.fromEnvironment('x') : identical(0, 0.0);\n"), ""
	if got != want {
		t.Errorf("got %s", got)
	}
}

// Before Dart 3.14, an undefined annotation had its own code, and undefined_method named the
// class of the receiver without its type arguments.
func TestUndefinedNamesInOlderSDKs(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	text := "@foo\nvoid f(List<int> a) => a.bar();\n"
	for v, want := range map[string][]string{
		"3.13.7": {"undefined_annotation", "for the type 'List'."},
		"3.14.4": {"undefined_identifier", "for the type 'List<int>'."},
	} {
		sdkver.Set(v)
		got := dumpDiags(t, text)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in %s", v, w, got)
			}
		}
	}
}

// dumpDiags returns the diagnostics of a package with one library.
func dumpDiags(t *testing.T, text string) string {
	t.Helper()
	version := sdkver.String()
	sdk := dartSDK("")
	sdkver.Set(version)
	if !project.IsFile(filepath.Join(sdk, "version")) {
		t.Skip("no Dart SDK")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"pubspec.yaml": "name: a\nenvironment:\n  sdk: ^3.11.0\n",
		"lib/a.dart":   text,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(out.String(), "// file: lib/a.dart\n")
}
