// Package filestamp lets a long-lived process keep what it read from a file or directory
// and check with one stat that it is still current.
package filestamp

import (
	"sync"
	"time"
)

// stamp identifies one version of a file. ctime changes with every write, rename and
// permission change, and programs cannot set it back.
type stamp struct {
	dev, ino     uint64
	size         int64
	mtime, ctime int64 // nanoseconds
	mode         uint32
}

// racyMargin is how much older than the read both times must be. Kernel timestamps are
// coarse, so a file written twice in one tick keeps its stamp. Same as `dartgo format`.
const racyMargin = int64(20 * time.Millisecond)

// settled says whether a later write is sure to change s, for a file read after read.
func (s stamp) settled(read time.Time) bool {
	margin := racyMargin
	if s.mtime%int64(time.Second) == 0 || s.ctime%int64(time.Second) == 0 {
		margin = int64(time.Second) // a file system that keeps whole seconds
	}
	before := read.UnixNano() - margin
	return s.mtime < before && s.ctime < before
}

// Memo keeps one value per path. The zero Memo is empty and ready to use, and a nil Memo
// keeps nothing.
type Memo[T any] struct{ entries sync.Map }

type entry[T any] struct {
	stamp stamp
	value T
}

// Get returns the value kept for path when the file did not change since, and otherwise
// what read returns. read says whether the stat of path covers all that it read. What it
// returns is kept only if it does, on a local file system, and only if the file was
// last changed safely before the read.
func (m *Memo[T]) Get(path string, read func() (value T, keep bool)) T {
	if m == nil {
		v, _ := read()
		return v
	}
	now := time.Now()
	st, ok := statPath(path)
	if ok {
		if e, found := m.entries.Load(path); found && e.(*entry[T]).stamp == st {
			return e.(*entry[T]).value
		}
	}
	v, keep := read()
	if ok && keep && st.settled(now) {
		// A change during the read leaves a stamp that differs from st.
		m.entries.Store(path, &entry[T]{st, v})
	} else {
		m.entries.Delete(path)
	}
	return v
}
