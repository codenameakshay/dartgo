package testrunner

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

var clock = regexp.MustCompile(`(?m)^\d\d:\d\d `)

func liveOutput(t *testing.T, lines ...string) string {
	t.Helper()
	var out strings.Builder
	l := newLiveReporter(&out, "compact", true, "", nil)
	l.color = false
	st := NewShardState()
	for _, line := range lines {
		l.Feed(1, []byte(line))
		st.Feed([]byte(line))
	}
	l.Finish(&Report{Results: st.Results(nil), Files: 1})
	var normalized []string
	for _, line := range strings.Split(strings.ReplaceAll(out.String(), "\r", "\n"), "\n") {
		if strings.HasPrefix(line, "00:") {
			line = strings.TrimRight(line, " ")
		}
		if line != "" {
			normalized = append(normalized, line)
		}
	}
	return clock.ReplaceAllString(strings.Join(normalized, "\n")+"\n", "MM:SS ")
}

const (
	liveSuite = `{"suite":{"id":0,"platform":"vm","path":"/p/a_test.dart"},"type":"suite","time":0}`
	liveLoad  = `{"test":{"id":1,"name":"loading /p/a_test.dart","suiteID":0,"groupIDs":[],"metadata":{"skip":false}},"type":"testStart","time":0}`
	liveLoadD = `{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":1}`
	liveGroup = `{"group":{"id":2,"suiteID":0,"parentID":null,"name":null,"testCount":3},"type":"group","time":1}`
)

func TestForcedCompactStillUsesPlainTextWhenRedirected(t *testing.T) {
	if value, set := os.LookupEnv("NO_COLOR"); set {
		t.Cleanup(func() { _ = os.Setenv("NO_COLOR", value) })
		if err := os.Unsetenv("NO_COLOR"); err != nil {
			t.Fatal(err)
		}
	}
	if prev, ok := os.LookupEnv("NO_COLOR"); ok {
		os.Unsetenv("NO_COLOR")
		t.Cleanup(func() { os.Setenv("NO_COLOR", prev) })
	}
	t.Setenv("TERM", "xterm")
	t.Setenv("CLICOLOR", "1")
	t.Setenv("FORCE_COLOR", "1")
	t.Setenv("CLICOLOR", "1")
	t.Setenv("TERM", "xterm")
	t.Setenv("_DART_TEST_TESTING", "false")
	t.Setenv("GITHUB_ACTIONS", "false")
	var out strings.Builder
	if reporter := DefaultReporter(&out); reporter != "compact" {
		t.Fatalf("FORCE_COLOR selected %q, want compact", reporter)
	}
	l := newLiveReporter(&out, "compact", true, "", nil)
	l.Finish(&Report{Results: []TestResult{{Result: "success"}}})
	if got := out.String(); !strings.Contains(got, "All tests passed!") || strings.Contains(got, "\x1b[") {
		t.Fatalf("redirected compact stdout: %q", got)
	}
}

func liveTestStart(id int, name string) string {
	return `{"test":{"id":` + strconv.Itoa(id) + `,"name":"` + name + `","suiteID":0,"groupIDs":[2]},"type":"testStart","time":2}`
}

func liveTestDone(id int, result string, skipped bool) string {
	sk := "false"
	if skipped {
		sk = "true"
	}
	return `{"testID":` + strconv.Itoa(id) + `,"result":"` + result + `","skipped":` + sk + `,"hidden":false,"type":"testDone","time":3}`
}

