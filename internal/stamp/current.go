package stamp

import (
	"sync"
	"time"
)

// State is the metadata of an existing file or directory, for a process that keeps what
// it read. Two equal states of a path mean the same content if the first was Settled.
type State struct{ s state }

// Current is the state of path as it is now, with links followed. ok is false when path
// does not exist, or when its filesystem does not keep reliable times.
func Current(path string) (st State, ok bool) {
	s, ok := statPath(path)
	if !ok || s == (state{}) {
		return State{}, false
	}
	reliable, known := reliableDevs.Load(s.dev)
	if !known {
		reliable = reliableFS(path)
		reliableDevs.Store(s.dev, reliable)
	}
	return State{s}, reliable.(bool)
}

var reliableDevs sync.Map // device number -> bool

// Settled says whether a write after read, the time just before the file was read, is
// sure to change st.
func (st State) Settled(read time.Time) bool {
	return !racy(st.s.mtime, read.UnixNano()) && !racy(st.s.ctime, read.UnixNano())
}
