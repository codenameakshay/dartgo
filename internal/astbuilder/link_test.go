package astbuilder

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// extraCorpus is an optional large Dart project to parse as well, for example a checkout
// of a Flutter app: DARTGO_CORPUS=/path/to/app go test ./internal/astbuilder.
var extraCorpus = os.Getenv("DARTGO_CORPUS")

func dartFiles(t testing.TB, root string) []string {
	var files []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".dart") {
			files = append(files, p)
		}
		return nil
	})
	return files
}

func parseBoth(src string) (full, link Result) {
	fs := features.Latest()
	return ParseFile(src, fs, fs, features.CurrentVersion), ParseLink(src, fs, fs, features.CurrentVersion)
}

func inMixin(n ast.Node) bool {
	for p := n; p != nil; p = p.Parent() {
		if _, ok := p.(*ast.MixinDeclaration); ok {
			return true
		}
	}
	return false
}

func declarationLevel(b ast.Node) bool {
	switch p := b.Parent().(type) {
	case *ast.MethodDeclaration, *ast.ConstructorDeclaration, *ast.PrimaryConstructorBody:
		return true
	case *ast.FunctionExpression:
		fd, ok := p.Parent().(*ast.FunctionDeclaration)
		if !ok {
			return false
		}
		_, local := fd.Parent().(*ast.FunctionDeclarationStatement)
		return !local
	}
	return false
}

func sameTok(a, b *scanner.Token) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Offset == b.Offset && a.End() == b.End()
}

func methodBodyHasSuper(b *ast.BlockFunctionBody) bool {
	if _, ok := b.Parent().(*ast.MethodDeclaration); !ok {
		return false
	}
	for t := b.Block().LeftBracket().Next; t != nil && t != b.Block().RightBracket() && !t.IsA(scanner.TokenTypeEof); t = t.Next {
		if t.Keyword() == scanner.KeywordSuper {
			return true
		}
	}
	return false
}

func exprBodyHasSuper(b *ast.ExpressionFunctionBody) bool {
	if _, ok := b.Parent().(*ast.MethodDeclaration); !ok {
		return false
	}
	for t := b.FunctionDefinition().Next; t != nil && t != b.Semicolon() && !t.IsA(scanner.TokenTypeEof); t = t.Next {
		if t.Keyword() == scanner.KeywordSuper {
			return true
		}
	}
	return false
}

func compareTrees(full, link ast.Node, path string, skipped bool) error {
	if full.NodeKind() != link.NodeKind() || full.Offset() != link.Offset() || full.End() != link.End() {
		return fmt.Errorf("%s: %v(%d,%d) vs %v(%d,%d)", path, full.NodeKind(), full.Offset(), full.End(), link.NodeKind(), link.Offset(), link.End())
	}
	if fb, ok := full.(*ast.BlockFunctionBody); ok && skipped && !inMixin(fb) && declarationLevel(fb) && !methodBodyHasSuper(fb) {
		lb := link.(*ast.BlockFunctionBody)
		if lb.Block().Statements().Len() != 0 || !sameTok(fb.Keyword(), lb.Keyword()) || !sameTok(fb.Star(), lb.Star()) ||
			!sameTok(fb.Block().LeftBracket(), lb.Block().LeftBracket()) || !sameTok(fb.Block().RightBracket(), lb.Block().RightBracket()) {
			return fmt.Errorf("%s: link body is not an empty twin", path)
		}
		return nil
	}
	if fb, ok := full.(*ast.ExpressionFunctionBody); ok && skipped && !inMixin(fb) && declarationLevel(fb) && !exprBodyHasSuper(fb) {
		lb := link.(*ast.ExpressionFunctionBody)
		if !sameTok(fb.Keyword(), lb.Keyword()) || !sameTok(fb.Star(), lb.Star()) ||
			!sameTok(fb.FunctionDefinition(), lb.FunctionDefinition()) || !sameTok(fb.Semicolon(), lb.Semicolon()) {
			return fmt.Errorf("%s: link expr body is not a skipped twin", path)
		}
		return nil
	}
	if fc, ok := full.(*ast.Comment); ok && len(fc.DocImports()) == 0 {
		// Link mode keeps a comment's tokens and skips its references.
		lc := link.(*ast.Comment)
		ft, lt := fc.Tokens(), lc.Tokens()
		if len(ft) != len(lt) || len(lc.References().Slice()) != 0 || len(lc.DocImports()) != 0 {
			return fmt.Errorf("%s: link comment is not the full one's tokens", path)
		}
		for i := range ft {
			if !sameTok(ft[i], lt[i]) {
				return fmt.Errorf("%s: comment token %d differs", path, i)
			}
		}
		return nil
	}
	fe, le := ast.SyntacticEntities(full), ast.SyntacticEntities(link)
	if len(fe) != len(le) {
		return fmt.Errorf("%s: %d vs %d children", path, len(fe), len(le))
	}
	for i := range fe {
		if fe[i].Name != le[i].Name || !sameTok(fe[i].Token, le[i].Token) || (fe[i].Node == nil) != (le[i].Node == nil) {
			return fmt.Errorf("%s: entity %d differs (%s)", path, i, fe[i].Name)
		}
		if fe[i].Node != nil {
			if err := compareTrees(fe[i].Node, le[i].Node, path+"/"+fe[i].Name, skipped); err != nil {
				return err
			}
		}
	}
	return nil
}

