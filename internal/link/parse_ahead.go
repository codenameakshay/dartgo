package link

import (
	"cmp"
	"runtime/debug"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/libgraph"
)

// parseAhead parses the files of cycles that still wait on their dependencies in
// link slots no cycle wants, so a cycle on the chain that bounds the link's wall time
// finds its syntax trees ready. Each tree is handed out once; a second request for
// the same file parses it again, as without parseAhead.
type parseAhead struct {
	parse ParseFunc
	units map[*libgraph.File]*aheadUnit // read-only once built
	order []*libgraph.File
	next  atomic.Int64
	stop  atomic.Bool
	wg    sync.WaitGroup

	// held is the source size of trees parsed ahead and not yet taken. Workers wait
	// while it is over parseAheadBudget, so the trees of the whole program do not
	// pile up before the cycles that need them link.
	mu    sync.Mutex
	freed sync.Cond
	held  int
}

// parseAheadBudget bounds held; a tree takes many times its source in memory.
const parseAheadBudget = 4 << 20

type aheadUnit struct {
	once     sync.Once
	taken    atomic.Bool
	unit     *ast.CompilationUnit
	panicked *parallelPanic // what parse panicked with and where, raised again in the cycle that wants the tree
	counted  bool           // in held; under parseAhead.mu
	released bool           // taken by the linker; under parseAhead.mu
}

// parse parses f once and reports whether this call did it.
func (u *aheadUnit) parse(parse ParseFunc, f *libgraph.File) (ran bool) {
	u.once.Do(func() {
		ran = true
		defer func() {
			if r := recover(); r != nil {
				u.panicked = &parallelPanic{value: r, stack: debug.Stack()}
			}
		}()
		u.unit = parse(f)
	})
	return ran
}

// newParseAhead queues the library and part files of cycles, highest rank first.
func newParseAhead(parse ParseFunc, cycles []*libgraph.Cycle, rank map[*libgraph.Cycle]int) *parseAhead {
	p := &parseAhead{parse: parse, units: map[*libgraph.File]*aheadUnit{}}
	p.freed.L = &p.mu
	cycles = slices.Clone(cycles)
	slices.SortStableFunc(cycles, func(a, b *libgraph.Cycle) int { return cmp.Compare(rank[b], rank[a]) })
	add := func(f *libgraph.File) {
		if f != nil && p.units[f] == nil {
			p.units[f] = &aheadUnit{}
			p.order = append(p.order, f)
		}
	}
	for _, c := range cycles {
		for _, lib := range c.Libraries {
			add(lib)
			for _, part := range lib.Parts {
				add(libgraph.IncludedPart(lib, part))
			}
		}
	}
	return p
}

// start starts the workers, one per slot.
func (p *parseAhead) start(sem *linkSlots, workers int) {
	for range workers {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for !p.stop.Load() {
				i := int(p.next.Add(1) - 1)
				if i >= len(p.order) {
					return
				}
				f := p.order[i]
				u := p.units[f]
				p.mu.Lock()
				for p.held >= parseAheadBudget && !p.stop.Load() {
					p.freed.Wait()
				}
				// Count the file before parsing it, so the workers together go
				// over the budget by one file at most.
				if !u.released {
					u.counted = true
					p.held += f.Size
				}
				p.mu.Unlock()
				ran := false
				if !u.taken.Load() {
					sem.acquire(-1) // after every cycle that is ready to link
					ran = !p.stop.Load() && !u.taken.Load() && u.parse(p.parse, f)
					sem.release(-1)
				}
				if !ran {
					p.mu.Lock()
					if u.counted && !u.released {
						u.counted = false
						p.held -= f.Size
						p.freed.Broadcast()
					}
					p.mu.Unlock()
				}
			}
		}()
	}
}

// get is the ParseFunc the linker uses.
func (p *parseAhead) get(f *libgraph.File) *ast.CompilationUnit {
	u := p.units[f]
	if u == nil || u.taken.Swap(true) {
		return p.parse(f)
	}
	u.parse(p.parse, f)
	unit, panicked := u.unit, u.panicked
	u.unit = nil
	p.release(u, f)
	if panicked != nil {
		panic(panicked)
	}
	return unit
}

// drop gives back the trees of c the linker did not take, because c was skipped
// or failed partway.
func (p *parseAhead) drop(c *libgraph.Cycle) {
	for _, lib := range c.Libraries {
		p.dropFile(lib)
		for _, part := range lib.Parts {
			p.dropFile(libgraph.IncludedPart(lib, part))
		}
	}
}

func (p *parseAhead) dropFile(f *libgraph.File) {
	u := p.units[f]
	if u == nil || u.taken.Swap(true) {
		return
	}
	u.once.Do(func() {}) // waits for a parse in progress, or stops one from starting
	u.unit, u.panicked = nil, nil
	p.release(u, f)
}

// release gives back the budget of f's tree, which the linker has taken or dropped.
func (p *parseAhead) release(u *aheadUnit, f *libgraph.File) {
	p.mu.Lock()
	u.released = true
	if u.counted {
		u.counted = false
		p.held -= f.Size
		p.freed.Broadcast()
	}
	p.mu.Unlock()
}

// finish stops the workers and waits for them.
func (p *parseAhead) finish() {
	p.stop.Store(true)
	p.mu.Lock()
	p.freed.Broadcast()
	p.mu.Unlock()
	p.wg.Wait()
}
