package oracleprint

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
)

func resolvedDocText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("testdata/resolved_doc.dart")
	if err != nil {
		t.Fatal(err)
	}
	res := astbuilder.ParseString(data)
	if res.Unit == nil {
		t.Fatal("no unit")
	}
	return ResolvedUnitText(res.Unit)
}

// TestResolvedUnitTextSyntax prints an unresolved parse with doc comment code blocks,
// directives and @nodoc, and compares it without resolution lines with
// testdata/resolved_doc.golden: oracle/bin/resolved.dart's dump of the same file through
// tool/resolved-strip.awk.
func TestResolvedUnitTextSyntax(t *testing.T) {
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("no awk")
	}
	cmd := exec.Command("awk", "-f", "../../tool/resolved-strip.awk")
	cmd.Stdin = strings.NewReader(resolvedDocText(t))
	got, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/resolved_doc.golden")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestResolvedUnitTextParameters checks which nodes print correspondingParameter: the
// analyzer prints it under arguments and right operands, right-hand sides and indexes.
func TestResolvedUnitTextParameters(t *testing.T) {
	lines := strings.Split(resolvedDocText(t), "\n")
	indent := regexp.MustCompile(`^ *`)
	var owners []string
	for i, l := range lines {
		if !strings.Contains(l, "correspondingParameter: ") {
			continue
		}
		n := len(indent.FindString(l))
		for j := i - 1; j >= 0; j-- {
			if len(indent.FindString(lines[j])) < n {
				owners = append(owners, strings.TrimSpace(lines[j]))
				break
			}
		}
	}
	want := []string{"IntegerLiteral", "NamedArgument", "rightOperand: IntegerLiteral", "index: IntegerLiteral", "rightHandSide: IntegerLiteral", "rightHandSide: IntegerLiteral"}
	if strings.Join(owners, "|") != strings.Join(want, "|") {
		t.Errorf("correspondingParameter under %q, want %q", owners, want)
	}
}

func TestResolvedUnitTextMayCompleteNormally(t *testing.T) {
	unit := astbuilder.ParseString([]byte("void f() { return; }")).Unit
	text := ResolvedUnitText(unit)
	if strings.Contains(text, "mayCompleteNormally:") {
		t.Fatal("reachability must be opt-in")
	}
	text = ResolvedUnitTextWithMayCompleteNormally(unit)
	if strings.Count(text, "mayCompleteNormally: true") != 2 {
		t.Fatalf("unresolved statements default to reachable:\n%s", text)
	}
	ast.Walk(unit, func(n ast.Node) bool {
		if s, ok := n.(ast.Statement); ok {
			s.SetMayCompleteNormally(false)
		}
		return true
	})
	text = ResolvedUnitTextWithMayCompleteNormally(unit)
	if strings.Count(text, "mayCompleteNormally: false") != 2 {
		t.Fatalf("flow state was not printed:\n%s", text)
	}
}

func TestResolvedUnitTextV1PrinterChanges(t *testing.T) {
	unit := astbuilder.ParseString([]byte("class A { int x; A() : x = 0; } void f() { .foo(); }")).Unit
	text := ResolvedUnitText(unit)
	if !strings.Contains(text, "fieldElement: <null>") {
		t.Fatalf("missing initializer field element:\n%s", text)
	}
	if strings.Contains(text, "isDotShorthand:") {
		t.Fatalf("obsolete dot-shorthand flag:\n%s", text)
	}
}

func TestResolvedUnitTextForEachWrite(t *testing.T) {
	unit := astbuilder.ParseString([]byte("void f() { var x = 0; for (x in []) {} }")).Unit
	var parts *ast.ForEachPartsWithIdentifier
	ast.Walk(unit, func(n ast.Node) bool {
		if p, ok := n.(*ast.ForEachPartsWithIdentifier); ok {
			parts = p
		}
		return true
	})
	if parts == nil {
		t.Fatal("missing for-each identifier")
	}
	for _, tc := range []struct {
		value ast.NamedWriteResolution
		want  string
	}{
		{nil, "write: <null>"},
		{&ast.InvalidNamedWriteResolution{}, "write: InvalidNamedWriteResolution\n"},
		{&ast.SetterInvocationResolution{}, "write: SetterInvocationResolution\n"},
		{&ast.VariableWriteResolution{}, "write: VariableWriteResolution\n"},
		{&ast.DynamicPropertyWriteResolution{}, "write: DynamicPropertyWriteResolution\n"},
	} {
		parts.SetWrite(tc.value)
		if got := ResolvedUnitText(unit); !strings.Contains(got, tc.want) {
			t.Fatalf("missing %q:\n%s", tc.want, got)
		}
	}
}
