package link

import (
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
	s.release()
	if r := <-got; r != 5 {
		t.Fatalf("first slot went to rank %d, want 5", r)
	}
	s.release()
	if r := <-got; r != 1 {
		t.Fatalf("second slot went to rank %d, want 1", r)
	}
}
