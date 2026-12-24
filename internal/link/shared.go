package link

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"maps"
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Shared keeps the cycles linked by earlier contexts of one run, so a later context that
// reaches a cycle with the same sources, language versions, feature sets and
// dependencies (and the same SDK and declared variables) reuses its elements instead of
// linking it again. Contexts must link and resolve one after the other: the factory's
// reference tree is only read while one context's cycles run.
type Shared struct {
	factory  *Factory
	declared string
	sdk      string
	cycles   map[string]sharedCycle
	uriKey   map[string]string
	reused   int
	stale    bool
}

// sharedCycle is a linked cycle and a hash of the source it was linked from. Its key
// has only the API signature of files that have one, so the source may have changed since.
type sharedCycle struct {
	libs   []LibraryElementImpl
	source [32]byte
}

// Stale says that the last link reused a cycle linked from an earlier version of its
// source with the same API: its elements are right but may have old offsets.
func (s *Shared) Stale() bool { return s.stale }

// Reused counts the cycles that contexts took from the store instead of linking.
func (s *Shared) Reused() int { return s.reused }

// NewShared is an empty store.
func NewShared() *Shared {
	return &Shared{cycles: map[string]sharedCycle{}, uriKey: map[string]string{}}
}

func declaredKey(declared map[string]string) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(declared)) {
		fmt.Fprintf(&b, "%q=%q;", k, declared[k])
	}
	return b.String()
}

// cycleKeys is the reuse key of every cycle of g, by cycle. Dependencies come first in
// g.Cycles, so a cycle's key can fold in the keys of the cycles it imports.
func cycleKeys(g *libgraph.Graph) map[*libgraph.Cycle]string {
	keys := make(map[*libgraph.Cycle]string, len(g.Cycles))
	for _, c := range g.Cycles {
		h := sha256.New()
		for _, lib := range c.Libraries {
			h.Write([]byte("library\x00"))
			for _, f := range libgraph.FileKinds(lib) {
				k := fileKey(f, f == lib)
				h.Write(k[:])
			}
		}
		deps := make([]string, 0, len(c.Deps))
		for _, d := range c.Deps {
			deps = append(deps, keys[d])
		}
		slices.Sort(deps)
		for _, d := range deps {
			h.Write([]byte(d))
		}
		keys[c] = hex.EncodeToString(h.Sum(nil))
	}
	return keys
}

// fileKey is f's part of its cycle's key. It depends on f alone, and on whether f is the
// library or a part, which its kind settles: only an orphan part is linked as a library.
func fileKey(f *libgraph.File, library bool) [32]byte {
	if f.LinkKey != nil && library == f.IsLibrary() {
		return *f.LinkKey
	}
	h := sha256.New()
	content := f.Hash[:]
	if f.API != nil {
		content = f.API[:]
	}
	fmt.Fprintf(h, "%q\x00%q\x00%x\x00%v\x00%v\x00", f.URIString(), f.Path, content, f.Exists, f.Lang)
	if f.Override != nil {
		fmt.Fprintf(h, "%v", *f.Override)
	}
	if f.Features != nil {
		h.Write([]byte(f.Features.Key()))
	}
	h.Write([]byte{1})
	for _, d := range f.Imports {
		writeDirectiveKey(h, d)
	}
	if library && f.CoreImport != nil {
		writeDirectiveKey(h, f.CoreImport)
	}
	for _, d := range f.Exports {
		writeDirectiveKey(h, d)
	}
	for _, d := range f.Parts {
		writeDirectiveKey(h, d)
		fmt.Fprintf(h, "%t\x00", libgraph.IncludedPart(f, d) != nil)
	}
	sum := [32]byte(h.Sum(nil))
	if library == f.IsLibrary() {
		f.LinkKey = &sum
	}
	return sum
}

// cycleSource hashes the text of the cycle's own files.
func cycleSource(c *libgraph.Cycle) [32]byte {
	h := sha256.New()
	for _, lib := range c.Libraries {
		for _, f := range libgraph.FileKinds(lib) {
			h.Write(f.Hash[:])
		}
	}
	return [32]byte(h.Sum(nil))
}

