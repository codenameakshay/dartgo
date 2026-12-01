package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func lintTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPortedLintDiagnostics(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const fixtures = "../../testdata/fixtures/linter-rules"
	const review = "../../testdata/lint"
	selected := map[string]string{}
	for _, name := range strings.Fields(lintTestFile(t, review+"/sdk-cases.txt")) {
		// The 3.14 suite split and renamed the dot-shorthand cases.
		if name == "exhaustive_cases__test_dotShorthands_enumLike" {
			name = "exhaustive_cases__test_class_enumLike_dotShorthand_missingCase"
		}
		rule, _, _ := strings.Cut(name, "__")
		selected[rule] = filepath.Join(fixtures, name)
	}
	dump := func(mode, dir, only string) string {
		t.Helper()
		var out bytes.Buffer
		if err := runDiags(&out, mode, dir, sdk, nil, only); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	// The Dart oracle dumps Dart files; yamldiags.dart uses the SDK pubspec validator.
	app := dump("dump", review+"/app", "")
	appOracle := lintTestFile(t, review+"/app.oracle")
	pub := dump("final", review+"/pub", "")
	pubOracle := lintTestFile(t, review+"/pub.final")
	for _, rule := range lintUnitRuleNames(t, "lint") {
		t.Run(rule, func(t *testing.T) {
			if dir := selected[rule]; dir != "" {
				var fixture struct {
					Diagnostics struct {
						Expected map[string][]struct {
							Code           string
							Offset, Length int
						}
					}
				}
				if err := json.Unmarshal([]byte(lintTestFile(t, dir+"/fixture.json")), &fixture); err != nil {
					t.Fatal(err)
				}
				var want, got []string
				for file, diagnostics := range fixture.Diagnostics.Expected {
					for _, d := range diagnostics {
						if strings.HasPrefix(d.Code, "lint.") {
							want = append(want, fmt.Sprintf("$ROOT/%s\t%d\t%d", file, d.Offset, d.Length))
						}
					}
				}
				for line := range strings.SplitSeq(dump("dump", dir, rule), "\n") {
					if cols := strings.Split(line, "\t"); len(cols) >= 4 {
						got = append(got, strings.Join(cols[:3], "\t"))
					}
				}
				slices.Sort(got)
				slices.Sort(want)
				if len(want) == 0 || !slices.Equal(want, got) {
					t.Fatalf("%s: got %v, want %v", filepath.Base(dir), got, want)
				}
				return
			}
			matching := func(text string) []string {
				var out []string
				for line := range strings.SplitSeq(text, "\n") {
					cols := strings.Split(line, "\t")
					if len(cols) >= 4 && (cols[3] == rule || strings.HasPrefix(cols[3], rule+"_")) || strings.HasSuffix(line, " • "+rule) {
						out = append(out, line)
					}
				}
				return out
			}
			got, want := matching(app), matching(appOracle)
			if rule == "package_names" || rule == "secure_pubspec_urls" {
				got, want = matching(pub), matching(pubOracle)
			}
			if len(want) == 0 || !slices.Equal(want, got) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
	if got, want := dump("final", review+"/app", ""), lintTestFile(t, review+"/app.final"); got != want {
		t.Fatalf("final diagnostics, with ignores and severity overrides:\n%s\nwant:\n%s", got, want)
	}
}
