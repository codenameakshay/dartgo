package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/project"
)

func TestAnalyzeHandsOffTerminalOutput(t *testing.T) {
	stdout, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()
	t.Setenv("FLUTTER_ROOT", t.TempDir())
	bin := filepath.Join(os.Getenv("FLUTTER_ROOT"), "bin", "flutter")
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, nil, 0755); err != nil {
		t.Fatal(err)
	}
	orig := execFlutter
	t.Cleanup(func() { execFlutter = orig })
	execFlutter = func(path string, argv []string) int {
		if path != bin || strings.Join(argv[1:], " ") != "analyze --no-pub" {
			t.Fatalf("handoff: %q %q", path, argv)
		}
		return 77
	}
	var stderr bytes.Buffer
	if code := runAnalyze([]string{"--no-pub"}, stdout, &stderr); code != 77 ||
		stderr.String() != "dartgo analyze: handing off to flutter analyze: stdout is a terminal\n" {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}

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
	for _, o := range []*project.Options{nil, {}, {Lint: true}, {LegacyPlugins: []string{"custom_lint"}}} {
		if r := unsupportedOptions(o); r != "" {
			t.Errorf("%+v: %s", o, r)
		}
	}
	for want, o := range map[string]*project.Options{
		"lint":       {Lint: true, LintRules: []string{"avoid_print"}},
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