// Dependency keys cover imported and exported libraries, but not invalid targets
// (such as an import of a part). These still affect the linked directive's URI.
func writeDirectiveKey(h hash.Hash, d *libgraph.DirectiveState) {
	u := d.SelectedURI()
	fmt.Fprintf(h, "%d\x00%d\x00", d.Selected, u.Kind)
	if u.Kind == libgraph.WithFile {
		fmt.Fprintf(h, "%q\x00%q\x00%t\x00", u.File.URIString(), u.File.Path, u.File.IsLibrary())
	}
}

// factoryFor is the shared factory when g can use it: its SDK and declared variables
// match the store's. Cycles whose libraries the store already holds from other
// sources, and the cycles that depend on them, are added to local: they link into a
// private copy of the reference tree and are not stored. Otherwise it is a private
// factory, and nothing of g is recorded. With exact, a cycle the store linked from
// another version of its source is local too.
func (s *Shared) factoryFor(g *libgraph.Graph, keys map[*libgraph.Cycle]string, local map[*libgraph.Cycle]bool, exact bool) (*Factory, map[*libgraph.Cycle]bool, bool) {
	declared, sdk := declaredKey(g.Ctx.Declared), fmt.Sprint(g.Ctx.SDK.Dir, g.Ctx.SDK.Embedder)
	if s.factory != nil && (s.declared != declared || s.sdk != sdk) {
		return NewFactory(g.Ctx.Declared), local, false
	}
	shared, cloned := local, false
	for _, c := range g.Cycles {
		if shared[c] {
			continue
		}
		conflict := false
		for _, lib := range c.Libraries {
			if k, ok := s.uriKey[lib.URIString()]; ok && k != keys[c] {
				conflict = true
			}
		}
		if stored, ok := s.cycles[keys[c]]; exact && ok && stored.source != cycleSource(c) {
			conflict = true
		}
		for _, dep := range c.Deps {
			conflict = conflict || shared[dep]
		}
		if conflict {
			if !cloned {
				shared, cloned = make(map[*libgraph.Cycle]bool, len(local)+1), true
				maps.Copy(shared, local)
			}
			shared[c] = true
		}
	}
	if !canShareSDK(g.Cycles, shared) {
		return NewFactory(g.Ctx.Declared), local, false
	}
	if s.factory == nil {
		s.factory, s.declared, s.sdk = NewFactory(g.Ctx.Declared), declared, sdk
	}
	return s.factory, shared, true
}

// The factory initializes types from dart:core and dart:async. Reuse must
// not supply them to a cycle that cannot reach both in its own graph.
func canShareSDK(cycles []*libgraph.Cycle, local map[*libgraph.Cycle]bool) bool {
	ready := make(map[*libgraph.Cycle]bool, len(cycles))
	for _, c := range cycles {
		var core, async bool
		for _, lib := range c.Libraries {
			switch lib.URIString() {
			case "dart:core":
				core = true
			case "dart:async":
				async = true
			}
		}
		if core || async {
			if !core || !async || local[c] {
				return false
			}
			ready[c] = true
			continue
		}
		for _, dep := range c.Deps {
			if ready[dep] {
				ready[c] = true
				break
			}
		}
		if !ready[c] {
			return false
		}
	}
	return len(cycles) != 0
}

// Body resolution updates linked declarations. A cycle that can see those
// declarations must use the same private copies and cannot be stored either.
func resolutionCycles(g *libgraph.Graph, roots []*libgraph.File) map[*libgraph.Cycle]bool {
	local := make(map[*libgraph.Cycle]bool, len(roots))
	for _, f := range roots {
		if c := f.Cycle(); c != nil {
			local[c] = true
		}
	}
	for _, c := range g.Cycles {
		for _, dep := range c.Deps {
			if local[dep] {
				local[c] = true
				break
			}
		}
	}
	return local
}
