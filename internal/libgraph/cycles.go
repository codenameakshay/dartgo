package libgraph

import (
	"sort"

	"github.com/codenameakshay/dartgo/internal/project"
)

// Cycle is a strongly connected component of libraries and the cycles it depends on.
type Cycle struct {
	// Index counts cycles in the order they were evaluated: dependencies first.
	Index     int
	Libraries []*File // sorted by path
	Deps      []*Cycle
}

type node struct {
	file      *File
	index     int
	lowLink   int
	deps      []*node
	depsReady bool
}

type walker struct {
	g     *Graph
	nodes map[*File]*node
}

func (w *walker) node(f *File) *node {
	n, ok := w.nodes[f]
	if !ok {
		n = &node{file: f}
		w.nodes[f] = n
	}
	return n
}

// dependencies is _LibraryNode.computeDependencies: the libraries imported or
// exported by the library's files, in order, without repeats.
func (w *walker) dependencies(n *node) []*node {
	if n.depsReady {
		return n.deps
	}
	seen := map[*File]bool{}
	add := func(d *DirectiveState) {
		if u := d.SelectedURI(); u.Kind == WithFile && u.File.Kind == Library && !seen[u.File] {
			seen[u.File] = true
			n.deps = append(n.deps, w.node(u.File))
		}
	}
	for _, f := range FileKinds(n.file) {
		for _, d := range f.Imports {
			add(d)
		}
		if f == n.file && f.CoreImport != nil {
			add(f.CoreImport)
		}
		for _, d := range f.Exports {
			add(d)
		}
	}
	n.depsReady = true
	return n.deps
}

func (w *walker) evaluateScc(scc []*node) {
	sort.Slice(scc, func(i, j int) bool { return project.CompareDartStrings(scc[i].file.Path, scc[j].file.Path) < 0 })
	c := &Cycle{Index: len(w.g.Cycles)}
	seen := map[*Cycle]bool{}
	for _, n := range scc {
		for _, d := range n.deps {
			if d.file.cycle != nil && !seen[d.file.cycle] {
				seen[d.file.cycle] = true
				c.Deps = append(c.Deps, d.file.cycle)
			}
		}
	}
	for _, n := range scc {
		c.Libraries = append(c.Libraries, n.file)
	}
	w.g.Cycles = append(w.g.Cycles, c)
	for _, n := range scc {
		n.file.cycle = c
	}
}

// walk is DependencyWalker.walk: Tarjan's algorithm from start.
func (w *walker) walk(start *node) {
	if start.file.cycle != nil {
		return
	}
	index := 1
	var stack []*node
	var strongConnect func(n *node)
	strongConnect = func(n *node) {
		n.index, n.lowLink = index, index
		index++
		stack = append(stack, n)
		for _, d := range w.dependencies(n) {
			if d.file.cycle != nil {
				continue
			}
			if d == n {
				continue
			}
			if d.index == 0 {
				strongConnect(d)
				if d.lowLink < n.lowLink {
					n.lowLink = d.lowLink
				}
			} else if d.index < n.lowLink {
				n.lowLink = d.index
			}
		}
		if n.lowLink == n.index {
			var scc []*node
			for {
				other := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				scc = append(scc, other)
				if other == n {
					break
				}
			}
			w.evaluateScc(scc)
		}
	}
	strongConnect(start)
}

// ComputeCycles computes the library cycle of each library in roots, in order.
func (g *Graph) ComputeCycles(roots []*File) {
	for _, c := range g.Cycles {
		for _, f := range c.Libraries {
			f.cycle = nil
		}
	}
	g.Cycles = nil
	for _, r := range roots {
		w := &walker{g: g, nodes: map[*File]*node{}}
		w.walk(w.node(r))
	}
}

// Cycle is the cycle the library belongs to.
func (f *File) Cycle() *Cycle { return f.cycle }

// ComputeDocumentationCycles loads doc-imported libraries without adding them
// to the importing library's dependency cycle. Missing files still have empty
// library elements, as ordinary imports do.
func (g *Graph) ComputeDocumentationCycles() {
	for i := 0; i < len(g.Cycles); i++ {
		for _, library := range g.Cycles[i].Libraries {
			for _, file := range FileKinds(library) {
				for _, directive := range file.DocImports {
					uri := directive.SelectedURI()
					if uri.Kind == WithFile && uri.File.IsLibrary() {
						w := &walker{g: g, nodes: map[*File]*node{}}
						w.walk(w.node(uri.File))
					}
				}
			}
		}
	}
}