func TestParseLinkMatchesFull(t *testing.T) {
	roots := []string{"../../testdata/fixtures/summary-elements", "../../testdata/errors"}
	if extraCorpus != "" {
		roots = append(roots, extraCorpus)
	}
	total, fallbacks := 0, 0
	for _, root := range roots {
		if _, err := os.Stat(root); err != nil {
			t.Logf("skipping missing %s", root)
			continue
		}
		for _, f := range dartFiles(t, root) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			src := Decode(data)
			full, link := parseBoth(src)
			total++
			if full.Threw != link.Threw {
				t.Errorf("%s: threw %v vs %v", f, full.Threw, link.Threw)
				continue
			}
			if full.Threw {
				continue
			}
			if len(full.Diagnostics) != len(link.Diagnostics) && len(full.Diagnostics) == 0 {
				t.Errorf("%s: link mode reported %d diagnostics on a clean file", f, len(link.Diagnostics))
				continue
			}
			clean := !scanner.Scan([]byte(src), scannerConfiguration(features.Latest(), false), true, nil, false).HasErrors
			if !clean {
				fallbacks++
			}
			if err := compareTrees(full.Unit, link.Unit, f, clean); err != nil {
				t.Errorf("%v", err)
			}
		}
	}
	t.Logf("%d files compared, %d fell back to full parse", total, fallbacks)
}

func TestParseLinkSkipsBodies(t *testing.T) {
	src := "class A { A() { x; } void f() async { y; } }\nmixin M { void g() { super.g(); } }\nint h() { return 1; }\nvar v = () { z; };\n"
	full, link := parseBoth(src)
	if len(link.Diagnostics) != 0 || len(full.Diagnostics) != 0 {
		t.Fatal(link.Diagnostics)
	}
	count := func(r Result) (n int) {
		ast.Walk(r.Unit, func(nd ast.Node) bool {
			if _, ok := nd.(*ast.ExpressionStatement); ok {
				n++
			}
			return true
		})
		return
	}
	if count(full) != 4 || count(link) != 2 {
		t.Fatalf("statements full=%d link=%d", count(full), count(link))
	}
}

func TestParseLinkFallsBackOnScannerErrors(t *testing.T) {
	src := "class A { void f() { x; }\n"
	full, link := parseBoth(src)
	if kinds(full) != kinds(link) || len(full.Diagnostics) != len(link.Diagnostics) {
		t.Fatalf("link mode must match full on an unbalanced file")
	}
}

