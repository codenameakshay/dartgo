package link

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// LinkProject links every cycle of the graph into one factory, at most GOMAXPROCS
// cycles at a time, each as soon as the cycles it depends on are linked. A cycle that
// panics, or depends on one that failed, adds an error and leaves the others linking;
// the result holds the libraries of the cycles that linked.
func LinkProject(g *libgraph.Graph, parse ParseFunc) (*Result, error) {
	return linkProject(nil, g, parse)
}

// Link is LinkProject that reuses the cycles of earlier contexts and leaves its own for
// later ones.
func (s *Shared) Link(g *libgraph.Graph, parse ParseFunc) (*Result, error) {
	return linkProject(s, g, parse)
}

func linkProject(shared *Shared, g *libgraph.Graph, parse ParseFunc) (*Result, error) {
	var factory *Factory
	var keys map[*libgraph.Cycle]string
	if shared != nil {
		keys = cycleKeys(g)
		var ok bool
		if factory, ok = shared.factoryFor(g, keys); !ok {
			shared, keys = nil, nil
		}
	} else {
		factory = NewFactory(g.Ctx.Declared)
	}
	for _, c := range g.Cycles {
		factory.DeclareLibraries(c.Libraries)
	}
	type outcome struct {
		done    chan struct{}
		libs    []LibraryElementImpl
		err     error
		skipped bool
		reused  bool
	}
	outcomes := map[*libgraph.Cycle]*outcome{}
	for _, c := range g.Cycles {
		o := &outcome{done: make(chan struct{})}
		if shared != nil {
			if libs, ok := shared.cycles[keys[c]]; ok {
				o.libs = libs
				close(o.done)
				o.reused = true
				shared.reused++
			}
		}
		outcomes[c] = o
	}
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, c := range g.Cycles {
		o := outcomes[c]
		if o.reused {
			continue
		}
		go func() {
			defer close(o.done)
			for _, d := range c.Deps {
				od := outcomes[d]
				<-od.done
				if od.err != nil || od.skipped {
					o.skipped = true
				}
			}
			if o.skipped {
				return
			}
			sem <- struct{}{}
			defer func() { <-sem }()
			o.libs, o.err = linkCycle(factory, c, parse)
		}()
	}
	result := &Result{Libraries: map[string]LibraryElementImpl{}, Factory: factory}
	var errs []error
	var failed map[string]struct{}
	for _, c := range g.Cycles {
		o := outcomes[c]
		<-o.done
		if o.err != nil || o.skipped {
			if failed == nil {
				failed = make(map[string]struct{})
			}
			for _, lib := range c.Libraries {
				failed[lib.URIString()] = struct{}{}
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
			if shared != nil && !o.reused {
				shared.cycles[keys[c]] = o.libs
				for _, lib := range c.Libraries {
					shared.uriKey[lib.URIString()] = keys[c]
				}
			}
		}
	}
	if len(failed) != 0 {
		// The root map stays read-only until every cycle stops using it.
		for uri := range failed {
			factory.RootReference().RemoveLibrary(uri)
		}
		failedSet := OrderedSetFromGo(failed)
		factory.session.ClassHierarchy().RemoveOfLibraries(failedSet)
		factory.session.InheritanceManager().RemoveOfLibraries(failedSet)
	}
	return result, errors.Join(errs...)
}

func linkCycle(factory *Factory, c *libgraph.Cycle, parse ParseFunc) (_ []LibraryElementImpl, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("link: cycle of %s: %v\n%s", c.Libraries[0].URIString(), r, debug.Stack())
		}
	}()
	linker := Link(factory, c.Libraries, parse)
	libs := make([]LibraryElementImpl, 0, len(c.Libraries))
	for _, builder := range linker.BuilderList() {
		library := builder.Element()
		detachRetainedNodes(library)
		libs = append(libs, library)
	}
	return libs, nil
}
