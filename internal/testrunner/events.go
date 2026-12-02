package testrunner

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
)

type sourceLocation struct {
	URL    string `json:"url"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type rawEvent struct {
	Type  string `json:"type"`
	Time  int64  `json:"time"`
	Suite *struct {
		ID   int    `json:"id"`
		Path string `json:"path"`
	} `json:"suite"`
	Test *struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		SuiteID  int    `json:"suiteID"`
		GroupIDs []int  `json:"groupIDs"`
		Metadata struct {
			Skip bool `json:"skip"`
		} `json:"metadata"`
		sourceLocation
	} `json:"test"`
	Group *struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		SuiteID   int    `json:"suiteID"`
		ParentID  *int   `json:"parentID"`
		TestCount int    `json:"testCount"`
	} `json:"group"`
	TestID      int    `json:"testID"`
	Result      string `json:"result"`
	Skipped     bool   `json:"skipped"`
	Hidden      bool   `json:"hidden"`
	Error       string `json:"error"`
	StackTrace  string `json:"stackTrace"`
	IsFailure   bool   `json:"isFailure"`
	Message     string `json:"message"`
	MessageType string `json:"messageType"`
	Success     *bool  `json:"success"`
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

	source    sourceLocation
	ordinal   int
	synthetic bool

	// The engine retains skipped membership even if a later error also adds
	// the test to failed. observed() normalizes Result for other consumers.
	skippedAtCompletion  bool
	errorAfterCompletion bool
}

type resultKey struct {
	file, name string
	source     sourceLocation
	ordinal    int
}

func (t TestResult) key() resultKey {
	return resultKey{t.File, t.Name, t.source, t.ordinal}
}

// Failed reports whether the test did not succeed.
func (t TestResult) Failed() bool { return t.Result != "success" }

// An error can arrive after testDone, or just before the reporter stops.
func (t TestResult) observed() TestResult {
	for _, err := range t.Errors {
		if !err.Failure {
			t.Result, t.Skipped = "error", false
			break
		}
		if t.Result != "error" {
			t.Result, t.Skipped = "failure", false
		}
	}
	return t
}

type suiteState struct {
	path            string
	startMs         int64
	lastMs          int64
	testCount       int
	hasGroup        bool
	loaded          bool
	loadFail        bool
	blocked         bool
	done            int
	failedCallbacks int
	started         int
	finished        int
}

func (s *suiteState) complete(terminal, success bool) bool {
	if s.finished != s.started {
		return false
	}
	if s.loadFail {
		return true
	}
	if !s.loaded {
		return false
	}
	if !s.hasGroup {
		return terminal
	}
	// Failed callbacks can be visible even though the group count excludes
	// them. Only trust the terminal event to resolve a deficit from blocked
	// tests or a user test with a callback name.
	return s.done >= s.testCount ||
		(terminal && !success && (s.blocked || s.done+s.failedCallbacks >= s.testCount))
}

func callbackName(name, callback string) bool {
	return name == callback || strings.HasSuffix(name, " "+callback)
}

// ShardState folds one tester's package:test JSON events.
type ShardState struct {
	mu         sync.Mutex
	suites     map[int]*suiteState
	tests      map[int]*TestResult
	testSuit   map[int]int
	ordinals   map[resultKey]int
	order      []int
	finished   bool
	success    bool
	conflicted bool
}

// NewShardState returns an empty state.
func NewShardState() *ShardState {
	return &ShardState{
		suites: map[int]*suiteState{}, tests: map[int]*TestResult{}, testSuit: map[int]int{},
		ordinals: map[resultKey]int{},
	}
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
			if st := s.suites[e.Suite.ID]; st == nil {
				s.suites[e.Suite.ID] = &suiteState{path: e.Suite.Path, startMs: e.Time, lastMs: e.Time}
			} else if st.path != e.Suite.Path {
				s.conflicted = true
			}
		}
	case "group":
		if e.Group != nil && e.Group.ParentID == nil {
			if st := s.suites[e.Group.SuiteID]; st != nil {
				if st.hasGroup && st.testCount != e.Group.TestCount {
					s.conflicted = true
				} else {
					st.hasGroup = true
					st.testCount = e.Group.TestCount
				}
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
		if existing := s.tests[e.Test.ID]; existing != nil {
			if existing.Name != e.Test.Name || existing.source != e.Test.sourceLocation || s.testSuit[e.Test.ID] != e.Test.SuiteID {
				s.conflicted = true
			}
			return
		}
		result := &TestResult{File: file, Name: e.Test.Name, source: e.Test.sourceLocation}
		// Count all starts, including passes that will not be kept after a crash.
		key := result.key()
		result.ordinal = s.ordinals[key]
		s.ordinals[key]++
		s.tests[e.Test.ID] = result
		s.testSuit[e.Test.ID] = e.Test.SuiteID
		s.order = append(s.order, e.Test.ID)
		if st := s.suites[e.Test.SuiteID]; st != nil {
			st.started++
		}
	case "print":
		if t := s.tests[e.TestID]; t != nil {
			t.Prints = append(t.Prints, e.Message)
		}
	case "error":
		if t := s.tests[e.TestID]; t != nil {
			t.errorAfterCompletion = t.errorAfterCompletion || t.Result != ""
			t.Errors = append(t.Errors, TestError{Message: e.Error, Stack: e.StackTrace, Failure: e.IsFailure})
		}
	case "testDone":
		t := s.tests[e.TestID]
		if t == nil || (e.Result != "success" && e.Result != "failure" && e.Result != "error") {
			return
		}
		if t.Result != "" {
			if t.Result != e.Result || t.Skipped != e.Skipped || t.Hidden != e.Hidden {
				s.conflicted = true
				if e.Result == "error" || (e.Result == "failure" && t.Result == "success") {
					t.Result, t.Skipped, t.Hidden = e.Result, e.Skipped, e.Hidden
				}
			}
			return
		}
		t.Result, t.Skipped, t.Hidden = e.Result, e.Skipped, e.Hidden
		t.skippedAtCompletion = e.Skipped
		if st := s.suites[s.testSuit[e.TestID]]; st != nil {
			st.lastMs = e.Time
			st.finished++
			if !st.loaded && !st.loadFail && !st.hasGroup && t.Name == "loading "+st.path {
				st.loaded = e.Result == "success"
				st.loadFail = e.Result != "success"
			} else {
				setup := t.Failed() && callbackName(t.Name, "(setUpAll)")
				if setup {
					st.blocked = true
				}
				if !t.Hidden {
					if setup || (t.Failed() && callbackName(t.Name, "(tearDownAll)")) {
						st.failedCallbacks++
					} else {
						st.done++
					}
				}
			}
		}
	case "done":
		success := e.Success != nil && *e.Success
		if e.Success == nil || (s.finished && s.success != success) {
			s.conflicted = true
		}
		s.success = success && (!s.finished || s.success)
		s.finished = true
	}
}

// SawSuite reports whether any event named a suite at path. A file that a tag
// filter removes whole produces none.
func (s *ShardState) SawSuite(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.suites {
		if st.path == path {
			return true
		}
	}
	return false
}

func (s *ShardState) SawAnySuite() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.suites) > 0
}

// SuccessfulTerminal reports whether whether package:test emitted done:true.
func (s *ShardState) SuccessfulTerminal() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finished && s.success
}

func (s *ShardState) conflictingEvents() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conflicted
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

// ReadEventsStrict validates a complete package:test JSONL stream. It is used
// by the normalizer, where accepting a truncated or malformed baseline would
// make parity results misleading.
func (s *ShardState) ReadEventsStrict(r io.Reader) error {
	br := bufio.NewReaderSize(r, 1<<20)
	lineNo := 0
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			lineNo++
			if line[len(line)-1] != '\n' {
				return fmt.Errorf("events line %d is truncated", lineNo)
			}
			line = line[:len(line)-1]
			var event rawEvent
			if json.Unmarshal(line, &event) != nil || event.Type == "" {
				return fmt.Errorf("events line %d is not a valid package:test event", lineNo)
			}
			if s.Finished() {
				return fmt.Errorf("events line %d follows terminal done event", lineNo)
			}
			s.Feed(line)
			if s.conflictingEvents() {
				return fmt.Errorf("conflicting event on events line %d", lineNo)
			}
		}
		if err != nil {
			if err != io.EOF {
				return err
			}
			break
		}
	}
	if !s.Finished() {
		return fmt.Errorf("events stream has no terminal done event")
	}
	return nil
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
		if st.complete(s.finished, s.success) {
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
		t := s.tests[id].observed()
		if _, ok := files[t.File]; files != nil && !ok {
			continue
		}
		if len(t.Errors) > 0 {
			t.Errors = append([]TestError(nil), t.Errors...)
		}
		if len(t.Prints) > 0 {
			t.Prints = append([]string(nil), t.Prints...)
		}
		if t.Result == "" {
			t.Result = "error"
			t.synthetic = true
			t.Errors = append(t.Errors, TestError{Message: "test did not finish"})
		}
		out = append(out, t)
	}
	return out
}

// ObservedFailures keeps reported failures, even if the tester crashed before
// testDone. It does not count unfinished tests with no reported error.
func (s *ShardState) ObservedFailures(files map[string]float64) []TestResult {
	return s.observedResults(files, true)
}

func (s *ShardState) observedResults(files map[string]float64, failuresOnly bool) []TestResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []TestResult
	for _, id := range s.order {
		t := s.tests[id].observed()
		if _, ok := files[t.File]; ok && t.Result != "" && (!failuresOnly || t.Failed()) {
			if len(t.Errors) > 0 {
				t.Errors = append([]TestError(nil), t.Errors...)
			}
			if len(t.Prints) > 0 {
				t.Prints = append([]string(nil), t.Prints...)
			}
			out = append(out, t)
		}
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
		case t.observed().Failed():
			c.Failed++
		case t.Hidden:
		case t.Skipped:
			c.Skipped++
		default:
			c.Passed++
		}
	}
	for _, st := range s.suites {
		if st.complete(s.finished, s.success) {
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
		if t.Hidden && !t.Failed() {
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
