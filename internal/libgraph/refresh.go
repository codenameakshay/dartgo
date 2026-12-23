package libgraph

import (
	"reflect"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

// Digest is a key of a file kept on the file. It holds until Refresh changes the file.
type Digest struct {
	Pubspec, Sum [32]byte
	Set          bool
}

// Refresh reads the files that changed since g was built, for a caller that knows the
// context did not change. It returns false when a change is more than new text, such as
// a new import or a file that appeared: then g is as it was, and out of date.
func (g *Graph) Refresh(sources *SourceCache) bool {
	if g.listed {
		return false // the graph depends on which files are in a directory
	}
	type change struct {
		file   *File
		source *sourceSnapshot
		view   *sourceView
	}
	files := make([]*File, 0, len(g.byPath))
	for _, f := range g.byPath {
		files = append(files, f)
	}
	var (
		mu      sync.Mutex
		changes []change
		stop    atomic.Bool
		next    atomic.Int64
		wg      sync.WaitGroup
	)
	for range min(runtime.GOMAXPROCS(0), maxReaders) {
		wg.Go(func() {
			for !stop.Load() {
				i := int(next.Add(1) - 1)
				if i >= len(files) {
					return
				}
				f := files[i]
				s := sources.load(g, f.Path)
				if s == f.source || (!s.exists && !f.Exists) {
					continue
				}
				c := change{file: f, source: s}
				if s.exists != f.Exists {
					stop.Store(true)
					return
				}
				if s.hash != f.Hash {
					c.view = s.directives(f.Features, f.Lang)
					if !reflect.DeepEqual(c.view.override, f.Override) || !sameDirectives(c.view.unlinked, f.Unlinked) {
						stop.Store(true)
						return
					}
				}
				mu.Lock()
				changes = append(changes, c)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if stop.Load() {
		return false
	}
	g.sources = sources
	for _, c := range changes {
		f := c.file
		f.source = c.source
		if c.view == nil {
			continue // written again with the same text
		}
		f.Hash, f.Size = c.source.hash, len(c.source.text)
		f.API, f.LinkKey, f.Digests = nil, nil, [2]Digest{}
		f.Unlinked = c.view.unlinked
		update := func(states []*DirectiveState, directives []Directive) {
			for i, d := range directives {
				states[i].Directive = d // the offsets
			}
		}
		update(f.Imports, f.Unlinked.Imports)
		update(f.Exports, f.Unlinked.Exports)
		update(f.Parts, f.Unlinked.Parts)
		update(f.DocImports, f.docDirectives())
	}
	return true
}

// sameDirectives says whether a and b differ in offsets at most.
func sameDirectives(a, b *Unlinked) bool {
	plain := func(u *Unlinked) Unlinked {
		c := *u
		for _, list := range []*[]Directive{&c.LibraryDocs, &c.PartOfNameDocs, &c.PartOfURIDocs, &c.Imports, &c.Exports, &c.Parts} {
			*list = slices.Clone(*list)
			for i := range *list {
				(*list)[i].Offset = 0
			}
		}
		return c
	}
	return reflect.DeepEqual(plain(a), plain(b))
}

// LimitCycles leaves in g.Cycles the cycles that ComputeCycles(roots) and
// ComputeDocumentationCycles would find, given the cycles of more roots. restore puts
// the others back.
func (g *Graph) LimitCycles(roots []*File) (restore func()) {
	all := g.Cycles
	reached := make(map[*Cycle]bool, len(all))
	var visit func(c *Cycle)
	visit = func(c *Cycle) {
		if c == nil || reached[c] {
			return
		}
		reached[c] = true
		for _, d := range c.Deps {
			visit(d)
		}
		for _, lib := range c.Libraries {
			for _, f := range FileKinds(lib) {
				for _, d := range f.DocImports {
					if u := d.SelectedURI(); u.Kind == WithFile && u.File.IsLibrary() {
						visit(u.File.cycle)
					}
				}
			}
		}
	}
	for _, r := range roots {
		visit(r.cycle)
	}
	g.Cycles = make([]*Cycle, 0, len(reached))
	for _, c := range all {
		if reached[c] {
			g.Cycles = append(g.Cycles, c)
		}
	}
	return func() { g.Cycles = all }
}
