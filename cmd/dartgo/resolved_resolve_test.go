package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

// TestResolvedFixtures resolves a few resolution fixtures end to end (link, then
// internal/resolve) and checks that each node the analyzer's test expects appears,
// line for line, in the dump (offsets dropped). tool/resolved-gate.sh compares all.
func TestResolvedFixtures(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	offset := regexp.MustCompile(` @\d+$`)
	for _, name := range []string{
		"assignment__test_compound_plus_int_context_int",
		"record_literal__test_hasContext_named_extraInContext",
		"type_literal__test_class",
		"field_promotion__test_super_get_inGenericClass",
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "fixtures", "resolution", name))
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "fixture.json"))
			if err != nil {
				t.Skip(err)
			}
			var fixture struct {
				Nodes []struct {
					Kind     string `json:"kind"`
					Expected string `json:"expected"`
				} `json:"nodes"`
			}
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := runResolved(&out, "dump", dir, sdk, nil); err != nil {
				t.Fatal(err)
			}
			var lines []string
			for _, l := range strings.Split(out.String(), "\n") {
				lines = append(lines, offset.ReplaceAllString(l, ""))
			}
			dump := strings.Join(lines, "\n")
			for _, node := range fixture.Nodes {
				if node.Kind != "resolved" {
					continue
				}
				if !containsIndented(dump, strings.TrimRight(node.Expected, "\n")) {
					t.Errorf("node not in the dump:\n%s\ndump:\n%s", node.Expected, dump)
				}
			}
		})
	}
}

func TestResolvedMalformed(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	check := func(t *testing.T, path string) {
		t.Helper()
		var out bytes.Buffer
		if err := runResolved(&out, "dump", path, sdk, nil); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "CompilationUnit") {
			t.Fatalf("no resolved unit:\n%s", &out)
		}
	}
	t.Run("non_method_call", func(t *testing.T) {
		path := writeResolvedSource(t, t.TempDir(), "invalid.dart", `
class C { int get call => 1; }
int Function() convert(C value) => value;
`)
		check(t, path)
	})
	errs, err := filepath.Glob("../../testdata/errors/*.dart")
	if err != nil || len(errs) == 0 {
		t.Fatalf("no malformed inputs: %v", err)
	}
	for _, path := range errs {
		t.Run(filepath.Base(path), func(t *testing.T) { check(t, path) })
	}
	for _, name := range []string{
		"assignment__test_compound_plus_int_context_int",
		"record_literal__test_hasContext_named_extraInContext",
		"field_promotion__test_super_get_inGenericClass",
	} {
		t.Run(name, func(t *testing.T) {
			files, err := filepath.Glob(filepath.Join("../../testdata/fixtures/resolution", name, "lib", "*.dart"))
			if err != nil || len(files) == 0 {
				t.Fatalf("no fixture sources: %v", err)
			}
			input, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			for i := 1; i < 4; i++ {
				t.Run(strconv.Itoa(i), func(t *testing.T) {
					path := writeResolvedSource(t, t.TempDir(), filepath.Base(files[0]), string(input[:len(input)*i/4]))
					check(t, path)
				})
			}
		})
	}
}

func TestInheritedGetterIsNotAMethod(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := t.TempDir()
	path := writeResolvedSource(t, dir, "main.dart", "class A { int get call => 1; } class B extends A {}")
	g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
	g.Discover([]string{path})
	file := g.Add(path)
	g.ComputeCycles([]*libgraph.File{file})
	res, err := link.LinkProject(g, elementsParse(true))
	if err != nil {
		t.Fatal(err)
	}
	lib := res.Libraries[file.URIString()]
	class := lib.Classes()[1]
	if class.(model.InterfaceElementImpl).GetInheritedMember(model.NewName(nil, "call")) == nil {
		t.Fatal("fixture did not inherit the getter")
	}
	if got := class.(model.InterfaceElementImpl).LookUpInheritedMethod(lib, "call"); got != nil {
		t.Fatalf("getter was returned as a method: %v", got)
	}
}

// containsIndented reports whether block occurs in text at some indentation,
// its first line possibly after a property name ("expression: ").
func containsIndented(text, block string) bool {
	want := strings.Split(block, "\n")
	got := strings.Split(text, "\n")
	for i := range got {
		head, ok := strings.CutSuffix(got[i], want[0])
		if !ok || i+len(want) > len(got) {
			continue
		}
		indent := head[:len(head)-len(strings.TrimLeft(head, " "))]
		if rest := head[len(indent):]; rest != "" && !strings.HasSuffix(rest, ": ") {
			continue
		}
		match := true
		for j, w := range want[1:] {
			if got[i+j+1] != indent+w {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
