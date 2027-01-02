package testrunner

import (
	"fmt"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func TestGitHubReporterMatchesPackageTest(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", true, "", nil)
	for _, e := range []string{
		`{"type":"suite","suite":{"id":0,"path":"test/a_test.dart"}}`,
		`{"type":"testStart","test":{"id":1,"name":"loading test/a_test.dart","suiteID":0,"groupIDs":[]}}`,
		`{"type":"testDone","testID":1,"result":"success","hidden":true}`,
		`{"type":"group","group":{"id":3,"suiteID":0,"name":"g","parentID":null}}`,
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
		"::group::✅ Passing tests\n" +
		"✅ test/a_test.dart: g prints\n" +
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

func TestGitHubLateErrorsAreNotRepeatedAtFinish(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run(fmt.Sprint(hidden), func(t *testing.T) {
			var out strings.Builder
			l := newLiveReporter(&out, "github", false, "", nil)
			st := NewShardState()
			for _, line := range []string{
				liveSuite, liveTestStart(3, "late"),
				fmt.Sprintf(`{"type":"testDone","testID":3,"result":"success","hidden":%t}`, hidden),
				`{"type":"error","testID":3,"error":"first","stackTrace":"trace\n"}`,
				`{"type":"error","testID":3,"error":"second","stackTrace":""}`,
			} {
				l.Feed(0, []byte(line))
				st.Feed([]byte(line))
			}
			if l.passed != 0 || l.failed != 1 {
				t.Errorf("live counts: passed=%d failed=%d", l.passed, l.failed)
			}
			l.Finish(&Report{Results: st.Results(nil)})
			if got := out.String(); strings.Count(got, "first\n") != 1 ||
				strings.Count(got, "second\n") != 1 ||
				strings.Count(got, "(failed after test completion)") != 2 ||
				!strings.HasSuffix(got, "\n::error::0 tests passed, 1 failed.\n") {
				t.Fatalf("late errors repeated or miscounted:\n%s", got)
			}
		})
	}
}

func TestGitHubStackTrimRight(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", false, "", nil)
	for _, line := range []string{
		liveSuite, liveTestStart(3, "bad"),
		`{"type":"error","testID":3,"error":"boom","stackTrace":"  trace\u00a0\ufeff\n"}`,
		liveTestDone(3, "failure", false),
	} {
		l.Feed(0, []byte(line))
	}
	if !strings.HasSuffix(out.String(), "boom\n  trace\n::endgroup::\n") {
		t.Fatalf("Dart trimRight mismatch: %q", out.String())
	}
}

func TestGitHubFinishKeepsCrashedTestMessages(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", true, "", nil)
	for _, line := range []string{liveSuite, liveTestStart(3, "crashes"),
		`{"type":"print","testID":3,"message":"before crash"}`} {
		l.Feed(0, []byte(line))
	}
	l.Finish(&Report{Crashed: 1, Results: []TestResult{{
		File: "/p/a_test.dart", Name: "crashes", Result: "error",
		Prints: []string{"before crash"}, Errors: []TestError{{Message: "tester died"}},
	}}})
	want := "\n::group::❌ /p/a_test.dart: crashes (failed)\nbefore crash\ntester died\n\n::endgroup::\n\n::error::0 tests passed, 1 failed.\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestGitHubUserTestWithCallbackSuffixIsNotSynthetic(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", false, "", nil)
	for _, line := range []string{
		liveSuite,
		`{"type":"group","group":{"id":2,"suiteID":0,"name":"group","parentID":null}}`,
		liveTestStart(3, "group ordinary (setUpAll)"),
		liveTestDone(3, "success", false),
	} {
		l.Feed(0, []byte(line))
	}
	if !strings.Contains(out.String(), "✅ group ordinary (setUpAll)\n") {
		t.Fatalf("user test mistaken for callback: %q", out.String())
	}
}

func TestGitHubFailureWithoutErrorStillCountsAsFailed(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", false, "", nil)
	for _, line := range []string{liveSuite, liveTestStart(3, "cancelled"), liveTestDone(3, "error", false)} {
		l.Feed(0, []byte(line))
	}
	// The icon depends on errors, but the engine's counts depend on state.
	if l.passed != 0 || l.failed != 1 {
		t.Fatalf("passed=%d failed=%d", l.passed, l.failed)
	}
}

func TestGitHubSkippedErrorsUseEngineCounts(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprint(late), func(t *testing.T) {
			var out strings.Builder
			l := newLiveReporter(&out, "github", false, "", nil)
			st := NewShardState()
			lines := []string{liveSuite, liveTestStart(3, "skip")}
			errLine := `{"type":"error","testID":3,"error":"boom","stackTrace":""}`
			if !late {
				lines = append(lines, errLine)
			}
			lines = append(lines, liveTestDone(3, "success", true))
			if late {
				lines = append(lines, errLine)
			}
			for _, line := range lines {
				l.Feed(0, []byte(line))
				st.Feed([]byte(line))
			}
			l.Finish(&Report{Results: st.Results(nil)})
			want := "\n::group::⏭️ Skipped tests\n❌ skip (failed)\n::endgroup::\n\n🎉 0 tests passed, 1 skipped.\n"
			if late {
				want = "\n::group::⏭️ Skipped tests\n⏭️ skip (skipped)\n::endgroup::\n::group::❌ skip (failed after test completion)\nboom\n\n::endgroup::\n\n::error::0 tests passed, 1 failed, 1 skipped.\n"
			}
			if out.String() != want {
				t.Fatalf("got %q want %q", out.String(), want)
			}
		})
	}
}