func TestLiveCompactAllPassed(t *testing.T) {
	got := liveOutput(t, liveSuite, liveLoad, liveLoadD, liveGroup,
		liveTestStart(3, "adds"), liveTestDone(3, "success", false),
		`{"protocolVersion":"0.1.1","type":"start"}`,
		liveTestStart(4, "subtracts"), liveTestDone(4, "success", false),
		`{"success":true,"type":"done","time":9}`)
	want := "MM:SS +0: loading /p/a_test.dart\n" +
		"MM:SS +0: /p/a_test.dart: adds\n" +
		"MM:SS +1: /p/a_test.dart: adds\n" +
		"MM:SS +1: /p/a_test.dart: subtracts\n" +
		"MM:SS +2: /p/a_test.dart: subtracts\n" +
		"MM:SS +2: All tests passed!\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestLiveCompactFailureBlockAndSkip(t *testing.T) {
	got := liveOutput(t, liveSuite, liveLoad, liveLoadD, liveGroup,
		liveTestStart(3, "ok"), liveTestDone(3, "success", false),
		`{"test":{"id":4,"name":"later","suiteID":0,"groupIDs":[2],"metadata":{"skip":true}},"type":"testStart"}`,
		`{"testID":4,"messageType":"skip","message":"Skip: not yet","type":"print","time":3}`,
		liveTestDone(4, "success", true),
		liveTestStart(5, "bad"),
		`{"testID":5,"messageType":"print","message":"hello","type":"print","time":4}`,
		`{"testID":5,"error":"Expected: <3>\n  Actual: <2>","stackTrace":"package:test expect\nt.dart 5:3 main.<fn>","isFailure":true,"type":"error","time":5}`,
		liveTestDone(5, "failure", false))
	for _, want := range []string{
		"MM:SS +1 ~1: /p/a_test.dart: later\n",
		"hello\n",
		"MM:SS +1 ~1 -1: /p/a_test.dart: bad [E]\n  Expected: <3>\n    Actual: <2>\n  package:test expect\n  t.dart 5:3 main.<fn>\n",
		"MM:SS +1 ~1 -1: Some tests failed.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "All tests passed") || strings.Contains(got, "Skip:") || strings.Contains(got, "Failing tests:") {
		t.Errorf("compact reporter printed an incorrect message:\n%s", got)
	}
}

func TestLiveCompactSkippedOnlyAndNoTests(t *testing.T) {
	got := liveOutput(t, liveSuite, liveLoad, liveLoadD, liveGroup,
		liveTestStart(3, "s"), liveTestDone(3, "success", true))
	if !strings.HasSuffix(got, "MM:SS +0 ~1: All tests skipped.\n") {
		t.Errorf("got:\n%s", got)
	}
	got = liveOutput(t, liveSuite, liveLoad, liveLoadD, liveGroup,
		liveTestStart(3, "a"), liveTestDone(3, "success", false),
		liveTestStart(4, "s"), liveTestDone(4, "success", true))
	if !strings.HasSuffix(got, "MM:SS +1 ~1: 1 skipped test.\nMM:SS +1 ~1: All other tests passed!\n") {
		t.Errorf("got:\n%s", got)
	}
	var out strings.Builder
	l := newLiveReporter(&out, "compact", true, "", nil)
	l.Finish(&Report{})
	if out.String() != "No tests ran.\n" {
		t.Errorf("empty run printed %q", out.String())
	}
}

func TestLiveFailureSummaryListsFourThenCount(t *testing.T) {
	var out strings.Builder
	var fails []TestResult
	for _, n := range []string{"e", "d", "c", "b", "a", "f"} {
		fails = append(fails, TestResult{File: "/p/x_test.dart", Name: n, Result: "failure"})
	}
	writeFailureSummary(&out, fails)
	want := "\nFailing tests:\n  /p/x_test.dart: a\n  /p/x_test.dart: b\n  /p/x_test.dart: c\n  /p/x_test.dart: d\n  ... and 2 more\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestLiveShowsFailureOfCrashedTesterFromResults(t *testing.T) {
	var out strings.Builder
	l := newLiveReporter(&out, "expanded", true, "", nil)
	l.Finish(&Report{Crashed: 1, Results: []TestResult{
		{File: "/p/a_test.dart", Name: "(tester crashed)", Result: "error", Errors: []TestError{{Message: "boom"}}},
	}})
	got := clock.ReplaceAllString(out.String(), "MM:SS ")
	if !strings.Contains(got, "/p/a_test.dart: (tester crashed) [E]\n  boom\n") || !strings.Contains(got, "Some tests failed.") {
		t.Fatalf("got:\n%s", got)
	}
}

func TestTruncateTextKeepsFirstAndLastWords(t *testing.T) {
	text := "one two three four five six seven eight nine ten"
	if got := truncateText(text, 40); got != "one ... five six seven eight nine ten" {
		t.Fatalf("got %q", got)
	}
	if got := truncateText(text, 200); got != text {
		t.Fatalf("got %q", got)
	}
}

