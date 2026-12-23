// Package filestamp lets a long-lived process keep what it read from a file or directory
// and check with one stat that it is still current.
package filestamp

import (
	"sync"
	"time"

	"github.com/codenameakshay/dartgo/internal/stamp"
)

// Memo keeps one value per path. The zero Memo is empty and ready to use, and a nil Memo
// keeps nothing.
type Memo[T any] struct{ entries sync.Map }

type entry[T any] struct {
	stamp stamp.State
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
	st, ok := stamp.Current(path)
	if ok {
		if e, found := m.entries.Load(path); found && e.(*entry[T]).stamp == st {
			return e.(*entry[T]).value
		}
	}
	v, keep := read()
	if ok && keep && st.Settled(now) {
		// A change during the read leaves a stamp that differs from st.
		m.entries.Store(path, &entry[T]{st, v})
	} else {
		m.entries.Delete(path)
	}
	return v
}