func TestGitHubSyntheticTestsAndPaths(t *testing.T) {
	for _, printPath := range []bool{false, true} {
		for _, name := range []string{"loading /p/a_test.dart", "(setUpAll)", "group (tearDownAll)"} {
			for _, info := range []string{"", "message", "error"} {
				t.Run(fmt.Sprintf("%t/%s/%s", printPath, name, info), func(t *testing.T) {
					var out strings.Builder
					l := newLiveReporter(&out, "github", printPath, "", nil)
					start := liveTestStart(3, name)
					if strings.HasPrefix(name, "loading ") {
						start = strings.Replace(start, "[2]", "[]", 1)
					}
					lines := []string{liveSuite,
						`{"type":"group","group":{"id":2,"suiteID":0,"name":"group"}}`, start}
					result := "success"
					switch info {
					case "message":
						lines = append(lines, `{"type":"print","testID":3,"message":"hello\n"}`)
					case "error":
						lines = append(lines, `{"type":"error","testID":3,"error":"boom","stackTrace":"  stack\n\n"}`)
						result = "error"
					}
					lines = append(lines, fmt.Sprintf(`{"type":"testDone","testID":3,"result":%q,"hidden":%t}`, result, info != "error"))
					st := NewShardState()
					for _, line := range lines {
						l.Feed(0, []byte(line))
						st.Feed([]byte(line))
					}
					l.Finish(&Report{Results: st.Results(nil)})
					want := "\n"
					displayName := name
					if printPath && !strings.HasPrefix(name, "loading ") {
						displayName = "/p/a_test.dart: " + name
					}
					if info == "message" {
						// test_core 0.6.20: a passing test with output joins the passing group.
						want += "::group::✅ Passing tests\n✅ " + displayName + "\nhello\n\n::endgroup::\n"
					} else if info == "error" {
						want += "::group::❌ " + displayName + " (failed)\nboom\n  stack\n::endgroup::\n"
					}
					if info == "error" {
						want += "\n::error::0 tests passed, 1 failed.\n"
					} else {
						want += "\n🎉 0 tests passed.\n"
					}
					if out.String() != want {
						t.Fatalf("got %q want %q", out.String(), want)
					}
				})
			}
		}
	}
}

