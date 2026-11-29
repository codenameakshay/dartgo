package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
)

func TestParseAnalyze(t *testing.T) {
	c, reason := parseAnalyze([]string{"--no-pub", "--no-fatal-infos", "--fatal-warnings", "--no-preamble", "lib"})
	if reason != "" || c.pub || c.fatalInfos || !c.fatalWarnings || c.preamble || !c.congratulate || len(c.paths) != 1 {
		t.Fatalf("got %+v %q", c, reason)
	}
	if c, _ := parseAnalyze([]string{"--", "--watch"}); len(c.paths) != 1 || c.paths[0] != "--watch" {
		t.Fatalf("a path after -- is not an option: %+v", c)
	}
	for _, args := range [][]string{{"--watch"}, {"--write=x"}, {"--machine"}, {"-v"}, {"--no-watch"}, {"--pub=false"}, {"a", "b"}, {"--no-current-package"}} {
		if _, reason := parseAnalyze(args); reason == "" {
			t.Errorf("%v must hand off", args)
		}
	}
}

func TestUnsupportedOptions(t *testing.T) {
	for _, o := range []*project.Options{nil, {}, {Lint: true}, {Lint: true, LintRules: []string{"avoid_empty_else"}}, {LegacyPlugins: []string{"custom_lint"}}} {
		if r := unsupportedOptions(o); r != "" {
			t.Errorf("%+v: %s", o, r)
		}
	}
	for want, o := range map[string]*project.Options{
		"lint rule always_specify_types is not ported": {Lint: true, LintRules: []string{"avoid_empty_else", "always_specify_types", "avoid_as"}},
		"plugins":    {Plugins: []project.PluginConfig{{}}},
		"experiment": {ExperimentFlags: []string{"macros"}},
		"Chrome OS":  {ChromeOSManifestChecks: true},
	} {
		if r := unsupportedOptions(o); !strings.Contains(r, want) {
			t.Errorf("%s: got %q", want, r)
		}
	}
}

func TestAnalyzeFixDataHandoff(t *testing.T) {
	for _, tc := range []struct {
		file string
		want bool
	}{
		{"lib/fix_data.yaml", true},
		{"lib/fix_data/nested/fix.yaml", true},
		{"lib/fix_data/nested/notes.txt", false},
		{"test/fix_data.yaml", false},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, tc.file)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, nil, 0644); err != nil {
				t.Fatal(err)
			}
			if got := hasFixData(root); got != tc.want {
				t.Errorf("hasFixData = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAnalyzeManifestChecksWithoutDartOrYAMLTargets(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	root := t.TempDir()
	options := "analyzer:\n  exclude: [analysis_options.yaml]\n  optional-checks: chrome-os-manifest-checks\n"
	for name, content := range map[string]string{
		"analysis_options.yaml": options,
		"AndroidManifest.xml":   "<manifest />",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	_, reason := analyzeSupport(locateDiags(root, "", sdk, nil, true))
	if !strings.Contains(reason, "Chrome OS manifest checks") {
		t.Fatalf("expected manifest handoff, got %q", reason)
	}
}
