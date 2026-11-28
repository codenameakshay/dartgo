package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
)

// elementsFixtureSelected applies the U4a selection rule to one summary-elements
// fixture: it is out when its expected text has a metadata, constant-initializer or
// default-value section, or when its source declares a variable, field or member
// the analyzer would give an inferred type.
func elementsFixtureSelected(dir string) (bool, string) {
	data, err := os.ReadFile(filepath.Join(dir, "fixture.json"))
	if err != nil {
		return false, "no fixture.json"
	}
	var fx struct {
		Elements struct {
			Expected string `json:"expected"`
		} `json:"elements"`
	}
	if err := json.Unmarshal(data, &fx); err != nil {
		return false, "bad fixture.json"
	}
	for _, line := range strings.Split(fx.Elements.Expected, "\n") {
		w := strings.TrimSpace(line)
		switch {
		case w == "metadata", strings.HasPrefix(w, "constantInitializer"), strings.HasPrefix(w, "initializer"), strings.HasPrefix(w, "defaultValue"):
			return false, "expected text: " + strings.Fields(w)[0]
		}
	}
	reason := ""
	filepath.WalkDir(filepath.Join(dir, "lib"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".dart") || reason != "" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		res := astbuilder.ParseString(src)
		if res.Unit == nil {
			reason = "unparsed"
			return nil
		}
		reason = inferenceReason(res.Unit)
		return nil
	})
	return reason == "", reason
}

func inferenceReason(unit *ast.CompilationUnit) (reason string) {
	untypedList := func(l *ast.VariableDeclarationList) bool { return l.Type() == nil }
	params := func(l *ast.FormalParameterList) bool {
		if l == nil {
			return false
		}
		for _, p := range l.Parameters().Slice() {
			if r, ok := p.(*ast.RegularFormalParameter); ok && r.Type() == nil && r.FunctionTypedSuffix() == nil {
				return true
			}
		}
		return false
	}
	member := func(m ast.ClassMember) {
		switch m := m.(type) {
		case *ast.FieldDeclaration:
			if untypedList(m.Fields()) {
				reason = "untyped field"
			}
		case *ast.MethodDeclaration:
			if m.IsStatic() {
				return
			}
			if m.ReturnType() == nil || params(m.Parameters()) {
				reason = "untyped member signature"
			}
		}
	}
	for _, d := range unit.Declarations().Slice() {
		switch d := d.(type) {
		case *ast.TopLevelVariableDeclaration:
			if untypedList(d.Variables()) {
				return "untyped top-level variable"
			}
		case *ast.ClassDeclaration:
			for _, m := range d.Body().Members().Slice() {
				member(m)
			}
		case *ast.MixinDeclaration:
			for _, m := range d.Body().Members().Slice() {
				member(m)
			}
		case *ast.EnumDeclaration:
			// Enum constants print resolved initializers (E() creations, the values
			// list) in any library, which needs the AstResolver.
			if body, ok := d.Body().(*ast.BlockEnumBody); ok && body.Constants().Len() > 0 {
				return "enum constants (resolved initializers)"
			}
			for _, m := range d.Body().Members().Slice() {
				member(m)
			}
		case *ast.ExtensionDeclaration:
			for _, m := range d.Body().Members().Slice() {
				member(m)
			}
		case *ast.ExtensionTypeDeclaration:
			for _, m := range d.Body().Members().Slice() {
				member(m)
			}
		}
		if reason != "" {
			return reason
		}
	}
	return reason
}

func TestElementsSelection(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "fixtures", "summary-elements")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skip(err)
	}
	var selected []string
	reasons := map[string]int{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		ok, why := elementsFixtureSelected(filepath.Join(root, e.Name()))
		if ok {
			selected = append(selected, e.Name())
		} else {
			reasons[why]++
		}
	}
	sort.Strings(selected)
	t.Logf("selected %d of %d", len(selected), len(entries))
	for why, n := range reasons {
		t.Logf("excluded %d: %s", n, why)
	}
	if out := os.Getenv("DARTGO_SELECT_OUT"); out != "" {
		os.WriteFile(out, []byte(strings.Join(selected, "\n")+"\n"), 0o644)
	}
}