func TestLiveLateErrorDoesNotSubtractHiddenPass(t *testing.T) {
	for _, reporter := range []string{"compact", "expanded"} {
		t.Run(reporter, func(t *testing.T) {
			var out strings.Builder
			l := newLiveReporter(&out, reporter, true, "", nil)
			defer l.stop()
			for _, line := range []string{liveSuite, liveLoad, liveLoadD,
				`{"type":"error","testID":1,"error":"late load error"}`} {
				l.Feed(0, []byte(line))
			}
			if l.passed != 0 || l.failed != 1 || strings.Contains(out.String(), "+-1") {
				t.Fatalf("hidden pass subtracted: passed=%d failed=%d output=%q", l.passed, l.failed, out.String())
			}
		})
	}
}

func TestLiveExpandedOutputDoesNotUseGitHubGroups(t *testing.T) {
	for _, reporter := range []string{"", "expanded"} {
		t.Run(reporter, func(t *testing.T) {
			var out strings.Builder
			l := newLiveReporter(&out, reporter, false, "", nil)
			st := NewShardState()
			for _, line := range []string{liveSuite, liveLoad, liveLoadD,
				liveTestStart(3, "prints"),
				`{"type":"print","testID":3,"message":"hello"}`,
				liveTestDone(3, "success", false)} {
				l.Feed(0, []byte(line))
				st.Feed([]byte(line))
			}
			l.Finish(&Report{Results: st.Results(nil)})
			want := "MM:SS +0: loading /p/a_test.dart\nMM:SS +0: prints\nhello\nMM:SS +1: All tests passed!\n"
			if got := clock.ReplaceAllString(out.String(), "MM:SS "); got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestLiveReporterExplicitColorOption(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	yes, no := true, false

	var forcedOn strings.Builder
	lOn := newLiveReporter(&forcedOn, "expanded", false, "", &yes)
	lOn.Finish(&Report{Results: []TestResult{{Result: "success"}}})
	if !strings.Contains(forcedOn.String(), "\x1b[32m+1\x1b[0m") {
		t.Fatalf("explicit Color=true did not emit ANSI colors: %q", forcedOn.String())
	}

	var forcedOff strings.Builder
	lOff := newLiveReporter(&forcedOff, "expanded", false, "", &no)
	lOff.Finish(&Report{Results: []TestResult{{Result: "success"}}})
	if strings.Contains(forcedOff.String(), "\x1b[") {
		t.Fatalf("explicit Color=false emitted ANSI colors: %q", forcedOff.String())
	}
}

func TestExpandedFailureSummaryAndColorsOlderTestCore(t *testing.T) {
	defer sdkver.Set("3.14.4")
	rep := &Report{Results: []TestResult{{File: "test/a_test.dart", Name: "boom", Result: "failure"}}}

	sdkver.Set("3.11.1")
	var out311 strings.Builder
	newLiveReporter(&out311, "expanded", false, "", nil).Finish(rep)
	if strings.Contains(out311.String(), "Failing tests:") {
		t.Fatalf("3.11.1 (test_core 0.6.16) must not print Failing tests summary: %q", out311.String())
	}

	sdkver.Set("3.12.2")
	var out312 strings.Builder
	newLiveReporter(&out312, "expanded", false, "", nil).Finish(rep)
	if !strings.Contains(out312.String(), "Failing tests:\n  test/a_test.dart: boom\n") {
		t.Fatalf("3.12.2 (test_core 0.6.17) must print Failing tests summary: %q", out312.String())
	}

	if prev, ok := os.LookupEnv("NO_COLOR"); ok {
		os.Unsetenv("NO_COLOR")
		t.Cleanup(func() { os.Setenv("NO_COLOR", prev) })
	}
	t.Setenv("TERM", "xterm")
	t.Setenv("CLICOLOR", "1")
	t.Setenv("FORCE_COLOR", "1")
	var buf strings.Builder
	sdkver.Set("3.12.2")
	if useTerminalColors(&buf) {
		t.Fatal("3.12.2 (test_core 0.6.17) must ignore FORCE_COLOR on non-TTY")
	}
	sdkver.Set("3.13.7")
	if !useTerminalColors(&buf) {
		t.Fatal("3.13.7 (test_core 0.6.18) must honor FORCE_COLOR")
	}
}
