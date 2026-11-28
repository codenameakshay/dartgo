package oracleprint

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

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
