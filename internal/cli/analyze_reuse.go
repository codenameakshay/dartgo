package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

// discovery is what one request found out about its targets before linking. The worker
// keeps it for the next request with the same targets, which can use it when nothing
// changed since but the text of analyzed files.
type discovery struct {
	roots []diagsRoot
	// snap covers every file, directory and probe that roots depends on. It is what lets
	// the whole-run cache answer without looking for roots.
	snap     *analyzecache.ContextSnapshot
	pubspecs *analyzecache.Pubspecs
	graphs   map[*libgraph.Context]*contextGraph
}

// contextGraph is the library graph of one context root, and what follows from it.
type contextGraph struct {
	g        *libgraph.Graph
	analyzed []string
	libs     []*libgraph.File // the libraries to analyze, in the order of analyzed
	roots    []*libgraph.File // libs by path
	// options are the analysis options of each library, and requested the library that
	// reports each analyzed file.
	options   map[*libgraph.File]*project.Options
	requested map[string]*libgraph.File
	files     []*libgraph.File // every file of the graph
	// results are the libraries' results in the last run, by API key.
	results map[[32]byte][]*diagsFile
	// fixed: a part's library came from a second graph, which Refresh does not cover.
	fixed bool
}

// maxDiscoveries bounds the targets the worker remembers, unless DARTGO_DAEMON_MAX_PACKAGES
// does. An editor or a script asks for a few; the rest is discovered again.
const maxDiscoveries = 8

func discoveryKey(targetItems []string, sdk string, usePlugins bool, store *analyzecache.Store) string {
	return fmt.Sprintf("%q %q %t %q", targetItems, sdk, usePlugins, store.Dir())
}

// takeDiscovery returns the discovery kept under key if it still holds, brought up to
// date. It is no longer kept then: a request that fails must not leave half of its work.
func (w *workerState) takeDiscovery(key string, store *analyzecache.Store) *discovery {
	d := w.discoveries[key]
	if d == nil {
		return nil
	}
	w.drop(key)
	analyzed := map[string]bool{}
	for _, dr := range d.roots {
		for _, path := range dr.analyzed {
			analyzed[path] = strings.HasSuffix(path, ".dart")
		}
	}
	if d.snap = store.RefreshSnapshot(d.snap, func(path string) bool { return analyzed[path] }); d.snap == nil {
		return nil
	}
	if d.pubspecs = d.pubspecs.Refresh(store); d.pubspecs == nil {
		return nil
	}
	return d
}

func (w *workerState) keepDiscovery(key string, d *discovery) {
	w.drop(key)
	w.keepNewest(w.maxDiscoveries - 1)
	w.discoveries[key] = d
	w.recent = append(w.recent, key)
}

func (w *workerState) drop(key string) {
	delete(w.discoveries, key)
	w.recent = slices.DeleteFunc(w.recent, func(k string) bool { return k == key })
}

// keepNewest forgets all but the n targets that were used last.
func (w *workerState) keepNewest(n int) {
	for len(w.recent) > n {
		w.drop(w.recent[0])
	}
}

// packageVersion is where a package is and its language version.
type packageVersion struct {
	lib  string
	lang project.Version
}

// notePackages drops the linked libraries when a package of a context root moved since the
// root's last discovery, as after `flutter pub upgrade`. They hold one version of each
// library. With the old one kept, every request would link the new one again, and all that
// imports it.
func (w *workerState) notePackages(roots []diagsRoot) {
	moved := false
	for _, dr := range roots {
		if dr.cr.WS.Packages == nil {
			continue
		}
		old, now := w.packages[dr.cr.Root], map[string]packageVersion{}
		for _, p := range dr.cr.WS.Packages.List {
			v := packageVersion{lib: p.LibDir()}
			if p.Version != nil {
				v.lang = *p.Version
			}
			before, ok := old[p.Name]
			moved = moved || ok && before != v
			now[p.Name] = v
		}
		w.packages[dr.cr.Root] = now
	}
	if moved {
		w.links = link.NewShared()
	}
}

// graph is the library graph of dr with its cycles, from the last request if it can be
// brought up to date.
func (s *diagsSession) graph(dr diagsRoot) *contextGraph {
	if s.discovery != nil {
		if c := s.discovery.graphs[dr.ctx]; c != nil && slices.Equal(c.analyzed, dr.analyzed) && c.g.Refresh(&s.sources) {
			return c
		}
	}
	c := s.buildGraph(dr)
	if s.discovery != nil {
		delete(s.discovery.graphs, dr.ctx)
		if !c.fixed {
			s.discovery.graphs[dr.ctx] = c
		}
	}
	return c
}
