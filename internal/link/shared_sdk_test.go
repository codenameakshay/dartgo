package link

import (
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
)

func TestSharedDoesNotSupplySDKLibrariesOutsideTheGraph(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"a.dart": "class A {}",
		"b.dart": "import 'dart:core' if (flag) 'package:missing/missing.dart';",
	}, "a.dart")
	g.Ctx.Declared = map[string]string{"flag": "true"}
	shared := NewShared()
	if _, err := shared.Link(g, parseLink); err != nil {
		t.Fatal(err)
	}
	later := libgraph.New(g.Ctx)
	path := filepath.Join(g.Ctx.Root.Root, "b.dart")
	later.Discover([]string{path})
	later.ComputeCycles([]*libgraph.File{later.Add(path)})
	if _, err := LinkProject(later, parseLink); err == nil {
		t.Fatal("the isolated graph unexpectedly linked without dart:core")
	}
	if _, err := shared.Link(later, parseLink); err == nil {
		t.Fatal("the later context linked using a library outside its graph")
	}
}

func TestSharedRecoversAfterFailedSDKLink(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": "class A { final String value = ''; }"}, "a.dart")
	shared := NewShared()
	_, err := shared.Link(g, func(f *libgraph.File) *ast.CompilationUnit {
		if filepath.Base(f.Path) == "object.dart" {
			v := features.Version{Major: f.Lang.Major, Minor: f.Lang.Minor}
			return astbuilder.ParseLink("", f.Features, f.Features.RestrictToVersion(v), v).Unit
		}
		return parseLink(f)
	})
	if err == nil {
		t.Fatal("the incomplete SDK unexpectedly linked")
	}
	if _, err := shared.Link(g, parseLink); err != nil {
		t.Fatalf("failed SDK state leaked into the next link: %v", err)
	}
}
