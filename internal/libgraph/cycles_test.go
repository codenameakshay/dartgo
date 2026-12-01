package libgraph

import "testing"

func lib(path string, imports ...*File) *File {
	f := &File{Path: path, Unlinked: &Unlinked{}}
	for _, i := range imports {
		f.Imports = append(f.Imports, &DirectiveState{Primary: DirURI{Kind: WithFile, File: i}, Selected: -1})
	}
	return f
}

func TestCyclesOrderDependenciesFirst(t *testing.T) {
	core := lib("/core.dart")
	a, b, c := lib("/a.dart"), lib("/b.dart"), lib("/c.dart")
	a.Imports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: b}, Selected: -1}}
	b.Imports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: c}, Selected: -1}, {Primary: DirURI{Kind: WithFile, File: core}, Selected: -1}}
	c.Imports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: a}, Selected: -1}}
	top := lib("/top.dart", a, core)
	g := &Graph{}
	g.ComputeCycles([]*File{top})
	if len(g.Cycles) != 3 {
		t.Fatalf("cycles %d, want 3", len(g.Cycles))
	}
	if g.Cycles[0].Libraries[0] != core || g.Cycles[1].Index != 1 || len(g.Cycles[1].Libraries) != 3 {
		t.Fatalf("unexpected order: %+v", g.Cycles)
	}
	if got := g.Cycles[1].Deps; len(got) != 1 || got[0] != g.Cycles[0] {
		t.Fatalf("deps of the a-b-c cycle: %+v", got)
	}
	if got := top.Cycle().Deps; len(got) != 2 {
		t.Fatalf("deps of top: %+v", got)
	}
}

func TestSelfImportIsNotADependencyCycle(t *testing.T) {
	a := lib("/a.dart")
	a.Imports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: a}, Selected: -1}}
	g := &Graph{}
	g.ComputeCycles([]*File{a})
	if len(g.Cycles) != 1 || len(g.Cycles[0].Deps) != 0 {
		t.Fatalf("%+v", g.Cycles)
	}
}

func TestCyclesKeepDirectDependencyOrder(t *testing.T) {
	a, b := lib("/a.dart"), lib("/b.dart")
	top := lib("/top.dart", b, a, b)
	g := &Graph{}
	g.ComputeCycles([]*File{a, b, top})
	if got := top.Cycle().Deps; len(got) != 2 || got[0] != b.Cycle() || got[1] != a.Cycle() {
		t.Fatalf("direct dependencies are not in first-reference order: %+v", got)
	}
}

func TestDocumentationImportsLoadSeparateCycles(t *testing.T) {
	a, missing := lib("/a.dart"), lib("/missing.dart")
	a.DocImports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: missing}, Selected: -1}}
	missing.Imports = []*DirectiveState{{Primary: DirURI{Kind: WithFile, File: a}, Selected: -1}}
	g := &Graph{}
	g.ComputeCycles([]*File{a})
	g.ComputeDocumentationCycles()
	if len(g.Cycles) != 2 || missing.Cycle() == nil {
		t.Fatal("missing doc import library was not linked separately")
	}
	if a.Cycle() == missing.Cycle() || len(a.Cycle().Deps) != 0 {
		t.Fatal("documentation imports must not create ordinary dependency edges")
	}
}
