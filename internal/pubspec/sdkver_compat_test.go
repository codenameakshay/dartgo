package pubspec

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func setSDK(t *testing.T, v string) {
	t.Helper()
	orig := sdkver.String()
	sdkver.Set(v)
	t.Cleanup(func() { sdkver.Set(orig) })
}

func TestValidateWorkspaceGlobBefore312(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "packages"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "name: root\nworkspace:\n  - packages/*\n"
	path := filepath.Join(dir, "pubspec.yaml")

	setSDK(t, "3.11.1")
	ds311 := Validate(path, content)
	if len(ds311) != 1 || ds311[0].Code.Name != "path_does_not_exist" || ds311[0].Message != "The path 'packages/*' doesn't exist." {
		t.Fatalf("3.11.1: expected literal path_does_not_exist for packages/*, got %+v", ds311)
	}

	setSDK(t, "3.12.2")
	ds312 := Validate(path, content)
	if len(ds312) != 0 {
		t.Fatalf("3.12.2: expected no diagnostics when glob base exists, got %+v", ds312)
	}
}
