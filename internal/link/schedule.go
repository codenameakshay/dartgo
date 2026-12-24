package link

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// LinkProject links every cycle of the graph into one factory, at most GOMAXPROCS
// cycles at a time, each as soon as the cycles it depends on are linked. A cycle that
// panics, or depends on one that failed, adds an error and leaves the others linking;
// the result holds the libraries of the cycles that linked.
func LinkProject(g *libgraph.Graph, parse ParseFunc) (*Result, error) {
	return linkProject(nil, g, parse, nil, false)
}

// Link is LinkProject that reuses the cycles of earlier contexts and leaves its own for
// later ones.
func (s *Shared) Link(g *libgraph.Graph, parse ParseFunc) (*Result, error) {
	return linkProject(s, g, parse, nil, false)
}

// LinkForResolution links the graph before resolving the bodies of libraries in roots.
func (s *Shared) LinkForResolution(g *libgraph.Graph, parse ParseFunc, roots []*libgraph.File) (*Result, error) {
	return linkProject(s, g, parse, resolutionCycles(g, roots), false)
}

// LinkForResolutionExact is LinkForResolution that reuses only cycles linked from the
// same source, for results that depend on the offsets of what they import.
func (s *Shared) LinkForResolutionExact(g *libgraph.Graph, parse ParseFunc, roots []*libgraph.File) (*Result, error) {
	return linkProject(s, g, parse, resolutionCycles(g, roots), true)
}