func TestParseLinkMissingSemicolonInExpressionBodyDoesNotSwallowNextMember(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"void_after_int", "class A {\n  int foo() => 1\n  void bar() => 2;\n}\n", 2},
		{"int_after_string", "class A {\n  String foo() => 'hi'\n  int bar() => 2;\n}\n", 2},
		{"late_field_after_int", "class A {\n  int foo() => 1\n  late int x = 2;\n}\n", 2},
		{"void_after_bang", "class A {\n  int foo(int? x) => x!\n  void bar() => 2;\n}\n", 2},
		{"void_after_empty_arrow", "class A {\n  int foo() =>\n  void bar() => 2;\n}\n", 0},
		{"getter_after_int", "class A {\n  int foo() => 1\n  get bar => 2;\n}\n", 2},
		{"field_after_empty_list_index", "class A {\n  List<int> get a => []\n  List<int> b = [];\n}\n", 2},
		{"field_after_generic_is_gt", "class A {\n  bool f(Object x) => x is List<int>\n  Map<String, int> m = {};\n}\n", 2},
		{"field_after_nested_generic_gtgt", "class A {\n  bool f(Object x) => x is List<Map<String, int>>\n  Map<String, int> m = {};\n}\n", 2},
		{"field_after_nullable_type_question", "class A {\n  bool f(Object x) => x is List<int>?\n  Map<String, int> m = {};\n}\n", 0},
		{"field_after_contextual_keyword", "class A {\n  Object get a => type\n  List<int> b = [];\n}\n", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			full, link := parseBoth(tc.src)
			if err := compareTrees(full.Unit, link.Unit, tc.name, true); err != nil {
				t.Fatalf("ParseLink diverged from ParseFile: %v", err)
			}
			fullMembers := full.Unit.Declarations().At(0).(*ast.ClassDeclaration).Body().(*ast.BlockClassBody).Members().Length()
			linkMembers := link.Unit.Declarations().At(0).(*ast.ClassDeclaration).Body().(*ast.BlockClassBody).Members().Length()
			if linkMembers != fullMembers {
				t.Fatalf("link members = %d, full members = %d", linkMembers, fullMembers)
			}
			if tc.want > 0 && linkMembers != tc.want {
				t.Fatalf("members = %d, want %d (swallowed next member)", linkMembers, tc.want)
			}
		})
	}
}

func TestParseLinkSpeed(t *testing.T) {
	if extraCorpus == "" {
		t.Skip("set DARTGO_CORPUS to a large Dart project")
	}
	var srcs []string
	for _, f := range dartFiles(t, extraCorpus) {
		if data, err := os.ReadFile(f); err == nil {
			srcs = append(srcs, Decode(data))
		}
	}
	run := func(link bool) time.Duration {
		best := time.Hour
		for i := 0; i < 3; i++ {
			start := time.Now()
			fs := features.Latest()
			for _, s := range srcs {
				if link {
					ParseLink(s, fs, fs, features.CurrentVersion)
				} else {
					ParseFile(s, fs, fs, features.CurrentVersion)
				}
			}
			if d := time.Since(start); d < best {
				best = d
			}
		}
		return best
	}
	f, l := run(false), run(true)
	t.Logf("%d files: full %v, link %v, link/full %.2f", len(srcs), f, l, float64(l)/float64(f))
}

func TestUnitLineStartsDropsSpareRoom(t *testing.T) {
	spare := append(make([]int, 0, 100), 0, 10, 20)
	if got := unitLineStarts(spare); len(got) != 2 || &got[0] == &spare[0] {
		t.Errorf("kept the scanner's array of capacity %d for 2 line starts", cap(spare))
	}
	tight := []int{0, 10, 20}
	if got := unitLineStarts(tight); len(got) != 2 || &got[0] != &tight[0] || cap(got) != 2 {
		t.Errorf("copied a tight array, or left room to append into it")
	}
}
