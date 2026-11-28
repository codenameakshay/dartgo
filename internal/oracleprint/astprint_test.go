package oracleprint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
)

// resolutionKeys are the lines the AST printer reads from resolution; an unresolved
// parse prints them as null, so the shape check drops them with their nested lines.
var resolutionKeys = []string{
	"element:", "staticType:", "staticInvokeType:", "typeArgumentTypes", "tearOffTypeArgumentTypes",
	"readElement:", "readType:", "writeElement:", "writeType:", "type:", "declaredFragment:",
	"matchedValueType:", "requiredType:", "patternTypeSchema:", "extendedType:", "constructorElement:",
	"isMap:", "stringValue:",
}

func stripResolution(lines []string) string {
	var out []string
	skipDeeper := -1
	for _, l := range lines {
		indent := len(l) - len(strings.TrimLeft(l, " "))
		if skipDeeper >= 0 && indent > skipDeeper {
			continue
		}
		skipDeeper = -1
		t := strings.TrimSpace(l)
		drop := false
		for _, k := range resolutionKeys {
			if t == strings.TrimSuffix(k, ":") || strings.HasPrefix(t, k) {
				drop = true
			}
		}
		if v, ok := strings.CutPrefix(t, "type: "); ok && astKinds()[v] {
			drop = false
		}
		if drop {
			skipDeeper = indent
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

var nodeHeader = regexp.MustCompile(`^ *(metadata|constantInitializers|(expression|initializer): expression_\d+)$`)

// expectedNodes returns every syntax node block of an element text (metadata
// annotations, constant initializers, initializer expressions), dedented.
func expectedNodes(text string) []string {
	lines := strings.Split(text, "\n")
	var out []string
	for i, l := range lines {
		if !nodeHeader.MatchString(l) {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " ")) + 2
		var block []string
		for _, m := range lines[i+1:] {
			mi := len(m) - len(strings.TrimLeft(m, " "))
			if mi < indent {
				break
			}
			if mi == indent && block != nil {
				out = append(out, stripResolution(block))
				block = nil
			}
			block = append(block, m[indent:])
		}
		if block != nil {
			out = append(out, stripResolution(block))
		}
	}
	return out
}

func printNode(n ast.Node) string {
	var b strings.Builder
	sink := NewTreeStringSink("", &b)
	writeAstNode(sink, NewElementPrinter(NewElementPrinterConfiguration(), sink), n)
	return stripResolution(strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n"))
}

// printedNodes prints, from an unresolved parse, every node the element text can show.
func printedNodes(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".dart") {
			return nil
		}
		data, _ := os.ReadFile(path)
		res := astbuilder.ParseString(data)
		if res.Unit == nil {
			return nil
		}
		ast.Walk(res.Unit, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Annotation, *ast.ConstructorFieldInitializer, *ast.SuperConstructorInvocation,
				*ast.RedirectingConstructorInvocation, *ast.AssertInitializer:
				out = append(out, printNode(n))
			case *ast.VariableDeclaration:
				if x.Initializer() != nil {
					out = append(out, printNode(x.Initializer()))
				}
			case *ast.FormalParameterDefaultClause:
				out = append(out, printNode(x.Value()))
			}
			return true
		})
		return nil
	})
	return out
}

// TestAstPrinterShape prints the annotations, initializer expressions and constructor
// initializers of the summary-elements fixtures from an unresolved parse and requires
// every node block of the analyzer's element text, without resolution lines, to be one
// of them. Nodes the linker synthesizes (mixin application super calls, enum values; tokens at @0 or @-1) are skipped. Nodes the resolver rewrites (a method invocation that becomes an instance
// creation, say) differ by design; the test reports the count and needs 80% to match.
func TestAstPrinterShape(t *testing.T) {
	root := "../../testdata/fixtures/summary-elements"
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skip("no fixtures")
	}
	var fixtures, matched, mismatched int
	var firstBad []string
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(root, e.Name(), "fixture.json"))
		if err != nil {
			continue
		}
		var fx struct {
			Elements struct {
				Expected string `json:"expected"`
			} `json:"elements"`
		}
		if json.Unmarshal(raw, &fx) != nil || false {
			continue
		}
		var want []string
		for _, w := range uniqueSorted(expectedNodes(fx.Elements.Expected)) {
			if !strings.Contains(w, " @0\n") && !strings.Contains(w, " @-1") {
				want = append(want, w)
			}
		}
		if len(want) == 0 {
			continue
		}
		got := uniqueSorted(printedNodes(filepath.Join(root, e.Name(), "lib")))
		fixtures++
		if subset(want, got) {
			matched++
		} else {
			mismatched++
			if os.Getenv("DARTGO_SHAPE_DIFF") != "" {
				t.Logf("%s\nwant:\n%s\ngot:\n%s", e.Name(), strings.Join(want, "\n--\n"), strings.Join(got, "\n--\n"))
			}
			if len(firstBad) < 5 {
				firstBad = append(firstBad, e.Name())
			}
		}
	}
	t.Logf("syntax node shape: %d fixtures, %d match, %d differ (first: %v)", fixtures, matched, mismatched, firstBad)
	if fixtures > 0 && matched*10 < fixtures*8 {
		t.Errorf("only %d of %d fixtures print their syntax nodes like the analyzer", matched, fixtures)
	}
}

func uniqueSorted(xs []string) []string {
	sort.Strings(xs)
	out := xs[:0]
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}

func subset(want, got []string) bool {
	have := map[string]bool{}
	for _, g := range got {
		have[g] = true
	}
	for _, w := range want {
		if !have[w] {
			return false
		}
	}
	return true
}

var astKinds = sync.OnceValue(func() map[string]bool {
	m := map[string]bool{}
	for k := ast.NodeKind(0); k <= ast.KindYieldStatement; k++ {
		m[k.String()] = true
	}
	return m
})
