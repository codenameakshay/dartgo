package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
