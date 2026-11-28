//go:build wip

package link

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
)

func testSDK(t *testing.T) string {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		home, _ := os.UserHomeDir()
		sdk = filepath.Join(home, "fvm", "versions", "stable", "bin", "cache", "dart-sdk")
	}
	if _, err := os.Stat(filepath.Join(sdk, "lib", "core", "core.dart")); err != nil {
		t.Skip("no Dart SDK at " + sdk)
	}
	return sdk
}

func parseLink(f *libgraph.File) *ast.CompilationUnit {
	var source string
	if f.Exists {
		if data, err := os.ReadFile(f.Path); err == nil {
			source = astbuilder.Decode(data)
		}
	}
	fs := f.Features
	if fs == nil {
		fs = features.Latest()
	}
	lang := features.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
	return astbuilder.ParseLink(source, fs, fs.RestrictToVersion(lang), lang).Unit
}

func TestLinkProjectOneClass(t *testing.T) {
	sdk := testSDK(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(path, []byte("class A {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover([]string{path})
	lib := g.Add(path)
	g.ComputeCycles([]*libgraph.File{lib})
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	a := res.Libraries[lib.URIString()]
	if a == nil {
		t.Fatalf("no element for %s", lib.URIString())
	}
	if classes := a.Classes(); len(classes) != 1 || *classes[0].Name() != "A" {
		t.Fatalf("classes = %v", classes)
	}
	if res.Libraries["dart:core"] == nil || res.Libraries["dart:async"] == nil {
		t.Fatal("dart:core and dart:async not linked")
	}
}
