package main

import (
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
	for _, o := range []*project.Options{nil, {}, {Lint: true}, {LegacyPlugins: []string{"custom_lint"}}} {
		if r := unsupportedOptions(o); r != "" {
			t.Errorf("%+v: %s", o, r)
		}
	}
	for want, o := range map[string]*project.Options{
		"lint":       {Lint: true, LintRules: []string{"avoid_print"}},
		"plugins":    {Plugins: []project.PluginConfig{{}}},
		"experiment": {ExperimentFlags: []string{"macros"}},
	} {
		if r := unsupportedOptions(o); !strings.Contains(r, want) {
			t.Errorf("%s: got %q", want, r)
		}
	}
}
