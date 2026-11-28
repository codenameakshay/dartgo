package testrunner

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync"
)

// JSONMerger folds the package:test JSON event streams of several testers
// into one stream with a single start, one id space and one done event. A
// suite's events are written together once the suite is complete, so a tester
// that dies mid-suite leaves no half suite behind.
type JSONMerger struct {
	mu      sync.Mutex
	out     []io.Writer
	header  map[string]any
	started bool
	next    int
	suites  int
	err     error
}

// NewJSONMerger returns a merger writing to every out.
func NewJSONMerger(out ...io.Writer) *JSONMerger {
	return &JSONMerger{out: out}
}

type jsonLine struct {
	Type  string `json:"type"`
	Suite *struct {
		ID   int    `json:"id"`
		Path string `json:"path"`
	} `json:"suite"`
	Group *struct {
		ID      int `json:"id"`
		SuiteID int `json:"suiteID"`
	} `json:"group"`
	Test *struct {
		ID      int `json:"id"`
		SuiteID int `json:"suiteID"`
	} `json:"test"`
	TestID  *int `json:"testID"`
	SuiteID *int `json:"suiteID"`
}

// JSONStream is one tester's side of a JSONMerger.
type JSONStream struct {
	m       *JSONMerger
	offset  int64
	suiteOf map[int]int
	path    map[int]string
	order   []int
	buf     map[int][][]byte
	emitted map[int]bool
	ids     map[int]int
}

// Stream starts a tester stream whose event times are shifted by offsetMs.
func (m *JSONMerger) Stream(offsetMs int64) *JSONStream {
	return &JSONStream{
		m: m, offset: offsetMs, suiteOf: map[int]int{}, path: map[int]string{},
		buf: map[int][][]byte{}, emitted: map[int]bool{}, ids: map[int]int{},
	}
}

// Feed takes one line of the tester's events.
func (s *JSONStream) Feed(line []byte) {
	var e jsonLine
	if json.Unmarshal(line, &e) != nil {
		return
	}
	suite := -1
	switch e.Type {
	case "start":
		s.m.mu.Lock()
		if s.m.header == nil {
			var h map[string]any
			if json.Unmarshal(line, &h) == nil {
				s.m.header = h
			}
		}
		s.m.mu.Unlock()
		return
	case "allSuites", "done":
		return
	case "suite":
		if e.Suite == nil {
			return
		}
		suite = e.Suite.ID
		s.suiteOf[suite] = suite
		s.path[suite] = e.Suite.Path
		s.order = append(s.order, suite)
	case "group":
		if e.Group == nil {
			return
		}
		suite = e.Group.SuiteID
		s.suiteOf[e.Group.ID] = suite
	case "testStart":
		if e.Test == nil {
			return
		}
		suite = e.Test.SuiteID
		s.suiteOf[e.Test.ID] = suite
	default:
		switch {
		case e.TestID != nil:
			id, ok := s.suiteOf[*e.TestID]
			if !ok {
				return
			}
			suite = id
		case e.SuiteID != nil:
			suite = *e.SuiteID
		default:
			return
		}
	}
	if _, ok := s.path[suite]; !ok {
		return
	}
	if s.emitted[suite] {
		// package:test can report asynchronous errors after testDone. The
		// suite and test IDs already exist in the merged stream.
		s.write([][]byte{line})
		return
	}
	s.buf[suite] = append(s.buf[suite], append([]byte(nil), line...))
}

// Flush writes every buffered suite whose path is in complete.
func (s *JSONStream) Flush(complete map[string]float64) {
	for _, suite := range s.order {
		if s.emitted[suite] {
			continue
		}
		if _, ok := complete[s.path[suite]]; !ok {
			continue
		}
		s.emitted[suite] = true
		s.write(s.buf[suite])
		delete(s.buf, suite)
	}
}

func (s *JSONStream) remap(id int) int {
	if v, ok := s.ids[id]; ok {
		return v
	}
	v := s.m.next
	s.m.next++
	s.ids[id] = v
	return v
}

func asInt(v any) (int, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	i, err := n.Int64()
	return int(i), err == nil
}

func (s *JSONStream) remapField(obj map[string]any, key string) {
	if id, ok := asInt(obj[key]); ok {
		obj[key] = s.remap(id)
	}
}

func (s *JSONStream) write(lines [][]byte) {
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	s.m.writeStart()
	for _, line := range lines {
		dec := json.NewDecoder(bytes.NewReader(line))
		dec.UseNumber()
		var e map[string]any
		if dec.Decode(&e) != nil {
			continue
		}
		if t, ok := asInt(e["time"]); ok {
			e["time"] = t + int(s.offset)
		}
		s.remapField(e, "testID")
		s.remapField(e, "suiteID")
		if suite, ok := e["suite"].(map[string]any); ok {
			s.remapField(suite, "id")
			s.m.suites++
		}
		if group, ok := e["group"].(map[string]any); ok {
			s.remapField(group, "id")
			s.remapField(group, "suiteID")
			s.remapField(group, "parentID")
		}
		if test, ok := e["test"].(map[string]any); ok {
			s.remapField(test, "id")
			s.remapField(test, "suiteID")
			if ids, ok := test["groupIDs"].([]any); ok {
				for i, v := range ids {
					if id, ok := asInt(v); ok {
						ids[i] = s.remap(id)
					}
				}
			}
		}
		s.m.emit(e)
	}
}

func (m *JSONMerger) writeStart() {
	if m.started {
		return
	}
	m.started = true
	h := map[string]any{"protocolVersion": "0.1.1", "runnerVersion": nil}
	for k, v := range m.header {
		h[k] = v
	}
	h["type"] = "start"
	h["time"] = 0
	h["pid"] = os.Getpid()
	m.emit(h)
}

func (m *JSONMerger) emit(e map[string]any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(e) != nil {
		return
	}
	for _, w := range m.out {
		n, err := w.Write(b.Bytes())
		if n != b.Len() && err == nil {
			err = io.ErrShortWrite
		}
		if m.err == nil {
			m.err = err
		}
	}
}

// Finish writes the allSuites and done events.
func (m *JSONMerger) Finish(success bool, elapsedMs int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeStart()
	m.emit(map[string]any{"type": "allSuites", "count": m.suites, "time": elapsedMs})
	m.emit(map[string]any{"type": "done", "success": success, "time": elapsedMs})
	return m.err
}
