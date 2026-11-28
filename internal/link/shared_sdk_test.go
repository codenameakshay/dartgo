package link

import (
	"path/filepath"
	"testing"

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