func linkProject(shared *Shared, g *libgraph.Graph, parse ParseFunc, local map[*libgraph.Cycle]bool, exact bool) (*Result, error) {
	var factory *Factory
	var keys map[*libgraph.Cycle]string
	if shared != nil {
		shared.stale = false
		keys = cycleKeys(g)
		var ok bool
		if factory, local, ok = shared.factoryFor(g, keys, local, exact); !ok {
			shared, keys = nil, nil
		}
	} else {
		factory = NewFactory(g.Ctx.Declared)
	}
	contextFactory := factory
	var refs []LibraryReference
	for _, c := range g.Cycles {
		if shared != nil && local[c] {
			continue
		}
		factory.DeclareLibraries(c.Libraries)
		if shared != nil && len(local) != 0 {
			for _, lib := range c.Libraries {
				refs = append(refs, factory.root.LibraryIfExists(lib.URIString()))
			}
		}
	}
	if shared != nil && len(local) != 0 {
		contextFactory = newFactory(factory.context, NewRootReferenceWithLibraries(refs))
		for _, c := range g.Cycles {
			if local[c] {
				contextFactory.DeclareLibraries(c.Libraries)
			}
		}
	}
	type outcome struct {
		done    chan struct{}
		libs    []LibraryElementImpl
		err     error
		skipped bool
		reused  bool
		end     time.Duration
	}
	outcomes := map[*libgraph.Cycle]*outcome{}
	for _, c := range g.Cycles {
		o := &outcome{done: make(chan struct{})}
		if shared != nil && !local[c] {
			if stored, ok := shared.cycles[keys[c]]; ok {
				o.libs = stored.libs
				shared.stale = shared.stale || stored.source != cycleSource(c)
				close(o.done)
				o.reused = true
				shared.reused++
			}
		}
		outcomes[c] = o
	}
	sem := &linkSlots{free: runtime.GOMAXPROCS(0)}
	timings := os.Getenv("DARTGO_CYCLE_TIMINGS") != ""
	start := time.Now()
	rank := cycleRanks(g.Cycles)
	var toLink []*libgraph.Cycle
	for _, c := range g.Cycles {
		if !outcomes[c].reused {
			toLink = append(toLink, c)
		}
	}
	ahead := newParseAhead(parse, toLink, rank)
	parse = ahead.get
	for _, c := range g.Cycles {
		o := outcomes[c]
		if o.reused {
			continue
		}
		go func() {
			defer close(o.done)
			defer ahead.drop(c) // the trees of a skipped or failed cycle
			var last *libgraph.Cycle
			for _, d := range c.Deps {
				od := outcomes[d]
				<-od.done
				if last == nil || od.end > outcomes[last].end {
					last = d
				}
				if od.err != nil || od.skipped {
					o.skipped = true
				}
			}
			if o.skipped {
				return
			}
			sem.acquire(rank[c])
			defer sem.release(rank[c])
			cycleFactory := factory
			if local[c] {
				cycleFactory = contextFactory
			}
			began := time.Since(start)
			var parseTime atomic.Int64 // the cycle's libraries parse their parts in parallel
			timedParse := parse
			if timings {
				timedParse = func(f *libgraph.File) *ast.CompilationUnit {
					t := time.Now()
					defer func() { parseTime.Add(int64(time.Since(t))) }()
					return parse(f)
				}
			}
			pprof.Do(context.Background(), pprof.Labels("cycle", c.Libraries[0].URIString()), func(context.Context) {
				o.libs, o.err = linkCycle(cycleFactory, c, timedParse, func(n int, f func(int)) { sem.parallel(rank[c], n, f) })
			})
			o.end = time.Since(start)
			if timings {
				// DARTGO_CYCLE_TIMINGS: one line per linked cycle, to find the chain that bounds the link's wall time.
				after := ""
				if last != nil {
					after = last.Libraries[0].URIString()
				}
				fmt.Fprintf(os.Stderr, "dartgo cycle=%s libs=%d parse=%d start=%d end=%d after=%s\n", c.Libraries[0].URIString(), len(c.Libraries), time.Duration(parseTime.Load()).Milliseconds(), began.Milliseconds(), o.end.Milliseconds(), after)
			}
		}()
	}
	ahead.start(sem, runtime.GOMAXPROCS(0)) // after the cycles, so the first ones run at once
	result := &Result{Libraries: map[string]LibraryElementImpl{}, Factory: contextFactory}
	var errs []error
	var failed map[string]struct{}
	var stableFailed map[string]struct{}
	for _, c := range g.Cycles {
		o := outcomes[c]
		<-o.done
		if o.err != nil || o.skipped {
			if failed == nil {
				failed = make(map[string]struct{})
			}
			for _, lib := range c.Libraries {
				failed[lib.URIString()] = struct{}{}
				if contextFactory != factory && !local[c] {
					if stableFailed == nil {
						stableFailed = make(map[string]struct{})
					}
					stableFailed[lib.URIString()] = struct{}{}
				}
			}
		}
		switch {
		case o.err != nil:
			errs = append(errs, o.err)
		case o.skipped:
			errs = append(errs, fmt.Errorf("link: cycle of %s not linked: a dependency failed", c.Libraries[0].URIString()))
		default:
			for _, library := range o.libs {
				result.Libraries[library.Uri()] = library
			}
			if shared != nil && !local[c] && !o.reused {
				shared.cycles[keys[c]] = sharedCycle{o.libs, cycleSource(c)}
				for _, lib := range c.Libraries {
					shared.uriKey[lib.URIString()] = keys[c]
				}
			}
		}
	}
	ahead.finish()
	// The root maps stay read-only until every cycle stops using them.
	contextFactory.removeFailedLibraries(failed)
	factory.removeFailedLibraries(stableFailed)
	if _, sdkFailed := failed["dart:core"]; shared != nil && sdkFailed {
		// The provider may already point to the failed SDK elements. A retry
		// must build a new factory even after the failed references are gone.
		shared.factory = nil
		clear(shared.cycles)
		clear(shared.uriKey)
	}
	return result, errors.Join(errs...)
}

func linkCycle(factory *Factory, c *libgraph.Cycle, parse ParseFunc, parallel func(n int, f func(i int))) (_ []LibraryElementImpl, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("link: cycle of %s: %v\n%s", c.Libraries[0].URIString(), r, debug.Stack())
		}
	}()
	linker := linkWith(factory, c.Libraries, parse, parallel)
	builders := linker.BuilderList()
	libs := make([]LibraryElementImpl, len(builders))
	for i, builder := range builders {
		libs[i] = builder.Element()
	}
	if parallel != nil && len(libs) >= 2 {
		parallel(len(libs), func(i int) { detachRetainedNodes(libs[i]) })
	} else {
		for _, library := range libs {
			detachRetainedNodes(library)
		}
	}
	return libs, nil
}

// cycleRanks gives each cycle the source bytes on its longest path to a cycle that
// nothing depends on: an estimate of how much linking still waits on it.
func cycleRanks(cycles []*libgraph.Cycle) map[*libgraph.Cycle]int {
	dependents := make(map[*libgraph.Cycle][]*libgraph.Cycle, len(cycles))
	for _, c := range cycles {
		for _, d := range c.Deps {
			dependents[d] = append(dependents[d], c)
		}
	}
	rank := make(map[*libgraph.Cycle]int, len(cycles))
	for i := len(cycles) - 1; i >= 0; i-- { // dependencies come first
		c := cycles[i]
		after := 0
		for _, d := range dependents[c] {
			after = max(after, rank[d])
		}
		cost := 0
		for _, lib := range c.Libraries {
			cost += 2048 + lib.Size // fixed per-library work plus its source
			for _, part := range lib.Parts {
				if f := part.SelectedURI().File; f != nil {
					cost += f.Size
				}
			}
		}
		rank[c] = cost + after
	}
	return rank
}

