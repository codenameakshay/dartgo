package link

import (
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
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
		p, _ := recover().(*parallelPanic)
		if p == nil || p.value != "boom" || !strings.Contains(p.String(), "slots_test.go") {
			t.Fatalf("recovered %v, want boom with the stack of the panic", p)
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

func TestLinkSlotsParallelRaisesThePanicOfTheLowestIndex(t *testing.T) {
	previous := runtime.GOMAXPROCS(4)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	s := &linkSlots{free: 4}
	s.acquire(1)
	started := make(chan struct{})
	defer func() {
		if p, _ := recover().(*parallelPanic); p == nil || p.value != 1 {
			t.Fatalf("recovered %v, want the panic of index 1", p)
		}
	}()
	s.parallel(1, 3, func(i int) {
		switch i {
		case 1:
			close(started)
			time.Sleep(50 * time.Millisecond)
			panic(1)
		case 2:
			<-started
			panic(2)
		}
	})
}

func TestParseAheadCountsAFileBeforeParsingIt(t *testing.T) {
	var files []*libgraph.File
	for range 4 {
		files = append(files, &libgraph.File{Size: parseAheadBudget * 3 / 4})
	}
	var parsing atomic.Int32
	release := make(chan struct{})
	p := newParseAhead(func(*libgraph.File) *ast.CompilationUnit {
		parsing.Add(1)
		<-release
		return nil
	}, []*libgraph.Cycle{{Libraries: files}}, nil)
	p.start(&linkSlots{free: 4}, 4)
	for deadline := time.Now().Add(5 * time.Second); parsing.Load() < 2; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("parse-ahead never started")
		}
	}
	time.Sleep(50 * time.Millisecond)
	if n := parsing.Load(); n != 2 {
		t.Errorf("%d files parsing at once, want 2: a third goes over the budget", n)
	}
	close(release)
	for _, f := range files {
		p.get(f)
	}
	p.finish()
	if p.held != 0 {
		t.Errorf("held = %d after every file was taken, want 0", p.held)
	}
}

func TestParseAheadReleasesPanickedAndDroppedFiles(t *testing.T) {
	broken := &libgraph.File{Size: 100}
	skipped := &libgraph.File{Size: 200}
	p := newParseAhead(func(f *libgraph.File) *ast.CompilationUnit {
		if f == broken {
			panic("bad file")
		}
		return nil
	}, []*libgraph.Cycle{{Libraries: []*libgraph.File{broken}}, {Libraries: []*libgraph.File{skipped}}}, nil)
	p.start(&linkSlots{free: 2}, 2)
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		p.mu.Lock()
		held := p.held
		p.mu.Unlock()
		if held == 300 && p.next.Load() >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("held = %d, want both files parsed ahead", held)
		}
	}
	func() {
		defer func() {
			pp, _ := recover().(*parallelPanic)
			if pp == nil || pp.value != "bad file" || !strings.Contains(string(pp.stack), "TestParseAheadReleasesPanickedAndDroppedFiles") {
				t.Errorf("get raised %v, want the parse's panic with its stack", pp)
			}
		}()
		p.get(broken)
	}()
	p.drop(&libgraph.Cycle{Libraries: []*libgraph.File{skipped}})
	p.finish()
	if p.held != 0 {
		t.Errorf("held = %d after a panicked and a dropped file, want 0", p.held)
	}
}
