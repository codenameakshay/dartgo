package testrunner

import (
	"reflect"
	"testing"
)

func TestTesterArgsCarryEveryFilter(t *testing.T) {
	r := &runner{opts: Options{
		Names: []string{"a.b", "c"}, PlainNames: []string{"x"}, Tags: []string{"a || b", "slow"}, ExcludeTags: []string{"golden", "web"},
		FailFast: true, RunSkipped: true, Timeout: "2x", IgnoreTimeouts: true, Seed: "7", Concurrency: 3,
	}}
	got := r.args("/e.jsonl")
	want := []string{
		"--no-color", "-r", "silent", "--file-reporter=json:/e.jsonl", "--chain-stack-traces",
		"--timeout", "2x", "--ignore-timeouts", "--concurrency=3",
		"--name", "a.b", "--name", "c", "--plain-name", "x",
		"--test-randomize-ordering-seed=7", "--tags", "a || b", "--tags", "slow", "--exclude-tags", "golden", "--exclude-tags", "web",
		"--fail-fast", "--run-skipped",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestFrontendArgsCarryDefines(t *testing.T) {
	args := (Env{}).frontendArgs("/p", "/o.dill", "/s.dart", "", []string{"A=1", "B=two words"})
	var seen []string
	for _, a := range args {
		if len(a) > 2 && a[:2] == "-D" && (a == "-DA=1" || a == "-DB=two words") {
			seen = append(seen, a)
		}
	}
	if !reflect.DeepEqual(seen, []string{"-DA=1", "-DB=two words"}) {
		t.Fatalf("defines missing from the frontend arguments: %q", args)
	}
}