// linkSlots limits how many cycles link at once and hands a freed slot to the
// waiting cycle with the highest rank, so the chain that bounds the link's wall
// time does not queue behind side branches. Parse-ahead work holds slots with a
// negative rank: it gets only slots no cycle waits for, and a cycle that finds no
// free slot takes over one that parse-ahead holds, running beside that parse until
// it ends instead of waiting for it.
// ponytail: linear scan of the waiters; a heap if cycles reach the tens of thousands.
type linkSlots struct {
	mu      sync.Mutex
	free    int
	parsing int // slots held by parse-ahead work
	taken   int // parse-ahead holders whose slot a cycle took over
	waits   []linkWaiter
}

type linkWaiter struct {
	rank  int
	ready chan struct{}
}

func (s *linkSlots) acquire(rank int) {
	s.mu.Lock()
	switch {
	case s.free > 0:
		s.free--
		if rank < 0 {
			s.parsing++
		}
		s.mu.Unlock()
		return
	case rank >= 0 && s.parsing > 0:
		s.parsing--
		s.taken++
		s.mu.Unlock()
		return
	}
	ready := make(chan struct{})
	s.waits = append(s.waits, linkWaiter{rank, ready})
	s.mu.Unlock()
	<-ready
}

func (s *linkSlots) release(rank int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rank < 0 {
		if s.taken > 0 { // this slot already went to a cycle
			s.taken--
			return
		}
		s.parsing--
	}
	if len(s.waits) == 0 {
		s.free++
		return
	}
	best := 0
	for i, w := range s.waits {
		if w.rank > s.waits[best].rank {
			best = i
		}
	}
	if s.waits[best].rank < 0 {
		s.parsing++
	}
	close(s.waits[best].ready)
	s.waits = slices.Delete(s.waits, best, best+1)
}

// cancel takes w out of the queue and reports whether it was still waiting; if not,
// the slot was handed to it and the caller must release it.
func (s *linkSlots) cancel(w linkWaiter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.waits {
		if s.waits[i].ready == w.ready {
			s.waits = slices.Delete(s.waits, i, i+1)
			return true
		}
	}
	return false
}

// parallel runs f(0..n-1) on the calling goroutine, which holds a slot for a cycle
// of the given rank, and on helpers that queue for slots at that rank and give up
// when the work runs out. Helpers never take over a parse-ahead slot, so they do not
// slow the cycles that run. A panic in f stops handing out work and is raised again
// on the calling goroutine once every helper has stopped: the panic of the lowest
// index, which is the one a serial run raises, as a *parallelPanic.
func (s *linkSlots) parallel(rank, n int, f func(i int)) {
	var next atomic.Int64
	var stopped atomic.Bool
	var mu sync.Mutex
	var first *parallelPanic
	work := func() {
		i := -1
		defer func() {
			if r := recover(); r != nil {
				stopped.Store(true)
				mu.Lock()
				if first == nil || i < first.index {
					first = &parallelPanic{i, r, debug.Stack()}
				}
				mu.Unlock()
			}
		}()
		for !stopped.Load() {
			i = int(next.Add(1) - 1)
			if i >= n {
				return
			}
			f(i)
		}
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) - 1 {
		w := linkWaiter{rank, make(chan struct{})}
		s.mu.Lock()
		if s.free > 0 {
			s.free--
			close(w.ready)
		} else {
			s.waits = append(s.waits, w)
		}
		s.mu.Unlock()
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-w.ready:
			case <-done:
				if s.cancel(w) {
					return
				}
			}
			defer s.release(rank)
			work()
		}()
	}
	work()
	close(done)
	wg.Wait()
	if first != nil {
		panic(first)
	}
}

// parallelPanic is what parallel panics with: the value f panicked with and the
// stack of the goroutine it panicked on, which the re-raised panic no longer has.
type parallelPanic struct {
	index int
	value any
	stack []byte
}

func (p *parallelPanic) String() string { return fmt.Sprintf("%v\n%s", p.value, p.stack) }
