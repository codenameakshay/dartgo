package testrunner

import "testing"

func TestReorderedSameNameTestsKeepOneRowWithBothDiagnostics(t *testing.T) {
	a, b := TestError{Message: "attempt one"}, TestError{Message: "attempt two"}
	r := &runner{}
	r.addResults([]TestResult{
		{File: "/p/a_test.dart", Name: "same", Result: "error", Errors: []TestError{a}, ordinal: 0},
		{File: "/p/a_test.dart", Name: "same", Result: "success", ordinal: 1},
	})
	r.addResults([]TestResult{
		{File: "/p/a_test.dart", Name: "same", Result: "success", ordinal: 0},
		{File: "/p/a_test.dart", Name: "same", Result: "error", Errors: []TestError{b}, ordinal: 1},
	})
	got := r.report.Results
	if len(got) != 2 {
		t.Fatalf("want two rows (one per test), got %+v", got)
	}
	if !got[0].Failed() || got[1].Failed() {
		t.Fatalf("want one failed row then one passed row, got %+v", got)
	}
	if len(got[0].Errors) != 2 || got[0].Errors[0] != a || got[0].Errors[1] != b {
		t.Fatalf("failed row lost a diagnostic: %+v", got[0].Errors)
	}
}

func TestRetryMergeKeepsTheLargerFailureCount(t *testing.T) {
	r := &runner{}
	row := func(res string, msg string) TestResult {
		x := TestResult{File: "/p/a_test.dart", Name: "same", Result: res}
		if msg != "" {
			x.Errors = []TestError{{Message: msg}}
		}
		return x
	}
	r.addResults([]TestResult{row("failure", "one")})
	r.addResults([]TestResult{row("failure", "two"), row("failure", "three")})
	if got := r.report.Results; len(got) != 2 || !got[0].Failed() || !got[1].Failed() {
		t.Fatalf("want two failed rows, got %+v", got)
	}
}
