package link

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestLinkSlotsServeHighestRankFirst(t *testing.T) {
	s := &linkSlots{free: 1}
	s.acquire(0)
	got := make(chan int, 2)
	for _, rank := range []int{1, 5} {
		go func() { s.acquire(rank); got <- rank }()
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		s.mu.Lock()
		n := len(s.waits)
		s.mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiters never queued")
		}
	}
	s.release(0)
	if r := <-got; r != 5 {
		t.Fatalf("first slot went to rank %d, want 5", r)
	}
	s.release(5)
	if r := <-got; r != 1 {
		t.Fatalf("second slot went to rank %d, want 1", r)
	}
}

func TestLinkSlotsCycleTakesOverParseSlot(t *testing.T) {
	s := &linkSlots{free: 1}
	s.acquire(-1) // parse-ahead holds the only slot
	s.acquire(3)  // a ready cycle must not wait for it
	s.release(-1) // the parse ends; its slot is the cycle's now
	if s.free != 0 || s.parsing != 0 || s.taken != 0 {
		t.Fatalf("free=%d parsing=%d taken=%d after the parse ended, want all 0", s.free, s.parsing, s.taken)
	}
	parsed := make(chan struct{})
	go func() { s.acquire(-1); close(parsed) }()
	select {
	case <-parsed:
		t.Fatal("parse-ahead got a slot a cycle holds")
	case <-time.After(20 * time.Millisecond):
	}
	s.release(3)
	<-parsed
	if s.parsing != 1 {
		t.Fatalf("parsing=%d after handing the slot to parse-ahead, want 1", s.parsing)
	}
}

func TestLinkSlotsParallelRunsEachIndexOnceAndRaisesPanics(t *testing.T) {
	s := &linkSlots{free: 3}
	s.acquire(1) // the cycle's own slot
	var seen [50]atomic.Int32
	s.parallel(1, len(seen), func(i int) { seen[i].Add(1) })
	for i := range seen {
		if n := seen[i].Load(); n != 1 {
			t.Fatalf("index %d ran %d times, want 1", i, n)
		}
	}
	if s.free != 2 || len(s.waits) != 0 {
		t.Fatalf("free=%d waits=%d after parallel, want 2 and 0", s.free, len(s.waits))
	}
	defer func() {
		if r := recover(); r != "boom" {
			t.Fatalf("recovered %v, want boom", r)
		}
		if s.free != 2 || len(s.waits) != 0 {
			t.Fatalf("free=%d waits=%d after a panic, want 2 and 0", s.free, len(s.waits))
		}
	}()
	s.parallel(1, 8, func(i int) {
		if i == 5 {
			panic("boom")
		}
	})
}
