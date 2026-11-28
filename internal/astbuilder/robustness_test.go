package astbuilder

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func inspectTree(r Result) error {
	if r.Threw || r.Unit == nil {
		return fmt.Errorf("parse did not produce a tree")
	}
	seen := make(map[ast.Node]bool)
	var inspect func(ast.Node, ast.Node) error
	inspect = func(n, parent ast.Node) error {
		if seen[n] {
			return fmt.Errorf("%s is reachable more than once", n.NodeKind())
		}
		seen[n] = true
		if n.Parent() != parent {
			return fmt.Errorf("%s has parent %T, want %T", n.NodeKind(), n.Parent(), parent)
		}
		if n.BeginToken() == nil || n.EndToken() == nil {
			return fmt.Errorf("%s has nil boundary token", n.NodeKind())
		}
		_ = ast.Props(n)
		entities := n.ChildEntities()
		for i, e := range entities {
			if i != 0 && e.Offset() < entities[i-1].Offset() {
				return fmt.Errorf("%s children are out of source order", n.NodeKind())
			}
			if e.Node != nil {
				if err := inspect(e.Node, n); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return inspect(r.Unit, nil)
}

func TestTruncatedAndMutatedAST(t *testing.T) {
	seeds := []string{
		"@a\r\n/// 😀 [p.C.new]\r\n/// @docImport 'dart:math' as m;\r\nclass A<T> { A(this.x); final T x; }",
		"void f(List<int> xs) { for (var x in xs) { print('${x + 1}'); } }",
		"var x = a?..b[0] = <int>[if (flag) 1 else 2, ...values];",
		"var x = switch (input) { [var a, ...] when a > 0 => (a, x: null), _ => null };",
		"extension type T(int n) { int f({required int x}) => n + x; }",
	}
	checks, failures := 0, 0
	check := func(source []byte) {
		checks++
		if err := inspectTree(ParseString(source)); err != nil {
			failures++
			if failures <= 20 {
				t.Errorf("%q: %v", source, err)
			}
		}
	}
	for _, seed := range seeds {
		check([]byte(seed))
		for i := range len(seed) {
			check([]byte(seed[:i]))
			for _, replacement := range []byte{0x00, 0xff, '}', '(', '\'', '/', '.', '@'} {
				mutated := []byte(seed)
				mutated[i] = replacement
				check(mutated)
			}
		}
	}
	if failures > 20 {
		t.Errorf("%d total failures", failures)
	}
	t.Logf("checked %d original, truncated and byte-mutated inputs", checks)
}

func TestASTCorpusInvariants(t *testing.T) {
	roots := filepath.SplitList(os.Getenv("DARTGO_AST_AUDIT_CORPORA"))
	if len(roots) == 0 {
		t.Skip("set DARTGO_AST_AUDIT_CORPORA to the absolute conformance roots")
	}
	for _, root := range roots {
		files, threw := 0, 0
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".dart" {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files++
			r := ParseString(data)
			if r.Threw {
				// The conformance gate separately checks whether Dart threw too.
				threw++
			} else if err := inspectTree(r); err != nil {
				t.Errorf("%s: %v", path, err)
			}
			return nil
		})
		if err != nil || files == 0 {
			t.Fatalf("corpus %s: %v (%d Dart files)", root, err, files)
		}
		t.Logf("%s: checked %d trees; %d parser throws", root, files-threw, threw)
	}
}
