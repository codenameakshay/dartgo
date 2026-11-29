package verify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPubPackagesCachesAncestorAndMissForOneRun(t *testing.T) {
	root := t.TempDir()
	test := filepath.Join(root, "test")
	if err := os.Mkdir(test, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "pubspec.yaml"), []byte("name: "+name+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(root, "outer")
	cache := new(PubPackages)
	path := filepath.Join(test, "a.dart")
	p, inTest := cache.workspacePackage(path)
	if p == nil || p.(*pubPackage).name != "outer" || !inTest {
		t.Fatalf("expected a test in outer, got %v %v", p, inTest)
	}
	write(test, "inner")
	if got, _ := cache.workspacePackage(path); got != p {
		t.Fatal("same run did not cache the failed read of the nested manifest")
	}
	if got, inTest := new(PubPackages).workspacePackage(path); got == nil || got.(*pubPackage).name != "inner" || inTest {
		t.Fatalf("expected a non-test in inner, got %v %v", got, inTest)
	}
}
