package testrunner

import (
	"strings"
	"testing"
)

func TestGitHubReporterMatchesPackageTest(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", true, "")
	for _, e := range []string{
		`{"type":"suite","suite":{"id":0,"path":"test/a_test.dart"}}`,
		`{"type":"testStart","test":{"id":1,"name":"loading test/a_test.dart","suiteID":0,"groupIDs":[]}}`,
		`{"type":"testDone","testID":1,"result":"success","hidden":true}`,
		`{"type":"testStart","test":{"id":2,"name":"g (setUpAll)","suiteID":0,"groupIDs":[3]}}`,
		`{"type":"testDone","testID":2,"result":"success","hidden":true}`,
		`{"type":"testStart","test":{"id":4,"name":"g passes","suiteID":0,"groupIDs":[3]}}`,
		`{"type":"testDone","testID":4,"result":"success"}`,
		`{"type":"testStart","test":{"id":5,"name":"g skips","suiteID":0,"groupIDs":[3]}}`,
		`{"type":"print","testID":5,"messageType":"skip","message":"Skip: later"}`,
		`{"type":"testDone","testID":5,"result":"success","skipped":true}`,
		`{"type":"testStart","test":{"id":6,"name":"g prints","suiteID":0,"groupIDs":[3]}}`,
		`{"type":"print","testID":6,"messageType":"print","message":"hello"}`,
		`{"type":"testDone","testID":6,"result":"success"}`,
		`{"type":"testStart","test":{"id":7,"name":"g fails","suiteID":0,"groupIDs":[3]}}`,
		`{"type":"error","testID":7,"error":"Expected: 1\n  Actual: 2","stackTrace":"a.dart 1:1  main\n\n","isFailure":true}`,
		`{"type":"testDone","testID":7,"result":"failure"}`,
		`{"type":"print","testID":6,"messageType":"print","message":"late"}`,
	} {
		l.Feed(0, []byte(e))
	}
	l.Finish(&Report{Results: []TestResult{
		{File: "test/a_test.dart", Name: "loading test/a_test.dart", Result: "success", Hidden: true},
		{File: "test/a_test.dart", Name: "g passes", Result: "success"},
		{File: "test/a_test.dart", Name: "g skips", Result: "success", Skipped: true},
		{File: "test/a_test.dart", Name: "g prints", Result: "success"},
		{File: "test/a_test.dart", Name: "g fails", Result: "failure", Errors: []TestError{{Message: "x"}}},
	}})
	want := "\n" +
		"::group::✅ Passing tests\n" +
		"✅ test/a_test.dart: g passes\n" +
		"::endgroup::\n" +
		"::group::⏭️ Skipped tests\n" +
		"⏭️ test/a_test.dart: g skips (skipped)\n" +
		"Skip: later\n" +
		"::endgroup::\n" +
		"::group::✅ test/a_test.dart: g prints\n" +
		"hello\n" +
		"::endgroup::\n" +
		"::group::❌ test/a_test.dart: g fails (failed)\n" +
		"Expected: 1\n  Actual: 2\n" +
		"a.dart 1:1  main\n" +
		"::endgroup::\n" +
		"late\n" +
		"\n" +
		"::error::2 tests passed, 1 failed, 1 skipped.\n"
	if got := out.String(); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