func TestGitHubTransitionsAndLateMessage(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", false, "", nil)
	for _, line := range []string{liveSuite,
		liveTestStart(3, "skips"), liveTestDone(3, "success", true),
		liveTestStart(4, "passes"), liveTestDone(4, "success", false),
		`{"type":"print","testID":3,"message":"late\n"}`,
		`{"type":"testStart","test":{"id":5,"name":"with\nnewline","suiteID":0,"groupIDs":[2]}}`,
		`{"type":"print","testID":5,"message":"hello"}`,
		liveTestDone(5, "success", false),
	} {
		l.Feed(0, []byte(line))
	}
	want := "\n::group::⏭️ Skipped tests\n⏭️ skips (skipped)\n::endgroup::\n" +
		"::group::✅ Passing tests\n✅ passes\n::endgroup::\nlate\n\n" +
		// test_core 0.6.20 keeps a passing test that printed in the passing group.
		"::group::✅ Passing tests\n✅ with\nnewline\nhello\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestGitHubEmptyRun(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "github", false, "", nil)
	l.Finish(&Report{})
	if out.String() != "\n\n🎉 0 tests passed.\n" {
		t.Fatalf("empty run: %q", out.String())
	}
}

func TestGitHubReporterOlderTestCore(t *testing.T) {
	defer sdkver.Set("3.14.4")
	run := func(v string) string {
		sdkver.Set(v)
		var out strings.Builder
		l := newLiveReporter(&out, "github", false, "", nil)
		for _, e := range []string{
			`{"type":"suite","suite":{"id":0,"path":"test/a_test.dart"}}`,
			`{"type":"testStart","test":{"id":1,"name":"passes","suiteID":0,"groupIDs":[]}}`,
			`{"type":"testDone","testID":1,"result":"success"}`,
			`{"type":"testStart","test":{"id":2,"name":"prints","suiteID":0,"groupIDs":[]}}`,
			`{"type":"print","testID":2,"messageType":"print","message":"hello"}`,
			`{"type":"testDone","testID":2,"result":"success"}`,
			`{"type":"testStart","test":{"id":3,"name":"skips","suiteID":0,"groupIDs":[]}}`,
			`{"type":"print","testID":3,"messageType":"skip","message":"Skip: later"}`,
			`{"type":"testDone","testID":3,"result":"success","skipped":true}`,
		} {
			l.Feed(0, []byte(e))
		}
		l.Finish(&Report{Results: []TestResult{
			{File: "test/a_test.dart", Name: "passes", Result: "success"},
			{File: "test/a_test.dart", Name: "prints", Result: "success"},
			{File: "test/a_test.dart", Name: "skips", Result: "success", Skipped: true},
		}})
		return out.String()
	}
	want312 := "\n✅ passes\n::group::✅ prints\nhello\n::endgroup::\n::group::❎ skips (skipped)\nSkip: later\n::endgroup::\n\n🎉 2 tests passed, 1 skipped.\n"
	if got := run("3.12.2"); got != want312 {
		t.Fatalf("3.12.2 got:\n%q\nwant:\n%q", got, want312)
	}
	want313 := "\n::group::✅ Passing tests\n✅ passes\n::endgroup::\n::group::✅ prints\nhello\n::endgroup::\n::group::⏭️ Skipped tests\n⏭️ skips (skipped)\nSkip: later\n::endgroup::\n\n🎉 2 tests passed, 1 skipped.\n"
	if got := run("3.13.7"); got != want313 {
		t.Fatalf("3.13.7 got:\n%q\nwant:\n%q", got, want313)
	}
	want314 := "\n::group::✅ Passing tests\n✅ passes\n✅ prints\nhello\n::endgroup::\n::group::⏭️ Skipped tests\n⏭️ skips (skipped)\nSkip: later\n::endgroup::\n\n🎉 2 tests passed, 1 skipped.\n"
	if got := run("3.14.4"); got != want314 {
		t.Fatalf("3.14.4 got:\n%q\nwant:\n%q", got, want314)
	}
}
