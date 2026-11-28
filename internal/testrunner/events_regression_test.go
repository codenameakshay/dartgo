package testrunner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDuplicateDoneDoesNotCompleteUnfinishedSuite(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t1Aok)
	if got := s.CompleteFiles(); len(got) != 0 {
		t.Fatalf("duplicate testDone counted twice and completed the suite: %v", got)
	}
	feed(s, t2A, t2Afail)
	if got := s.CompleteFiles(); len(got) != 1 {
		t.Fatalf("suite did not complete after its second distinct test: %v", got)
	}
	if c := s.Counts(); c.Passed != 1 || c.Failed != 1 || c.Files != 1 {
		t.Fatalf("duplicate testDone changed totals: %+v", c)
	}
}

func TestReporterErrorsSurviveWithoutAnotherTestDone(t *testing.T) {
	s := NewShardState()
	lateError := `{"testID":3,"error":"late exception","isFailure":false,"type":"error","time":32}`
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A, lateError, errA)
	if c := s.Counts(); c.Passed != 0 || c.Failed != 1 {
		t.Fatalf("late error did not update the completed test: %+v", c)
	}
	failures := s.ObservedFailures(pathSet([]string{"/p/a_test.dart"}))
	if len(failures) != 2 || failures[0].Result != "error" || failures[1].Result != "failure" {
		t.Fatalf("retry lost errors reported after or without testDone: %+v", failures)
	}
}

func TestDuplicateTestStartDoesNotDuplicateResult(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1A, t1Aok)
	if got := len(Normalize(s.Results(nil))); got != 1 {
		t.Fatalf("one test ID produced %d results after duplicate testStart", got)
	}
	if c := s.Counts(); c.Passed != 1 {
		t.Fatalf("duplicate testStart changed totals: %+v", c)
	}
}

func TestDuplicateSuiteDoesNotResetFinishedTests(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A, t2Afail, suiteA)
	if c := s.Counts(); c.Passed != 1 || c.Failed != 1 || c.Files != 1 {
		t.Fatalf("duplicate suite event reset accounting: %+v", c)
	}
}

func TestHiddenSetupAndTeardownDoNotAffectVisibleTestAccounting(t *testing.T) {
	s := NewShardState()
	oneTestGroup := `{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":1},"type":"group","time":21}`
	setupStart := `{"test":{"id":10,"name":"setUpAll","suiteID":0},"type":"testStart","time":11}`
	setupDone := `{"testID":10,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":12}`
	teardownStart := `{"test":{"id":11,"name":"tearDownAll","suiteID":0},"type":"testStart","time":31}`
	teardownDone := `{"testID":11,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":32}`
	feed(s, suiteA, loadA, loadAok, oneTestGroup, setupStart, setupDone, t1A, t1Aok, teardownStart, teardownDone)
	if got := len(s.CompleteFiles()); got != 1 {
		t.Fatalf("hidden setup/teardown changed one-test suite completion: %v", s.CompleteFiles())
	}
	if c := s.Counts(); c.Passed != 1 || c.Skipped != 0 || c.Failed != 0 {
		t.Fatalf("hidden setup/teardown counted as user tests: %+v", c)
	}
}

func TestFailedSetupCanBlockMultipleTests(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA,
		`{"test":{"id":10,"name":"nested (setUpAll)","suiteID":0},"type":"testStart","time":22}`,
		`{"testID":10,"result":"error","skipped":false,"hidden":false,"type":"testDone","time":23}`)
	if got := s.CompleteFiles(); len(got) != 0 {
		t.Fatalf("failed setup completed the suite before done: %v", got)
	}
	feed(s, `{"success":false,"type":"done","time":24}`)
	if got := s.CompleteFiles(); len(got) != 1 || s.Counts().Failed != 1 {
		t.Fatalf("a failed setup should block its tests but count as one failure: %v, %+v", got, s.Counts())
	}
}

func TestFailedTeardownDoesNotStandInForUnrunTests(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok,
		`{"test":{"id":10,"name":"nested (tearDownAll)","suiteID":0},"type":"testStart","time":31}`,
		`{"testID":10,"result":"error","skipped":false,"hidden":false,"type":"testDone","time":32}`)
	if got := s.CompleteFiles(); len(got) != 0 || s.Counts().Failed != 1 {
		t.Fatalf("failed teardown counted as an unrun test: %v, %+v", got, s.Counts())
	}
}

func TestSkippedTestCountsAndCompletesSuite(t *testing.T) {
	s := NewShardState()
	oneTestGroup := `{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":1},"type":"group","time":21}`
	skippedDone := `{"testID":3,"result":"success","skipped":true,"hidden":false,"type":"testDone","time":30}`
	feed(s, suiteA, loadA, loadAok, oneTestGroup, t1A, skippedDone)
	if got := len(s.CompleteFiles()); got != 1 {
		t.Fatalf("skipped test did not satisfy suite completion: %v", s.CompleteFiles())
	}
	if c := s.Counts(); c.Skipped != 1 || c.Passed != 0 || c.Failed != 0 {
		t.Fatalf("skipped test totals: %+v", c)
	}
}

