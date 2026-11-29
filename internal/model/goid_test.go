package model

import (
	"runtime"
	"sync"
	"testing"
)

func TestGoroutineIDIsStablePerGoroutineAndDistinctAcrossLiveOnes(t *testing.T) {
	main := goroutineID()
	if main == 0 || goroutineID() != main {
		t.Fatalf("id changed on one goroutine: %d then %d", main, goroutineID())
	}
	const n = 32
	ids := make([]uint64, n)
	var started, release, done sync.WaitGroup
	started.Add(n)
	release.Add(1)
	done.Add(n)
	for i := range ids {
		go func() {
			defer done.Done()
			ids[i] = goroutineID()
			started.Done()
			release.Wait()
			for range 64 {
				runtime.Gosched()
				if got := goroutineID(); got != ids[i] {
					t.Errorf("goroutine %d changed id from %d to %d after yielding", i, ids[i], got)
					break
				}
			}
		}()
	}
	started.Wait()
	seen := map[uint64]bool{main: true}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("id %d is shared by two live goroutines", id)
		}
		seen[id] = true
	}
	release.Done()
	done.Wait()
}
