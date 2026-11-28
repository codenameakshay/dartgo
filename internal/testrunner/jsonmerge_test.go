package testrunner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func streamEvents(path string, name string, result string) []string {
	return []string{
		`{"protocolVersion":"0.1.1","runnerVersion":"1.0","pid":1,"type":"start","time":0}`,
		`{"suite":{"id":0,"platform":"vm","path":"` + path + `"},"type":"suite","time":1}`,
		`{"test":{"id":1,"name":"loading ` + path + `","suiteID":0,"groupIDs":[],"metadata":{"skip":false,"skipReason":null}},"type":"testStart","time":2}`,
		`{"testID":1,"result":"success","skipped":false,"hidden":true,"type":"testDone","time":3}`,
		`{"group":{"id":2,"suiteID":0,"parentID":null,"name":"","metadata":{"skip":false,"skipReason":null},"testCount":1},"type":"group","time":4}`,
		`{"test":{"id":3,"name":"` + name + `","suiteID":0,"groupIDs":[2],"metadata":{"skip":false,"skipReason":null}},"type":"testStart","time":5}`,
		`{"testID":3,"messageType":"print","message":"hi","type":"print","time":6}`,
		`{"testID":3,"result":"` + result + `","skipped":false,"hidden":false,"type":"testDone","time":7}`,
		`{"success":true,"type":"done","time":8}`,
	}
}

func TestJSONMergerRebasesIdsAndKeepsOneDone(t *testing.T) {
	var out bytes.Buffer
	m := NewJSONMerger(&out)
	var states []*ShardState
	for i, side := range []struct{ path, name, result string }{{"/p/a_test.dart", "alpha", "success"}, {"/p/b_test.dart", "beta", "failure"}} {
		st, stream := NewShardState(), m.Stream(int64(i)*1000)
		for _, l := range streamEvents(side.path, side.name, side.result) {
			st.Feed([]byte(l))
			stream.Feed([]byte(l))
		}
		stream.Flush(st.CompleteFiles())
		states = append(states, st)
	}
	m.Finish(false, 9)
	merged := NewShardState()
	if err := merged.ReadEventsStrict(strings.NewReader(out.String())); err != nil {
		t.Fatalf("merged stream is not a valid event stream: %v\n%s", err, out.String())
	}
	got := strings.Join(Normalize(merged.Results(nil)), "|")
	want := "/p/a_test.dart\talpha\tsuccess\tfalse|/p/b_test.dart\tbeta\tfailure\tfalse"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if n := strings.Count(out.String(), `"type":"start"`); n != 1 {
		t.Fatalf("want one start event, got %d", n)
	}
	if !strings.Contains(out.String(), fmt.Sprintf(`"pid":%d,`, os.Getpid())) {
		t.Fatalf("start reports a tester PID, not the runner PID: %s", out.String())
	}
	if n := strings.Count(out.String(), `"type":"done"`); n != 1 || !strings.Contains(out.String(), `"success":false,"time":9,"type":"done"`) {
		t.Fatalf("want one failing done event:\n%s", out.String())
	}
	if !strings.Contains(out.String(), `"count":2,"time":9,"type":"allSuites"`) {
		t.Fatalf("allSuites should count both suites:\n%s", out.String())
	}
	if !strings.Contains(out.String(), `"time":1005`) {
		t.Fatalf("second tester's times should be shifted by its start offset:\n%s", out.String())
	}
}

func TestJSONMergerKeepsLateErrorsForFlushedSuites(t *testing.T) {
	var out bytes.Buffer
	m := NewJSONMerger(&out)
	s := m.Stream(0)
	path := "/p/a_test.dart"
	for _, line := range streamEvents(path, "async test", "success") {
		s.Feed([]byte(line))
	}
	s.Flush(map[string]float64{path: 0})
	s.Feed([]byte(`{"type":"error","testID":3,"isFailure":false,"error":"late failure","time":9}`))
	if err := m.Finish(false, 10); err != nil {
		t.Fatal(err)
	}
	merged := NewShardState()
	if err := merged.ReadEventsStrict(strings.NewReader(out.String())); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(Normalize(merged.Results(nil)), ""); got != path+"\tasync test\terror\tfalse" {
		t.Fatalf("late failure was lost: %q\n%s", got, out.String())
	}
}

type shortJSONWriter struct{}

func (shortJSONWriter) Write([]byte) (int, error) { return 0, nil }

func TestJSONMergerReportsWriteFailure(t *testing.T) {
	m := NewJSONMerger(shortJSONWriter{})
	if err := m.Finish(true, 0); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("JSON write failure was lost: %v", err)
	}
}

func TestJSONMergerDropsSuitesThatNeverCompleted(t *testing.T) {
	var out bytes.Buffer
	m := NewJSONMerger(&out)
	st, stream := NewShardState(), m.Stream(0)
	lines := streamEvents("/p/a_test.dart", "alpha", "success")
	for _, l := range lines[:7] {
		st.Feed([]byte(l))
		stream.Feed([]byte(l))
	}
	stream.Flush(st.CompleteFiles())
	m.Finish(true, 1)
	if strings.Contains(out.String(), "alpha") {
		t.Fatalf("a suite that did not finish must not appear:\n%s", out.String())
	}
}
