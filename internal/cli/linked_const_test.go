package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
)

// A linked constant whose initializer has an implicitly const creation in the branch that is
// not taken is still constant (dio's kIsWeb).
func TestLinkedConstantInUntakenBranch(t *testing.T) {
	sdk := dartSDK("")
	if !project.IsFile(filepath.Join(sdk, "version")) {
		t.Skip("no Dart SDK")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"pubspec.yaml": "name: a\nenvironment:\n  sdk: ^3.11.0\n",
		"lib/a.dart":   "const web = bool.hasEnvironment('x') ? bool.fromEnvironment('x') : identical(0, 0.0);\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := runDiags(&out, "dump", dir, sdk, nil, ""); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "// file: lib/a.dart\n" {
		t.Errorf("got %s", got)
	}
}