func TestZeroTestSuiteCompletesOnlyAfterSuccessfulLoadAndRootGroup(t *testing.T) {
	s := NewShardState()
	zeroGroup := `{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","testCount":0},"type":"group","time":21}`
	feed(s, suiteA, loadA, loadAok, zeroGroup)
	if got := len(s.CompleteFiles()); got != 1 {
		t.Fatalf("loaded zero-test suite should complete after its root group: %v", s.CompleteFiles())
	}
	s = NewShardState()
	feed(s, suiteA, loadA, loadAok)
	if got := len(s.CompleteFiles()); got != 0 {
		t.Fatalf("suite without root group was treated as complete: %v", s.CompleteFiles())
	}
}

func TestIncompleteTestIsNotACompleteFileAndIsReportedAsFailure(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok, t2A)
	if got := len(s.CompleteFiles()); got != 0 {
		t.Fatalf("suite with unfinished test was treated as complete: %v", s.CompleteFiles())
	}
	results := s.Results(nil)
	var unfinished TestResult
	for _, result := range results {
		if result.Name == "two" {
			unfinished = result
		}
	}
	if len(results) != 3 || !unfinished.Failed() || len(unfinished.Errors) == 0 {
		t.Fatalf("unfinished test was not surfaced as a failure: %+v", results)
	}
	if c := s.Counts(); c.Failed != 0 {
		t.Fatalf("querying unfinished results mutated live counts: %+v", c)
	}
}

func TestMalformedAndUnrelatedEventsDoNotChangeAccounting(t *testing.T) {
	s := NewShardState()
	s.Feed([]byte(`{"type":"suite","suite":{"id":"bad"}}`))
	s.Feed([]byte(`not json`))
	s.Feed([]byte(`{"type":"testDone","testID":987,"result":"success"}`))
	if c := s.Counts(); c != (Counts{}) || s.Finished() {
		t.Fatalf("malformed/unmatched events changed accounting: counts=%+v finished=%v", c, s.Finished())
	}
}

func TestLoadingTestMustMatchSuitePath(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA,
		`{"test":{"id":8,"name":"loading /p/other_test.dart","suiteID":0},"type":"testStart","time":11}`,
		`{"testID":8,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":12}`)
	if got := s.CompleteFiles(); len(got) != 0 {
		t.Fatalf("unrelated test named loading was treated as this suite load: %v", got)
	}
	feed(s, loadA, loadAok, groupA, t1A, t1Aok, t2A, t2Afail,
		`{"success":false,"type":"done","time":60}`)
	if got := len(s.CompleteFiles()); got != 1 {
		t.Fatalf("suite did not complete after matching load and terminal: %v", s.CompleteFiles())
	}
}

func TestOrdinaryTestCanUseLoadingName(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok,
		`{"test":{"id":4,"name":"loading /p/a_test.dart","suiteID":0},"type":"testStart","time":31}`,
		`{"testID":4,"result":"success","skipped":false,"hidden":false,"type":"testDone","time":32}`,
		`{"success":true,"type":"done","time":33}`)
	if got := s.CompleteFiles(); len(got) != 1 || s.Counts().Passed != 2 {
		t.Fatalf("ordinary test was mistaken for the loader: %v, %+v", got, s.Counts())
	}
}

func TestTerminalDoesNotForgiveUnaccountedGroupTests(t *testing.T) {
	s := NewShardState()
	feed(s, suiteA, loadA, loadAok, groupA, t1A, t1Aok,
		`{"success":true,"type":"done","time":40}`)
	if got := s.CompleteFiles(); len(got) != 0 {
		t.Fatalf("terminal event forgave a missing group test: %v", got)
	}
}

func TestNormalizeEventsFileRequiresCompleteValidStreamAndKeepsHiddenFailures(t *testing.T) {
	terminalFailure := strings.Join([]string{
		suiteA,
		loadA,
		`{"testID":1,"result":"error","skipped":false,"hidden":true,"type":"testDone","time":20}`,
		`{"success":false,"type":"done","time":21}`,
	}, "\n") + "\n"
	path := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(path, []byte(terminalFailure), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := NormalizeEventsFile(path, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "loading /p/a_test.dart\terror\tfalse") {
		t.Fatalf("failed loading result was omitted: %q", out.String())
	}
	for _, invalid := range []string{
		"not json\n",
		suiteA + "\n" + loadA,
		suiteA + "\n" + loadA + "\n",
	} {
		if err := os.WriteFile(path, []byte(invalid), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := NormalizeEventsFile(path, &out); err == nil {
			t.Fatalf("accepted malformed or unterminated reporter stream %q", invalid)
		}
	}
}
