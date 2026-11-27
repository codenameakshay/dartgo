package testrunner

import (
	"bufio"
	"encoding/json"
	"io"
	"sort"
	"sync"
)

type rawEvent struct {
	Type  string `json:"type"`
	Time  int64  `json:"time"`
	Suite *struct {
		ID   int    `json:"id"`
		Path string `json:"path"`
	} `json:"suite"`
	Test *struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		SuiteID int    `json:"suiteID"`
	} `json:"test"`
	Group *struct {
		SuiteID   int  `json:"suiteID"`
		ParentID  *int `json:"parentID"`
		TestCount int  `json:"testCount"`
	} `json:"group"`
	TestID     int    `json:"testID"`
	Result     string `json:"result"`
	Skipped    bool   `json:"skipped"`
	Hidden     bool   `json:"hidden"`
	Error      string `json:"error"`
	StackTrace string `json:"stackTrace"`
	IsFailure  bool   `json:"isFailure"`
	Message    string `json:"message"`
	Success    *bool  `json:"success"`
}

// TestError is one error event attached to a test.
type TestError struct {
	Message string
	Stack   string
	Failure bool
}

// TestResult is the outcome of one test, hidden ones (loading, setUpAll)
// included.
type TestResult struct {
	File    string
	Name    string
	Result  string
	Skipped bool
	Hidden  bool
	Errors  []TestError
	Prints  []string
}

// Failed reports whether the test did not succeed.
func (t TestResult) Failed() bool { return t.Result != "success" }

type suiteState struct {
	path      string
	startMs   int64
	lastMs    int64
	testCount int
	hasGroup  bool
	loaded    bool
	loadFail  bool
	done      int
}

func (s *suiteState) complete() bool {
	if s.loadFail {
		return true
	}
	return s.loaded && s.hasGroup && s.done >= s.testCount
}

// ShardState folds one tester's package:test JSON events.
type ShardState struct {
	mu       sync.Mutex
	suites   map[int]*suiteState
	tests    map[int]*TestResult
	testSuit map[int]int
	order    []int
	finished bool
	success  bool
}

// NewShardState returns an empty state.
func NewShardState() *ShardState {
	return &ShardState{suites: map[int]*suiteState{}, tests: map[int]*TestResult{}, testSuit: map[int]int{}}
}

// Feed folds one JSON line. Lines that are not events are ignored.
func (s *ShardState) Feed(line []byte) {
	var e rawEvent
	if json.Unmarshal(line, &e) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch e.Type {
	case "suite":
		if e.Suite != nil {
			s.suites[e.Suite.ID] = &suiteState{path: e.Suite.Path, startMs: e.Time, lastMs: e.Time}
		}
	case "group":
		if e.Group != nil && e.Group.ParentID == nil {
			if st := s.suites[e.Group.SuiteID]; st != nil {
				st.hasGroup = true
				st.testCount = e.Group.TestCount
			}
		}
	case "testStart":
		if e.Test == nil {
			return
		}
		st := s.suites[e.Test.SuiteID]
		file := ""
		if st != nil {
			file = st.path
		}
		s.tests[e.Test.ID] = &TestResult{File: file, Name: e.Test.Name}
		s.testSuit[e.Test.ID] = e.Test.SuiteID
		s.order = append(s.order, e.Test.ID)
	case "print":
		if t := s.tests[e.TestID]; t != nil {
			t.Prints = append(t.Prints, e.Message)
		}
	case "error":
		if t := s.tests[e.TestID]; t != nil {
			t.Errors = append(t.Errors, TestError{Message: e.Error, Stack: e.StackTrace, Failure: e.IsFailure})
		}
	case "testDone":
		t := s.tests[e.TestID]
		if t == nil {
			return
		}
		t.Result, t.Skipped, t.Hidden = e.Result, e.Skipped, e.Hidden
		if st := s.suites[s.testSuit[e.TestID]]; st != nil {
			st.lastMs = e.Time
			if e.Hidden {
				if len(t.Name) > 8 && t.Name[:8] == "loading " {
					st.loaded = true
					st.loadFail = e.Result != "success"
				}
			} else {
				st.done++
			}
		}
	case "done":
		s.finished = true
		s.success = e.Success != nil && *e.Success
	}
}

// ReadEvents feeds every line of r.
func (s *ShardState) ReadEvents(r io.Reader) error {
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			s.Feed(line)
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// Finished reports whether the tester emitted its final done event.
func (s *ShardState) Finished() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finished
}

// CompleteFiles returns the suites whose every test finished, with their
// elapsed seconds, keyed by path.
func (s *ShardState) CompleteFiles() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]float64{}
	for _, st := range s.suites {
		if st.complete() {
			out[st.path] = float64(st.lastMs-st.startMs) / 1000
		}
	}
	return out
}

// Results returns the results of tests in the given files; nil keeps all.
func (s *ShardState) Results(files map[string]float64) []TestResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []TestResult
	for _, id := range s.order {
		t := s.tests[id]
		if t.Result == "" {
			t.Result = "error"
			t.Errors = append(t.Errors, TestError{Message: "test did not finish"})
		}
		if _, ok := files[t.File]; files != nil && !ok {
			continue
		}
		out = append(out, *t)
	}
	return out
}

// Counts is a live tally of finished tests.
type Counts struct {
	Passed, Failed, Skipped, Files int
}

// Counts tallies finished tests and complete files.
func (s *ShardState) Counts() Counts {
	s.mu.Lock()
	defer s.mu.Unlock()
	var c Counts
	for _, t := range s.tests {
		switch {
		case t.Result == "":
		case t.Failed():
			c.Failed++
		case t.Hidden:
		case t.Skipped:
			c.Skipped++
		default:
			c.Passed++
		}
	}
	for _, st := range s.suites {
		if st.complete() {
			c.Files++
		}
	}
	return c
}

// Normalize lists "file<TAB>name<TAB>result<TAB>skipped" for every non-hidden
// test, sorted, so two runs compare as multisets.
func Normalize(results []TestResult) []string {
	var out []string
	for _, t := range results {
		if t.Hidden {
			continue
		}
		sk := "false"
		if t.Skipped {
			sk = "true"
		}
		out = append(out, t.File+"\t"+t.Name+"\t"+t.Result+"\t"+sk)
	}
	sort.Strings(out)
	return out
}
