package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
)

// TestElementsOutputFormat checks the hash and dump plumbing of `dartgo elements` with a
// stand-in linker: file order, cycle order, part and orphan lines, $ROOT scrubbing.
func TestElementsOutputFormat(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: p\nenvironment:\n  sdk: ^3.0.0\n")
	write("lib/a.dart", "import 'b.dart';\npart 'p.dart';\n")
	write("lib/b.dart", "class B {}\n")
	write("lib/p.dart", "part of 'a.dart';\n")
	write("lib/orphan.dart", "part of 'missing.dart';\n")

	saved := linkGraph
	defer func() { linkGraph = saved }()
	linkGraph = func(_ *link.Shared, g *libgraph.Graph, parse func(*libgraph.File) *ast.CompilationUnit, want map[string]bool) (map[string]string, error) {
		texts := map[string]string{}
		for _, c := range g.Cycles {
			for _, l := range c.Libraries {
				if parse(l) == nil {
					t.Errorf("no unit for %s", l.Path)
				}
				texts[l.URI.String()] = "library at " + l.Path + "\n"
			}
		}
		return texts, nil
	}
	run := func(mode string) string {
		var b strings.Builder
		if err := runElements(&b, mode, root, sdk, nil, true); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	wantDump := "// file: lib/b.dart\nlibrary at $ROOT/lib/b.dart\n" +
		"// file: lib/a.dart\nlibrary at $ROOT/lib/a.dart\n" +
		"// file: lib/orphan.dart\n// no library\n" +
		"// file: lib/p.dart\n// part of file://" + root + "/lib/a.dart\n"
	if got := run("dump"); got != wantDump {
		t.Errorf("dump:\n%s\nwant:\n%s", got, wantDump)
	}
	var paths []string
	for _, line := range strings.Split(strings.TrimSpace(run("hash")), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[1] != "1" || len(f[2]) != 64 {
			t.Errorf("bad hash line %q", line)
		}
		paths = append(paths, f[0])
	}
	if got := strings.Join(paths, " "); got != "lib/a.dart lib/b.dart lib/orphan.dart lib/p.dart" {
		t.Errorf("hash order: %s", got)
	}
}
